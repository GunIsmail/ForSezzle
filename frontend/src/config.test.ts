import { describe, expect, it } from 'vitest';
import { defaults, loadConfig } from './config';

describe('loadConfig', () => {
  it('uses the defaults when nothing is set', () => {
    const { config, warnings } = loadConfig({});

    expect(config).toEqual(defaults);
    expect(warnings).toHaveLength(0);
  });

  it('reads valid values', () => {
    const { config, warnings } = loadConfig({
      VITE_API_BASE_URL: 'https://calculator.test/api/v1',
      VITE_REQUEST_TIMEOUT_MS: '2000',
      VITE_MAX_ENTRY_DIGITS: '12',
      VITE_DISPLAY_PRECISION: '10',
    });

    expect(config.apiBaseUrl).toBe('https://calculator.test/api/v1');
    expect(config.requestTimeoutMs).toBe(2000);
    expect(config.maxEntryDigits).toBe(12);
    expect(config.displayPrecision).toBe(10);
    expect(warnings).toHaveLength(0);
  });

  it('ignores surrounding spaces', () => {
    const { config, warnings } = loadConfig({
      VITE_REQUEST_TIMEOUT_MS: '  2000  ',
      VITE_API_BASE_URL: '  /custom/api  ',
    });

    expect(config.requestTimeoutMs).toBe(2000);
    expect(config.apiBaseUrl).toBe('/custom/api');
    expect(warnings).toHaveLength(0);
  });

  it('treats an empty value as unset', () => {
    const { config, warnings } = loadConfig({ VITE_REQUEST_TIMEOUT_MS: '', VITE_API_BASE_URL: '   ' });

    expect(config.requestTimeoutMs).toBe(defaults.requestTimeoutMs);
    expect(config.apiBaseUrl).toBe(defaults.apiBaseUrl);
    expect(warnings).toHaveLength(0);
  });

  it('removes a trailing slash from the base URL', () => {
    // "/api/v1/" would produce "/api/v1//calculate", which some proxies treat
    // as a different path.
    expect(loadConfig({ VITE_API_BASE_URL: '/api/v1/' }).config.apiBaseUrl).toBe('/api/v1');
    expect(loadConfig({ VITE_API_BASE_URL: '/api/v1///' }).config.apiBaseUrl).toBe('/api/v1');
  });

  it('warns when the base URL is nothing but slashes', () => {
    const { config, warnings } = loadConfig({ VITE_API_BASE_URL: '///' });

    expect(config.apiBaseUrl).toBe(defaults.apiBaseUrl);
    expect(warnings).toHaveLength(1);
    expect(warnings[0]?.setting).toBe('VITE_API_BASE_URL');
  });

  it('warns and falls back on values it cannot use', () => {
    const cases = [
      { variable: 'VITE_REQUEST_TIMEOUT_MS', value: 'soon', reason: 'not a number' },
      { variable: 'VITE_REQUEST_TIMEOUT_MS', value: '10.5', reason: 'not a whole number' },
      { variable: 'VITE_REQUEST_TIMEOUT_MS', value: '100', reason: 'below the minimum' },
      { variable: 'VITE_REQUEST_TIMEOUT_MS', value: '600000', reason: 'above the maximum' },
      { variable: 'VITE_MAX_ENTRY_DIGITS', value: '0', reason: 'below the minimum' },
      { variable: 'VITE_MAX_ENTRY_DIGITS', value: '-5', reason: 'negative' },
      { variable: 'VITE_MAX_ENTRY_DIGITS', value: '100', reason: 'above the maximum' },
      { variable: 'VITE_DISPLAY_PRECISION', value: '0', reason: 'below the minimum' },
      { variable: 'VITE_DISPLAY_PRECISION', value: '50', reason: 'above the maximum' },
      { variable: 'VITE_DISPLAY_PRECISION', value: 'lots', reason: 'not a number' },
    ];

    for (const testCase of cases) {
      const { config, warnings } = loadConfig({ [testCase.variable]: testCase.value });

      expect(warnings, `${testCase.variable}=${testCase.value} is ${testCase.reason}`).toHaveLength(1);
      expect(warnings[0]?.setting).toBe(testCase.variable);
      expect(warnings[0]?.message.length).toBeGreaterThan(0);

      // The app still has a usable configuration.
      expect(config).toEqual(defaults);
    }
  });

  it('collects one warning per bad setting', () => {
    const { config, warnings } = loadConfig({
      VITE_REQUEST_TIMEOUT_MS: 'soon',
      VITE_MAX_ENTRY_DIGITS: '0',
      VITE_DISPLAY_PRECISION: '99',
    });

    expect(warnings).toHaveLength(3);
    expect(config).toEqual(defaults);
  });
});
