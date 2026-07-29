interface DisplayProps {
  expression: string;
  entry: string;
  isCalculating: boolean;
  errorMessage: string | null;
}

/** The screen: the calculation above, the current number below. */
export function Display({ expression, entry, isCalculating, errorMessage }: DisplayProps) {
  return (
    <div className="display">
      <div className="display__expression" data-testid="expression">
        {expression || ' '}
      </div>

      {/* output with aria-live means a screen reader announces each result. */}
      <output className="display__entry" data-testid="entry" aria-live="polite">
        {entry}
      </output>

      <div className="display__footer">
        {isCalculating && <span className="display__status">Calculating…</span>}
        {errorMessage !== null && (
          <span className="display__error" role="alert">
            {errorMessage}
          </span>
        )}
      </div>
    </div>
  );
}
