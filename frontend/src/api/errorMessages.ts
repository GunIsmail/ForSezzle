import { ApiError } from './client';

/**
 * Wording shown for each error code the backend can return.
 *
 * The backend messages are written for a developer reading a log. These are
 * written for someone using a calculator, which is why the mapping lives in the
 * frontend and the codes, not the messages, are the contract between the two.
 */
const messagesByCode: Record<string, string> = {
  division_by_zero: 'Cannot divide by zero.',
  negative_square_root: 'Cannot take the square root of a negative number.',
  result_out_of_range: 'The result is too large to show.',
  undefined_result: 'That calculation has no result.',
  invalid_operand: 'One of the values is not a valid number.',
  invalid_arity: 'That operation needs a different number of values.',
  unknown_operation: 'This calculator does not support that operation.',
  invalid_request: 'The calculator sent a request the service could not read.',
  network_error: 'Cannot reach the calculator service. Is the backend running?',
};

/** Turns any thrown value into a message that can be shown on screen. */
export function describeError(error: unknown): string {
  if (error instanceof ApiError) {
    // An unmapped code falls back to the backend message, which is still
    // better than hiding the reason completely.
    return messagesByCode[error.code] ?? error.message;
  }
  return 'Something went wrong. Please try again.';
}
