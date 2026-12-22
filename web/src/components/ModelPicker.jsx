import { MODEL_GROUPS, isKnownModelId } from '../data/models.js';
import { cn } from '../utils/format.js';

export default function ModelPicker({
  value = '',
  onChange,
  compact = false,
  label = 'Модель',
}) {
  const selected = isKnownModelId(value) ? value : '';

  return (
    <div className={cn('model-picker', compact && 'compact')}>
      {label && <span className="model-picker-label">{label}</span>}
      <select
        className="select model-picker-select"
        value={selected}
        onChange={(event) => onChange?.(event.target.value)}
        title="Модель для генерации ответа"
      >
        <option value="">По умолчанию</option>
        {MODEL_GROUPS.map((group) => (
          <optgroup key={group.id} label={group.label}>
            {group.models.map((model) => (
              <option key={model.id} value={model.id}>
                {model.label}
              </option>
            ))}
          </optgroup>
        ))}
      </select>
    </div>
  );
}
