import { describe, expect, it } from 'vitest';
import { formatNumber, parseEntry } from './format';

describe('formatNumber', () => {
  it('shows whole numbers without a decimal point', () => {
    expect(formatNumber(42)).toBe('42');
    expect(formatNumber(-7)).toBe('-7');
    expect(formatNumber(0)).toBe('0');
  });

  it('keeps the decimals that matter', () => {
    expect(formatNumber(2.5)).toBe('2.5');
    expect(formatNumber(-0.125)).toBe('-0.125');
  });

  it('removes floating point noise', () => {
    // This is what the backend returns for 0.1 + 0.2, on purpose: rounding is
    // a display decision, so it happens here.
    expect(formatNumber(0.30000000000000004)).toBe('0.3');
  });

  it('uses exponent notation for very large numbers', () => {
    expect(formatNumber(1e21)).toBe('1e+21');
  });

  it('falls back to zero for values that are not numbers', () => {
    expect(formatNumber(Number.NaN)).toBe('0');
    expect(formatNumber(Number.POSITIVE_INFINITY)).toBe('0');
  });
});

describe('parseEntry', () => {
  it('reads a typed number', () => {
    expect(parseEntry('42')).toBe(42);
    expect(parseEntry('-2.5')).toBe(-2.5);
  });

  it('treats a half typed entry as zero', () => {
    expect(parseEntry('-')).toBe(0);
    expect(parseEntry('')).toBe(0);
  });

  it('reads a trailing decimal point as a whole number', () => {
    expect(parseEntry('7.')).toBe(7);
  });
});
