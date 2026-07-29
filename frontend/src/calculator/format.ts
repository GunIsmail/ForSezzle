import { config } from '../config';

/**
 * Formats a number for the display.
 *
 * The backend does not round, because how many digits to show is a display
 * decision, not an arithmetic one. So 0.1 + 0.2 arrives as
 * 0.30000000000000004 and is shortened to 0.3 here.
 */
export function formatNumber(value: number): string {
  if (!Number.isFinite(value)) {
    return '0';
  }

  // toPrecision drops the floating point noise, and parseFloat then removes the
  // trailing zeros it leaves behind. The digit count is a configured value.
  return String(Number.parseFloat(value.toPrecision(config.displayPrecision)));
}

/**
 * Reads what is on the display as a number.
 *
 * A half typed entry such as "-" or "0." is not a number yet, so it counts
 * as zero rather than becoming NaN.
 */
export function parseEntry(entry: string): number {
  const value = Number(entry);
  return Number.isFinite(value) ? value : 0;
}
