/**
 * Every setting the frontend reads at startup.
 *
 * This is the only file that touches import.meta.env. Nothing else reads an
 * environment variable or hardcodes a limit, so all the values that could
 * differ between a laptop and a container are listed here in one place.
 */
export interface AppConfig {
  /** Where the API lives. A relative path is proxied to the Go service. */
  apiBaseUrl: string;
  /** How long to wait before giving up on a request. */
  requestTimeoutMs: number;
  /** How many digits may be typed, so the display cannot overflow. */
  maxEntryDigits: number;
  /** How many significant digits a result keeps when it is displayed. */
  displayPrecision: number;
}

/** A setting that could not be used, and what happened instead. */
export interface ConfigWarning {
  setting: string;
  message: string;
}

/** The values used when a variable is unset or unusable. */
export const defaults: AppConfig = {
  apiBaseUrl: '/api/v1',
  requestTimeoutMs: 10_000,
  maxEntryDigits: 16,
  displayPrecision: 12,
};

/** The range each numeric setting has to stay inside to be accepted. */
const limits = {
  requestTimeoutMs: { min: 500, max: 60_000 },
  maxEntryDigits: { min: 1, max: 30 },
  // toPrecision accepts 1 to 100, but a float64 carries about 17 significant
  // digits, so anything above that only adds noise.
  displayPrecision: { min: 1, max: 17 },
};

type Environment = Record<string, string | undefined>;

interface LoadResult {
  config: AppConfig;
  warnings: ConfigWarning[];
}

/**
 * Builds the configuration from an environment.
 *
 * The environment is a parameter rather than being read directly, so a test can
 * pass any combination of values without touching the real one.
 */
export function loadConfig(env: Environment): LoadResult {
  const warnings: ConfigWarning[] = [];

  function readNumber(variable: string, fallback: number, min: number, max: number): number {
    const raw = env[variable]?.trim();
    if (raw === undefined || raw === '') {
      return fallback;
    }

    const value = Number(raw);
    if (!Number.isFinite(value)) {
      warnings.push({ setting: variable, message: `"${raw}" is not a number, using ${fallback}` });
      return fallback;
    }
    if (!Number.isInteger(value)) {
      warnings.push({ setting: variable, message: `${value} is not a whole number, using ${fallback}` });
      return fallback;
    }
    if (value < min || value > max) {
      warnings.push({ setting: variable, message: `${value} is outside ${min}-${max}, using ${fallback}` });
      return fallback;
    }
    return value;
  }

  const rawBaseUrl = env.VITE_API_BASE_URL?.trim();
  let apiBaseUrl = defaults.apiBaseUrl;
  if (rawBaseUrl !== undefined && rawBaseUrl !== '') {
    // A trailing slash would produce "/api/v1//calculate", which some proxies
    // treat as a different path.
    apiBaseUrl = rawBaseUrl.replace(/\/+$/, '');
    if (apiBaseUrl === '') {
      warnings.push({
        setting: 'VITE_API_BASE_URL',
        message: `"${rawBaseUrl}" has no path left after trimming, using ${defaults.apiBaseUrl}`,
      });
      apiBaseUrl = defaults.apiBaseUrl;
    }
  }

  return {
    config: {
      apiBaseUrl,
      requestTimeoutMs: readNumber(
        'VITE_REQUEST_TIMEOUT_MS',
        defaults.requestTimeoutMs,
        limits.requestTimeoutMs.min,
        limits.requestTimeoutMs.max,
      ),
      maxEntryDigits: readNumber(
        'VITE_MAX_ENTRY_DIGITS',
        defaults.maxEntryDigits,
        limits.maxEntryDigits.min,
        limits.maxEntryDigits.max,
      ),
      displayPrecision: readNumber(
        'VITE_DISPLAY_PRECISION',
        defaults.displayPrecision,
        limits.displayPrecision.min,
        limits.displayPrecision.max,
      ),
    },
    warnings,
  };
}

const loaded = loadConfig(import.meta.env as unknown as Environment);

/** The configuration the app runs with. */
export const config: AppConfig = loaded.config;

/** Settings that had to fall back to a default. Reported once at startup. */
export const configWarnings: ConfigWarning[] = loaded.warnings;
