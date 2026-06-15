export function envInt(name, fallback) {
  const value = __ENV[name];
  if (value === undefined || value === '') {
    return fallback;
  }
  const parsed = Number.parseInt(value, 10);
  return Number.isNaN(parsed) ? fallback : parsed;
}

export function envFloat(name, fallback) {
  const value = __ENV[name];
  if (value === undefined || value === '') {
    return fallback;
  }
  const parsed = Number.parseFloat(value);
  return Number.isNaN(parsed) ? fallback : parsed;
}

export const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8080/api/v1').replace(/\/$/, '');
export const PASSWORD = __ENV.PASSWORD || 'password123';
export const ADMIN_EMAIL = __ENV.ADMIN_EMAIL || 'admin@example.com';
export const USER_POOL_START = envInt('USER_POOL_START', 1);
export const USER_POOL_SIZE = envInt('USER_POOL_SIZE', 1000);
export const ACCOUNTS_PER_USER = envInt('ACCOUNTS_PER_USER', 2);
export const MERCHANT_COUNT = envInt('MERCHANT_COUNT', 100);
export const THINK_TIME_SECONDS = envFloat('THINK_TIME_SECONDS', 0.1);
export const REQUEST_TIMEOUT = __ENV.REQUEST_TIMEOUT || '30s';

export function commonThresholds() {
  return {
    checks: [`rate>${__ENV.MIN_CHECK_RATE || '0.95'}`],
    http_req_failed: [`rate<${__ENV.MAX_FAILURE_RATE || '0.05'}`],
    http_req_duration: [`p(95)<${__ENV.MAX_P95_MS || '750'}`],
  };
}

export function singleScenarioOptions(defaultVus, defaultDuration) {
  return {
    scenarios: {
      main: {
        executor: 'constant-vus',
        vus: envInt('VUS', defaultVus),
        duration: __ENV.DURATION || defaultDuration,
      },
    },
    thresholds: commonThresholds(),
  };
}
