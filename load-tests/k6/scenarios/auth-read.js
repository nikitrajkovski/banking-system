import { sleep } from 'k6';
import { singleScenarioOptions, THINK_TIME_SECONDS } from '../lib/config.js';
import { customerEmail, customerIndex, customerReadFlow, login } from '../lib/api.js';

export const options = singleScenarioOptions(20, '2m');

export default function () {
  const index = customerIndex();
  const token = login(customerEmail(index));
  if (token !== '') {
    customerReadFlow(token, index);
  }
  sleep(THINK_TIME_SECONDS);
}
