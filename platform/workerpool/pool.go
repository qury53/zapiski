// Package workerpool реализует ограниченный пул фоновых воркеров.
//
// Зачем это нужно:
// некоторые операции длятся дольше, чем gRPC-запрос (например, генерация
// квиза нейросетью занимает 30-90 секунд). Такую операцию нельзя выполнять
// прямо в обработчике запроса: клиент отвалится по таймауту, а при отмене
// контекста работа оборвётся на середине.
//
// Решение: обработчик запроса только кладёт задачу в очередь и сразу
// отвечает клиенту. Отдельные горутины (воркеры) берут задачи из очереди
// и выполняют их в фоне, уже не завися от клиентского запроса.
//
// Схема:
//
//	Submit(job) ──> [jobs: буферизованный канал] ──> worker 1
//	                                              ├─> worker 2
//	                                              └─> worker N
package workerpool

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
)

var (
	// ErrStopped возвращается, если Submit вызван после Stop.
	ErrStopped = errors.New("workerpool: pool is stopped")

	// ErrQueueFull возвращается, когда очередь заполнена.
	// Вызывающий сам решает, что делать: вернуть 429, пометить задачу
	// failed, попробовать позже и т.п.
	ErrQueueFull = errors.New("workerpool: queue is full")
)

// Handler — это сама работа над одной задачей.
//
// Пул не знает, что именно делает Handler. Он просто вызывает его
// и смотрит на ошибку. Для quiz Handler будет "сгенерировать вопросы
// и сохранить их в БД".
//
// ctx ограничен JobTimeout и отменяется при остановке пула, поэтому
// внутри Handler нужно передавать его в БД/HTTP-вызовы.
type Handler[T any] func(ctx context.Context, job T) error

// Config — настройки пула.
type Config struct {
	// Workers — сколько задач обрабатывать одновременно.
	// Для LLM-генерации обычно 2-4: больше — риск получить 429 от провайдера.
	Workers int

	// QueueSize — сколько задач может ждать в очереди.
	// 0 — очередь без буфера: задача принимается, только если воркер
	// прямо сейчас готов её взять.
	QueueSize int

	// JobTimeout — максимальное время на одну задачу.
	// Должен быть больше таймаута HTTP-клиента провайдера (у SmartAPI 90 с),
	// иначе вы будете отменять почти успешные запросы.
	JobTimeout time.Duration
}

func (c Config) validate() error {
	if c.Workers < 1 {
		return fmt.Errorf("workers must be >= 1, got %d", c.Workers)
	}

	if c.QueueSize < 0 {
		return fmt.Errorf("queue size must be >= 0, got %d", c.QueueSize)
	}

	if c.JobTimeout <= 0 {
		return fmt.Errorf("job timeout must be > 0, got %s", c.JobTimeout)
	}

	return nil
}

// Pool — очередь задач и фиксированное число воркеров.
//
// T — тип задачи. Для quiz это int64 (id квиза), но пул универсальный:
// можно сделать Pool[string], Pool[*domain.Quiz] и т.д.
type Pool[T any] struct {
	cfg     Config
	log     *logger.Logger
	handler Handler[T]

	// jobs — и есть очередь. Буферизованный канал: Submit кладёт,
	// воркеры читают. Размер буфера = cfg.QueueSize.
	jobs chan T

	// baseCtx — корень для контекстов задач.
	// ВАЖНО: он не связан с контекстом gRPC-запроса, поэтому задача
	// продолжит работать, даже когда клиент уже получил ответ и отключился.
	baseCtx context.Context
	cancel  context.CancelFunc

	// mu защищает closed и отправку в jobs.
	//
	// Зачем RWMutex: нельзя закрыть канал, пока в него кто-то отправляет,
	// иначе будет panic "send on closed channel". Submit держит RLock
	// на всё время отправки, Stop берёт Lock и только потом закрывает канал.
	mu     sync.RWMutex
	closed bool

	// wg позволяет Stop дождаться, пока все воркеры закончат работу.
	wg sync.WaitGroup
}

