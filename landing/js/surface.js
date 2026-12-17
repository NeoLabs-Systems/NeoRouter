/* NeoRouter landing — Control Surface interactions */
(function () {
  'use strict';

  const nav = document.querySelector('[data-nav]');
  const toggle = document.querySelector('[data-nav-toggle]');
  const mobileMenu = document.querySelector('[data-mobile-menu]');

  /* ---------- nav ---------- */
  const onScrollNav = () => {
    if (!nav) return;
    nav.classList.toggle('scrolled', window.scrollY > 10);
  };
  window.addEventListener('scroll', onScrollNav, { passive: true });
  onScrollNav();

  if (toggle && nav) {
    toggle.addEventListener('click', () => {
      const open = nav.classList.toggle('open');
      toggle.setAttribute('aria-label', open ? 'Close menu' : 'Open menu');
      toggle.setAttribute('aria-expanded', open ? 'true' : 'false');
    });
    mobileMenu?.querySelectorAll('a').forEach((link) => {
      link.addEventListener('click', () => {
        nav.classList.remove('open');
        toggle.setAttribute('aria-expanded', 'false');
        toggle.setAttribute('aria-label', 'Open menu');
      });
    });
  }

  /* ---------- scroll reveals ---------- */
  if ('IntersectionObserver' in window) {
    document.documentElement.classList.add('has-reveals');
    const io = new IntersectionObserver((entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          entry.target.classList.add('in');
          io.unobserve(entry.target);
        }
      });
    }, { threshold: 0.05 });
    document.querySelectorAll('.reveal').forEach((el) => io.observe(el));
  }

  /* ---------- scroll progress ---------- */
  const bar = document.createElement('div');
  bar.className = 'scroll-progress';
  bar.setAttribute('aria-hidden', 'true');
  document.body.appendChild(bar);
  const onProgress = () => {
    const max = document.documentElement.scrollHeight - window.innerHeight;
    bar.style.width = (max > 0 ? (window.scrollY / max) * 100 : 0) + '%';
  };
  window.addEventListener('scroll', onProgress, { passive: true });
  onProgress();

  /* ---------- static GitHub Pages hosts have no app ---------- */
  if (location.hostname.includes('github.io')) {
    document.querySelectorAll('a.signin').forEach((a) => { a.style.display = 'none'; });
    document.querySelectorAll('a[data-start]').forEach((a) => {
      a.href = 'https://github.com/NeoLabs-Systems/NeoRouter#-install';
    });
  }

})();
