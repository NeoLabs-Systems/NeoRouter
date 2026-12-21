(function () {
  'use strict';
  const labels = { operational: 'Working', degraded: 'Partly working', unavailable: 'Down', unknown: 'Unknown' };
  const titles = { operational: 'Everything is working.', degraded: 'Something needs attention.', unavailable: 'NeoRouter is down.', unknown: 'No status right now.' };
  const requestTimeoutMs = 10_000;
  const refreshIntervalMs = 60_000;
  let first = true;
  function node(tag, className, text) {
    const element = document.createElement(tag);
    if (className) element.className = className;
    if (text) element.textContent = text;
    return element;
  }
  function safeStatus(value) { return Object.hasOwn(labels, value) ? value : 'unknown'; }
  function render(data) {
    const status = safeStatus(data.status);
    document.getElementById('status-icon').setAttribute('class', 'st-mark ' + status);
    document.getElementById('overall').textContent = titles[status];
    document.getElementById('note').textContent = data.note || '';
    const updatedDate = data.updatedAt ? new Date(data.updatedAt) : null;
    document.getElementById('updated').textContent = updatedDate && !Number.isNaN(updatedDate.getTime()) ? updatedDate.toLocaleTimeString('en-GB') : 'just now, without an answer';
    const items = Array.isArray(data.components) ? data.components : [];
    const list = document.getElementById('components');
    list.replaceChildren();
    items.forEach(function (item) {
      const state = safeStatus(item.status);
      const row = node('article', 'st-row');
      const details = node('div');
      details.append(node('h3', '', item.name), node('p', '', item.description));
      row.append(node('span', 'st-dot ' + state), details, node('b', state, labels[state]));
      list.append(row);
    });
    const chart = document.getElementById('history');
    chart.replaceChildren();
    const hours = Array.isArray(data.history) ? data.history : [];
    const historyBlock = document.getElementById('history-block');
    if (historyBlock) historyBlock.hidden = !hours.length;
    chart.classList.toggle('grow', first && hours.length > 0);
    if (hours.length) first = false;
    hours.forEach(function (hour, i) {
      const state = safeStatus(hour.status);
      const bar = node('span', state);
      bar.style.setProperty('--i', i);
      const when = hour.time ? new Date(hour.time) : null;
      const prefix = when && !Number.isNaN(when.getTime()) ? when.toLocaleString('en-GB') + ': ' : '';
      bar.title = prefix + (state === 'unknown' ? 'No data' : labels[state]);
      chart.append(bar);
    });
    chart.setAttribute('aria-label', hours.length ? '48 hours of hourly status samples. Grey bars indicate no data.' : 'No status history available.');
  }
  const isStaticPages = Boolean(
    (document.documentElement && document.documentElement.hasAttribute('data-static-pages')) ||
    (typeof location !== 'undefined' && location.hostname.endsWith('github.io'))
  );
  if (isStaticPages) {
    render({ status: 'unknown', note: 'This is a static copy of the site without a live NeoRouter server behind it.' });
    return;
  }
  async function refresh() {
    const controller = new AbortController();
    const deadline = setTimeout(() => controller.abort(), requestTimeoutMs);
    try {
      const response = await fetch('/api/public/status', {
        headers: { accept: 'application/json' },
        cache: 'no-store',
        signal: controller.signal,
      });
      if (!response.ok) throw new Error('Status unavailable');
      render(await response.json());
    } catch {
      render({ status: 'unknown', note: 'This page could not reach the server. It tries again every minute.' });
    } finally {
      clearTimeout(deadline);
      // Start the next interval only after this request and its body finish.
      setTimeout(refresh, refreshIntervalMs);
    }
  }
  refresh();
}());
