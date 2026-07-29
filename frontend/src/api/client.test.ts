import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError, calculate, fetchOperations, NETWORK_ERROR_CODE } from './client';

/** Builds a fake Response, which is all the client reads from fetch. */
function jsonResponse(status: number, body: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: () => Promise.resolve(body),
  } as Response;
}

/** A response whose body is not JSON at all, like an HTML error page. */
function brokenResponse(status: number): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: () => Promise.reject(new Error('not JSON')),
  } as Response;
}

const fetchMock = vi.fn();

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

describe('fetchOperations', () => {
  it('returns the list the backend sends', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(200, {
        operations: [{ operation: 'add', symbol: '+', arity: 2, summary: 'Adds.' }],
      }),
    );

    const operations = await fetchOperations();

    expect(operations).toHaveLength(1);
    expect(operations[0]?.operation).toBe('add');
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/operations', expect.anything());
  });
});

describe('calculate', () => {
  it('posts the operation and the operands as JSON', async () => {
    fetchMock.mockResolvedValue(jsonResponse(200, { operation: 'divide', operands: [10, 4], result: 2.5 }));

    const result = await calculate('divide', [10, 4]);

    expect(result.result).toBe(2.5);

    const [url, options] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe('/api/v1/calculate');
    expect(options.method).toBe('POST');
    expect(options.body).toBe('{"operation":"divide","operands":[10,4]}');
  });

  it('turns an error response into an ApiError that keeps the code', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(422, {
        error: { code: 'division_by_zero', message: 'division by zero is undefined' },
      }),
    );

    // rejects.toThrow only checks the message, so the error is caught to be
    // able to assert on the code as well.
    const error = await calculate('divide', [1, 0]).catch((thrown: unknown) => thrown);

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).code).toBe('division_by_zero');
    expect((error as ApiError).status).toBe(422);
  });

  it('handles an error response that is not JSON', async () => {
    // A proxy in front of the service could reply with an HTML page.
    fetchMock.mockResolvedValue(brokenResponse(502));

    const error = await calculate('add', [1, 2]).catch((thrown: unknown) => thrown);

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).code).toBe('unexpected_error');
    expect((error as ApiError).status).toBe(502);
  });

  it('handles an error response with no error object', async () => {
    fetchMock.mockResolvedValue(jsonResponse(500, { message: 'something else entirely' }));

    const error = await calculate('add', [1, 2]).catch((thrown: unknown) => thrown);

    expect((error as ApiError).code).toBe('unexpected_error');
  });

  it('reports a network failure separately from an API error', async () => {
    fetchMock.mockRejectedValue(new TypeError('Failed to fetch'));

    const error = await calculate('add', [1, 2]).catch((thrown: unknown) => thrown);

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).code).toBe(NETWORK_ERROR_CODE);
    expect((error as ApiError).status).toBe(0);
  });

  it('reports a successful response whose body cannot be read', async () => {
    fetchMock.mockResolvedValue(brokenResponse(200));

    const error = await calculate('add', [1, 2]).catch((thrown: unknown) => thrown);

    expect((error as ApiError).code).toBe('invalid_response');
  });
});
