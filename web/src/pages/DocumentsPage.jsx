import { useRef } from 'react';
import {
  FileText,
  ListChecks,
  Sparkles,
  Trash2,
  UploadCloud,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import { useApp } from '../context/AppContext.jsx';
import { formatBytes, formatRelative, plural } from '../utils/format.js';

export default function DocumentsPage() {
  const { documents, uploadDocument, deleteDocument, startQuizFromDocument } =
    useApp();
  const fileRef = useRef(null);

  const handleFiles = (files) => {
    const file = files?.[0];
    if (file) uploadDocument(file);
  };

  return (
    <div className="stack-lg">
      <div className="page-heading">
        <div>
          <span className="section-label">Материалы</span>
          <h2>Документы</h2>
          <p>
            Загружайте PDF и текстовые файлы — они пригодятся для чата и
            генерации квизов.
          </p>
        </div>
        <button
          className="btn btn-primary"
          onClick={() => fileRef.current?.click()}
        >
          <UploadCloud size={17} />
          Загрузить документ
        </button>
      </div>

      <div className="documents-layout">
        <section className="card document-panel">
          <div className="panel-head">
            <div>
              <span className="section-label">Хранилище</span>
              <h3>
                {documents.length}{' '}
                {plural(documents.length, ['документ', 'документа', 'документов'])}
              </h3>
            </div>
            <button
              className="icon-btn icon-btn-sm"
              onClick={() => fileRef.current?.click()}
              title="Загрузить документ"
              aria-label="Загрузить документ"
            >
              <UploadCloud size={16} />
            </button>
          </div>

          <div
            className="dropzone"
            onClick={() => fileRef.current?.click()}
            onDragOver={(event) => event.preventDefault()}
            onDrop={(event) => {
              event.preventDefault();
              handleFiles(event.dataTransfer.files);
            }}
            role="button"
            tabIndex={0}
            onKeyDown={(event) => {
              if (event.key === 'Enter' || event.key === ' ') {
                fileRef.current?.click();
              }
            }}
          >
            <UploadCloud size={20} />
            <strong>Загрузить PDF или текст</strong>
            <span>Перетащите файл сюда или нажмите</span>
          </div>
          <input
            ref={fileRef}
            type="file"
            accept=".pdf,.txt,.doc,.docx,application/pdf,text/plain"
            hidden
            onChange={(event) => {
              handleFiles(event.target.files);
              event.target.value = '';
            }}
          />

          <div className="document-list">
            {documents.map((document) => (
              <div className="document-item" key={document.id}>
                <span className="document-icon">
                  <FileText size={16} />
                </span>
                <div className="document-main">
                  <strong title={document.filename}>{document.filename}</strong>
                  <span>
                    {formatBytes(document.sizeBytes)} ·{' '}
                    {formatRelative(document.createdAt)}
                  </span>
                </div>
                {document.status === 'ready' ? (
                  <button
                    className="icon-btn icon-btn-sm"
                    onClick={() => startQuizFromDocument(document)}
                    title="Создать квиз"
                    aria-label="Создать квиз по документу"
                  >
                    <ListChecks size={15} />
                  </button>
                ) : (
                  <Badge
                    variant={document.status === 'pending' ? 'yellow' : 'red'}
                  >
                    {document.status === 'pending' ? '…' : '!'}
                  </Badge>
                )}
                <button
                  className="icon-btn icon-btn-sm icon-btn-danger"
                  onClick={() => deleteDocument(document.id)}
                  title="Удалить документ"
                  aria-label="Удалить документ"
                >
                  <Trash2 size={14} />
                </button>
              </div>
            ))}
            {documents.length === 0 && (
              <div className="document-empty">Пока нет загруженных файлов</div>
            )}
          </div>
        </section>

        <aside className="documents-aside">
          <section className="card tip-card">
            <span className="tip-icon">
              <Sparkles size={18} />
            </span>
            <h3>Как это работает</h3>
            <ol>
              <li>Загрузите PDF или текстовый документ.</li>
              <li>Дождитесь обработки файла.</li>
              <li>Используйте его в чате или создайте по нему квиз.</li>
            </ol>
          </section>
        </aside>
      </div>
    </div>
  );
}
