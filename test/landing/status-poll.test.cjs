const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '../../landing/js/status.js'), 'utf8');
const REQUEST_TIMEOUT_MS = 10_000;
const REFRESH_INTERVAL_MS = 60_000;

function start(fetchResponse) {
  const timers = new Map();
  const nodes = new Map();
  const requests = [];
  let nextTimer = 0;
  const makeNode = () => ({
    children: [],
    textContent: '',
    append(...children) { this.children.push(...children); },
    replaceChildren() { this.children = []; },
    setAttribute() {},
    classList: { toggle() {} },
  });
  const document = {
    createElement: makeNode,
    getElementById(id) {
      if (!nodes.has(id)) nodes.set(id, makeNode());
      return nodes.get(id);
    },
  };
  vm.runInNewContext(source, {
    AbortController, document,
    fetch(url, options) {
      assert.equal(url, '/api/public/status');
      requests.push(options);
      return fetchResponse(options, requests.length);
    },
    setTimeout(run, delay) {
      const id = ++nextTimer;
      timers.set(id, { run, delay });
      return id;
    },
    clearTimeout(id) { timers.delete(id); },
  });
  return {
    requests,
    heading: () => nodes.get('overall')?.textContent,
    delays: () => [...timers.values()].map(timer => timer.delay),
    fire(delay) {
      const match = [...timers].find(([, timer]) => timer.delay === delay);
      assert.ok(match, `missing a timer with delay ${delay}`);
      timers.delete(match[0]);
      match[1].run();
    },
  };
}

function whenAborted(signal) {
  return new Promise((_, reject) => {
    signal?.addEventListener('abort', () => reject(signal.reason), { once: true });
  });
}

function healthyResponse() {
  return { ok: true, json: async () => ({ status: 'operational' }) };
}

async function settle() {
  await new Promise(setImmediate);
}

test('a hanging status request is cancelled before a serial retry', async () => {
  const page = start((options, n) =>
    n === 1 ? whenAborted(options.signal) : Promise.resolve(healthyResponse()));
  await settle();
  assert.equal(page.requests.length, 1);
  assert.deepEqual(page.delays(), [REQUEST_TIMEOUT_MS]);
  page.fire(REQUEST_TIMEOUT_MS);
  await settle();
  assert.equal(page.requests[0].signal.aborted, true);
  assert.equal(page.heading(), 'No status right now.');
  assert.equal(page.requests.length, 1);
  assert.deepEqual(page.delays(), [REFRESH_INTERVAL_MS]);

  page.fire(REFRESH_INTERVAL_MS);
  await settle();
  assert.equal(page.requests.length, 2);
  assert.equal(page.requests[1].signal.aborted, false);
  assert.equal(page.heading(), 'Everything is working.');
  assert.deepEqual(page.delays(), [REFRESH_INTERVAL_MS]);
});

test('the request deadline also covers reading the response body', async () => {
  const page = start(async options => ({ ok: true, json: () => whenAborted(options.signal) }));
  await settle();
  assert.deepEqual(page.delays(), [REQUEST_TIMEOUT_MS]);
  page.fire(REQUEST_TIMEOUT_MS);
  await settle();
  assert.equal(page.heading(), 'No status right now.');
  assert.deepEqual(page.delays(), [REFRESH_INTERVAL_MS]);
});

test('normal HTTP errors and successful responses keep the existing refresh cadence', async () => {
  const page = start(async (_, n) => n === 1 ? { ok: false } : healthyResponse());
  await settle();
  assert.equal(page.heading(), 'No status right now.');
  assert.deepEqual(page.delays(), [REFRESH_INTERVAL_MS]);
  page.fire(REFRESH_INTERVAL_MS);
  await settle();
  assert.equal(page.heading(), 'Everything is working.');
  assert.deepEqual(page.delays(), [REFRESH_INTERVAL_MS]);
});
