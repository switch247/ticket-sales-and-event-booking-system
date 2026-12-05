import http from "k6/http";
import { check, sleep } from "k6";

const BASE_URL = __ENV.API_BASE_URL || "http://localhost:8080";

export const options = {
  stages: [
    { duration: "10s", target: 10 },
    { duration: "20s", target: 25 },
    { duration: "10s", target: 0 },
  ],
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<300"],
  },
};

export default function () {
  const health = http.get(`${BASE_URL}/healthz`);
  check(health, { "healthz 200": (r) => r.status === 200 });

  const events = http.get(`${BASE_URL}/api/v1/events?limit=12&sort=date`);
  check(events, { "events 200": (r) => r.status === 200 });

  const search = http.get(
    `${BASE_URL}/api/v1/events?search=addis&category=festival&limit=12`,
  );
  check(search, { "search 200": (r) => r.status === 200 });

  sleep(0.5);
}
