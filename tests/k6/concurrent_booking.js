import http from "k6/http";
import { check } from "k6";

const BASE_URL = __ENV.API_BASE_URL || "http://localhost:8080";
const EMAIL = __ENV.TEST_EMAIL || "attendee@ticketflow.local";
const PASSWORD = __ENV.TEST_PASSWORD || "Password123!";
const EVENT_ID = __ENV.EVENT_ID || "";
const TICKET_TYPE_ID = __ENV.TICKET_TYPE_ID || "";

export const options = {
  scenarios: {
    concurrent_bookings: {
      executor: "shared-iterations",
      vus: 15,
      iterations: 30,
      maxDuration: "30s",
    },
  },
  thresholds: {
    "http_req_duration{name:create_booking}": ["p(95)<1000"],
  },
};

export function setup() {
  const loginRes = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({ email: EMAIL, password: PASSWORD }),
    { headers: { "Content-Type": "application/json" } },
  );
  check(loginRes, { "login ok": (r) => r.status === 200 });
  const body = loginRes.json();
  const token = body?.data?.access_token;

  let eventId = EVENT_ID;
  let ticketTypeId = TICKET_TYPE_ID;

  if (!eventId || !ticketTypeId) {
    const evRes = http.get(`${BASE_URL}/api/v1/events?limit=1`);
    const ev = evRes.json()?.data?.items?.[0];
    if (ev) {
      eventId = ev.id;
      const ttRes = http.get(`${BASE_URL}/api/v1/events/${eventId}/ticket-types`);
      const tt = ttRes.json()?.data?.items?.[0];
      if (tt) ticketTypeId = tt.id;
    }
  }

  return { token, eventId, ticketTypeId };
}

export default function (data) {
  if (!data.token || !data.eventId || !data.ticketTypeId) return;

  const res = http.post(
    `${BASE_URL}/api/v1/bookings`,
    JSON.stringify({
      event_id: data.eventId,
      ticket_type_id: data.ticketTypeId,
      quantity: 1,
      idempotency_key: `k6-${__VU}-${__ITER}-${Date.now()}`,
    }),
    {
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${data.token}`,
      },
      tags: { name: "create_booking" },
    },
  );

  check(res, {
    "no 5xx server error": (r) => r.status < 500,
    "created or conflict/rate-limited": (r) =>
      r.status === 201 || r.status === 409 || r.status === 429,
  });
}
