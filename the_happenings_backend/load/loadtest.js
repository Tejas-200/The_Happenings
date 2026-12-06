import http from 'k6/http';
import { check, sleep } from 'k6';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const TOKEN = __ENV.TEST_TOKEN || '';

export const options = {
  stages: [
    { duration: '30s', target: 10 },  // warm-up / baseline load
    { duration: '1m', target: 50 },   // steady load
    { duration: '1m', target: 150 },  // stress ramp
    { duration: '30s', target: 0 },   // cool-down / recovery
  ],
  thresholds: {
    http_req_failed: ['rate<0.01'],     // < 1% failed requests
    http_req_duration: ['p(95)<300'],   // 95% of requests under 300ms
  },
};

export default function () {
  const resPosts = http.get(`${BASE_URL}/api/posts`);
  check(resPosts, {
    'posts status 200': (r) => r.status === 200,
  });

  const q = encodeURIComponent('go');
  const resSearch = http.get(`${BASE_URL}/api/search?q=${q}`);
  check(resSearch, {
    'search status 200': (r) => r.status === 200,
  });

  if (TOKEN && __ENV.TEST_POST_ID) {
    const params = {
      headers: { Authorization: `Bearer ${TOKEN}` },
    };
    const resLike = http.post(
      `${BASE_URL}/api/posts/${__ENV.TEST_POST_ID}/likes`,
      null,
      params
    );
    check(resLike, {
      'like toggle status 200': (r) => r.status === 200,
    });
  }

  sleep(0.5);
}