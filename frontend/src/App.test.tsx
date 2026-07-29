import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import App from './App';

/** The operation list the fake backend reports. */
const operations = [
  { operation: 'add', symbol: '+', arity: 2, summary: 'Adds the second operand to the first.' },
  { operation: 'divide', symbol: '÷', arity: 2, summary: 'Divides the first operand by the second.' },
  { operation: 'root', symbol: '√', arity: 1, summary: 'Returns the square root of the operand.' },
];

interface CalculateBody {
  operation: string;
  operands: number[];
}

function jsonResponse(status: number, body: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: () => Promise.resolve(body),
  } as Response;
}

const fetchMock = vi.fn();

/**
 * Stands in for the Go service. The handler decides what a calculate request
 * gets back, so a test can return a result or an error without touching the
 * component.
 */
function mockBackend(handleCalculate: (body: CalculateBody) => Response) {
  fetchMock.mockImplementation((url: string, options?: RequestInit) => {
    if (url.endsWith('/operations')) {
      return Promise.resolve(jsonResponse(200, { operations }));
    }
    const body = JSON.parse(String(options?.body)) as CalculateBody;
    return Promise.resolve(handleCalculate(body));
  });
}

/** Waits for the keypad, which only appears once the operations have loaded. */
async function renderCalculator() {
  render(<App />);
  await screen.findByRole('button', { name: '7' });
}

function pressKey(name: string | RegExp) {
  return userEvent.click(screen.getByRole('button', { name }));
}

function displayedValue() {
  return screen.getByTestId('entry').textContent;
}

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock);
});

afterEach(() => {
  fetchMock.mockReset();
  vi.unstubAllGlobals();
});

describe('the keypad', () => {
  it('is built from the operations the backend reports', async () => {
    mockBackend(() => jsonResponse(200, { operation: 'add', operands: [1, 1], result: 2 }));
    await renderCalculator();

    // The buttons exist because the backend listed them, not because they are
    // hardcoded in the frontend.
    expect(screen.getByRole('button', { name: /divides the first operand/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /square root/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /adds the second operand/i })).toBeInTheDocument();
  });

  it('shows a message when the operations cannot be loaded', async () => {
    fetchMock.mockRejectedValue(new TypeError('Failed to fetch'));
    render(<App />);

    expect(await screen.findByRole('alert')).toHaveTextContent(/cannot reach the calculator service/i);

    // The digits still work, because typing a number needs no backend. The
    // operation row is empty instead, since the backend never said which
    // operations exist.
    expect(screen.getByRole('button', { name: '7' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /divides the first operand/i })).not.toBeInTheDocument();
  });
});

describe('running a calculation', () => {
  it('sends the operands to the backend and shows the result', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 2.5 }));
    await renderCalculator();

    await pressKey('1');
    await pressKey('0');
    await pressKey(/divides the first operand/i);
    await pressKey('4');
    await pressKey('Calculate the result');

    await waitFor(() => {
      expect(displayedValue()).toBe('2.5');
    });

    // The calculation itself happened on the server, not in the browser.
    const calculateCall = fetchMock.mock.calls.find(([url]) => String(url).endsWith('/calculate'));
    expect(calculateCall).toBeDefined();
    expect(JSON.parse(String((calculateCall?.[1] as RequestInit).body))).toEqual({
      operation: 'divide',
      operands: [10, 4],
    });
    expect(screen.getByTestId('expression')).toHaveTextContent('10 ÷ 4 =');
  });

  it('sends a single operand for square root', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 3 }));
    await renderCalculator();

    await pressKey('9');
    await pressKey(/square root/i);

    await waitFor(() => {
      expect(displayedValue()).toBe('3');
    });

    const calculateCall = fetchMock.mock.calls.find(([url]) => String(url).endsWith('/calculate'));
    expect(JSON.parse(String((calculateCall?.[1] as RequestInit).body))).toEqual({
      operation: 'root',
      operands: [9],
    });
  });

  it('chains operations the way a physical calculator does', async () => {
    // 2 + 3 has to be calculated before × is pressed, so the running total is
    // what continues into the next operation.
    mockBackend((body) => jsonResponse(200, { ...body, result: body.operands[0]! + body.operands[1]! }));
    await renderCalculator();

    await pressKey('2');
    await pressKey(/adds the second operand/i);
    await pressKey('3');
    await pressKey(/adds the second operand/i);

    await waitFor(() => {
      expect(displayedValue()).toBe('5');
    });
    expect(screen.getByTestId('expression')).toHaveTextContent('5 +');
  });
});

