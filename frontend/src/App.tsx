import { useEffect } from 'react';
import { Display } from './components/Display';
import { Keypad } from './components/Keypad';
import { useCalculator } from './hooks/useCalculator';

/** Which operation each keyboard character stands for. */
const keyboardOperations: Record<string, string> = {
  '+': 'add',
  '-': 'subtract',
  '*': 'multiply',
  '/': 'divide',
};

export default function App() {
  const { state, operations, isLoadingOperations, operationsError, dispatch } = useCalculator();

  // Keyboard support. The keypad is the main way to use the calculator, this is
  // a shortcut for anyone who would rather type.
  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      const key = event.key;

      if (key >= '0' && key <= '9') {
        dispatch({ type: 'digit', digit: key });
        return;
      }
      if (key === '.' || key === ',') {
        dispatch({ type: 'decimal' });
        return;
      }
      if (key === 'Enter' || key === '=') {
        // A focused button already reacts to Enter, so handling it here as well
        // would run the same action twice.
        if (event.target instanceof HTMLButtonElement) {
          return;
        }
        dispatch({ type: 'equals' });
        return;
      }
      if (key === 'Backspace') {
        dispatch({ type: 'backspace' });
        return;
      }
      if (key === 'Escape') {
        dispatch({ type: 'clear' });
        return;
      }

      const operationName = keyboardOperations[key];
      if (operationName === undefined) {
        return;
      }
      // Only dispatch if the backend actually offers that operation.
      const operation = operations.find((candidate) => candidate.operation === operationName);
      if (operation !== undefined) {
        dispatch({ type: 'chooseOperation', operation });
      }
    }

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [dispatch, operations]);

  return (
    <main className="app">
      <header className="app__header">
        <h1 className="app__title">Calculator</h1>
        <p className="app__subtitle">Every result comes from the Go service.</p>
      </header>

      <section className="calculator" aria-label="Calculator">
        <Display
          expression={state.expression}
          entry={state.entry}
          isCalculating={state.isCalculating}
          errorMessage={state.errorMessage ?? operationsError}
        />

        {isLoadingOperations ? (
          <p className="calculator__notice">Loading the keypad…</p>
        ) : (
          <Keypad
            operations={operations}
            disabled={state.isCalculating}
            onDigit={(digit) => dispatch({ type: 'digit', digit })}
            onDecimal={() => dispatch({ type: 'decimal' })}
            onToggleSign={() => dispatch({ type: 'toggleSign' })}
            onBackspace={() => dispatch({ type: 'backspace' })}
            onClear={() => dispatch({ type: 'clear' })}
            onOperation={(operation) => dispatch({ type: 'chooseOperation', operation })}
            onEquals={() => dispatch({ type: 'equals' })}
          />
        )}
      </section>

      <footer className="app__footer">
        <p>Keyboard: digits, + − * /, Enter to calculate, Backspace to delete, Esc to clear.</p>
      </footer>
    </main>
  );
}
