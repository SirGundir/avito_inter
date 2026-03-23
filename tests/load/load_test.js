import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';

const LOAD_PROFILE = __ENV.LOAD_PROFILE || 'stages';
const RATE = Number(__ENV.RATE || 100);
const DURATION = __ENV.DURATION || '6m';
const PRE_ALLOCATED_VUS = Number(__ENV.PRE_ALLOCATED_VUS || 250);
const MAX_VUS = Number(__ENV.MAX_VUS || 500);
const MIN_RPS_THRESHOLD = Number(__ENV.MIN_RPS_THRESHOLD || 95);
const STAGE_RPS_THRESHOLD = Number(__ENV.STAGE_RPS_THRESHOLD || 45);
const SLEEP_MIN_SEC = Number(__ENV.SLEEP_MIN_SEC || 1);
const SLEEP_MAX_SEC = Number(__ENV.SLEEP_MAX_SEC || 3);

const slotsRequestDuration = new Trend('slots_request_duration');
const bookingRequestDuration = new Trend('booking_request_duration');
const successfulBookings = new Counter('successful_bookings');
const failedBookings = new Counter('failed_bookings');
const slots4xx = new Counter('slots_4xx');
const slots5xx = new Counter('slots_5xx');
const booking4xx = new Counter('booking_4xx');
const booking5xx = new Counter('booking_5xx');
const bookingUnexpectedErrorRate = new Rate('booking_unexpected_error_rate');

const sharedThresholds = {
  // Critical endpoint SLI
  'http_req_failed{endpoint:slots}': ['rate<0.01'],
  'http_req_failed{endpoint:rooms_list}': ['rate<0.01'],
  'http_req_failed{endpoint:my_bookings}': ['rate<0.01'],
  // Booking may legitimately return 409 conflicts. Track only unexpected statuses
  booking_unexpected_error_rate: ['rate<0.01'],
  slots_request_duration: ['p(95)<200', 'p(99)<500'],
  http_req_duration: ['p(95)<300'],
};

export const options =
  LOAD_PROFILE === 'rps100'
    ? {
        scenarios: {
          steady: {
            executor: 'constant-arrival-rate',
            rate: RATE,
            timeUnit: '1s',
            duration: DURATION,
            preAllocatedVUs: PRE_ALLOCATED_VUS,
            maxVUs: MAX_VUS,
          },
        },
        thresholds: {
          ...sharedThresholds,
          http_reqs: [`rate>${MIN_RPS_THRESHOLD}`],
        },
      }
    : {
        stages: [
          { duration: '30s', target: 10 },
          { duration: '1m', target: 50 },
          { duration: '2m', target: 100 },
          { duration: '2m', target: 100 },
          { duration: '30s', target: 0 },
        ],
        thresholds: {
          ...sharedThresholds,
          http_reqs: [`rate>${STAGE_RPS_THRESHOLD}`],
        },
      };

const BASE_URL = __ENV.BASE_URL || __ENV.E2E_BASE_URL || 'http://localhost:8081';

function formatDateUTC(date) {
  const year = date.getUTCFullYear();
  const month = String(date.getUTCMonth() + 1).padStart(2, '0');
  const day = String(date.getUTCDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

export function setup() {
  const adminLoginRes = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role: 'admin' }),
    { headers: { 'Content-Type': 'application/json' } }
  );
  if (adminLoginRes.status !== 200) {
    throw new Error(`admin dummyLogin failed: status=${adminLoginRes.status} body=${adminLoginRes.body}`);
  }
  const adminToken = adminLoginRes.json('token');

  const userLoginRes = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role: 'user' }),
    { headers: { 'Content-Type': 'application/json' } }
  );
  if (userLoginRes.status !== 200) {
    throw new Error(`user dummyLogin failed: status=${userLoginRes.status} body=${userLoginRes.body}`);
  }
  const userToken = userLoginRes.json('token');

  const roomRes = http.post(
    `${BASE_URL}/rooms/create`,
    JSON.stringify({
      name: 'Load Test Room',
      description: 'Room for load testing',
      capacity: 50,
    }),
    {
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${adminToken}`,
      },
    }
  );
  if (roomRes.status !== 201) {
    throw new Error(`create room failed: status=${roomRes.status} body=${roomRes.body}`);
  }
  const roomId = roomRes.json('room.id');

  const scheduleRes = http.post(
    `${BASE_URL}/rooms/${roomId}/schedule/create`,
    JSON.stringify({
      roomId,
      // All days to avoid empty traffic profile on weekends
      daysOfWeek: [1, 2, 3, 4, 5, 6, 7],
      startTime: '09:00',
      endTime: '18:00',
    }),
    {
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${adminToken}`,
      },
    }
  );
  if (scheduleRes.status !== 201) {
    throw new Error(`create schedule failed: status=${scheduleRes.status} body=${scheduleRes.body}`);
  }

  // Wait until slots exist for the chosen date to make load profile stable
  const bookingDate = formatDateUTC(new Date(Date.now() + 24 * 60 * 60 * 1000));
  let ready = false;
  for (let attempt = 0; attempt < 20; attempt++) {
    const probe = http.get(`${BASE_URL}/rooms/${roomId}/slots/list?date=${bookingDate}`, {
      headers: { Authorization: `Bearer ${userToken}` },
      tags: { endpoint: 'slots_probe' },
    });

    if (probe.status === 200) {
      const slots = probe.json('slots');
      if (slots && slots.length > 0) {
        ready = true;
        break;
      }
    }

    sleep(1);
  }

  if (!ready) {
    throw new Error(`slots are not ready for load profile; roomId=${roomId} date=${bookingDate}`);
  }

  return { userToken, roomId, bookingDate };
}

