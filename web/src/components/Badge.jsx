import { cn } from '../utils/format.js';

export default function Badge({ children, variant = 'neutral', dot = false, className }) {
  return (
    <span className={cn('badge', `badge-${variant}`, className)}>
      {dot && <span className="badge-dot" />}
      {children}
    </span>
  );
}
