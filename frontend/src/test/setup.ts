// Adds matchers such as toBeInTheDocument to expect, and clears the rendered
// DOM between tests so one test cannot see another one's output.
import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

afterEach(() => {
  cleanup();
});
