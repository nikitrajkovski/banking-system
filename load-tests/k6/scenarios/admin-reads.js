import { sleep } from 'k6';
import { singleScenarioOptions, THINK_TIME_SECONDS } from '../lib/config.js';
import { adminLogin, adminReadFlow } from '../lib/api.js';

export const options = singleScenarioOptions(3, '2m');

export function setup() {
  return {
    adminToken: adminLogin(),
  };
}

export default function (data) {
  if (data.adminToken !== '') {
    adminReadFlow(data.adminToken);
  }
  sleep(THINK_TIME_SECONDS);
}
