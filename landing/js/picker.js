// Local educational example: no real request, key, or analytics event.
(() => {
  const controls = document.querySelector('[data-route-controls]');
  if (!controls) return;
  const panel = controls.closest('.route-demo');
  const decision = panel.querySelector('[data-route-decision]');
  const result = panel.querySelector('[data-route-result]');
  const scenarios = {
    free: ['Key permits free models', 'An available free model answers'],
    fallback: ['First provider is busy', 'Another eligible model answers'],
    budget: ['Key has reached its spending limit', 'Request stops before a paid call'],
  };
  function render() {
    const scenario = controls.querySelector('input:checked')?.value;
    if (!Object.hasOwn(scenarios, scenario)) return;
    [decision.textContent, result.textContent] = scenarios[scenario];
  }
  controls.addEventListener('change', render);
  render(); // Honor form state restored by the browser.
  controls.hidden = false;
})();
