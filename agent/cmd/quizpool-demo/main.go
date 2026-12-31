// Демонстрация работы workerpool: имитирует генерацию квизов.
//
// Запуск из папки agent:
//
//	go run ./cmd/quizpool-demo
//
// Что происходит:
//  1. Создаётся пул из 2 воркеров с очередью на 2 задачи.
//  2. "RPC" быстро кладёт 5 задач в очередь и печатает результат Submit.
//  3. Воркеры по очереди "генерируют" квизы по 2 секунды.
//  4. Stop дожидается, пока доедят оставшиеся задачи.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/workerpool"
)

func main() {
	log := logger.New(
		&logger.Config{LogLevel: int(slog.LevelInfo)},
		"quiz-demo",
	)

	// 1. Создаём пул. handler — это функция generateQuiz,
	//    которая будет вызвана для каждого quizID.
	pool, err := workerpool.New(
		workerpool.Config{
			Workers:    2,                // два "повара"
			QueueSize:  2,                // на листке помещается 2 заказа
			JobTimeout: 10 * time.Second, // на один квиз не больше 10 секунд
		},
		log,
		generateQuiz,
	)
	if err != nil {
		panic(err)
	}

	// 2. Запускаем воркеров. После этого они ждут задачи из канала.
	pool.Start()
	fmt.Println("пул запущен: 2 воркера, очередь на 2 задачи")

	// Небольшая пауза, чтобы оба воркера успели встать в ожидание задачи.
	// Без неё первые задачи могут попасть в буфер, а не сразу к воркерам,
	// и вывод про переполнение очереди будет зависеть от планировщика.
	time.Sleep(100 * time.Millisecond)

	// 3. Имитируем 5 RPC-запросов GenerateQuiz.
	//    Submit не ждёт генерации: он только кладёт id в очередь.
	for id := int64(1); id <= 5; id++ {
		err := pool.Submit(id)
		fmt.Printf("GenerateQuiz(quiz=%d) -> %v\n", id, err)
	}

	// 4. Даём воркерам поработать, затем корректно останавливаем пул.
	//    К этому моменту квизы 1 и 2 уже готовы, а 3 и 4 ещё в работе.
	time.Sleep(2500 * time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Println("останавливаем пул, ждём текущие задачи...")

	if err := pool.Stop(ctx); err != nil {
		fmt.Printf("Stop: %v\n", err)
	}

	fmt.Println("пул остановлен")
}

// generateQuiz — та самая долгая работа, которую нельзя делать в RPC.
// Пул передаёт сюда ctx (с таймаутом) и job (id квиза int64).
func generateQuiz(ctx context.Context, quizID int64) error {
	fmt.Printf("  воркер: начал квиз %d\n", quizID)

	select {
	case <-time.After(2 * time.Second):
		fmt.Printf("  воркер: закончил квиз %d\n", quizID)
		return nil

	case <-ctx.Done():
		// Так задача отреагирует на JobTimeout или на Stop, который не успел.
		fmt.Printf("  воркер: отменил квиз %d: %v\n", quizID, ctx.Err())
		return ctx.Err()
	}
}
