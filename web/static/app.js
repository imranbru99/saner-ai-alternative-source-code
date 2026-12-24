(() => {
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  $$('[data-toggle]').forEach(b => b.onclick = () => document.getElementById(b.dataset.toggle).classList.toggle('open'));
  $$('[data-submit]').forEach(s => s.onchange = () => s.form.submit());
  $$('[data-print]').forEach(b => b.onclick = () => print());
  document.addEventListener('submit', e => { const b = e.submitter; if (b && b.dataset.confirm && !confirm(b.dataset.confirm)) e.preventDefault(); });
  const links = $$('aside nav a').filter(a => location.pathname === a.pathname || (!['/app', '/admin'].includes(a.pathname) && location.pathname.startsWith(a.pathname + '/')));
  if (links.length) links.at(-1).classList.add('on');
  if (document.body.classList.contains('app')) {
    const es = new EventSource('/app/live'); window.live = es;
    addEventListener('pagehide', () => es.close()); addEventListener('pageshow', e => { if (e.persisted) location.reload(); });
    es.addEventListener('notification', e => {
      const d = JSON.parse(e.data), u = $('#unread'); u.hidden = false; u.textContent = +(u.textContent || 0) + 1;
      const t = document.createElement('a'); t.className = 'toast'; t.textContent = d.title; t.href = d.href || '/app/notifications'; document.body.append(t); setTimeout(() => t.remove(), 6000);
    });
  }
})();
(() => {
  const box = document.querySelector('.focus[data-minutes]'), go = document.getElementById('go'); if (!box || !go) return;
  const dial = document.getElementById('dial'), field = box.querySelector('[name=minutes]'), total = box.dataset.minutes * 60; let spent = 0, from = 0;
  const show = () => { const s = spent + (from ? Math.floor((Date.now() - from) / 1000) : 0), left = Math.abs(total - s); dial.textContent = (s > total ? '+' : '') + Math.floor(left / 60) + ':' + String(left % 60).padStart(2, '0'); dial.classList.toggle('over', s > total); field.value = Math.round(s / 60); return s; };
  go.onclick = () => { if (from) { spent = show(); from = 0; go.textContent = 'Continue'; } else { from = Date.now(); go.textContent = 'Pause'; } };
  setInterval(show, 500);
})();
