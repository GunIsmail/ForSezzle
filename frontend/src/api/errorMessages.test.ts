import { describe, expect, it } from 'vitest';
import { ApiError } from './client';
import { describeError } from './errorMessages';

describe('describeError', () => {
  it('rewrites a known code for the person using the calculator', () => {
    const error = new ApiError('division_by_zero', 'division by zero is undefined', 422);

    // The backend message is written for a log, this one is written for a user.
    expect(describeError(error)).toBe('Cannot divide by zero.');
  });

  it('covers the codes the backend can return', () => {
    const codes = [
      'negative_square_root',
      'result_out_of_range',
      'undefined_result',
      'invalid_operand',
      'invalid_arity',
      'unknown_operation',
      'invalid_request',
      'network_error',
    ];

    for (const code of codes) {
      const message = describeError(new ApiError(code, 'raw backend message', 400));
      expect(message).not.toBe('raw backend message');
      expect(message.length).toBeGreaterThan(0);
    }
  });

  it('falls back to the backend message for a code it does not know', () => {
    const error = new ApiError('brand_new_code', 'something specific happened', 400);

    expect(describeError(error)).toBe('something specific happened');
  });

  it('handles a value that is not an ApiError at all', () => {
    expect(describeError(new Error('boom'))).toBe('Something went wrong. Please try again.');
    expect(describeError('a string')).toBe('Something went wrong. Please try again.');
  });
});
