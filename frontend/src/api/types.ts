/** One operation as described by GET /api/v1/operations. */
export interface Operation {
  /** The name to send in a calculate request, for example "divide". */
  operation: string;
  /** The character shown on the keypad, for example "÷". */
  symbol: string;
  /** How many operands the operation needs. */
  arity: number;
  /** A short description, used as the button tooltip. */
  summary: string;
}

/** The body of a successful POST /api/v1/calculate. */
export interface CalculateResult {
  operation: string;
  operands: number[];
  result: number;
}

/** The body the backend returns for every failed request. */
export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
    details?: Record<string, unknown>;
  };
}