export default function (data) {
  const { userToken, roomId, bookingDate } = data;

  if (Math.random() < 0.999) {
    const startTime = Date.now();
    const slotsRes = http.get(
      `${BASE_URL}/rooms/${roomId}/slots/list?date=${bookingDate}`,
      {
        headers: { Authorization: `Bearer ${userToken}` },
        tags: { endpoint: 'slots' },
      }
    );
    const duration = Date.now() - startTime;

    slotsRequestDuration.add(duration);
    if (slotsRes.status >= 400 && slotsRes.status < 500) {
      slots4xx.add(1);
    }
    if (slotsRes.status >= 500) {
      slots5xx.add(1);
    }

    check(slotsRes, {
      'slots request successful': (r) => r.status === 200,
      'slots request under 200ms (SLI)': () => duration < 200,
      'slots returned': (r) => r.json('slots') !== null,
    });
  }

  if (Math.random() < 0.3) {
    const roomsRes = http.get(`${BASE_URL}/rooms/list`, {
      headers: { Authorization: `Bearer ${userToken}` },
      tags: { endpoint: 'rooms_list' },
    });

    check(roomsRes, {
      'list rooms successful': (r) => r.status === 200,
    });
  }

  if (Math.random() < 0.05) {
    const slotsRes = http.get(
      `${BASE_URL}/rooms/${roomId}/slots/list?date=${bookingDate}`,
      {
        headers: { Authorization: `Bearer ${userToken}` },
        tags: { endpoint: 'slots' },
      }
    );

    if (slotsRes.status === 200) {
      const slots = slotsRes.json('slots');
      if (slots && slots.length > 0) {
        const randomSlot = slots[Math.floor(Math.random() * slots.length)];

        const startTime = Date.now();
        const bookingRes = http.post(`${BASE_URL}/bookings/create`, JSON.stringify({ slotId: randomSlot.id }), {
          headers: {
            'Content-Type': 'application/json',
            Authorization: `Bearer ${userToken}`,
          },
          tags: { endpoint: 'booking_create' },
        });
        const duration = Date.now() - startTime;

        bookingRequestDuration.add(duration);
        if (bookingRes.status >= 400 && bookingRes.status < 500) {
          booking4xx.add(1);
        }
        if (bookingRes.status >= 500) {
          booking5xx.add(1);
        }

        if (bookingRes.status === 201) {
          successfulBookings.add(1);
          bookingUnexpectedErrorRate.add(false);
        } else {
          failedBookings.add(1);
          // 409 is expected contention for booking endpoint under load
          const unexpected = bookingRes.status !== 409;
          bookingUnexpectedErrorRate.add(unexpected);
        }

        check(bookingRes, {
          'booking request completed': (r) => r.status === 201 || r.status === 409,
          'booking under 300ms': () => duration < 300,
        });
      }
    }
  }

  if (Math.random() < 0.1) {
    const myBookingsRes = http.get(`${BASE_URL}/bookings/my`, {
      headers: { Authorization: `Bearer ${userToken}` },
      tags: { endpoint: 'my_bookings' },
    });

    check(myBookingsRes, {
      'my bookings successful': (r) => r.status === 200,
    });
  }

  const minSleep = Math.min(SLEEP_MIN_SEC, SLEEP_MAX_SEC);
  const maxSleep = Math.max(SLEEP_MIN_SEC, SLEEP_MAX_SEC);
  sleep(Math.random() * (maxSleep - minSleep) + minSleep);
}

export function handleSummary(data) {
  const metricValue = (name, key, fallback = 0) => {
    const metric = data.metrics[name];
    if (!metric || !metric.values || metric.values[key] === undefined || metric.values[key] === null) {
      return fallback;
    }
    return metric.values[key];
  };

  const p95Slots = Number(metricValue('slots_request_duration', 'p(95)'));
  const p99Slots = Number(metricValue('slots_request_duration', 'p(99)'));
  const reqCount = Number(metricValue('http_reqs', 'count'));
  const reqRate = Number(metricValue('http_reqs', 'rate'));
  const failRate = Number(metricValue('http_req_failed', 'rate'));
  const okBookings = Number(metricValue('successful_bookings', 'count'));
  const koBookings = Number(metricValue('failed_bookings', 'count'));
  const slots4xxCount = Number(metricValue('slots_4xx', 'count'));
  const slots5xxCount = Number(metricValue('slots_5xx', 'count'));
  const booking4xxCount = Number(metricValue('booking_4xx', 'count'));
  const booking5xxCount = Number(metricValue('booking_5xx', 'count'));
  const bookingUnexpectedRate = Number(metricValue('booking_unexpected_error_rate', 'rate'));

  return {
    'load-test-results.json': JSON.stringify(data, null, 2),
    stdout: `\nLoad Test Summary\nCritical endpoint GET /rooms/{roomId}/slots/list\n  P95: ${p95Slots.toFixed(2)}ms (target <200ms)\n  P99: ${p99Slots.toFixed(2)}ms (target <500ms)\nOverall\n  Requests: ${reqCount}\n  Failed rate (raw http_req_failed): ${failRate.toFixed(4)}\n  RPS: ${reqRate.toFixed(2)}\nSlots diagnostics\n  4xx: ${slots4xxCount}\n  5xx: ${slots5xxCount}\nBookings\n  Successful: ${okBookings}\n  Failed: ${koBookings}\n  4xx: ${booking4xxCount}\n  5xx: ${booking5xxCount}\n  Unexpected error rate (not 201/409): ${bookingUnexpectedRate.toFixed(4)}\n`,
  };
}
