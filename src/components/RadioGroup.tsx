import type { Option } from '../types';

type Props = {
  name: string;
  legend: string;
  options: Option[];
  value: string;
  onChange: (value: string) => void;
  error?: string;
};

/**
 * A set of radio buttons under one question. The fieldset and legend tie the
 * question to every choice for keyboard and screen reader users.
 */
export default function RadioGroup({ name, legend, options, value, onChange, error }: Props) {
  return (
    <fieldset className="field" aria-describedby={error ? `${name}-error` : undefined}>
      <legend>{legend}</legend>
      {options.map((option) => (
        <label key={option.id} className="choice">
          <input
            type="radio"
            name={name}
            value={option.id}
            checked={value === option.id}
            aria-invalid={error ? true : undefined}
            onChange={() => onChange(option.id)}
          />
          <span>{option.label}</span>
        </label>
      ))}
      {error && (
        <p className="error" id={`${name}-error`}>
          {error}
        </p>
      )}
    </fieldset>
  );
}
