import type { Operation } from '../api/types';
import { formatNumber, parseEntry } from './format';

/**
 * A calculation the backend still has to run.
 *
 * The reducer never calls the API itself. It only records what needs to be
 * calculated, and the hook that owns the reducer sends the request. That keeps
 * this file a plain function of state and action, which is what makes it easy
 * to test — the same split the backend makes between the calculator package
 * and the HTTP layer.
 */
export interface CalculationRequest {
  operation: string;
  operands: number[];
}

export interface CalculatorState {
  /** The number being typed, shown large on the display. */
  entry: string;
  /** The smaller line above the entry, for example "12 ÷". */
  expression: string;
  /** The left operand, kept while the second one is being typed. */
  storedValue: number | null;
  /** The operation waiting for its second operand. */
  pendingOperation: Operation | null;
  /** An operation chosen while another one was still running. */
  queuedOperation: Operation | null;
  /** True when the next digit replaces the entry instead of being appended. */
  replaceEntry: boolean;
  /** True while a request is in flight, which disables the keypad. */
  isCalculating: boolean;
  /** What the hook should send, or null when there is nothing to send. */
  request: CalculationRequest | null;
  /** The message shown in the error area, or null when there is no error. */
  errorMessage: string | null;
}

export type CalculatorAction =
  | { type: 'digit'; digit: string }
  | { type: 'decimal' }
  | { type: 'toggleSign' }
  | { type: 'backspace' }
  | { type: 'clear' }
  | { type: 'chooseOperation'; operation: Operation }
  | { type: 'equals' }
  | { type: 'calculationSucceeded'; result: number }
  | { type: 'calculationFailed'; message: string };

export const initialState: CalculatorState = {
  entry: '0',
  expression: '',
  storedValue: null,
  pendingOperation: null,
  queuedOperation: null,
  replaceEntry: false,
  isCalculating: false,
  request: null,
  errorMessage: null,
};

/** How many digits may be typed, so the display cannot overflow. */
const maxEntryDigits = 16;

export function calculatorReducer(state: CalculatorState, action: CalculatorAction): CalculatorState {
  // The keypad is disabled while a request is in flight, but a keyboard press
  // could still arrive, and it must not change the state under the request.
  if (state.isCalculating && action.type !== 'calculationSucceeded' && action.type !== 'calculationFailed') {
    return state;
  }

  switch (action.type) {
    case 'digit':
      return typeDigit(state, action.digit);
    case 'decimal':
      return typeDecimal(state);
    case 'toggleSign':
      return toggleSign(state);
    case 'backspace':
      return backspace(state);
    case 'clear':
      return initialState;
    case 'chooseOperation':
      return chooseOperation(state, action.operation);
    case 'equals':
      return sendPendingOperation(state);
    case 'calculationSucceeded':
      return applyResult(state, action.result);
    case 'calculationFailed':
      return applyFailure(state, action.message);
  }
}

/** Any key press clears the error message that is on screen. */
function clearError(state: CalculatorState): CalculatorState {
  if (state.errorMessage === null) {
    return state;
  }
  return { ...state, errorMessage: null };
}

function typeDigit(state: CalculatorState, digit: string): CalculatorState {
  const current = clearError(state);

  if (current.replaceEntry) {
    return { ...current, entry: digit, replaceEntry: false };
  }

  const digitCount = current.entry.replace('-', '').replace('.', '').length;
  if (digitCount >= maxEntryDigits) {
    return current;
  }

  // "0" and "-0" are placeholders, so the first digit takes their place
  // instead of producing "05".
  if (current.entry === '0') {
    return { ...current, entry: digit };
  }
  if (current.entry === '-0') {
    return { ...current, entry: `-${digit}` };
  }
  return { ...current, entry: current.entry + digit };
}

function typeDecimal(state: CalculatorState): CalculatorState {
  const current = clearError(state);

  if (current.replaceEntry) {
    return { ...current, entry: '0.', replaceEntry: false };
  }
  if (current.entry.includes('.')) {
    return current;
  }
  return { ...current, entry: `${current.entry}.` };
}

