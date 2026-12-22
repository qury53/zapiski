import { useMemo } from 'react';
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';

// Модели иногда пишут формулы через \(...\) и \[...\], а remark-math понимает
// только $...$ и $$...$$. Конвертируем делимитеры вне блоков кода.
function normalizeMath(source = '') {
  const parts = String(source).split(/(```[\s\S]*?```)/g);

  return parts
    .map((part) => {
      if (part.startsWith('```')) return part;

      return part
        .replace(/\\\[([\s\S]*?)\\\]/g, (_, expr) => `\n$$\n${expr.trim()}\n$$\n`)
        .replace(/\\\(([\s\S]*?)\\\)/g, (_, expr) => `$${expr.trim()}$`);
    })
    .join('');
}

export default function Markdown({ children }) {
  const content = useMemo(() => normalizeMath(children || ''), [children]);

  return (
    <div className="markdown">
      <ReactMarkdown
        remarkPlugins={[remarkGfm, remarkMath]}
        rehypePlugins={[rehypeKatex]}
      >
        {content}
      </ReactMarkdown>
    </div>
  );
}