// New создаёт пул, но НЕ запускает воркеров. Для запуска вызовите Start.
//
// Параметры:
//   - cfg     — сколько воркеров, какой размер очереди, какой таймаут;
//   - log     — логгер приложения;
//   - handler — функция, которую будут вызывать воркеры.
//
// T выводится автоматически из handler. Если handler имеет тип
// func(context.Context, int64) error, то получится *Pool[int64].
func New[T any](
	cfg Config,
	log *logger.Logger,
	handler Handler[T],
) (*Pool[T], error) {
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("workerpool: invalid config: %w", err)
	}

	if log == nil {
		return nil, errors.New("workerpool: logger is nil")
	}

	if handler == nil {
		return nil, errors.New("workerpool: handler is nil")
	}

	baseCtx, cancel := context.WithCancel(context.Background())

	return &Pool[T]{
		cfg:     cfg,
		log:     log,
		handler: handler,
		jobs:    make(chan T, cfg.QueueSize),
		baseCtx: baseCtx,
		cancel:  cancel,
	}, nil
}

// Start запускает cfg.Workers горутин.
// Вызывать один раз после New и до Submit.
func (p *Pool[T]) Start() {
	for i := 0; i < p.cfg.Workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// worker — тело одной горутины.
//
// range по каналу читает задачи, пока канал не закрыт (это делает Stop).
// Когда канал закрыт и очередь опустела, цикл завершается сам.
func (p *Pool[T]) worker(id int) {
	defer p.wg.Done()

	for job := range p.jobs {
		p.handle(id, job)
	}
}

// handle вызывает пользовательский Handler для одной задачи.
func (p *Pool[T]) handle(workerID int, job T) {
	// Паника внутри Handler не должна ронять весь процесс.
	// Восстанавливаемся, логируем и продолжаем брать следующие задачи.
	defer func() {
		if r := recover(); r != nil {
			p.log.Error(
				"workerpool: panic in handler",
				slog.Int("worker", workerID),
				slog.Any("panic", r),
				slog.String("stack", string(debug.Stack())),
			)
		}
	}()

	// У каждой задачи свой контекст с таймаутом.
	// Он отменяется, если:
	//   1) истёк JobTimeout;
	//   2) пул остановлен и Stop не дождался завершения.
	ctx, cancel := context.WithTimeout(p.baseCtx, p.cfg.JobTimeout)
	defer cancel()

	if err := p.handler(ctx, job); err != nil {
		p.log.Error(
			"workerpool: job failed",
			slog.Int("worker", workerID),
			slog.Any("error", err),
		)
	}
}

// Submit кладёт задачу в очередь, НЕ блокируясь.
//
// Если очередь заполнена — сразу возвращает ErrQueueFull.
// Это осознанный выбор: лучше быстро сказать клиенту "попробуйте позже",
// чем копить бесконечное число ожидающих горутин и запросов.
func (p *Pool[T]) Submit(job T) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.closed {
		return ErrStopped
	}

	select {
	case p.jobs <- job:
		return nil
	default:
		return ErrQueueFull
	}
}

// QueueLen возвращает текущее число задач, ждущих в очереди.
// Полезно для метрик и логов.
func (p *Pool[T]) QueueLen() int {
	return len(p.jobs)
}

// Stop перестаёт принимать новые задачи, даёт воркерам доработать то,
// что уже лежит в очереди, и ждёт их завершения.
//
// ctx ограничивает ожидание: если воркеры не успели за отведённое время,
// текущие задачи отменяются по контексту, а Stop возвращает ошибку ctx.
// Незавершённые задачи должны быть восстановлены при следующем старте
// приложения (например, квизы со статусом pending).
func (p *Pool[T]) Stop(ctx context.Context) error {
	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		return nil
	}

	p.closed = true
	close(p.jobs) // после этого worker-циклы завершатся, когда доедят очередь
	p.mu.Unlock()

	done := make(chan struct{})

	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Все задачи доработаны.
		p.cancel()
		return nil

	case <-ctx.Done():
		// Не успели. Отменяем текущие задачи, чтобы не висели вечно.
		p.cancel()
		return ctx.Err()
	}
}