function toggleSign(state: CalculatorState): CalculatorState {
  const current = clearError(state);
  const entry = current.entry.startsWith('-') ? current.entry.slice(1) : `-${current.entry}`;

  // replaceEntry is cleared so the sign survives the next digit press.
  return { ...current, entry, replaceEntry: false };
}

function backspace(state: CalculatorState): CalculatorState {
  const current = clearError(state);

  // The entry is a result, and editing a computed number digit by digit is
  // more surprising than clearing it.
  if (current.replaceEntry) {
    return { ...current, entry: '0', replaceEntry: false };
  }

  const shortened = current.entry.slice(0, -1);
  if (shortened === '' || shortened === '-') {
    return { ...current, entry: '0' };
  }
  return { ...current, entry: shortened };
}

function chooseOperation(state: CalculatorState, operation: Operation): CalculatorState {
  const current = clearError(state);
  const entryValue = parseEntry(current.entry);

  // A one operand operation, such as square root, already has what it needs.
  if (operation.arity === 1) {
    return {
      ...current,
      expression: `${operation.symbol}(${current.entry}) =`,
      isCalculating: true,
      request: { operation: operation.operation, operands: [entryValue] },
    };
  }

  // Pressing two operations in a row only swaps the pending one: "2 + ×".
  if (current.pendingOperation !== null && current.storedValue !== null && current.replaceEntry) {
    return {
      ...current,
      pendingOperation: operation,
      expression: `${formatNumber(current.storedValue)} ${operation.symbol}`,
    };
  }

  // An operation is pending and a second operand has been typed, so run that
  // one now and keep the new operation for its result. This is what makes
  // "2 + 3 × 4" behave the way a physical calculator does.
  if (current.pendingOperation !== null && current.storedValue !== null) {
    return {
      ...current,
      queuedOperation: operation,
      isCalculating: true,
      expression: `${formatNumber(current.storedValue)} ${current.pendingOperation.symbol} ${current.entry} =`,
      request: {
        operation: current.pendingOperation.operation,
        operands: [current.storedValue, entryValue],
      },
    };
  }

  // Nothing pending: keep the operand and wait for the second one.
  return {
    ...current,
    storedValue: entryValue,
    pendingOperation: operation,
    replaceEntry: true,
    expression: `${current.entry} ${operation.symbol}`,
  };
}

function sendPendingOperation(state: CalculatorState): CalculatorState {
  const current = clearError(state);

  // Equals with nothing pending does nothing, like on a real calculator.
  if (current.pendingOperation === null || current.storedValue === null) {
    return current;
  }

  return {
    ...current,
    isCalculating: true,
    expression: `${formatNumber(current.storedValue)} ${current.pendingOperation.symbol} ${current.entry} =`,
    request: {
      operation: current.pendingOperation.operation,
      operands: [current.storedValue, parseEntry(current.entry)],
    },
  };
}

function applyResult(state: CalculatorState, result: number): CalculatorState {
  const entry = formatNumber(result);

  // An operation was chosen while this one was running, so it becomes the
  // pending one and the result becomes its left operand.
  if (state.queuedOperation !== null) {
    return {
      ...state,
      entry,
      expression: `${entry} ${state.queuedOperation.symbol}`,
      storedValue: result,
      pendingOperation: state.queuedOperation,
      queuedOperation: null,
      replaceEntry: true,
      isCalculating: false,
      request: null,
      errorMessage: null,
    };
  }

  return {
    ...state,
    entry,
    storedValue: null,
    pendingOperation: null,
    replaceEntry: true,
    isCalculating: false,
    request: null,
    errorMessage: null,
  };
}

function applyFailure(state: CalculatorState, message: string): CalculatorState {
  // The pending operation is dropped, so the user carries on from the number
  // they can see rather than from a half finished calculation.
  return {
    ...state,
    storedValue: null,
    pendingOperation: null,
    queuedOperation: null,
    replaceEntry: true,
    isCalculating: false,
    request: null,
    errorMessage: message,
  };
}
