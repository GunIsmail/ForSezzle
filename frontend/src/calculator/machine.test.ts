import { describe, expect, it } from 'vitest';
import type { Operation } from '../api/types';
import type { CalculatorAction, CalculatorState } from './machine';
import { calculatorReducer, initialState } from './machine';

const add: Operation = { operation: 'add', symbol: '+', arity: 2, summary: 'Adds.' };
const multiply: Operation = { operation: 'multiply', symbol: '×', arity: 2, summary: 'Multiplies.' };
const divide: Operation = { operation: 'divide', symbol: '÷', arity: 2, summary: 'Divides.' };
const root: Operation = { operation: 'root', symbol: '√', arity: 1, summary: 'Square root.' };

/** Feeds a list of actions through the reducer, which is all a reducer is. */
function run(actions: CalculatorAction[], from: CalculatorState = initialState): CalculatorState {
  return actions.reduce(calculatorReducer, from);
}

/** Shorthand for typing a number one digit at a time. */
function type(text: string): CalculatorAction[] {
  return [...text].map((character) =>
    character === '.' ? { type: 'decimal' as const } : { type: 'digit' as const, digit: character },
  );
}

describe('typing a number', () => {
  it('replaces the leading zero with the first digit', () => {
    expect(run(type('7')).entry).toBe('7');
  });

  it('appends the digits that follow', () => {
    expect(run(type('123')).entry).toBe('123');
  });

  it('allows one decimal point only', () => {
    expect(run(type('1.5')).entry).toBe('1.5');
    expect(run([...type('1.5'), { type: 'decimal' }]).entry).toBe('1.5');
  });

  it('starts a decimal entry with a zero', () => {
    expect(run([{ type: 'decimal' }]).entry).toBe('0.');
  });

  it('stops accepting digits once the display is full', () => {
    const state = run(type('12345678901234567890'));
    expect(state.entry).toBe('1234567890123456');
  });

  it('changes the sign back and forth', () => {
    expect(run([...type('42'), { type: 'toggleSign' }]).entry).toBe('-42');
    expect(run([...type('42'), { type: 'toggleSign' }, { type: 'toggleSign' }]).entry).toBe('42');
  });

  it('keeps the minus sign when a digit follows it', () => {
    expect(run([...type('4'), { type: 'toggleSign' }, { type: 'digit', digit: '2' }]).entry).toBe('-42');
  });

  it('keeps the minus sign when the first digit follows a negative zero', () => {
    // Pressing ± on a fresh calculator gives "-0", and the digit has to take
    // the place of the zero rather than sit next to it.
    const state = run([{ type: 'toggleSign' }, { type: 'digit', digit: '5' }]);
    expect(state.entry).toBe('-5');
  });

  it('deletes the last digit', () => {
    expect(run([...type('123'), { type: 'backspace' }]).entry).toBe('12');
  });

  it('leaves a zero behind when the last digit is deleted', () => {
    expect(run([...type('7'), { type: 'backspace' }]).entry).toBe('0');
    expect(run([...type('7'), { type: 'toggleSign' }, { type: 'backspace' }]).entry).toBe('0');
  });

  it('clears everything', () => {
    const state = run([...type('12'), { type: 'chooseOperation', operation: add }, ...type('3'), { type: 'clear' }]);
    expect(state).toEqual(initialState);
  });
});

describe('choosing an operation', () => {
  it('remembers the first operand and waits for the second', () => {
    const state = run([...type('12'), { type: 'chooseOperation', operation: divide }]);

    expect(state.storedValue).toBe(12);
    expect(state.pendingOperation).toEqual(divide);
    expect(state.expression).toBe('12 ÷');
    // Nothing to calculate yet.
    expect(state.request).toBeNull();
    expect(state.isCalculating).toBe(false);
  });

  it('replaces the entry when the second operand is typed', () => {
    const state = run([...type('12'), { type: 'chooseOperation', operation: divide }, ...type('4')]);

    expect(state.entry).toBe('4');
    expect(state.storedValue).toBe(12);
  });

  it('swaps the operation when two are pressed in a row', () => {
    const state = run([
      ...type('12'),
      { type: 'chooseOperation', operation: add },
      { type: 'chooseOperation', operation: multiply },
    ]);

    expect(state.pendingOperation).toEqual(multiply);
    expect(state.request).toBeNull();
    expect(state.expression).toBe('12 ×');
  });

  it('calculates immediately for a one operand operation', () => {
    const state = run([...type('9'), { type: 'chooseOperation', operation: root }]);

    expect(state.request).toEqual({ operation: 'root', operands: [9] });
    expect(state.isCalculating).toBe(true);
    expect(state.expression).toBe('√(9) =');
  });

  it('finishes the pending operation and queues the new one', () => {
    // "2 + 3 ×" has to produce 5 before the multiplication can continue.
    const state = run([
      ...type('2'),
      { type: 'chooseOperation', operation: add },
      ...type('3'),
      { type: 'chooseOperation', operation: multiply },
    ]);

    expect(state.request).toEqual({ operation: 'add', operands: [2, 3] });
    expect(state.queuedOperation).toEqual(multiply);
    expect(state.isCalculating).toBe(true);
  });
});

