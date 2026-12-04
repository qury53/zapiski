import {
  AlertTriangle,
  CheckCircle2,
  Info,
  X,
  XCircle,
} from 'lucide-react';
import { useApp } from '../context/AppContext.jsx';
import { cn } from '../utils/format.js';

const icons = {
  success: CheckCircle2,
  info: Info,
  warning: AlertTriangle,
  error: XCircle,
};

export default function Toast() {
  const { toast, dismissToast } = useApp();
  if (!toast) return null;

  const Icon = icons[toast.variant] || Info;

  return (
    <div className={cn('toast', `toast-${toast.variant}`)} role="status">
      <Icon size={19} />
      <span>{toast.message}</span>
      <button
        className="toast-close"
        onClick={dismissToast}
        aria-label="Закрыть уведомление"
      >
        <X size={15} />
      </button>
    </div>
  );
}
