import { sleep } from 'k6';
import { commonThresholds, envInt, THINK_TIME_SECONDS } from '../lib/config.js';
import {
  adminLogin,
  adminReadFlow,
  customerEmail,
  customerIndex,
  customerReadFlow,
  fraudDepositFlow,
  login,
  moneyMovementFlow,
  purchaseFlow,
} from '../lib/api.js';

const duration = __ENV.DURATION || '5m';

export const options = {
  scenarios: {
    customer_reads: {
      executor: 'constant-vus',
      exec: 'customerReads',
      vus: envInt('READ_VUS', 20),
      duration,
    },
    money_movements: {
      executor: 'constant-vus',
      exec: 'moneyMovements',
      vus: envInt('MONEY_VUS', 8),
      duration,
    },
    purchases: {
      executor: 'constant-vus',
      exec: 'merchantPurchases',
      vus: envInt('PURCHASE_VUS', 12),
      duration,
    },
    fraud_spike: {
      executor: 'constant-vus',
      exec: 'fraudSpike',
      vus: envInt('FRAUD_VUS', 2),
      duration,
    },
    admin_reads: {
      executor: 'constant-vus',
      exec: 'adminReads',
      vus: envInt('ADMIN_VUS', 2),
      duration,
    },
  },
  thresholds: commonThresholds(),
};

export function setup() {
  return {
    adminToken: adminLogin(),
  };
}

export function customerReads() {
  const index = customerIndex();
  const token = login(customerEmail(index));
  if (token !== '') {
    customerReadFlow(token, index);
  }
  sleep(THINK_TIME_SECONDS);
}

export function moneyMovements() {
  const index = customerIndex();
  const token = login(customerEmail(index));
  if (token !== '') {
    moneyMovementFlow(token, index);
  }
  sleep(THINK_TIME_SECONDS);
}

export function merchantPurchases() {
  const index = customerIndex();
  const token = login(customerEmail(index));
  if (token !== '') {
    purchaseFlow(token, index);
  }
  sleep(THINK_TIME_SECONDS);
}

export function fraudSpike() {
  const index = customerIndex();
  const token = login(customerEmail(index));
  if (token !== '') {
    fraudDepositFlow(token, index);
  }
  sleep(THINK_TIME_SECONDS);
}

export function adminReads(data) {
  if (data.adminToken !== '') {
    adminReadFlow(data.adminToken);
  }
  sleep(THINK_TIME_SECONDS);
}