describe('when the backend rejects the calculation', () => {
  it('shows a readable message for division by zero', async () => {
    mockBackend(() =>
      jsonResponse(422, { error: { code: 'division_by_zero', message: 'division by zero is undefined' } }),
    );
    await renderCalculator();

    await pressKey('5');
    await pressKey(/divides the first operand/i);
    await pressKey('0');
    await pressKey('Calculate the result');

    // The backend message would say "division by zero is undefined", the user
    // sees the wording the frontend chose for that code.
    expect(await screen.findByRole('alert')).toHaveTextContent('Cannot divide by zero.');
  });

  it('shows a readable message for the square root of a negative number', async () => {
    mockBackend(() =>
      jsonResponse(422, {
        error: { code: 'negative_square_root', message: 'square root of a negative number is undefined' },
      }),
    );
    await renderCalculator();

    await pressKey('9');
    await pressKey('Change the sign');
    await pressKey(/square root/i);

    expect(await screen.findByRole('alert')).toHaveTextContent(/cannot take the square root/i);
  });

  it('clears the message as soon as the next key is pressed', async () => {
    mockBackend(() =>
      jsonResponse(422, { error: { code: 'division_by_zero', message: 'division by zero is undefined' } }),
    );
    await renderCalculator();

    await pressKey('5');
    await pressKey(/divides the first operand/i);
    await pressKey('0');
    await pressKey('Calculate the result');
    await screen.findByRole('alert');

    await pressKey('7');

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(displayedValue()).toBe('7');
  });
});

describe('the keyboard', () => {
  it('works as an alternative to the keypad', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 8 }));
    await renderCalculator();

    await userEvent.keyboard('5+3{Enter}');

    await waitFor(() => {
      expect(displayedValue()).toBe('8');
    });
  });

  it('clears the calculator with Escape', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 0 }));
    await renderCalculator();

    await userEvent.keyboard('123');
    expect(displayedValue()).toBe('123');

    await userEvent.keyboard('{Escape}');
    expect(displayedValue()).toBe('0');
  });

  it('deletes the last digit with Backspace', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 0 }));
    await renderCalculator();

    await userEvent.keyboard('123{Backspace}');

    expect(displayedValue()).toBe('12');
  });

  it('accepts both the dot and the comma as a decimal point', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 0 }));
    await renderCalculator();

    await userEvent.keyboard('1.5');
    expect(displayedValue()).toBe('1.5');

    await userEvent.keyboard('{Escape}2,5');
    expect(displayedValue()).toBe('2.5');
  });

  it('treats the equals key like Enter', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 9 }));
    await renderCalculator();

    await userEvent.keyboard('4+5=');

    await waitFor(() => {
      expect(displayedValue()).toBe('9');
    });
  });

  it('ignores keys the calculator has no use for', async () => {
    mockBackend((body) => jsonResponse(200, { ...body, result: 0 }));
    await renderCalculator();

    await userEvent.keyboard('12');
    // "a" is not a key on the calculator, and "%" is a valid symbol that this
    // backend does not offer, so neither must change anything.
    await userEvent.keyboard('a%');

    expect(displayedValue()).toBe('12');
    expect(fetchMock.mock.calls.filter(([url]) => String(url).endsWith('/calculate'))).toHaveLength(0);
  });
});
