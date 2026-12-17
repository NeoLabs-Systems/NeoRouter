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
  const motion = matchMedia('(prefers-reduced-motion: reduce)');
  const nodes = [...panel.querySelectorAll('.route-path li')];
  let animations = [];
  function stopTrace() {
    animations.forEach((effect) => effect.cancel());
    animations = [];
  }
  motion.addEventListener('change', stopTrace);
  controls.addEventListener('change', () => {
    render();
    stopTrace();
    if (motion.matches || typeof nodes[0]?.animate !== 'function') return;
    // One packet crosses the three stages; keyboard and pointer use the
    // same native change event. The text is readable throughout.
    animations = nodes.map((node, i) => node.animate([
      {transform: 'translateX(0)', borderColor: 'var(--app-line-2)'},
      {transform: 'translateX(4px)', borderColor: 'var(--app-gold)', offset: 0.4},
      {transform: 'translateX(0)', borderColor: 'var(--app-line-2)'},
    ], {duration: 380, delay: i * 120, easing: 'ease-out'}));
  });
  render(); // Honor form state restored by the browser.
  controls.hidden = false;
})();