describe('pressing equals', () => {
  it('asks for the pending calculation', () => {
    const state = run([...type('10'), { type: 'chooseOperation', operation: divide }, ...type('4'), { type: 'equals' }]);

    expect(state.request).toEqual({ operation: 'divide', operands: [10, 4] });
    expect(state.isCalculating).toBe(true);
    expect(state.expression).toBe('10 ÷ 4 =');
  });

  it('does nothing when no operation is pending', () => {
    const state = run([...type('10'), { type: 'equals' }]);

    expect(state.request).toBeNull();
    expect(state.isCalculating).toBe(false);
    expect(state.entry).toBe('10');
  });
});

describe('when the result arrives', () => {
  it('shows it and forgets the operation', () => {
    const before = run([...type('10'), { type: 'chooseOperation', operation: divide }, ...type('4'), { type: 'equals' }]);
    const after = calculatorReducer(before, { type: 'calculationSucceeded', result: 2.5 });

    expect(after.entry).toBe('2.5');
    expect(after.storedValue).toBeNull();
    expect(after.pendingOperation).toBeNull();
    expect(after.isCalculating).toBe(false);
    expect(after.request).toBeNull();
  });

  it('starts a fresh decimal number when the next key is the decimal point', () => {
    const withResult = calculatorReducer(
      run([...type('10'), { type: 'chooseOperation', operation: divide }, ...type('4'), { type: 'equals' }]),
      { type: 'calculationSucceeded', result: 2.5 },
    );

    expect(calculatorReducer(withResult, { type: 'decimal' }).entry).toBe('0.');
  });

  it('clears the whole result on backspace instead of editing it', () => {
    const withResult = calculatorReducer(
      run([...type('10'), { type: 'chooseOperation', operation: divide }, ...type('4'), { type: 'equals' }]),
      { type: 'calculationSucceeded', result: 2.5 },
    );

    expect(calculatorReducer(withResult, { type: 'backspace' }).entry).toBe('0');
  });

  it('lets the next digit start a new number', () => {
    const withResult = calculatorReducer(
      run([...type('10'), { type: 'chooseOperation', operation: divide }, ...type('4'), { type: 'equals' }]),
      { type: 'calculationSucceeded', result: 2.5 },
    );

    expect(calculatorReducer(withResult, { type: 'digit', digit: '7' }).entry).toBe('7');
  });

  it('carries on with the queued operation', () => {
    const before = run([
      ...type('2'),
      { type: 'chooseOperation', operation: add },
      ...type('3'),
      { type: 'chooseOperation', operation: multiply },
    ]);
    const after = calculatorReducer(before, { type: 'calculationSucceeded', result: 5 });

    expect(after.entry).toBe('5');
    expect(after.storedValue).toBe(5);
    expect(after.pendingOperation).toEqual(multiply);
    expect(after.queuedOperation).toBeNull();
    expect(after.expression).toBe('5 ×');
  });
});

describe('when the calculation fails', () => {
  it('shows the message and drops the pending operation', () => {
    const before = run([...type('5'), { type: 'chooseOperation', operation: divide }, ...type('0'), { type: 'equals' }]);
    const after = calculatorReducer(before, { type: 'calculationFailed', message: 'Cannot divide by zero.' });

    expect(after.errorMessage).toBe('Cannot divide by zero.');
    expect(after.pendingOperation).toBeNull();
    expect(after.storedValue).toBeNull();
    expect(after.isCalculating).toBe(false);
    expect(after.request).toBeNull();
    // The number stays on screen so the user can carry on from it.
    expect(after.entry).toBe('0');
  });

  it('clears the message on the next key press', () => {
    const failed = calculatorReducer(initialState, { type: 'calculationFailed', message: 'Cannot divide by zero.' });

    expect(calculatorReducer(failed, { type: 'digit', digit: '5' }).errorMessage).toBeNull();
  });
});

describe('while a calculation is running', () => {
  it('ignores key presses', () => {
    const busy = run([...type('10'), { type: 'chooseOperation', operation: divide }, ...type('4'), { type: 'equals' }]);

    // The keypad is disabled, but a keyboard press could still arrive.
    expect(calculatorReducer(busy, { type: 'digit', digit: '9' })).toBe(busy);
    expect(calculatorReducer(busy, { type: 'clear' })).toBe(busy);
    expect(calculatorReducer(busy, { type: 'equals' })).toBe(busy);
  });

  it('still accepts the result', () => {
    const busy = run([...type('10'), { type: 'chooseOperation', operation: divide }, ...type('4'), { type: 'equals' }]);

    expect(calculatorReducer(busy, { type: 'calculationSucceeded', result: 2.5 }).entry).toBe('2.5');
  });
});
