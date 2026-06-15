import http from 'k6/http';
import { check } from 'k6';
import {
  ACCOUNTS_PER_USER,
  ADMIN_EMAIL,
  BASE_URL,
  MERCHANT_COUNT,
  PASSWORD,
  REQUEST_TIMEOUT,
  USER_POOL_SIZE,
  USER_POOL_START,
} from './config.js';

export function customerIndex(offset = 0) {
  return USER_POOL_START + (((__VU * 17) + __ITER + offset) % USER_POOL_SIZE);
}

export function customerEmail(index = customerIndex()) {
  return `bench${String(index).padStart(6, '0')}@example.com`;
}

export function accountIdForCustomer(index, accountOffset = 0) {
  return 4 + ((index - 1) * ACCOUNTS_PER_USER) + (accountOffset % ACCOUNTS_PER_USER);
}

export function nextCustomerIndex(index) {
  return USER_POOL_START + ((index - USER_POOL_START + 1) % USER_POOL_SIZE);
}

export function activeMerchantId() {
  let id = 1 + (((__VU * 13) + __ITER) % MERCHANT_COUNT);
  if (id === 3) {
    id = 1;
  }
  return id;
}

export function amount(minCents = 100, maxCents = 10000) {
  const span = maxCents - minCents + 1;
  const cents = minCents + (((__VU * 31) + (__ITER * 17)) % span);
  return Number((cents / 100).toFixed(2));
}

export function authHeaders(token) {
  return {
    Authorization: `Bearer ${token}`,
    'Content-Type': 'application/json',
  };
}

export function login(email = customerEmail(), password = PASSWORD) {
  const response = http.post(
    `${BASE_URL}/auth/login`,
    JSON.stringify({ email, password }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { endpoint: 'auth.login' },
      timeout: REQUEST_TIMEOUT,
    },
  );

  check(response, {
    'login status is 200': (r) => r.status === 200,
    'login returns token': (r) => typeof r.body === 'string' && r.body.split('.').length === 3,
  });

  return response.status === 200 ? response.body.trim() : '';
}

export function adminLogin() {
  return login(ADMIN_EMAIL, PASSWORD);
}

export function apiGet(path, token, endpoint) {
  return http.get(`${BASE_URL}${path}`, {
    headers: authHeaders(token),
    tags: { endpoint },
    timeout: REQUEST_TIMEOUT,
  });
}

export function apiPost(path, token, body, endpoint) {
  return http.post(`${BASE_URL}${path}`, JSON.stringify(body), {
    headers: authHeaders(token),
    tags: { endpoint },
    timeout: REQUEST_TIMEOUT,
  });
}

export function expectStatus(response, expected, label) {
  return check(response, {
    [`${label} status is ${expected}`]: (r) => r.status === expected,
  });
}

export function customerReadFlow(token, index = customerIndex()) {
  const accountId = accountIdForCustomer(index, 0);

  expectStatus(apiGet('/auth/me', token, 'auth.me'), 200, 'current user');
  expectStatus(apiGet(`/accounts/${accountId}`, token, 'accounts.get'), 200, 'account detail');
  expectStatus(apiGet(`/accounts/${accountId}/balance`, token, 'accounts.balance'), 200, 'account balance');
  expectStatus(apiGet(`/accounts/${accountId}/statement?size=10`, token, 'accounts.statement'), 200, 'account statement');
  expectStatus(apiGet(`/transactions?accountId=${accountId}&size=10`, token, 'transactions.list'), 200, 'transaction list');
}

export function moneyMovementFlow(token, index = customerIndex()) {
  const accountId = accountIdForCustomer(index, 0);
  const targetAccountId = accountIdForCustomer(nextCustomerIndex(index), 0);

  expectStatus(
    apiPost('/transactions/deposit', token, {
      accountId,
      amount: amount(100, 5000),
      currency: 'MKD',
      description: 'k6 deposit',
    }, 'transactions.deposit'),
    200,
    'deposit',
  );

  expectStatus(
    apiPost('/transactions/withdraw', token, {
      accountId,
      amount: amount(100, 2500),
      currency: 'MKD',
      description: 'k6 withdrawal',
    }, 'transactions.withdraw'),
    200,
    'withdrawal',
  );

  expectStatus(
    apiPost('/transfers', token, {
      fromAccountId: accountId,
      toAccountId: targetAccountId,
      amount: amount(100, 1500),
      currency: 'MKD',
      description: 'k6 transfer',
    }, 'transfers.create'),
    200,
    'transfer',
  );
}

export function purchaseFlow(token, index = customerIndex()) {
  const accountId = accountIdForCustomer(index, 0);

  expectStatus(apiGet('/merchants', token, 'merchants.list'), 200, 'merchant list');
  expectStatus(
    apiPost('/purchases', token, {
      accountId,
      merchantId: activeMerchantId(),
      amount: amount(100, 3500),
      currency: 'MKD',
      description: 'k6 purchase',
    }, 'purchases.create'),
    200,
    'purchase',
  );
}

export function fraudDepositFlow(token, index = customerIndex()) {
  const accountId = accountIdForCustomer(index, 0);

  expectStatus(
    apiPost('/transactions/deposit', token, {
      accountId,
      amount: 10001,
      currency: 'MKD',
      description: 'k6 fraud threshold deposit',
    }, 'transactions.deposit.fraud'),
    200,
    'fraud threshold deposit',
  );
}

export function adminReadFlow(token) {
  expectStatus(apiGet('/admin/stats', token, 'admin.stats'), 200, 'admin stats');
  expectStatus(apiGet('/audit-logs?size=20', token, 'audit.logs'), 200, 'audit logs');
  expectStatus(apiGet('/fraud-checks?size=20', token, 'fraud.checks'), 200, 'fraud checks');
}
