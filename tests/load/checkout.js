import http from 'k6/http';
import exec from 'k6/execution';
import { check, fail } from 'k6';
import { Counter } from 'k6/metrics';

const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8000').replace(/\/+$/, '');
const EVENT_ID = Number(__ENV.EVENT_ID || 1);
const TOTAL_TICKETS = 100;
const ITERATIONS = 5000;

const JSON_HEADERS = { 'Content-Type': 'application/json', Accept: 'application/json' };

const serverErrors = new Counter('server_errors');
const unexpectedStatuses = new Counter('unexpected_statuses');

export const options = {
    scenarios: {
        checkout: {
            executor: 'shared-iterations',
            vus: Number(__ENV.VUS || 1000),
            iterations: ITERATIONS,
            maxDuration: __ENV.MAX_DURATION || '5m',
        },
    },
    thresholds: {
        server_errors: ['count==0'],
        unexpected_statuses: ['count==0'],
        'http_req_failed{name:checkout}': ['rate==0'],
        'checks{name:checkout}': ['rate==1'],
    },
};

export function setup() {
    const response = http.post(`${BASE_URL}/api/admin/reset`, JSON.stringify({ total_tickets: TOTAL_TICKETS }), {
        headers: JSON_HEADERS,
        tags: { name: 'reset' },
        responseCallback: http.expectedStatuses(200),
    });

    if (response.status !== 200) {
        fail(`reset failed: status ${response.status} body ${response.body}`);
    }
}

export default function () {
    const iteration = exec.scenario.iterationInTest;
    const payload = {
        event_id: EVENT_ID,
        email: `load-${iteration}@example.com`,
        quantity: (iteration % 4) + 1,
    };

    const response = http.post(`${BASE_URL}/api/checkout`, JSON.stringify(payload), {
        headers: JSON_HEADERS,
        tags: { name: 'checkout' },
        responseCallback: http.expectedStatuses(201, 409, 422),
    });

    if (response.status >= 500 || response.status === 0) {
        serverErrors.add(1);
    }
    if (![201, 409, 422].includes(response.status)) {
        unexpectedStatuses.add(1);
    }

    check(response, { 'status is 201, 409 or 422': (r) => [201, 409, 422].includes(r.status) }, { name: 'checkout' });
}

export function teardown() {
    const response = http.get(`${BASE_URL}/api/events/${EVENT_ID}/stats`, {
        headers: JSON_HEADERS,
        tags: { name: 'stats' },
        responseCallback: http.expectedStatuses(200),
    });

    if (response.status !== 200) {
        fail(`stats failed: status ${response.status} body ${response.body}`);
    }

    const stats = response.json();
    console.log(`final stats: ${JSON.stringify(stats)}`);

    const problems = [];
    if (stats.sold_tickets !== TOTAL_TICKETS) {
        problems.push(`sold_tickets = ${stats.sold_tickets}, want ${TOTAL_TICKETS}`);
    }
    if (stats.remaining_tickets !== 0) {
        problems.push(`remaining_tickets = ${stats.remaining_tickets}, want 0`);
    }
    if (stats.sold_tickets + stats.remaining_tickets !== stats.total_tickets) {
        problems.push(
            `sold_tickets + remaining_tickets = ${stats.sold_tickets + stats.remaining_tickets}, want total_tickets ${stats.total_tickets}`,
        );
    }

    if (problems.length > 0) {
        fail(`stock invariant broken: ${problems.join('; ')}`);
    }
}
