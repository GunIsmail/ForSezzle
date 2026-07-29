import type { ApiErrorBody, CalculateResult, Operation } from './types';

/**
 * An error the API reported, or a failure to reach it at all.
 *
 * The code is what the UI branches on. Messages are only meant to be read.
 */
export class ApiError extends Error {
  readonly code: string;
  readonly status: number;

  constructor(code: string, message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
  }
}

/** Used when the request never reached the backend. */
export const NETWORK_ERROR_CODE = 'network_error';

/**
 * Where the API lives. The default is a relative path, which the Vite dev
 * server and the nginx container both forward to the Go service, so the
 * browser talks to a single origin.
 */
const baseUrl = import.meta.env.VITE_API_BASE_URL ?? '/api/v1';

/** How long to wait before giving up on a request. */
const requestTimeoutMs = 10_000;

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;

  try {
    response = await fetch(`${baseUrl}${path}`, {
      ...init,
      signal: AbortSignal.timeout(requestTimeoutMs),
    });
  } catch {
    // fetch only rejects when the request could not be made at all: the server
    // is down, the network is gone, or the timeout above fired.
    throw new ApiError(NETWORK_ERROR_CODE, 'Could not reach the calculator service.', 0);
  }

  if (!response.ok) {
    throw await readError(response);
  }

  try {
    return (await response.json()) as T;
  } catch {
    throw new ApiError('invalid_response', 'The service returned a response that could not be read.', response.status);
  }
}

/**
 * Turns a failed response into an ApiError.
 *
 * The backend always answers with an error object, but a proxy or a load
 * balancer in front of it might not, so a non JSON body is handled too.
 */
async function readError(response: Response): Promise<ApiError> {
  try {
    const body = (await response.json()) as ApiErrorBody;
    if (body.error?.code) {
      return new ApiError(body.error.code, body.error.message, response.status);
    }
  } catch {
    // Fall through to the generic error below.
  }

  return new ApiError('unexpected_error', `The service replied with status ${response.status}.`, response.status);
}

/** Reads the operations the backend supports. */
export async function fetchOperations(): Promise<Operation[]> {
  const body = await request<{ operations: Operation[] }>('/operations');
  return body.operations;
}

/** Runs one calculation. */
export function calculate(operation: string, operands: number[]): Promise<CalculateResult> {
  return request<CalculateResult>('/calculate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ operation, operands }),
  });
}
