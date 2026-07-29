export type KeyVariant = 'digit' | 'operation' | 'control' | 'equals';

interface KeyButtonProps {
  label: string;
  onPress: () => void;
  variant: KeyVariant;
  disabled: boolean;
  /** Read by screen readers when the label is a symbol such as "÷". */
  description: string;
}

/** One key on the keypad. */
export function KeyButton({ label, onPress, variant, disabled, description }: KeyButtonProps) {
  return (
    <button
      type="button"
      className={`key key--${variant}`}
      onClick={onPress}
      disabled={disabled}
      aria-label={description}
      title={description}
    >
      {label}
    </button>
  );
}
