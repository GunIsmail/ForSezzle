import type { Operation } from '../api/types';
import { KeyButton } from './KeyButton';

interface KeypadProps {
  operations: Operation[];
  disabled: boolean;
  onDigit: (digit: string) => void;
  onDecimal: () => void;
  onToggleSign: () => void;
  onBackspace: () => void;
  onClear: () => void;
  onOperation: (operation: Operation) => void;
  onEquals: () => void;
}

const digits = ['7', '8', '9', '4', '5', '6', '1', '2', '3'];

/**
 * The keys.
 *
 * The digits and controls are fixed, but the operation row is built from what
 * the backend reports, so the keypad can never offer an operation the service
 * does not know about.
 */
export function Keypad({
  operations,
  disabled,
  onDigit,
  onDecimal,
  onToggleSign,
  onBackspace,
  onClear,
  onOperation,
  onEquals,
}: KeypadProps) {
  return (
    <div className="keypad">
      <div className="keypad__controls">
        <KeyButton label="C" description="Clear everything" variant="control" disabled={disabled} onPress={onClear} />
        <KeyButton
          label="⌫"
          description="Delete the last digit"
          variant="control"
          disabled={disabled}
          onPress={onBackspace}
        />
        <KeyButton label="±" description="Change the sign" variant="control" disabled={disabled} onPress={onToggleSign} />
      </div>

      <div className="keypad__operations">
        {operations.map((operation) => (
          <KeyButton
            key={operation.operation}
            label={operation.symbol}
            description={operation.summary}
            variant="operation"
            disabled={disabled}
            onPress={() => onOperation(operation)}
          />
        ))}
      </div>

      <div className="keypad__digits">
        {digits.map((digit) => (
          <KeyButton
            key={digit}
            label={digit}
            description={digit}
            variant="digit"
            disabled={disabled}
            onPress={() => onDigit(digit)}
          />
        ))}
        <KeyButton label="0" description="0" variant="digit" disabled={disabled} onPress={() => onDigit('0')} />
        <KeyButton label="." description="Decimal point" variant="digit" disabled={disabled} onPress={onDecimal} />
        <KeyButton label="=" description="Calculate the result" variant="equals" disabled={disabled} onPress={onEquals} />
      </div>
    </div>
  );
}
