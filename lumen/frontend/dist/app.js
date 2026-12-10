'use strict';
/* Lumen — launcher de jeux. Vanilla JS, aucune dépendance. */

// ------------------------------------------------------------------ icons
const P = {
  home: '<path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V20a1 1 0 0 0 1 1h4v-6h4v6h4a1 1 0 0 0 1-1V9.5"/>',
  grid: '<rect x="3" y="3" width="7.5" height="7.5" rx="2"/><rect x="13.5" y="3" width="7.5" height="7.5" rx="2"/><rect x="3" y="13.5" width="7.5" height="7.5" rx="2"/><rect x="13.5" y="13.5" width="7.5" height="7.5" rx="2"/>',
  chart: '<path d="M4 20V10"/><path d="M10 20V4"/><path d="M16 20v-7"/><path d="M22 20H2"/>',
  image: '<rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="2"/><path d="m21 16-5-5-9 9"/>',
  folder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>',
  hdd: '<rect x="2" y="13" width="20" height="8" rx="2"/><path d="M5.5 13 8 4h8l2.5 9"/><circle cx="17" cy="17" r=".5" fill="currentColor"/>',
  bolt: '<path d="M13 2 4 14h7l-1 8 9-12h-7Z"/>',
  gear: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1Z"/>',
  play: '<path d="M7 4.5v15a1 1 0 0 0 1.5.86l12.5-7.5a1 1 0 0 0 0-1.72L8.5 3.64A1 1 0 0 0 7 4.5Z" fill="currentColor" stroke="none"/>',
  star: '<path d="m12 2.8 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5L12 17.6l-5.8 3.1 1.1-6.5L2.6 9.6l6.5-.9Z"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>',
  x: '<path d="M6 6l12 12M18 6 6 18"/>',
  min: '<path d="M5 12h14"/>',
  max: '<rect x="5" y="5" width="14" height="14" rx="1.5"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  back: '<path d="M15 5 8 12l7 7"/>',
  next: '<path d="m9 5 7 7-7 7"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  cal: '<rect x="3" y="5" width="18" height="16" rx="3"/><path d="M3 10h18M8 3v4M16 3v4"/>',
  more: '<circle cx="5" cy="12" r="1.4" fill="currentColor"/><circle cx="12" cy="12" r="1.4" fill="currentColor"/><circle cx="19" cy="12" r="1.4" fill="currentColor"/>',
  eye: '<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/>',
  eyeoff: '<path d="M3 3l18 18"/><path d="M10.6 5.1A10 10 0 0 1 12 5c6.4 0 10 7 10 7a17 17 0 0 1-3.2 4.1M6.6 6.6C3.8 8.4 2 12 2 12s3.6 7 10 7a9.6 9.6 0 0 0 4.4-1"/><path d="M9.9 9.9a3 3 0 0 0 4.2 4.2"/>',
  edit: '<path d="M4 20h4L19 9a2.8 2.8 0 0 0-4-4L4 16Z"/>',
  trash: '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/>',
  refresh: '<path d="M20 11A8 8 0 0 0 5.3 6.7L3 9M4 13a8 8 0 0 0 14.7 4.3L21 15"/><path d="M3 4v5h5M21 20v-5h-5"/>',
  cpu: '<rect x="5" y="5" width="14" height="14" rx="2"/><rect x="9" y="9" width="6" height="6" rx="1"/><path d="M9 2v3M15 2v3M9 19v3M15 19v3M2 9h3M2 15h3M19 9h3M19 15h3"/>',
  ram: '<rect x="2" y="7" width="20" height="10" rx="2"/><path d="M6 17v3M10 17v3M14 17v3M18 17v3M6 10.5h2M11 10.5h2M16 10.5h2"/>',
  minimize: '<path d="M4 14h6v6M20 10h-6V4M14 10l7-7M3 21l7-7"/>',
  power: '<path d="M12 3v9"/><path d="M5.6 7.1a8 8 0 1 0 12.8 0"/>',
  rocket: '<path d="M5 15c-1.5 1.3-2 5-2 5s3.7-.5 5-2c.7-.8.7-2.1-.1-2.9A2.2 2.2 0 0 0 5 15Z"/><path d="m12 15-3-3a22 22 0 0 1 2-4A12.9 12.9 0 0 1 22 2c0 2.7-.8 7.5-6 11a22.4 22.4 0 0 1-4 2Z"/><path d="M9 12H4s.6-3 2-4c1.6-1.1 5 0 5 0M12 15v5s3-.6 4-2c1.1-1.6 0-5 0-5"/>',
  palette: '<circle cx="13.5" cy="6.5" r="1" fill="currentColor"/><circle cx="17.5" cy="10.5" r="1" fill="currentColor"/><circle cx="8.5" cy="7.5" r="1" fill="currentColor"/><circle cx="6.5" cy="12.5" r="1" fill="currentColor"/><path d="M12 2a10 10 0 0 0 0 20c.9 0 1.7-.8 1.7-1.7 0-.4-.2-.8-.4-1.1-.3-.3-.4-.7-.4-1.1 0-.9.8-1.7 1.7-1.7h2A5.6 5.6 0 0 0 22 11c0-5-4.5-9-10-9Z"/>',
  sparkles: '<path d="M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8Z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8Z"/>',
  layers: '<path d="m12 2 10 5-10 5L2 7Z"/><path d="m2 17 10 5 10-5M2 12l10 5 10-5"/>',
  monitor: '<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8M12 17v4"/>',
  key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.7 12.3 9.3-9.3M17 6l3 3M14 9l2 2"/>',
  link: '<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/>',
  video: '<rect x="2" y="5" width="15" height="14" rx="2"/><path d="m17 10 5-3v10l-5-3"/>',
  check: '<path d="m5 12 5 5L20 7"/>',
  film: '<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M7.5 4v16M16.5 4v16M3 9h4.5M3 15h4.5M16.5 9H21M16.5 15H21"/>',
  down: '<path d="M12 4v12M6 11l6 6 6-6M5 20h14"/>',
  trophy: '<path d="M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0Z"/><path d="M17 5h3v2a3 3 0 0 1-3 3M7 5H4v2a3 3 0 0 0 3 3"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5v.5"/>',
  gamepad: '<rect x="2" y="6" width="20" height="12" rx="6"/><path d="M6 12h4M8 10v4"/><circle cx="15.5" cy="11" r=".8" fill="currentColor"/><circle cx="17.5" cy="13" r=".8" fill="currentColor"/>',
  activity: '<path d="M3 12h4l3-8 4 16 3-8h4"/>',
  thermo: '<path d="M14 14.8V4a2 2 0 0 0-4 0v10.8a4 4 0 1 0 4 0Z"/><path d="M12 10v7"/>',
  steam: '<circle cx="12" cy="12" r="9.5"/><circle cx="15.5" cy="9" r="2.6"/><circle cx="8.6" cy="15.2" r="1.8"/><path d="m3 13.3 4.2 1.7M10 14l3.6-2.8"/>',
  epic: '<path d="M5 3h14v14l-7 4-7-4Z"/><path d="M9 7h-1.5v7H9M12 7v7M15 7h1.5v3.5H15"/>',
  riot: '<path d="M4 7l13-4 3 14h-3l-1-6-1 7h-3l-.5-5-1 5H7.5l-.5-4-1 4H4Z"/>',
  battlenet: '<path d="M12 3c-1 3-1 7 1 10s5 5 8 5M12 3c1 3 1 7-1 10s-5 5-8 5M4 9c3 0 7 1 9 4s3 6 2 8M20 9c-3 0-7 1-9 4s-3 6-2 8"/>',
  roblox: '<path d="M6.5 3 21 6.5 17.5 21 3 17.5Z"/><path d="m10.6 9.6 3.8.9-.9 3.8-3.8-.9Z"/>',
  gog: '<rect x="3" y="3" width="18" height="18" rx="4"/><path d="M8 9.5a1.5 1.5 0 1 0 0 3h1v-3M16 9.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3M8 15h1.5"/>',
  ubisoft: '<circle cx="12" cy="12" r="9"/><path d="M8 12a4 4 0 1 1 4 4"/><circle cx="12" cy="12" r="1.2" fill="currentColor"/>',
  minecraft: '<path d="m12 2 9 5v10l-9 5-9-5V7Z"/><path d="m3 7 9 5 9-5M12 12v10"/>',
  custom: '<path d="M4 4h16v16H4Z"/><path d="M4 9h16"/><circle cx="7" cy="6.5" r=".6" fill="currentColor"/>',
};
const ico = (n, extra = '') => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" ${extra}>${P[n] || P.gamepad}</svg>`;
const LOGO = `<svg viewBox="0 0 64 64"><defs><linearGradient id="lg1" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#c4b5fd"/><stop offset=".5" stop-color="var(--accent)"/><stop offset="1" stop-color="#22d3ee"/></linearGradient></defs><rect x="4" y="4" width="56" height="56" rx="18" fill="url(#lg1)"/><path d="M24 17v24h17" fill="none" stroke="#fff" stroke-width="6.5" stroke-linecap="round" stroke-linejoin="round"/><circle cx="43" cy="21" r="4.5" fill="#fff"/></svg>`;

const SOURCES = {
  steam: 'Steam', epic: 'Epic Games', riot: 'Riot', battlenet: 'Battle.net', roblox: 'Roblox',
  gog: 'GOG', ubisoft: 'Ubisoft', minecraft: 'Minecraft', custom: 'Ajoutés',
};
const ACCENTS = ['#8b5cf6', '#6366f1', '#3b82f6', '#06b6d4', '#10b981', '#f59e0b', '#f43f5e', '#ec4899'];
const PALETTE = [null, '#22d3ee', '#f472b6', '#facc15', '#34d399', '#fb923c', '#64748b'];

// ------------------------------------------------------------------ bridge
const MOCK = !(window.go && window.go.main && window.go.main.App);
const api = MOCK ? makeMock() : window.go.main.App;
const rt = window.runtime || { EventsOn() {}, WindowMinimise() {}, WindowToggleMaximise() {}, Quit() {} };

// ------------------------------------------------------------------ state
const S = {
  st: null, games: [], byId: new Map(), running: {},
  view: 'home', prev: 'home', heroId: null, tab: 'stats',
  filter: 'all', sort: 'recent', q: '', period: 'week',
  caps: null, capFilter: 'all', lbIndex: -1, perfTimer: 0, launching: null,
};

// ------------------------------------------------------------------ utils
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const now = () => Math.floor(Date.now() / 1000);
function hash(s) { let h = 2166136261; for (const c of s) { h ^= c.charCodeAt(0); h = Math.imul(h, 16777619); } return h >>> 0; }
const hue = g => hash(g.display || g.name || g.id) % 360;
function hexRgb(h) { const m = /^#?([\da-f]{2})([\da-f]{2})([\da-f]{2})$/i.exec(h || ''); return m ? [1, 2, 3].map(i => parseInt(m[i], 16)) : [139, 92, 246]; }

function fmtDur(sec, short) {
  sec = Math.max(0, Math.round(sec));
  const h = Math.floor(sec / 3600), m = Math.floor((sec % 3600) / 60);
  if (short) return h ? `${h}h${m ? ' ' + String(m).padStart(2, '0') + 'm' : ''}` : `${m}m`;
  if (h >= 100) return `${h.toLocaleString('fr-FR')} h`;
  if (h) return `${h} h ${String(m).padStart(2, '0')}`;
  if (m) return `${m} min`;
  return sec > 0 ? '< 1 min' : '0 min';
}
function durHTML(sec) {
  sec = Math.max(0, Math.round(sec));
  const h = Math.floor(sec / 3600), m = Math.floor((sec % 3600) / 60);
  return h ? `${h.toLocaleString('fr-FR')}<small>h</small>${String(m).padStart(2, '0')}<small>m</small>` : `${m}<small>m</small>`;
}
function fmtSize(b) {
  if (!b) return '—';
  const u = ['o', 'Ko', 'Mo', 'Go', 'To']; let i = 0;
  while (b >= 1024 && i < u.length - 1) { b /= 1024; i++; }
  return `${b.toLocaleString('fr-FR', { maximumFractionDigits: b < 10 ? 1 : 0 })} ${u[i]}`;
}
function dayStart(t = Date.now()) { const d = new Date(t); d.setHours(0, 0, 0, 0); return Math.floor(d / 1000); }
function fmtAgo(ts) {
  if (!ts) return 'Jamais';
  const d0 = dayStart(), d = dayStart(ts * 1000);
  const diff = Math.round((d0 - d) / 86400);
  if (diff <= 0) return "Aujourd'hui";
  if (diff === 1) return 'Hier';
  if (diff < 7) return `Il y a ${diff} jours`;
  return new Date(ts * 1000).toLocaleDateString('fr-FR', { day: 'numeric', month: 'short', year: diff > 300 ? 'numeric' : undefined });
}
function fmtWhen(ts) {
  const t = new Date(ts * 1000).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' });
  return `${fmtAgo(ts)} · ${t}`;
}

function art(g, kind) {
  if (MOCK) return mockArt(g, kind);
  return `/art?id=${encodeURIComponent(g.id)}&k=${kind}&v=${g.artV || 0}`;
}
function coverHTML(g, cls = '') {
  return `<div class="cover ${cls}" style="--h:${hue(g)}"><div class="gen"><span>${esc(g.display)}</span></div>` +
    `<img src="${art(g, 'cover')}" loading="lazy" decoding="async" alt="" onload="this.classList.add('ok')" onerror="this.remove()"></div>`;
}

// ------------------------------------------------------------------ settings / theme
function settings() { return S.st.settings; }
function applyTheme() {
  const s = settings(), html = document.documentElement;
  const [r, g, b] = hexRgb(s.accent);
  html.style.setProperty('--accent', s.accent);
  html.style.setProperty('--accent-rgb', `${r}, ${g}, ${b}`);
  html.style.setProperty('--card-w', { s: '146px', m: '178px', l: '224px' }[s.cardSize] || '178px');
  html.style.setProperty('--amb', (s.ambientStrength / 100).toFixed(2));
  html.classList.toggle('perf', s.perfMode);
  html.classList.toggle('noanim', s.perfMode || !s.animations);
  html.classList.toggle('noblur', s.perfMode || !s.blur);
  html.classList.toggle('noambient', s.perfMode || !s.ambient);
  $('#perf-btn').classList.toggle('on', s.perfMode);
}
async function saveSettings(patch) {
  Object.assign(S.st.settings, patch);
  applyTheme();
  S.st.settings = await api.SaveSettings(S.st.settings);
}

// ------------------------------------------------------------------ data helpers
function setState(st) {
  S.st = st;
  S.games = st.games || [];
  S.byId = new Map(S.games.map(g => [g.id, g]));
  S.running = st.running || {};
  applyTheme();
}
const visibleGames = () => S.games.filter(g => !g.hidden);
function recentGames(n = 12) {
  return visibleGames().filter(g => g.lastPlayed || S.running[g.id])
    .sort((a, b) => (S.running[b.id] ? 1e12 : b.lastPlayed) - (S.running[a.id] ? 1e12 : a.lastPlayed)).slice(0, n);
}
function featured() {
  const r = recentGames(1)[0];
  if (r) return r;
  const v = visibleGames();
  return v.find(g => g.favorite) || v.sort((a, b) => b.playtime - a.playtime)[0];
}
function allSessions() {
  const out = (S.st.sessions || []).slice();
  const t = now();
  for (const [id, start] of Object.entries(S.running)) out.push({ g: id, s: start, e: t });
  return out;
}
function playedBetween(from, to, sess = allSessions()) {
  let sum = 0;
  for (const s of sess) { const a = Math.max(s.s, from), b = Math.min(s.e, to); if (b > a) sum += b - a; }
  return sum;
}
function perGame(from, to) {
  const m = new Map();
  for (const s of allSessions()) {
    const a = Math.max(s.s, from), b = Math.min(s.e, to);
    if (b > a) m.set(s.g, (m.get(s.g) || 0) + b - a);
  }
  return m;
}

// ------------------------------------------------------------------ chrome
function renderChrome() {
  $('.brand-mark').innerHTML = LOGO;
  $('.splash-logo').innerHTML = LOGO;
  const icons = { clips: 'film', monitor: 'activity', home: 'home', library: 'grid', stats: 'chart', captures: 'image', local: 'hdd', performance: 'gear' };
  $$('#nav .nav-btn, .side-bottom .nav-btn').forEach(b => {
    if (b.id === 'perf-btn') { b.innerHTML = ico('bolt'); return; }
    b.innerHTML = ico(icons[b.dataset.tab || b.dataset.view]);
  });
  const [mn, mx, cl] = $$('.winctl button');
  mn.innerHTML = ico('min'); mx.innerHTML = ico('max'); cl.innerHTML = ico('x');
  $('.rail-add').innerHTML = ico('plus');
}
function updateNav() {
  const btns = $$('#nav .nav-btn');
  let idx = btns.findIndex(b => b.dataset.view === S.view && (!b.dataset.tab || b.dataset.tab === S.tab));
  if (S.view === 'game') idx = btns.findIndex(b => b.dataset.view === (S.prev === 'library' ? 'library' : 'home'));
  if (S.view === 'hub' && idx < 0) idx = -1;
  btns.forEach((b, i) => b.classList.toggle('active', i === idx));
  $$('.side-bottom .nav-btn[data-view]').forEach(b => b.classList.toggle('active', S.view === 'hub' && idx < 0));
  const pill = $('.nav-pill');
  if (idx >= 0) { pill.style.opacity = 1; pill.style.transform = `translateY(${idx * 54}px)`; } else pill.style.opacity = 0;
}
function renderRail() {
  const list = recentGames(14);
  const sel = S.view === 'game' || S.view === 'home' ? (S.heroId || featured()?.id) : null;
  $('#rail-list').innerHTML = list.map(g =>
    `<button class="bubble ${S.running[g.id] ? 'live' : ''} ${g.id === sel ? 'sel' : ''}" data-act="open" data-id="${esc(g.id)}" data-tip="${esc(g.display)}">${coverHTML(g)}</button>`).join('') ||
    `<div style="color:var(--dim);font-size:11px;text-align:center;padding:0 8px">Aucun jeu récent</div>`;
}
function renderNowPlaying() {
  const ids = Object.keys(S.running);
  $('#now-playing').innerHTML = ids.map(id => {
    const g = S.byId.get(id); if (!g) return '';
    return `<button class="np" data-act="open" data-id="${esc(id)}">${coverHTML(g)}<span class="dot"></span>${esc(g.display)} · <span data-since="${S.running[id]}">${fmtDur(now() - S.running[id], true)}</span></button>`;
  }).join('');
}
function crumbs(html) { $('#crumbs').innerHTML = html; }

// ------------------------------------------------------------------ ambient
let ambIdx = 0, ambCur = '';
function setAmbient(g) {
  const s = settings();
  if (!g || s.perfMode || !s.ambient) return;
  const url = MOCK ? art(g, 'hero') : art(g, 'blur');
  if (url === ambCur) return;
  ambCur = url;
  const img = new Image();
  img.onload = () => {
    if (ambCur !== url) return;
    const layers = $$('#ambient .amb');
    const next = layers[ambIdx ^ 1], cur = layers[ambIdx];
    next.style.backgroundImage = `url("${url}")`;
    next.classList.toggle('mock', MOCK);
    next.classList.add('on'); cur.classList.remove('on');
    ambIdx ^= 1;
  };
  img.src = url;
}

// ------------------------------------------------------------------ navigation
function goView(view, opts = {}) {
  if (view === 'game') { S.prev = S.view === 'game' ? S.prev : S.view; S.heroId = opts.id; }
  if (view === 'home') S.heroId = null;
  if (opts.tab) S.tab = opts.tab;
  S.view = view;
  stopPerfPoll(); stopMon(); stopClips();
  render();
}
function render() {
  const v = $('#view');
  let html = '';
  if (S.view === 'home' || S.view === 'game') html = viewHero();
  else if (S.view === 'library') html = viewLibrary();
  else if (S.view === 'monitor') html = viewMonitor();
  else if (S.view === 'clips') html = viewClips();
  else html = viewHub();
  v.innerHTML = html;
  updateNav(); renderRail(); renderNowPlaying();
  afterRender();
}
function afterRender() {
  if (S.view === 'library') { $('#grid').innerHTML = gridHTML(); setAmbient(featured()); }
  if (S.view === 'monitor') { placeTabPill(); startMon(); }
  if (S.view === 'clips') startClips();
  if (S.view === 'hub') { placeTabPill(); if (S.tab === 'performance') startPerfPoll(); if (S.tab === 'captures') loadCaptures(); }
}

// ------------------------------------------------------------------ hero view
function viewHero() {
  const g = S.view === 'game' ? S.byId.get(S.heroId) : featured();
  if (!g) {
    crumbs('Accueil');
    return `<div class="page"><div class="empty">${ico('gamepad')}<b>Aucun jeu détecté</b><span>Lumen cherche les jeux de Steam, Epic Games, Riot, Battle.net, Roblox, GOG, Ubisoft et Minecraft.<br>Tu peux aussi ajouter n'importe quel .exe.</span><div class="btn-row"><button class="btn acc" data-act="addGame">${ico('plus')}Ajouter un jeu</button><button class="btn" data-act="rescan">${ico('refresh')}Rescanner</button></div></div></div>`;
  }
  if (S.view === 'game') crumbs(`<button class="back" data-act="back">${ico('back')}</button>${esc(g.display)}<span class="sub">${SOURCES[g.source] || ''}</span>`);
  else crumbs(`Accueil<span class="sub">${greeting()}</span>`);
  setAmbient(g);
  const live = S.running[g.id];
  const shelfGames = (S.view === 'home' ? recentGames(12) : recentGames(12)).filter(x => x);
  const pool = shelfGames.length >= 3 ? shelfGames : visibleGames().slice(0, 12);
  const shelf = pool.length > 1 ? `<div class="shelf"><h3>${shelfGames.length >= 3 ? 'Continuer à jouer' : 'Ta bibliothèque'}</h3><div class="shelf-row">${pool.map((x, i) =>
    `<button class="mini ${x.id === g.id ? 'sel' : ''}" style="--i:${i}" data-act="open" data-id="${esc(x.id)}">${heroThumb(x)}<span>${esc(x.display)}<small>${S.running[x.id] ? '● En cours' : x.playtime ? fmtDur(x.playtime) : fmtAgo(x.lastPlayed)}</small></span></button>`).join('')}</div></div>` : '';
  return `<div class="hero ${shelf ? '' : 'noshelf'}" id="hero" data-id="${esc(g.id)}">
    <div class="hero-bg"><img src="${art(g, 'hero')}" alt="" onload="this.classList.add('ok')" onerror="heroFail(this)"></div>
    <div class="hero-float cover" style="--h:${hue(g)}"><div class="gen"><span>${esc(g.display)}</span></div><img src="${art(g, 'cover')}" alt="" onload="this.classList.add('ok')" onerror="this.remove()"></div>
    <div class="hero-shade"></div>
    <div class="hero-content">
      <div class="title-slot"><img class="hero-logo" src="${art(g, 'logo')}" alt="" onerror="logoFail(this)" data-title="${esc(g.display)}"></div>
      <div class="meta">
        ${live ? `<span class="chip live">${ico('play')}En cours · <span data-since="${live}">${fmtDur(now() - live)}</span></span>` : ''}
        <span class="chip">${ico(g.source)}${SOURCES[g.source] || g.source}</span>
        <span class="chip">${ico('clock')}${g.playtime ? fmtDur(g.playtime) + ' de jeu' : 'Jamais joué'}</span>
        <span class="chip">${ico('cal')}${fmtAgo(g.lastPlayed)}</span>
        ${g.size ? `<span class="chip">${ico('hdd')}${fmtSize(g.size)}</span>` : ''}
      </div>
      <div class="actions">
        <button class="btn-play ${live ? 'running' : ''} ${S.launching === g.id ? 'loading' : ''}" data-act="play" data-id="${esc(g.id)}">${ico(S.launching === g.id ? 'refresh' : 'play')}${live ? 'En cours' : S.launching === g.id ? 'Lancement…' : 'Jouer'}</button>
        <button class="btn-ghost ${g.favorite ? 'fav' : ''}" data-act="fav" data-id="${esc(g.id)}" data-tip="${g.favorite ? 'Retirer des favoris' : 'Ajouter aux favoris'}">${ico('star')}</button>
        <button class="btn-ghost" data-act="folder" data-id="${esc(g.id)}" data-tip="Ouvrir le dossier">${ico('folder')}</button>
        <button class="btn-ghost" data-act="menu" data-id="${esc(g.id)}" data-tip="Plus d'options">${ico('more')}</button>
      </div>
    </div>
    ${shelf}
  </div>`;
}
function heroThumb(g) {
  return `<div class="cover" style="--h:${hue(g)}"><div class="gen"><span>${esc(g.display)}</span></div><img src="${art(g, 'hero')}" loading="lazy" alt="" onload="this.classList.add('ok')" onerror="thumbFail(this)" data-cover="${esc(art(g, 'cover'))}"></div>`;
}
window.thumbFail = img => { if (img.dataset.cover && img.src.indexOf('k=cover') < 0 && !img.dataset.tried) { img.dataset.tried = 1; img.src = img.dataset.cover; } else img.remove(); };
window.heroFail = img => {
  const hero = img.closest('.hero'); if (!hero) return;
  hero.classList.add('nohero');
  const g = S.byId.get(hero.dataset.id);
  const bg = img.parentElement;
  img.remove();
  if (g && !MOCK) bg.insertAdjacentHTML('afterbegin', `<div class="fallback" style="background-image:url('${art(g, 'blur')}')"></div>`);
};
window.logoFail = img => { const t = document.createElement('div'); t.className = 'hero-title'; t.textContent = img.dataset.title; img.replaceWith(t); };
function greeting() {
  const h = new Date().getHours();
  return h < 5 ? 'Bonne nuit' : h < 12 ? 'Bonjour' : h < 18 ? 'Bon après-midi' : 'Bonsoir';
}

// ------------------------------------------------------------------ library
function viewLibrary() {
  crumbs('Bibliothèque');
  const vis = visibleGames();
  const counts = {};
  vis.forEach(g => counts[g.source] = (counts[g.source] || 0) + 1);
  const favs = vis.filter(g => g.favorite).length;
  const chips = [['all', 'Tous', vis.length, 'grid'], ['fav', 'Favoris', favs, 'star'], ['recent', 'Récents', recentGames(99).length, 'clock'],
    ...Object.keys(SOURCES).filter(k => counts[k]).map(k => [k, SOURCES[k], counts[k], k])];
  return `<div class="page" id="libpage">
    <div class="lib-head">
      <h1>Bibliothèque<small>${vis.length} jeux</small></h1>
      <div class="chips">${chips.map(([k, l, n, i]) => `<button class="fchip ${S.filter === k ? 'on' : ''}" data-act="filter" data-f="${k}">${ico(i)}${l}<span class="n">${n}</span></button>`).join('')}</div>
      <div class="search">${ico('search')}<input id="q" placeholder="Rechercher un jeu…" value="${esc(S.q)}" spellcheck="false"></div>
      <select class="select" id="sort">${[['recent', 'Récents'], ['az', 'A → Z'], ['time', 'Temps de jeu'], ['size', 'Taille']].map(([k, l]) => `<option value="${k}" ${S.sort === k ? 'selected' : ''}>${l}</option>`).join('')}</select>
    </div>
    <div class="grid" id="grid"></div>
  </div>`;
}
function filteredGames() {
  let list = visibleGames();
  const f = S.filter;
  if (f === 'fav') list = list.filter(g => g.favorite);
  else if (f === 'recent') list = recentGames(99);
  else if (f !== 'all') list = list.filter(g => g.source === f);
  if (S.q) { const q = S.q.toLowerCase(); list = list.filter(g => g.display.toLowerCase().includes(q)); }
  const by = {
    recent: (a, b) => (b.lastPlayed - a.lastPlayed) || a.display.localeCompare(b.display),
    az: (a, b) => a.display.localeCompare(b.display, 'fr'),
    time: (a, b) => b.playtime - a.playtime,
    size: (a, b) => b.size - a.size,
  }[S.sort];
  return list.slice().sort(by);
}
function gridHTML() {
  const list = filteredGames();
  if (!list.length) return `<div class="empty" style="grid-column:1/-1">${ico('search')}<b>Aucun jeu trouvé</b><span>${S.q ? 'Essaie une autre recherche.' : 'Rien dans cette catégorie.'}</span></div>`;
  return list.map((g, i) => {
    const live = S.running[g.id];
    return `<div class="card" style="--i:${i}" data-act="open" data-id="${esc(g.id)}" data-ctx="${esc(g.id)}">
      <div class="cwrap">${coverHTML(g)}
      <div class="badges"><span class="badge" title="${SOURCES[g.source]}">${ico(g.source)}</span>${live ? '<span class="badge live"><i></i>EN COURS</span>' : g.favorite ? `<span class="badge star">${ico('star')}</span>` : ''}</div>
      <button class="card-play" data-act="play" data-id="${esc(g.id)}">${ico('play')}</button></div>
      <div class="card-title">${esc(g.display)}</div>
      <div class="card-sub">${g.playtime ? fmtDur(g.playtime) : 'Jamais joué'}${g.size ? ' · ' + fmtSize(g.size) : ''}</div>
    </div>`;
  }).join('');
}

// ------------------------------------------------------------------ hub
const TABS = [['stats', 'Statistiques'], ['captures', 'Captures'], ['performance', 'Performance'], ['local', 'Jeux locaux'], ['appearance', 'Apparence'], ['system', 'Système']];
function viewHub() {
  crumbs(`Centre<span class="sub">${TABS.find(t => t[0] === S.tab)[1]}</span>`);
  const body = { stats: tabStats, captures: tabCaptures, performance: tabPerf, local: tabLocal, appearance: tabAppearance, system: tabSystem }[S.tab]();
  return `<div class="page" id="hub">
    <div class="hub-head"><div class="tabs"><div class="tab-pill"></div>${TABS.map(([k, l]) => `<button class="tab ${S.tab === k ? 'on' : ''}" data-act="tab" data-tab="${k}">${l}</button>`).join('')}</div></div>
    <div id="tabbody">${body}</div></div>`;
}
function placeTabPill() {
  const on = $('.tab.on'), pill = $('.tab-pill');
  if (!on || !pill) return;
  pill.style.width = on.offsetWidth + 'px';
  pill.style.transform = `translateX(${on.offsetLeft - 4}px)`;
}
function switchTab(tab) {
  const old = $('.tab.on');
  S.tab = tab;
  stopPerfPoll();
  if (!old) return render();
  $$('.tab').forEach(t => t.classList.toggle('on', t.dataset.tab === tab));
  crumbs(`Centre<span class="sub">${TABS.find(t => t[0] === tab)[1]}</span>`);
  $('#tabbody').innerHTML = { stats: tabStats, captures: tabCaptures, performance: tabPerf, local: tabLocal, appearance: tabAppearance, system: tabSystem }[tab]();
  placeTabPill(); updateNav();
  if (tab === 'performance') startPerfPoll();
  if (tab === 'captures') loadCaptures();
}

// ---- stats
function deltaHTML(cur, prev) {
  if (!prev && !cur) return '<span class="delta flat">—</span>';
  if (!prev) return '<span class="delta up">Nouveau</span>';
  const p = Math.round((cur - prev) / prev * 100);
  return `<span class="delta ${p > 0 ? 'up' : p < 0 ? 'down' : 'flat'}">${p > 0 ? '+' : ''}${p}%</span>`;
}
function sparkHTML(vals) {
  const m = Math.max(...vals, 1);
  return `<div class="spark">${vals.map((v, i) => `<i class="${v ? '' : 'z'}" style="--i:${i};height:${Math.max(8, v / m * 100)}%"></i>`).join('')}</div>`;
}
function tabStats() {
  const t = now(), d0 = dayStart(), sess = allSessions();
  const today = playedBetween(d0, t, sess), yest = playedBetween(d0 - 86400, d0, sess);
  const w = playedBetween(t - 7 * 86400, t, sess), wp = playedBetween(t - 14 * 86400, t - 7 * 86400, sess);
  const mo = playedBetween(t - 30 * 86400, t, sess), mp = playedBetween(t - 60 * 86400, t - 30 * 86400, sess);
  const total = S.games.reduce((a, g) => a + (g.playtime || 0), 0);
  const hours = Array.from({ length: 24 }, (_, h) => playedBetween(d0 + h * 3600, d0 + (h + 1) * 3600, sess));
  const days7 = Array.from({ length: 7 }, (_, i) => playedBetween(d0 - (6 - i) * 86400, d0 - (5 - i) * 86400, sess));
  const days30 = Array.from({ length: 30 }, (_, i) => playedBetween(d0 - (29 - i) * 86400, d0 - (28 - i) * 86400, sess));
  const top = S.games.filter(g => g.playtime).sort((a, b) => b.playtime - a.playtime);
  const kpi = (label, val, delta, foot, spark) => `<div class="panel kpi"><div class="label">${label}${delta}</div><div class="value">${durHTML(val)}</div><div class="foot">${foot}</div>${spark}</div>`;
  return `
  <div class="cols c4">
    ${kpi("Aujourd'hui", today, deltaHTML(today, yest), 'vs hier', sparkHTML(hours))}
    ${kpi('7 derniers jours', w, deltaHTML(w, wp), `Moy. ${fmtDur(w / 7)} / jour`, sparkHTML(days7))}
    ${kpi('30 derniers jours', mo, deltaHTML(mo, mp), `Moy. ${fmtDur(mo / 30)} / jour`, sparkHTML(days30))}
    ${kpi('Temps total', total, `<span class="delta flat">${top.length} jeux</span>`, 'Inclut le temps importé de Steam', sparkHTML(top.slice(0, 16).map(g => g.playtime)))}
  </div>
  <div class="panel">
    <div class="head"><h2>${ico('chart', 'width="16" height="16"')}Temps de jeu par jeu <small>${{ week: '7 derniers jours', month: '30 derniers jours', all: 'depuis toujours' }[S.period]}</small></h2>
      <div class="seg">${[['week', 'Semaine'], ['month', 'Mois'], ['all', 'Tout']].map(([k, l]) => `<button class="${S.period === k ? 'on' : ''}" data-act="period" data-p="${k}">${l}</button>`).join('')}</div></div>
    ${barsHTML()}
  </div>
  <div class="cols c2">${recapHTML()}${storageHTML()}</div>
  <div class="cols c2e">${heatHTML()}${sessionsHTML()}</div>`;
}
function barsHTML() {
  let items;
  if (S.period === 'all') items = S.games.filter(g => g.playtime).map(g => [g, g.playtime]);
  else {
    const t = now(), span = S.period === 'week' ? 7 : 30;
    items = [...perGame(t - span * 86400, t)].map(([id, v]) => [S.byId.get(id), v]).filter(x => x[0]);
  }
  items.sort((a, b) => b[1] - a[1]); items = items.slice(0, 10);
  if (!items.length) return `<div class="empty" style="padding:50px 0">${ico('clock')}<b>Pas encore de session</b><span>Lance un jeu : Lumen mesure ton temps de jeu automatiquement, même si tu passes par Steam ou Epic.</span></div>`;
  const m = items[0][1];
  return `<div class="bars">${items.map(([g, v], i) => `<div class="bar" data-act="open" data-id="${esc(g.id)}" data-tip="${esc(g.display)} · ${fmtDur(v)}"><span class="v">${fmtDur(v, true)}</span><div class="track"><div class="fill" style="--i:${i};height:${Math.max(4, v / m * 100)}%"></div></div>${coverHTML(g)}<span class="nm">${esc(g.display)}</span></div>`).join('')}</div>`;
}
function recapHTML() {
  const d = new Date(), ms = Math.floor(new Date(d.getFullYear(), d.getMonth(), 1) / 1000);
  const pms = Math.floor(new Date(d.getFullYear(), d.getMonth() - 1, 1) / 1000);
  const t = now(), sess = allSessions();
  const cur = playedBetween(ms, t, sess), prev = playedBetween(pms, ms, sess);
  const per = [...perGame(ms, t)].sort((a, b) => b[1] - a[1]);
  const monthSess = sess.filter(s => s.e > ms);
  const days = new Set(monthSess.map(s => dayStart(s.s * 1000))).size;
  const longest = monthSess.reduce((a, s) => Math.max(a, s.e - Math.max(s.s, ms)), 0);
  const month = d.toLocaleDateString('fr-FR', { month: 'long', year: 'numeric' });
  const g0 = per[0] && S.byId.get(per[0][0]);
  return `<div class="panel">
    <div class="head"><h2>${ico('trophy', 'width="16" height="16"')}Récap du mois <small>${month}</small></h2>${deltaHTML(cur, prev)}</div>
    <div class="cols c2e" style="gap:22px">
      <div>
        <div style="color:var(--muted);font-size:12px;font-weight:600">Temps de jeu ce mois-ci</div>
        <div class="recap-big">${durHTML(cur)}</div>
        ${g0 ? `<div class="gotm">${coverHTML(g0)}<div><div class="k">★ Jeu du mois</div><div class="t">${esc(g0.display)}</div><div class="s">${fmtDur(per[0][1])} · ${Math.round(per[0][1] / Math.max(cur, 1) * 100)}% de ton temps</div></div></div>` : ''}
        <div class="minis"><div>Jours actifs<b>${days}</b></div><div>Sessions<b>${monthSess.length}</b></div><div>Plus longue<b>${fmtDur(longest, true)}</b></div></div>
      </div>
      <div class="podium">${per.slice(0, 5).map(([id, v], i) => { const g = S.byId.get(id); return g ? `<div class="prow"><span class="rk">${i + 1}</span>${coverHTML(g)}<div style="min-width:0"><div class="nm">${esc(g.display)}</div><div class="pb"><i style="width:${v / per[0][1] * 100}%"></i></div></div><span class="tm">${fmtDur(v, true)}</span></div>` : ''; }).join('') || '<div style="color:var(--dim);font-size:13px;padding-top:10px">Joue un peu ce mois-ci pour voir ton podium ✨</div>'}</div>
    </div></div>`;
}
function storageHTML() {
  const list = S.games.filter(g => g.size > 0).sort((a, b) => b.size - a.size);
  const total = list.reduce((a, g) => a + g.size, 0);
  if (!total) return `<div class="panel"><div class="head"><h2>${ico('hdd', 'width="16" height="16"')}Stockage</h2></div><div style="color:var(--dim);font-size:13px">Calcul des tailles en cours…</div></div>`;
  const parts = list.slice(0, 6).map((g, i) => [g.display, g.size, PALETTE[i] || `rgb(${getComputedStyle(document.documentElement).getPropertyValue('--accent-rgb')})`]);
  const rest = list.slice(6).reduce((a, g) => a + g.size, 0);
  if (rest) parts.push(['Autres jeux', rest, PALETTE[6]]);
  parts[0][2] = 'var(--accent)';
  const C = 2 * Math.PI * 60; let off = 0;
  const circles = parts.map(([, v, c]) => { const len = v / total * C; const el = `<circle r="60" cx="75" cy="75" stroke="${c}" stroke-dasharray="${Math.max(0, len - 2)} ${C}" stroke-dashoffset="${-off}"/>`; off += len; return el; }).join('');
  return `<div class="panel"><div class="head"><h2>${ico('hdd', 'width="16" height="16"')}Stockage <small>${list.length} jeux installés</small></h2></div>
    <div class="donut-wrap"><div class="donut"><svg viewBox="0 0 150 150"><circle r="60" cx="75" cy="75" stroke="rgba(255,255,255,.05)" style="animation:none"/>${circles}</svg><div class="mid"><div><b>${fmtSize(total)}</b><span>au total</span></div></div></div>
    <div class="legend">${parts.map(([n, v, c]) => `<div class="lg"><i style="background:${c}"></i><span>${esc(n)}</span><b>${fmtSize(v)}</b></div>`).join('')}</div></div></div>`;
}
function heatHTML() {
  const grid = Array.from({ length: 7 }, () => new Array(24).fill(0));
  const from = now() - 90 * 86400;
  for (const s of allSessions()) {
    let a = Math.max(s.s, from);
    while (a < s.e) {
      const d = new Date(a * 1000);
      const next = Math.min(s.e, a + (3600 - (a % 3600)));
      grid[(d.getDay() + 6) % 7][d.getHours()] += next - a;
      a = next;
    }
  }
  const m = Math.max(1, ...grid.flat());
  const days = ['Lun', 'Mar', 'Mer', 'Jeu', 'Ven', 'Sam', 'Dim'];
  let best = [0, 0, 0];
  grid.forEach((r, i) => r.forEach((v, h) => { if (v > best[0]) best = [v, i, h]; }));
  let cells = '<span></span>' + Array.from({ length: 24 }, (_, h) => `<span class="hl">${h % 3 === 0 ? h + 'h' : ''}</span>`).join('');
  let k = 0;
  grid.forEach((r, i) => {
    cells += `<span class="dl">${days[i]}</span>` + r.map((v, h) => `<span class="c" style="--i:${k++};${v ? `background:rgba(var(--accent-rgb),${(.15 + .85 * v / m).toFixed(2)})` : ''}" data-tip="${days[i]} ${h}h–${h + 1}h · ${fmtDur(v)}"></span>`).join('');
  });
  return `<div class="panel"><div class="head"><h2>${ico('cal', 'width="16" height="16"')}Habitudes de jeu <small>90 derniers jours</small></h2>${best[0] ? `<span class="pill">Pic : ${days[best[1]]} ${best[2]}h</span>` : ''}</div>
    <div class="heat">${cells}</div>
    <div class="heat-legend">Moins${[.08, .3, .55, .8, 1].map(o => `<i style="background:rgba(var(--accent-rgb),${o})"></i>`).join('')}Plus</div></div>`;
}
function sessionsHTML() {
  const list = allSessions().sort((a, b) => b.s - a.s).slice(0, 8);
  return `<div class="panel"><div class="head"><h2>${ico('clock', 'width="16" height="16"')}Dernières sessions</h2></div><div class="rows">${list.map((s, i) => {
    const g = S.byId.get(s.g); if (!g) return '';
    const live = S.running[s.g] === s.s;
    return `<div class="rowc" style="--i:${i}" data-act="open" data-id="${esc(g.id)}">${coverHTML(g)}<div style="min-width:0"><div class="nm">${esc(g.display)}</div><div class="sub">${fmtWhen(s.s)}</div></div>${live ? '<span class="pill" style="color:#6ee7b7">En cours</span>' : '<span></span>'}<span class="tm">${fmtDur(s.e - s.s, true)}</span></div>`;
  }).join('') || '<div style="color:var(--dim);font-size:13px">Aucune session enregistrée pour l\'instant.</div>'}</div></div>`;
}

// ---- captures
function tabCaptures() {
  return `<div class="panel"><div class="head"><h2>${ico('image', 'width="16" height="16"')}Captures d'écran & clips <small id="capcount"></small></h2>
    <div style="display:flex;gap:10px"><div class="seg">${[['all', 'Tout'], ['img', 'Images'], ['vid', 'Vidéos']].map(([k, l]) => `<button class="${S.capFilter === k ? 'on' : ''}" data-act="capFilter" data-f="${k}">${l}</button>`).join('')}</div><button class="btn sm" data-act="capRefresh">${ico('refresh')}Actualiser</button><button class="btn sm acc" data-act="nav" data-view="clips">${ico('film')}Clips légers</button></div></div>
    <div id="capsrc" class="btn-row" style="margin-bottom:14px"></div>
    <div class="caps" id="caps"><div style="color:var(--dim)">Chargement…</div></div></div>`;
}
async function loadCaptures(force) {
  if (!S.caps || force) S.caps = await api.ListCaptures() || [];
  renderCaps();
}
function capList() { return S.caps.filter(c => S.capFilter === 'all' || (S.capFilter === 'vid' ? c.video : !c.video)); }
function renderCaps() {
  const el = $('#caps'); if (!el) return;
  const list = capList();
  $('#capcount').textContent = `${list.length} fichier${list.length > 1 ? 's' : ''}`;
  const srcs = [...new Set(S.caps.map(c => c.source))];
  $('#capsrc').innerHTML = srcs.map(s => `<button class="btn sm" data-act="capFolder" data-l="${esc(s)}">${ico('folder')}${esc(s)}</button>`).join('');
  el.innerHTML = list.map((c, i) => `<div class="cap" style="--i:${i}" data-act="lb" data-i="${i}">${c.video ? `<div class="vid">${ico('video')}</div>` : `<img src="${MOCK ? c.path : '/thumb?p=' + encodeURIComponent(c.path)}" loading="lazy" alt="" onload="this.classList.add('ok')">`}<div class="cap-meta"><span>${esc(c.source)}</span><span>${fmtAgo(c.time)}</span></div></div>`).join('') ||
    `<div class="empty" style="grid-column:1/-1">${ico('image')}<b>Aucune capture</b><span>Lumen regroupe les captures Windows (Win + Impr. écran), Xbox Game Bar (Win + Alt + Impr.), Steam (F12) et NVIDIA.</span></div>`;
}
function openLightbox(i) {
  const list = capList(); const c = list[i]; if (!c) return;
  S.lbIndex = i;
  const src = MOCK ? c.path : '/file?p=' + encodeURIComponent(c.path);
  const lb = $('#lightbox');
  lb.innerHTML = `${c.video ? `<video class="lb-media" src="${src}" controls autoplay></video>` : `<img class="lb-media" src="${src}" alt="">`}
    <button class="nav prev" data-act="lbMove" data-d="-1">${ico('back')}</button><button class="nav next" data-act="lbMove" data-d="1">${ico('next')}</button>
    <button class="icon-btn x" data-act="lbClose">${ico('x')}</button>
    <div class="lb-bar"><span>${esc(c.name)} · ${fmtWhen(c.time)} · ${fmtSize(c.size)}</span><button class="btn sm" data-act="capOpen">${ico('link')}Ouvrir</button><button class="btn sm" data-act="capReveal">${ico('folder')}Afficher</button></div>`;
  lb.classList.add('on');
}
function closeLightbox() { const lb = $('#lightbox'); lb.classList.remove('on'); lb.innerHTML = ''; S.lbIndex = -1; }

// ---- performance
function optRow(key, icon, title, desc, disabled) {
  const on = settings()[key];
  return `<div class="opt ${disabled ? 'dis' : ''}"><div class="ic">${ico(icon)}</div><div><b>${title}</b><p>${desc}</p></div><button class="switch ${on ? 'on' : ''}" data-act="set" data-k="${key}"></button></div>`;
}
function ringHTML(id, pct, color) {
  const C = 2 * Math.PI * 36;
  return `<div class="ring"><svg viewBox="0 0 84 84"><circle class="bgc" r="36" cx="42" cy="42"/><circle id="${id}" r="36" cx="42" cy="42" stroke="${color}" stroke-dasharray="${C * pct} ${C}"/></svg><div class="mid" id="${id}-t">${Math.round(pct * 100)}%</div></div>`;
}
function tabPerf() {
  const s = settings();
  const poll = s.pollSeconds;
  return `
  <div class="perf-hero ${s.perfMode ? 'on' : ''}" id="perfhero"><div class="bolt">${ico('bolt')}</div>
    <div><h2>Mode performance</h2><p>Lumen devient ultra léger : plus de flou, d'animations ni d'arrière-plan animé, détection des jeux ralentie. Pendant que tu joues, les options ci-dessous libèrent la RAM et le CPU pour ton jeu.</p></div>
    <button class="switch ${s.perfMode ? 'on' : ''}" data-act="togglePerf"></button></div>
  <div class="cols c4" style="margin-top:16px">
    <div class="panel gauge">${ringHTML('rg-l', 0, 'rgb(var(--accent-rgb))')}<div><div class="lbl">RAM de Lumen</div><div class="val" id="pf-l">—</div><div class="sub" id="pf-lp">—</div></div></div>
    <div class="panel gauge">${ringHTML('rg-s', 0, '#22d3ee')}<div><div class="lbl">RAM du PC</div><div class="val" id="pf-s">—</div><div class="sub" id="pf-sp">—</div></div></div>
    <div class="panel gauge" style="grid-column:span 2"><div style="flex:1"><div class="lbl">Optimiser maintenant</div><div class="sub" style="margin:4px 0 12px">Vide la mémoire inutilisée de Lumen, ou de tous les programmes ouverts avant de lancer un gros jeu.</div>
      <div class="btn-row"><button class="btn" data-act="freeRam">${ico('ram')}Libérer la RAM de Lumen</button><button class="btn acc" data-act="boostRam">${ico('rocket')}Booster la RAM du PC</button></div></div></div>
  </div>
  <div class="panel"><div class="head"><h2>${ico('gamepad', 'width="16" height="16"')}Quand un jeu est lancé <small>${s.perfMode ? 'actif' : 'actif uniquement en mode performance'}</small></h2></div>
    ${optRow('minimizeOnLaunch', 'minimize', 'Réduire Lumen au lancement', 'La fenêtre se réduit dans la barre des tâches dès que le jeu démarre.', !s.perfMode)}
    ${optRow('trimOnLaunch', 'ram', 'Libérer la RAM de Lumen pendant le jeu', "Vide la mémoire de l'interface pour la laisser au jeu (≈ 80–150 Mo récupérés).", !s.perfMode)}
    ${optRow('lowerSelf', 'cpu', 'Priorité basse pour Lumen', 'Lumen passe en priorité CPU basse tant qu\'un jeu tourne.', !s.perfMode)}
    ${optRow('highPowerPlan', 'power', 'Plan d\'alimentation « Performances élevées »', 'Active le mode hautes performances de Windows pendant la partie, puis remet ton plan habituel.', !s.perfMode)}
    ${optRow('boostPriority', 'rocket', 'Priorité CPU haute pour le jeu', 'Donne la priorité au jeu. Jamais appliqué aux jeux Riot (anti-triche Vanguard).', !s.perfMode)}
    ${optRow('killBloatOnLaunch', 'trash', 'Fermer les programmes inutiles au lancement', 'OneDrive, Teams, Widgets, Adobe… sont fermés automatiquement quand tu lances un jeu.', !s.perfMode)}
    ${optRow('closeOnLaunch', 'x', 'Fermer complètement Lumen au lancement', '0 Mo utilisé pendant le jeu, mais le temps de jeu n\'est plus mesuré.', !s.perfMode)}
  </div>
  <div class="panel"><div class="head"><h2>${ico('clock', 'width="16" height="16"')}Détection des jeux</h2></div>
    <div class="opt"><div class="ic">${ico('refresh')}</div><div><b>Fréquence de vérification</b><p>Plus c'est espacé, moins Lumen utilise de CPU (impact déjà quasi nul).</p></div>
    <div class="seg">${[3, 5, 10, 20].map(v => `<button class="${poll === v ? 'on' : ''}" data-act="poll" data-v="${v}">${v} s</button>`).join('')}</div></div>
  </div>`;
}
async function perfTick() {
  if (document.hidden || S.view !== 'hub' || S.tab !== 'performance') return;
  const p = await api.GetPerf();
  const C = 2 * Math.PI * 36;
  const set = (id, pct, text) => { const c = $('#' + id); if (c) { c.setAttribute('stroke-dasharray', `${C * Math.min(1, pct)} ${C}`); $('#' + id + '-t').textContent = text; } };
  const lp = p.sysTotal ? p.launcherBytes / p.sysTotal : 0;
  set('rg-l', Math.min(1, p.launcherBytes / (400 * 1048576)), fmtSize(p.launcherBytes).replace(/ .*/, ''));
  const used = p.sysTotal - p.sysAvail;
  set('rg-s', p.sysTotal ? used / p.sysTotal : 0, p.sysLoad + '%');
  const el = $('#pf-l'); if (!el) return;
  el.textContent = fmtSize(p.launcherBytes);
  $('#pf-lp').textContent = `${p.processes} processus · ${(lp * 100).toFixed(1)}% de ta RAM${p.boosted ? ' · boost actif' : ''}`;
  $('#pf-s').textContent = p.sysTotal ? `${fmtSize(used)} / ${fmtSize(p.sysTotal)}` : '—';
  $('#pf-sp').textContent = p.sysTotal ? `${fmtSize(p.sysAvail)} disponibles` : '—';
}
function startPerfPoll() { stopPerfPoll(); perfTick(); S.perfTimer = setInterval(perfTick, 2000); }
function stopPerfPoll() { clearInterval(S.perfTimer); S.perfTimer = 0; }

// ---- local games
function tabLocal() {
  const srcs = S.st.sources || [];
  const all = S.games.slice().sort((a, b) => a.display.localeCompare(b.display, 'fr'));
  return `
  <div class="panel"><div class="head"><h2>${ico('layers', 'width="16" height="16"')}Launchers détectés</h2><div class="btn-row"><button class="btn" data-act="rescan">${ico('refresh')}Rescanner</button><button class="btn acc" data-act="addGame">${ico('plus')}Ajouter un jeu (.exe)</button></div></div>
    <div class="sources">${srcs.map((s, i) => `<div class="src ${s.found ? 'ok' : 'off'}" style="--i:${i}" ${s.path ? `data-act="srcFolder" data-id="${s.id}"` : ''}><div class="ic">${ico(s.id)}</div><div><b>${esc(s.name)}</b><span>${s.found ? `${s.count} jeu${s.count > 1 ? 'x' : ''}` : 'Non trouvé'}</span></div></div>`).join('')}</div></div>
  <div class="panel glist"><div class="head"><h2>${ico('gamepad', 'width="16" height="16"')}Tous les jeux <small>${all.length} · ${all.filter(g => g.hidden).length} masqué(s)</small></h2></div>
    <div class="rows">${all.map((g, i) => `<div class="rowc ${g.hidden ? 'hid' : ''}" style="--i:${Math.min(i, 20)}">${coverHTML(g)}<div style="min-width:0"><div class="nm">${esc(g.display)}</div><div class="sub">${SOURCES[g.source] || g.source}${g.size ? ' · ' + fmtSize(g.size) : ''}${g.installDir ? ' · ' + esc(g.installDir) : ''}</div></div>
      <button class="icon-btn" data-act="art" data-id="${esc(g.id)}" data-tip="Changer la jaquette">${ico('image')}</button>
      <button class="icon-btn" data-act="rename" data-id="${esc(g.id)}" data-tip="Renommer">${ico('edit')}</button>
      <button class="icon-btn" data-act="${g.custom ? 'remove' : 'hide'}" data-id="${esc(g.id)}" data-tip="${g.custom ? 'Supprimer' : g.hidden ? 'Afficher' : 'Masquer'}">${ico(g.custom ? 'trash' : g.hidden ? 'eye' : 'eyeoff')}</button></div>`).join('')}</div></div>`;
}

// ---- appearance
function tabAppearance() {
  const s = settings();
  return `
  <div class="panel"><div class="head"><h2>${ico('palette', 'width="16" height="16"')}Couleur d'accent</h2></div>
    <div class="swatches">${ACCENTS.map(c => `<button class="sw ${s.accent.toLowerCase() === c ? 'on' : ''}" style="background:${c};color:${c}" data-act="accent" data-c="${c}"></button>`).join('')}<input type="color" id="accentpick" value="${s.accent}" title="Couleur personnalisée"></div></div>
  <div class="panel"><div class="head"><h2>${ico('sparkles', 'width="16" height="16"')}Effets</h2>${s.perfMode ? '<span class="pill" style="color:#fde047">Désactivés par le mode performance</span>' : ''}</div>
    ${optRow('animations', 'sparkles', 'Animations', 'Transitions, apparitions en cascade, effets au survol.')}
    ${optRow('blur', 'layers', 'Effet verre (flou)', 'Panneaux translucides floutés. Le plus coûteux pour la carte graphique.')}
    ${optRow('ambient', 'image', 'Arrière-plan ambiant', "Les couleurs du jeu sélectionné teintent l'interface.")}
    <div class="opt"><div class="ic">${ico('monitor')}</div><div><b>Intensité de l'arrière-plan</b><p>Force des couleurs ambiantes.</p></div><input type="range" min="20" max="100" value="${s.ambientStrength}" id="ambrange"></div>
    <div class="opt"><div class="ic">${ico('grid')}</div><div><b>Taille des jaquettes</b><p>Dans la bibliothèque.</p></div><div class="seg">${[['s', 'Petites'], ['m', 'Moyennes'], ['l', 'Grandes']].map(([k, l]) => `<button class="${s.cardSize === k ? 'on' : ''}" data-act="cardSize" data-v="${k}">${l}</button>`).join('')}</div></div>
  </div>
  <div class="panel"><div class="head"><h2>${ico('image', 'width="16" height="16"')}Images des jeux</h2></div>
    ${optRow('onlineArt', 'link', 'Télécharger les jaquettes', 'Récupère les images officielles depuis Steam (mises en cache, une seule fois).')}
    <div class="opt"><div class="ic">${ico('key')}</div><div><b>Clé API SteamGridDB <span class="pill">optionnel</span></b><p>Pour avoir des jaquettes pour les jeux hors Steam (Fortnite, Valorant…). Gratuite sur steamgriddb.com → Préférences → API.</p></div>
      <div class="btn-row"><input class="text-in" id="sgdb" type="password" placeholder="Colle ta clé ici" value="${esc(s.steamGridDbKey)}" style="min-width:200px"><button class="btn sm" data-act="saveKey">${ico('check')}OK</button><button class="btn sm" data-act="url" data-u="https://www.steamgriddb.com/profile/preferences/api">${ico('link')}</button></div></div>
  </div>`;
}

// ---- system
function tabSystem() {
  return `
  <div class="panel"><div class="head"><h2>${ico('monitor', 'width="16" height="16"')}Démarrage</h2></div>
    ${optRow('startWithWindows', 'power', 'Lancer Lumen au démarrage de Windows', 'Lumen s\'ouvre quand tu allumes ton PC.')}
    ${optRow('topbarStats', 'activity', 'CPU, GPU et température dans la barre du haut', 'Affiche en permanence l\'état du PC en haut de Lumen (mise à jour toutes les 3 s).')}
    ${optRow('startMinimized', 'minimize', 'Démarrer réduit', 'Au démarrage de Windows, Lumen reste dans la barre des tâches.')}
  </div>
  <div class="panel"><div class="head"><h2>${ico('hdd', 'width="16" height="16"')}Données</h2></div>
    <div class="opt"><div class="ic">${ico('folder')}</div><div><b>Dossier des données</b><p>${esc(S.st.dataDir || '')}</p></div><button class="btn sm" data-act="dataFolder">${ico('folder')}Ouvrir</button></div>
    <div class="opt"><div class="ic">${ico('image')}</div><div><b>Cache des images</b><p>Supprime les jaquettes téléchargées (elles seront retéléchargées).</p></div><button class="btn sm" data-act="clearArt">${ico('trash')}Vider</button></div>
    <div class="opt"><div class="ic">${ico('chart')}</div><div><b>Statistiques</b><p>Efface toutes les sessions enregistrées par Lumen. Le temps importé de Steam reste.</p></div><button class="btn sm danger" data-act="resetStats">${ico('trash')}Réinitialiser</button></div>
  </div>
  <div class="panel"><div class="head"><h2>${ico('info', 'width="16" height="16"')}À propos</h2></div>
    <div style="display:flex;gap:16px;align-items:center"><div style="width:54px;height:54px">${LOGO}</div><div><b style="font-size:16px">Lumen ${esc(S.st.version)}</b><div style="color:var(--dim);font-size:12.5px;margin-top:3px">Launcher de jeux léger · Steam, Epic Games, Riot, Battle.net, Roblox, GOG, Ubisoft, Minecraft et tes .exe</div></div></div>
    <div style="color:var(--dim);font-size:12.5px;margin-top:14px;line-height:1.6">Raccourcis : <b>Ctrl+F</b> rechercher · <b>Échap</b> retour · <b>Clic droit</b> sur un jeu pour plus d'options · Relancer Lumen.exe ramène la fenêtre.</div>
  </div>`;
}

// ------------------------------------------------------------------ actions
async function launch(id) {
  const g = S.byId.get(id); if (!g) return;
  if (S.running[id]) return toast(`${g.display} est déjà en cours`, 'play');
  S.launching = id;
  refreshHeroButton();
  toast(`Lancement de ${g.display}…`, 'rocket');
  const err = await api.Launch(id);
  setTimeout(() => { if (S.launching === id) { S.launching = null; refreshHeroButton(); } }, err ? 0 : 6000);
  if (err) toast(err, 'info');
  else { g.lastPlayed = now(); renderRail(); }
}
function refreshHeroButton() {
  const b = $('.btn-play'); if (!b) return;
  const g = S.byId.get(b.dataset.id); if (!g) return;
  const live = S.running[g.id], loading = S.launching === g.id && !live;
  b.className = `btn-play ${live ? 'running' : ''} ${loading ? 'loading' : ''}`;
  b.innerHTML = `${ico(loading ? 'refresh' : 'play')}${live ? 'En cours' : loading ? 'Lancement…' : 'Jouer'}`;
}
async function toggleFav(id) {
  const g = S.byId.get(id); if (!g) return;
  g.favorite = await api.ToggleFavorite(id);
  toast(g.favorite ? `${g.display} ajouté aux favoris` : `${g.display} retiré des favoris`, 'star');
  if (S.view === 'library') { $('#grid').innerHTML = gridHTML(); } else if (S.view !== 'hub') render();
}
async function rescan() {
  toast('Recherche des jeux…', 'refresh');
  setState(await api.Rescan());
  S.caps = null;
  render();
  toast(`${visibleGames().length} jeux trouvés`, 'check');
}
async function addGame() {
  const id = await api.AddGame();
  if (id) { toast('Jeu ajouté', 'check'); setState(await api.GetState()); goView('game', { id }); }
}
function showMenu(id, x, y) {
  const g = S.byId.get(id); if (!g) return;
  const m = $('#ctx');
  m.innerHTML = `<button data-act="play" data-id="${esc(id)}">${ico('play')}Jouer</button>
    <button data-act="open" data-id="${esc(id)}">${ico('info')}Voir la fiche</button>
    <button data-act="fav" data-id="${esc(id)}">${ico('star')}${g.favorite ? 'Retirer des favoris' : 'Ajouter aux favoris'}</button><hr>
    <button data-act="folder" data-id="${esc(id)}">${ico('folder')}Ouvrir le dossier</button>
    <button data-act="art" data-id="${esc(id)}" data-k="cover">${ico('image')}Changer la jaquette</button>
    <button data-act="art" data-id="${esc(id)}" data-k="hero">${ico('monitor')}Changer l'image de fond</button>
    ${g.customArt ? `<button data-act="resetArt" data-id="${esc(id)}">${ico('refresh')}Images par défaut</button>` : ''}
    <button data-act="rename" data-id="${esc(id)}">${ico('edit')}Renommer</button><hr>
    ${g.custom ? `<button data-act="remove" data-id="${esc(id)}">${ico('trash')}Retirer de Lumen</button>` : `<button data-act="hide" data-id="${esc(id)}">${ico('eyeoff')}${g.hidden ? 'Afficher' : 'Masquer'}</button>`}`;
  m.classList.add('on');
  const r = m.getBoundingClientRect();
  m.style.left = Math.min(x, innerWidth - r.width - 8) + 'px';
  m.style.top = Math.min(y, innerHeight - r.height - 8) + 'px';
}
const closeMenu = () => $('#ctx').classList.remove('on');

function dialog(title, text, { input, ok = 'OK', danger } = {}) {
  return new Promise(res => {
    const m = $('#modal');
    m.innerHTML = `<div class="dialog"><h3>${esc(title)}</h3>${text ? `<p>${esc(text)}</p>` : ''}${input !== undefined ? `<input class="text-in" id="dlg-in" value="${esc(input)}" spellcheck="false">` : ''}
      <div class="btn-row"><button class="btn" id="dlg-no">Annuler</button><button class="btn ${danger ? 'danger' : 'acc'}" id="dlg-ok">${esc(ok)}</button></div></div>`;
    m.classList.add('on');
    const inp = $('#dlg-in'); if (inp) { inp.focus(); inp.select(); }
    const done = v => { m.classList.remove('on'); m.innerHTML = ''; res(v); };
    $('#dlg-ok').onclick = () => done(inp ? inp.value : true);
    $('#dlg-no').onclick = () => done(null);
    m.onclick = e => { if (e.target === m) done(null); };
    m.onkeydown = e => { if (e.key === 'Enter') done(inp ? inp.value : true); if (e.key === 'Escape') { e.stopPropagation(); done(null); } };
  });
}

let toastN = 0;
function toast(msg, icon = 'info') {
  const el = document.createElement('div');
  el.className = 'toast'; el.innerHTML = `${ico(icon)}${esc(msg)}`;
  const box = $('#toasts'); box.appendChild(el);
  while (box.children.length > 3) box.firstChild.remove();
  const n = ++toastN;
  setTimeout(() => { el.classList.add('out'); setTimeout(() => el.remove(), 320); }, 2600 + (n % 1));
}

const ACTIONS = {
  nav: d => goView(d.view, { tab: d.tab }),
  open: d => goView('game', { id: d.id }),
  back: () => goView(S.prev === 'library' ? 'library' : S.prev === 'hub' ? 'hub' : 'home'),
  play: d => launch(d.id),
  fav: d => toggleFav(d.id),
  folder: async d => { const e = await api.OpenGameFolder(d.id); if (e) toast(e); },
  menu: (d, el) => { const r = el.getBoundingClientRect(); showMenu(d.id, r.left, r.bottom + 8); },
  filter: d => { S.filter = d.f; $$('.fchip').forEach(c => c.classList.toggle('on', c.dataset.f === d.f)); $('#grid').innerHTML = gridHTML(); },
  tab: d => switchTab(d.tab),
  period: d => { S.period = d.p; switchTab('stats'); },
  togglePerf: async () => {
    const on = !settings().perfMode;
    await saveSettings({ perfMode: on });
    const b = $('#perf-btn'); b.classList.remove('flash'); void b.offsetWidth; b.classList.add('flash');
    toast(on ? 'Mode performance activé ⚡' : 'Mode performance désactivé', 'bolt');
    if (on) { $$('#ambient .amb').forEach(a => a.classList.remove('on')); ambCur = ''; }
    if (S.view === 'hub' && (S.tab === 'performance' || S.tab === 'appearance')) switchTab(S.tab); else if (!on) render();
  },
  set: async (d, el) => {
    const v = !settings()[d.k];
    el.classList.toggle('on', v);
    await saveSettings({ [d.k]: v });
    if (d.k === 'topbarStats') updateTopStats();
    if (d.k === 'ambient' || d.k === 'animations') { ambCur = ''; setAmbient(featured()); }
  },
  poll: d => { saveSettings({ pollSeconds: +d.v }); $$('[data-act=poll]').forEach(b => b.classList.toggle('on', b.dataset.v === d.v)); },
  cardSize: d => { saveSettings({ cardSize: d.v }); $$('[data-act=cardSize]').forEach(b => b.classList.toggle('on', b.dataset.v === d.v)); },
  accent: d => { saveSettings({ accent: d.c }); $$('.sw').forEach(s => s.classList.toggle('on', s.dataset.c === d.c)); },
  saveKey: async () => { await saveSettings({ steamGridDbKey: $('#sgdb').value.trim() }); toast('Clé enregistrée — les jaquettes vont se mettre à jour', 'check'); setTimeout(async () => setState(await api.GetState()), 300); },
  url: d => api.OpenURL(d.u),
  freeRam: async () => { const b = await api.FreeLauncherRAM(); toast(`${fmtSize(b) === '—' ? '0 Mo' : fmtSize(b)} libérés`, 'ram'); perfTick(); },
  boostRam: async () => { toast('Optimisation de la RAM…', 'rocket'); const b = await api.BoostRAM(); toast(`Boost terminé : ${fmtSize(b) === '—' ? '0 Mo' : fmtSize(b)} libérés`, 'rocket'); perfTick(); },
  rescan: () => rescan(),
  addGame: () => addGame(),
  srcFolder: d => api.OpenSourceFolder(d.id),
  hide: async d => {
    const g = S.byId.get(d.id); g.hidden = !g.hidden; await api.SetHidden(d.id, g.hidden);
    toast(g.hidden ? `${g.display} masqué` : `${g.display} affiché`, g.hidden ? 'eyeoff' : 'eye');
    if (S.view === 'game' && g.hidden) goView('library'); else render();
  },
  remove: async d => {
    const g = S.byId.get(d.id);
    if (!await dialog('Retirer ce jeu ?', `${g.display} sera retiré de Lumen (le jeu n'est pas désinstallé).`, { ok: 'Retirer', danger: true })) return;
    await api.RemoveGame(d.id); setState(await api.GetState()); goView(S.view === 'game' ? 'library' : S.view);
  },
  rename: async d => {
    const g = S.byId.get(d.id);
    const v = await dialog('Renommer', 'Laisse vide pour revenir au nom d\'origine.', { input: g.display, ok: 'Renommer' });
    if (v === null) return;
    await api.Rename(d.id, v); g.display = v.trim() || g.name; render();
  },
  art: async d => { if (await api.ChooseArt(d.id, d.k || 'cover')) { setState(await api.GetState()); render(); toast('Image mise à jour', 'image'); } },
  resetArt: async d => { await api.ResetArt(d.id); setState(await api.GetState()); render(); },
  capFilter: d => { S.capFilter = d.f; $$('[data-act=capFilter]').forEach(b => b.classList.toggle('on', b.dataset.f === d.f)); renderCaps(); },
  capRefresh: () => loadCaptures(true),
  clipAll: async () => {
    const n = await api.CompressAllClips();
    if (n < 0) toast('ffmpeg introuvable : installe-le avec winget install Gyan.FFmpeg', 'info');
    else if (n === 0) toast('Tous tes clips sont déjà compressés 👌', 'check');
    else toast(`${n} clip${n > 1 ? 's' : ''} à compresser`, 'check');
    clipsTick();
  },
  clipCancel: async () => { await api.CancelClips(); toast('Compression arrêtée : les originaux sont intacts', 'check'); clipsTick(); },
  clipQ: d => { saveSettings({ clipQuality: d.v }); $$('[data-act=clipQ]').forEach(b => b.classList.toggle('on', b.dataset.v === d.v)); const q = CLQ.find(x => x[0] === d.v); if ($('#cl-qdesc') && q) $('#cl-qdesc').textContent = q[2]; },
  clipAdd: async () => { const dir = await api.AddClipFolder(); if (dir) { toast('Dossier ajouté', 'check'); clipsTick(); } },
  clipRm: async d => { await api.RemoveClipFolder(d.p); clipsTick(); },
  clipOpen: d => api.OpenClipFolder(d.p),
  clipRetry: async () => { renderClips(await api.RetryFFmpeg()); },
  capFolder: d => api.OpenCaptureFolder(d.l),
  lb: d => openLightbox(+d.i),
  lbMove: d => { const n = capList().length; if (n) openLightbox((S.lbIndex + +d.d + n) % n); },
  lbClose: () => closeLightbox(),
  capOpen: () => { const c = capList()[S.lbIndex]; if (c) api.OpenCapture(c.path); },
  capReveal: () => { const c = capList()[S.lbIndex]; if (c) api.RevealCapture(c.path); },
  dataFolder: () => api.OpenDataFolder(),
  clearArt: async () => { await api.ClearArtCache(); setState(await api.GetState()); toast('Cache vidé', 'trash'); },
  resetStats: async () => {
    if (!await dialog('Réinitialiser les statistiques ?', 'Toutes les sessions enregistrées par Lumen seront effacées.', { ok: 'Tout effacer', danger: true })) return;
    await api.ResetStats(); setState(await api.GetState()); toast('Statistiques réinitialisées', 'trash');
  },
  winMin: () => rt.WindowMinimise(),
  winMax: () => rt.WindowToggleMaximise(),
  winClose: () => rt.Quit(),
};

// ------------------------------------------------------------------ system monitor
const MON = { tab: 'overview', timer: 0, hist: { cpu: [], ram: [], gpu: [], temp: [] }, last: null, procs: null, pFilter: 'all', pSort: 'ram', pq: '', startup: null, clean: null, shown: false, sysOnce: false };
const MTABS = [['overview', "Vue d'ensemble"], ['processes', 'Programmes & RAM'], ['startup', 'Démarrage'], ['cleanup', 'Nettoyage']];
const KIND = {
  bloat: ['Inutile', '#fb7185'], launcher: ['Launcher', '#a78bfa'], browser: ['Navigateur', '#38bdf8'], app: ['Application', '#34d399'],
  background: ['Arrière-plan', '#fbbf24'], driver: ['Pilote', '#94a3b8'], system: ['Windows', '#64748b'], game: ['Jeu', '#22c55e'], self: ['Lumen', 'rgb(var(--accent-rgb))'],
};
const pct = v => `${Math.round(v)}<small>%</small>`;
function tempClass(c) { return c >= 85 ? 'hot' : c >= 70 ? 'warm' : 'cool'; }
function tempLabel(c) { return c >= 85 ? 'Très chaud' : c >= 70 ? 'Chaud' : c >= 50 ? 'Normal' : 'Frais'; }
function fmtRate(b) { return b >= 1048576 ? `${(b / 1048576).toFixed(1).replace('.', ',')} Mo/s` : `${Math.round(b / 1024)} Ko/s`; }
function fmtUptime(s) { const d = Math.floor(s / 86400), h = Math.floor(s % 86400 / 3600), m = Math.floor(s % 3600 / 60); return d ? `${d} j ${h} h` : h ? `${h} h ${m} min` : `${m} min`; }

function areaPath(vals, w, h, max = 100) {
  if (vals.length < 2) return ['', ''];
  const step = w / 59, off = w - (vals.length - 1) * step;
  const pts = vals.map((v, i) => [off + i * step, h - Math.max(0, Math.min(1, v / max)) * (h - 4) - 2]);
  let d = `M${pts[0][0].toFixed(1)},${pts[0][1].toFixed(1)}`;
  for (let i = 1; i < pts.length; i++) {
    const [x0, y0] = pts[i - 1], [x1, y1] = pts[i], cx = (x0 + x1) / 2;
    d += ` C${cx.toFixed(1)},${y0.toFixed(1)} ${cx.toFixed(1)},${y1.toFixed(1)} ${x1.toFixed(1)},${y1.toFixed(1)}`;
  }
  return [d, `${d} L${pts[pts.length - 1][0].toFixed(1)},${h} L${pts[0][0].toFixed(1)},${h} Z`];
}
function chartSVG(id, color) {
  return `<svg class="mchart" viewBox="0 0 300 70" preserveAspectRatio="none"><defs><linearGradient id="gr-${id}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="${color}" stop-opacity=".45"/><stop offset="1" stop-color="${color}" stop-opacity="0"/></linearGradient></defs><path id="a-${id}" fill="url(#gr-${id})"/><path id="l-${id}" fill="none" stroke="${color}" stroke-width="2" vector-effect="non-scaling-stroke"/></svg>`;
}
function setChart(id, vals, max) {
  const [l, a] = areaPath(vals, 300, 70, max);
  const pl = document.getElementById('l-' + id), pa = document.getElementById('a-' + id);
  if (pl) { pl.setAttribute('d', l); pa.setAttribute('d', a); }
}

function viewMonitor() {
  crumbs(`Moniteur système<span class="sub">${MTABS.find(t => t[0] === MON.tab)[1]}</span>`);
  return `<div class="page" id="hub"><div class="hub-head"><div class="tabs"><div class="tab-pill"></div>${MTABS.map(([k, l]) => `<button class="tab ${MON.tab === k ? 'on' : ''}" data-act="mtab" data-tab="${k}">${l}</button>`).join('')}</div>
    <span class="live-dot"><i></i>En direct</span></div><div id="tabbody">${monBody()}</div></div>`;
}
function monBody() { return { overview: monOverview, processes: monProcesses, startup: monStartup, cleanup: monCleanup }[MON.tab](); }
function switchMonTab(tab) {
  MON.tab = tab; MON.shown = false;
  $$('.tab').forEach(t => t.classList.toggle('on', t.dataset.tab === tab));
  crumbs(`Moniteur système<span class="sub">${MTABS.find(t => t[0] === tab)[1]}</span>`);
  $('#tabbody').innerHTML = monBody();
  placeTabPill(); startMon();
}

// ---- overview
function monOverview() {
  return `<div class="cols c4">
    <div class="panel mcard"><div class="mtop"><div class="mic" style="--c:rgb(var(--accent-rgb))">${ico('cpu')}</div><div><div class="lbl">Processeur</div><div class="mval" id="m-cpu">—</div></div></div><div class="msub" id="m-cpu-s">—</div>${chartSVG('cpu', 'rgb(var(--accent-rgb))')}</div>
    <div class="panel mcard"><div class="mtop"><div class="mic" style="--c:#22d3ee">${ico('ram')}</div><div><div class="lbl">Mémoire vive</div><div class="mval" id="m-ram">—</div></div></div><div class="msub" id="m-ram-s">—</div>${chartSVG('ram', '#22d3ee')}</div>
    <div class="panel mcard"><div class="mtop"><div class="mic" style="--c:#f472b6">${ico('monitor')}</div><div><div class="lbl">Carte graphique</div><div class="mval" id="m-gpu">—</div></div></div><div class="msub" id="m-gpu-s">—</div>${chartSVG('gpu', '#f472b6')}</div>
    <div class="panel mcard" id="m-temp-card"><div class="mtop"><div class="mic" style="--c:#fb923c">${ico('thermo')}</div><div><div class="lbl">Température</div><div class="mval" id="m-temp">—</div></div></div><div class="msub" id="m-temp-s">—</div>${chartSVG('temp', '#fb923c')}</div>
  </div>
  <div class="cols c2">
    <div class="panel"><div class="head"><h2>${ico('thermo', 'width="16" height="16"')}Capteurs</h2><small style="color:var(--dim)" id="m-procs"></small></div><div id="m-sensors" class="sensors"></div></div>
    <div class="panel reclaim" id="m-reclaim"><div class="head"><h2>${ico('rocket', 'width="16" height="16"')}RAM récupérable</h2></div><div id="m-reclaim-b"><span style="color:var(--dim)">Analyse des programmes…</span></div></div>
  </div>
  <div class="cols c2e">
    <div class="panel"><div class="head"><h2>${ico('hdd', 'width="16" height="16"')}Disques</h2></div><div id="m-disks" class="disks"></div></div>
    <div class="panel"><div class="head"><h2>${ico('info', 'width="16" height="16"')}Mon PC</h2></div><div id="m-sys" class="kv"></div></div>
  </div>`;
}
function renderOverview(s) {
  const H = MON.hist, el = id => document.getElementById(id);
  if (!el('m-cpu')) return;
  el('m-cpu').innerHTML = pct(s.cpu);
  el('m-cpu-s').textContent = `${s.cpuFreq ? s.cpuFreq.toFixed(2).replace('.', ',') + ' GHz · ' : ''}${s.threads} threads · ${s.procs} processus`;
  const ramP = s.ramTotal ? s.ramUsed / s.ramTotal * 100 : 0;
  el('m-ram').innerHTML = pct(ramP);
  el('m-ram-s').textContent = `${fmtSize(s.ramUsed)} / ${fmtSize(s.ramTotal)} · ${fmtSize(s.ramTotal - s.ramUsed)} libres`;
  const g0 = (s.gpus || [])[0];
  const gUtil = g0 && g0.util >= 0 ? g0.util : s.gpuUtil;
  el('m-gpu').innerHTML = gUtil >= 0 ? pct(gUtil) : '—';
  const vram = g0 && g0.memTotal ? `${fmtSize(g0.memUsed)} / ${fmtSize(g0.memTotal)} VRAM` : s.vramUsed ? `${fmtSize(s.vramUsed)} VRAM utilisée` : '';
  el('m-gpu-s').textContent = [g0 ? g0.name : 'GPU', vram].filter(Boolean).join(' · ');
  const gt = g0 && g0.temp >= 0 ? g0.temp : null;
  const mainTemp = gt ?? (s.temps && s.temps[0] ? s.temps[0].c : null);
  const card = el('m-temp-card');
  card.classList.remove('hot', 'warm', 'cool');
  if (mainTemp != null) {
    card.classList.add(tempClass(mainTemp));
    el('m-temp').innerHTML = `${Math.round(mainTemp)}<small>°C</small>`;
    el('m-temp-s').textContent = `${gt != null ? 'GPU' : 'Carte mère'} · ${tempLabel(mainTemp)}`;
    if (mainTemp >= 90 && !MON.warned) { MON.warned = true; toast(`Attention : ${gt != null ? 'GPU' : 'PC'} à ${Math.round(mainTemp)} °C`, 'thermo'); }
  } else { el('m-temp').textContent = '—'; el('m-temp-s').textContent = 'Capteur non disponible'; }
  const push = (a, v) => { if (!a.length) for (let i = 0; i < 59; i++) a.push(v); a.push(v); if (a.length > 60) a.shift(); };
  push(H.cpu, s.cpu); push(H.ram, ramP); push(H.gpu, Math.max(0, gUtil)); push(H.temp, mainTemp ?? 0);
  setChart('cpu', H.cpu); setChart('ram', H.ram); setChart('gpu', H.gpu); setChart('temp', H.temp, 100);

  const sensors = [];
  (s.gpus || []).forEach(g => {
    if (g.temp >= 0) sensors.push([`${g.name}`, `${g.temp} °C`, g.temp, 100]);
    if (g.fan >= 0) sensors.push(['Ventilateur GPU', `${g.fan} %`, g.fan, 100, true]);
    if (g.power >= 0) sensors.push(['Consommation GPU', `${Math.round(g.power)} W`, g.power, 450, true]);
    if (g.clock > 0) sensors.push(['Fréquence GPU', `${g.clock} MHz`, g.clock, 3000, true]);
  });
  (s.temps || []).forEach(t => sensors.push([t.label, `${Math.round(t.c)} °C`, t.c, 100]));
  sensors.push(['Réseau ↓', fmtRate(s.netDown), s.netDown, 12.5e6, true], ['Réseau ↑', fmtRate(s.netUp), s.netUp, 5e6, true]);
  const hasTemp = sensors.some(x => !x[4]);
  el('m-sensors').innerHTML = sensors.map(([n, v, val, max, neutral]) => `<div class="sensor ${neutral ? '' : tempClass(val)}"><span>${esc(n)}</span><div class="sbar"><i style="width:${Math.min(100, val / max * 100)}%"></i></div><b>${v}</b></div>`).join('') +
    (hasTemp ? '' : `<div class="note">${ico('info')}Windows ne donne pas la température du processeur sans pilote spécial (non inclus pour éviter les alertes antivirus). Les cartes graphiques NVIDIA sont lues directement.</div>`);
  el('m-procs').textContent = `actualisé toutes les 1,5 s`;
  el('m-disks').innerHTML = (s.disks || []).map(d => { const u = d.total - d.free, p = d.total ? u / d.total * 100 : 0; return `<div class="disk"><div class="dtop"><b>${esc(d.root)}</b><span>${esc(d.label || 'Disque local')}</span><em>${fmtSize(d.free)} libres sur ${fmtSize(d.total)}</em></div><div class="dbar ${p > 90 ? 'hot' : p > 75 ? 'warm' : ''}"><i style="width:${p}%"></i></div></div>`; }).join('');
  if (!MON.sysOnce || Math.random() < .1) {
    MON.sysOnce = true;
    el('m-sys').innerHTML = [['Système', s.os || 'Windows'], ['Processeur', s.cpuName || '—'], ['Carte graphique', (s.gpus || []).map(g => g.name).join(' + ') || '—'], ['Mémoire', fmtSize(s.ramTotal)], ['Allumé depuis', fmtUptime(s.uptime)]]
      .map(([k, v]) => `<div><span>${k}</span><b>${esc(v)}</b></div>`).join('');
  }
}
function renderReclaim() {
  const b = $('#m-reclaim-b'); if (!b || !MON.procs) return;
  const sug = MON.procs.filter(p => p.suggest);
  const tot = sug.reduce((a, p) => a + p.ram, 0);
  b.innerHTML = sug.length ? `<div class="rbig">${fmtSize(tot)}</div><div style="color:var(--muted);font-size:13px;margin:2px 0 12px">utilisés par ${sug.length} programme${sug.length > 1 ? 's' : ''} dont tu n'as pas besoin pour jouer</div>
    <div class="rlist">${sug.slice(0, 5).map(p => `<span>${procIcon(p)}${esc(p.name)}<em>${fmtSize(p.ram)}</em></span>`).join('')}</div>
    <div class="btn-row" style="margin-top:14px"><button class="btn acc" data-act="killAll">${ico('rocket')}Tout fermer</button><button class="btn" data-act="mtab" data-tab="processes">Voir le détail</button></div>`
    : `<div class="rbig" style="color:var(--good)">${ico('check', 'width="34" height="34"')}</div><div style="color:var(--muted);font-size:13px">Rien d'inutile ne tourne en ce moment. Ton PC est prêt pour jouer ✨</div>`;
}

// ---- processes
function procIcon(p) {
  const letter = esc((p.name || '?').trim()[0] || '?').toUpperCase();
  return `<span class="picon" style="--h:${hash(p.key) % 360}"><b>${letter}</b>${p.path && !MOCK ? `<img src="/picon?p=${encodeURIComponent(p.path)}" alt="" onerror="this.remove()">` : ''}</span>`;
}
function monProcesses() {
  return `<div class="panel reclaim-hero" id="p-hero"></div>
  <div class="panel"><div class="head" style="flex-wrap:wrap">
    <div class="seg">${[['all', 'Tout'], ['suggest', 'Inutiles'], ['app', 'Applications'], ['background', 'Arrière-plan'], ['system', 'Windows']].map(([k, l]) => `<button class="${MON.pFilter === k ? 'on' : ''}" data-act="pfilter" data-f="${k}">${l}</button>`).join('')}</div>
    <div style="display:flex;gap:10px;align-items:center"><div class="search">${ico('search')}<input id="pq" placeholder="Chercher un programme…" value="${esc(MON.pq)}" spellcheck="false"></div>
    <div class="seg">${[['ram', 'RAM'], ['cpu', 'CPU'], ['name', 'Nom']].map(([k, l]) => `<button class="${MON.pSort === k ? 'on' : ''}" data-act="psort" data-s="${k}">${l}</button>`).join('')}</div></div></div>
    <div class="ptable" id="ptable"><div style="color:var(--dim);padding:20px">Analyse des programmes…</div></div></div>`;
}
function filteredProcs() {
  let l = MON.procs || [];
  const f = MON.pFilter;
  if (f === 'suggest') l = l.filter(p => p.suggest);
  else if (f === 'app') l = l.filter(p => ['app', 'browser', 'launcher', 'game', 'bloat'].includes(p.kind) && p.windowed);
  else if (f === 'background') l = l.filter(p => !p.windowed && !['system', 'self'].includes(p.kind));
  else if (f === 'system') l = l.filter(p => p.kind === 'system');
  else l = l.filter(p => p.kind !== 'system' || p.ram > 150 * 1048576);
  if (MON.pq) { const q = MON.pq.toLowerCase(); l = l.filter(p => p.name.toLowerCase().includes(q) || p.exe.includes(q)); }
  const by = { ram: (a, b) => b.ram - a.ram, cpu: (a, b) => b.cpu - a.cpu, name: (a, b) => a.name.localeCompare(b.name, 'fr') }[MON.pSort];
  return l.slice().sort(by);
}
function renderProcs() {
  const t = $('#ptable'); if (!t || !MON.procs) return;
  const list = filteredProcs().slice(0, 150);
  const max = Math.max(1, ...list.map(p => p.ram));
  t.classList.toggle('static', MON.shown);
  t.innerHTML = list.map((p, i) => {
    const [kl, kc] = KIND[p.kind] || ['', '#888'];
    return `<div class="prow2 ${p.suggest ? 'sug' : ''}" style="--i:${Math.min(i, 20)}" data-pkey="${esc(p.key)}">${procIcon(p)}
      <div class="pn"><b>${esc(p.name)}</b><span>${esc(p.tip || p.exe)}</span></div>
      <span class="kind" style="--c:${kc}">${kl}</span>
      <span class="pc">${p.pids.length > 1 ? p.pids.length + ' proc.' : ''}</span>
      <span class="pcpu ${p.cpu > 25 ? 'hi' : ''}">${p.cpu >= 0.1 ? p.cpu.toFixed(1).replace('.', ',') + ' %' : '0 %'}</span>
      <div class="pram"><b>${fmtSize(p.ram)}</b><div class="sbar"><i style="width:${p.ram / max * 100}%"></i></div></div>
      ${p.killable ? `<button class="btn sm ${p.suggest ? 'acc' : 'danger'}" data-act="kill" data-key="${esc(p.key)}">${ico('x')}Fermer</button>` : `<span class="lock" data-tip="Protégé">${ico('key')}</span>`}
    </div>`;
  }).join('') || `<div class="empty">${ico('search')}<b>Rien ici</b><span>${MON.pFilter === 'suggest' ? 'Aucun programme inutile ne tourne 🎉' : 'Aucun programme ne correspond.'}</span></div>`;
  MON.shown = true;
  const h = $('#p-hero'); if (!h) return;
  const sug = MON.procs.filter(p => p.suggest), tot = sug.reduce((a, p) => a + p.ram, 0);
  const used = MON.procs.reduce((a, p) => a + p.ram, 0);
  h.innerHTML = `<div class="rh-ic">${ico(sug.length ? 'rocket' : 'check')}</div><div style="flex:1"><h2>${sug.length ? `${sug.length} programme${sug.length > 1 ? 's' : ''} inutile${sug.length > 1 ? 's' : ''} · ${fmtSize(tot)} récupérables` : 'Aucun programme inutile'}</h2>
    <p>${sug.length ? `${sug.map(p => esc(p.name)).slice(0, 6).join(', ')}${sug.length > 6 ? '…' : ''}` : 'Tout ce qui tourne a l\'air utile.'} — ${MON.procs.length} programmes utilisent ${fmtSize(used)} au total.</p></div>
    ${sug.length ? `<button class="btn acc" data-act="killAll">${ico('rocket')}Tout fermer</button>` : ''}`;
}

// ---- startup
function monStartup() {
  return `<div class="panel"><div class="head"><h2>${ico('power', 'width="16" height="16"')}Programmes lancés au démarrage de Windows <small id="st-count"></small></h2><button class="btn sm" data-act="stRefresh">${ico('refresh')}Actualiser</button></div>
    <p style="color:var(--dim);font-size:12.5px;margin:-4px 0 12px">Désactive ce que tu n'utilises pas : Windows démarrera plus vite et tu auras plus de RAM libre. Rien n'est désinstallé, tu peux réactiver quand tu veux.</p>
    <div class="ptable" id="sttable"><div style="color:var(--dim);padding:20px">Chargement…</div></div></div>`;
}
async function loadStartup(force) {
  if (!MON.startup || force) MON.startup = await api.GetStartupItems() || [];
  const t = $('#sttable'); if (!t) return;
  const on = MON.startup.filter(s => s.enabled).length;
  $('#st-count').textContent = `${on} activé${on > 1 ? 's' : ''} sur ${MON.startup.length}`;
  t.innerHTML = MON.startup.map((s, i) => `<div class="prow2 st ${s.enabled ? '' : 'off'}" style="--i:${Math.min(i, 20)}">${procIcon({ key: s.id, name: s.name, path: s.path })}
    <div class="pn"><b>${esc(s.name)}</b><span title="${esc(s.command)}">${esc(s.command)}</span></div>
    <span class="kind" style="--c:#94a3b8">${esc(s.location)}</span>
    <span class="pc">${s.enabled ? 'Activé' : 'Désactivé'}</span>
    <button class="switch ${s.enabled ? 'on' : ''}" data-act="stToggle" data-id="${esc(s.id)}"></button></div>`).join('') ||
    `<div class="empty">${ico('check')}<b>Aucun programme au démarrage</b></div>`;
}

// ---- cleanup
function monCleanup() {
  return `<div class="panel"><div class="head"><h2>${ico('trash', 'width="16" height="16"')}Nettoyage <small id="cl-total"></small></h2><button class="btn acc" data-act="cleanAll">${ico('sparkles')}Tout nettoyer</button></div>
    <div class="cleans" id="cleans"><div style="color:var(--dim)">Analyse du disque…</div></div></div>`;
}
async function loadCleanup(force) {
  if (!MON.clean || force) MON.clean = await api.GetCleanup() || [];
  const c = $('#cleans'); if (!c) return;
  const icons = { temp: 'clock', recycle: 'trash', crash: 'info', dx: 'layers' };
  $('#cl-total').textContent = `${fmtSize(MON.clean.filter(x => x.id !== 'dx').reduce((a, x) => a + x.size, 0))} à libérer`;
  c.innerHTML = MON.clean.map((x, i) => `<div class="clean" style="--i:${i}"><div class="ic">${ico(icons[x.id] || 'trash')}</div><b>${esc(x.name)}</b><p>${esc(x.desc)}</p>
    <div class="cfoot"><div><div class="csize">${x.size ? fmtSize(x.size) : '0 o'}</div><span>${x.count} fichier${x.count > 1 ? 's' : ''}</span></div><button class="btn sm ${x.id === 'dx' ? '' : 'acc'}" data-act="clean" data-id="${x.id}" ${x.size ? '' : 'disabled'}>Nettoyer</button></div></div>`).join('');
}

// ---- polling
async function monTick() {
  if (document.hidden || S.view !== 'monitor') return;
  if (MON.tab === 'overview') {
    const s = await api.GetSysStats(); MON.last = s; renderOverview(s);
    if (!MON.procs || Date.now() - (MON.procAt || 0) > 6000) { MON.procAt = Date.now(); MON.procs = await api.GetProcesses() || []; renderReclaim(); }
  } else if (MON.tab === 'processes') { MON.procs = await api.GetProcesses() || []; renderProcs(); }
}
function startMon() {
  stopMon();
  if (S.view !== 'monitor') return;
  if (MON.tab === 'startup') return loadStartup();
  if (MON.tab === 'cleanup') return loadCleanup(true);
  monTick();
  MON.timer = setInterval(monTick, MON.tab === 'overview' ? 1500 : 3000);
}
function stopMon() { clearInterval(MON.timer); MON.timer = 0; }

// ---- top bar mini stats
let topTimer = 0;
function updateTopStats() {
  clearInterval(topTimer);
  const el = $('#topstats');
  if (!settings().topbarStats) { el.innerHTML = ''; return; }
  const tick = async () => {
    if (document.hidden) return;
    const s = S.view === 'monitor' && MON.last ? MON.last : await api.GetSysStats();
    const g0 = (s.gpus || [])[0];
    const t = g0 && g0.temp >= 0 ? g0.temp : s.temps && s.temps[0] ? Math.round(s.temps[0].c) : null;
    el.innerHTML = `<button class="tstat" data-act="nav" data-view="monitor"><span>CPU <b>${Math.round(s.cpu)}%</b></span><span>RAM <b>${s.ramTotal ? Math.round(s.ramUsed / s.ramTotal * 100) : 0}%</b></span>${(g0 && g0.util >= 0) || s.gpuUtil >= 0 ? `<span>GPU <b>${Math.round(g0 && g0.util >= 0 ? g0.util : s.gpuUtil)}%</b></span>` : ''}${t != null ? `<span class="${tempClass(t)}">${ico('thermo')}<b>${t}°</b></span>` : ''}</button>`;
  };
  tick(); topTimer = setInterval(() => { if (!document.hidden) tick(); }, 3000);
}

Object.assign(ACTIONS, {
  mtab: d => { if (S.view !== 'monitor') { MON.tab = d.tab; goView('monitor'); } else switchMonTab(d.tab); },
  pfilter: d => { MON.pFilter = d.f; $$('[data-act=pfilter]').forEach(b => b.classList.toggle('on', b.dataset.f === d.f)); MON.shown = false; renderProcs(); },
  psort: d => { MON.pSort = d.s; $$('[data-act=psort]').forEach(b => b.classList.toggle('on', b.dataset.s === d.s)); renderProcs(); },
  kill: async d => {
    const p = (MON.procs || []).find(x => x.key === d.key); if (!p) return;
    if (p.kind === 'app' || p.kind === 'browser' || p.kind === 'game') {
      if (!await dialog(`Fermer ${p.name} ?`, 'Pense à enregistrer ton travail : les modifications non sauvegardées seront perdues.', { ok: 'Fermer', danger: true })) return;
    }
    const row = document.querySelector(`[data-pkey="${CSS.escape(d.key)}"]`); if (row) row.classList.add('dying');
    const r = await api.KillProcess(d.key);
    if (r.err) toast(r.err, 'info'); else toast(`${p.name} fermé · ${fmtSize(r.freed)} libérés`, 'check');
    MON.procs = await api.GetProcesses() || []; renderProcs(); renderReclaim();
  },
  killAll: async () => {
    const sug = (MON.procs || []).filter(p => p.suggest);
    if (!sug.length) return;
    if (!await dialog(`Fermer ${sug.length} programme${sug.length > 1 ? 's' : ''} ?`, sug.map(p => p.name).join(', '), { ok: 'Tout fermer' })) return;
    $$('.prow2.sug').forEach(r => r.classList.add('dying'));
    const r = await api.KillSuggested();
    toast(r.closed ? `${r.closed} programme${r.closed > 1 ? 's' : ''} fermé${r.closed > 1 ? 's' : ''} · ${fmtSize(r.freed)} libérés 🚀` : (r.err || 'Rien à fermer'), 'rocket');
    MON.procs = await api.GetProcesses() || []; renderProcs(); renderReclaim();
  },
  stRefresh: () => loadStartup(true),
  stToggle: async (d, el) => {
    const it = MON.startup.find(s => s.id === d.id); if (!it) return;
    const v = !it.enabled;
    const err = await api.SetStartupItem(d.id, v);
    if (err) return toast(err, 'info');
    it.enabled = v; loadStartup();
    toast(`${it.name} ${v ? 'réactivé' : 'ne se lancera plus au démarrage'}`, 'power');
  },
  clean: async (d, el) => {
    el.disabled = true; el.textContent = '…';
    const freed = await api.Clean(d.id);
    toast(`${fmtSize(freed) === '—' ? '0 o' : fmtSize(freed)} libérés`, 'sparkles');
    loadCleanup(true);
  },
  cleanAll: async el => {
    let tot = 0;
    for (const id of ['temp', 'crash', 'recycle']) tot += await api.Clean(id);
    toast(`Nettoyage terminé : ${fmtSize(tot) === '—' ? '0 o' : fmtSize(tot)} libérés ✨`, 'sparkles');
    loadCleanup(true);
  },
});
document.addEventListener('input', e => { if (e.target.id === 'pq') { MON.pq = e.target.value; renderProcs(); } });
document.addEventListener('contextmenu', e => {
  const r = e.target.closest('[data-pkey]');
  if (!r) return;
  e.stopPropagation(); e.preventDefault();
  const p = (MON.procs || []).find(x => x.key === r.dataset.pkey);
  if (!p) return;
  const m = $('#ctx');
  m.innerHTML = `${p.killable ? `<button data-act="kill" data-key="${esc(p.key)}">${ico('x')}Fermer</button>` : ''}<button data-act="reveal" data-key="${esc(p.key)}">${ico('folder')}Ouvrir l'emplacement</button>`;
  m.classList.add('on'); m.style.left = e.clientX + 'px'; m.style.top = e.clientY + 'px';
}, true);
ACTIONS.reveal = d => api.RevealProcess(d.key);

// ------------------------------------------------------------------ events
function bindEvents() {
  document.addEventListener('click', e => {
    if (!e.target.closest('#ctx')) closeMenu();
    const el = e.target.closest('[data-act]');
    if (!el || el.closest('#modal')) return;
    if (el.closest('#ctx')) closeMenu();
    const fn = ACTIONS[el.dataset.act];
    if (fn) { e.preventDefault(); fn(el.dataset, el); }
  });
  document.addEventListener('contextmenu', e => {
    const c = e.target.closest('[data-ctx],.bubble,.mini,.rowc[data-id]');
    e.preventDefault();
    if (c) showMenu(c.dataset.ctx || c.dataset.id, e.clientX, e.clientY);
  });
  document.addEventListener('input', e => {
    if (e.target.id === 'q') { S.q = e.target.value; $('#grid').innerHTML = gridHTML(); }
    if (e.target.id === 'ambrange') saveSettings({ ambientStrength: +e.target.value });
    if (e.target.id === 'accentpick') saveSettings({ accent: e.target.value });
  });
  document.addEventListener('change', e => { if (e.target.id === 'sort') { S.sort = e.target.value; $('#grid').innerHTML = gridHTML(); } });
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape') {
      if ($('#lightbox').classList.contains('on')) return closeLightbox();
      if ($('#ctx').classList.contains('on')) return closeMenu();
      if (S.view === 'game') return ACTIONS.back();
    }
    if ($('#lightbox').classList.contains('on') && (e.key === 'ArrowRight' || e.key === 'ArrowLeft')) return ACTIONS.lbMove({ d: e.key === 'ArrowRight' ? 1 : -1 });
    if ((e.ctrlKey && e.key.toLowerCase() === 'f') || (e.key === '/' && !/INPUT|TEXTAREA/.test(document.activeElement.tagName))) {
      e.preventDefault();
      if (S.view !== 'library') goView('library');
      $('#q').focus();
    }
    if (e.key.length === 1 && !e.ctrlKey && !e.altKey && S.view === 'library' && !/INPUT|TEXTAREA/.test(document.activeElement.tagName) && !$('#modal').classList.contains('on')) $('#q').focus();
  });
  // tooltips
  const tip = $('#tip');
  document.addEventListener('mouseover', e => {
    const el = e.target.closest('[data-tip]');
    if (!el) { tip.classList.remove('on'); return; }
    tip.textContent = el.dataset.tip;
    const r = el.getBoundingClientRect(), tr = tip.getBoundingClientRect();
    const side = el.closest('#sidebar') ? 'right' : el.closest('#rail') ? 'left' : 'top';
    let x, y;
    if (side === 'right') { x = r.right + 12; y = r.top + r.height / 2 - tr.height / 2; }
    else if (side === 'left') { x = r.left - tr.width - 12; y = r.top + r.height / 2 - tr.height / 2; }
    else { x = r.left + r.width / 2 - tr.width / 2; y = r.top - tr.height - 8; }
    tip.style.left = Math.max(6, Math.min(x, innerWidth - tr.width - 6)) + 'px';
    tip.style.top = Math.max(6, y) + 'px';
    tip.classList.add('on');
  });
  // ambient follows hovered card in the library (debounced)
  let hov;
  document.addEventListener('mouseover', e => {
    const c = e.target.closest('.card');
    if (!c) return;
    clearTimeout(hov);
    hov = setTimeout(() => setAmbient(S.byId.get(c.dataset.id)), 260);
  });
  window.addEventListener('resize', () => placeTabPill());
  // Lumen in the background (game running, other window focused): freeze every animation so it costs ~0 % CPU/GPU.
  const setIdle = () => document.documentElement.classList.toggle('idle', document.hidden || !document.hasFocus());
  window.addEventListener('blur', setIdle); window.addEventListener('focus', setIdle);
  document.addEventListener('visibilitychange', setIdle); setIdle();
  // live counters, paused while the window is hidden
  setInterval(() => {
    if (document.hidden) return;
    $$('[data-since]').forEach(el => { el.textContent = fmtDur(now() - +el.dataset.since, el.closest('.np') != null); });
  }, 15000);

  rt.EventsOn('state', st => {
    const keepSettings = S.st && S.st.settings;
    setState(st);
    if (keepSettings) S.st.settings = keepSettings;
    if (S.view === 'library') $('#grid').innerHTML = gridHTML();
    else if (S.view !== 'monitor' && !(S.view === 'hub' && ['appearance', 'system', 'performance'].includes(S.tab))) render();
    renderRail();
  });
  rt.EventsOn('running', running => {
    const before = Object.keys(S.running);
    S.running = running || {};
    for (const id of Object.keys(S.running)) if (!before.includes(id)) { const g = S.byId.get(id); if (g) { toast(`${g.display} est lancé — bon jeu !`, 'play'); g.lastPlayed = now(); } if (S.launching === id) S.launching = null; }
    for (const id of before) if (!S.running[id]) { const g = S.byId.get(id); if (g) toast(`Session de ${g.display} terminée`, 'clock'); }
    renderRail(); renderNowPlaying(); refreshHeroButton();
    if (S.view === 'library') $('#grid').innerHTML = gridHTML();
  });
  rt.EventsOn('toast', m => toast(m));
}

// ------------------------------------------------------------------ boot
(async function boot() {
  renderChrome();
  try { setState(await api.GetState()); }
  catch (e) { setState({ games: [], sessions: [], sources: [], running: {}, settings: { accent: '#8b5cf6', ambientStrength: 70 }, version: '?' }); }
  bindEvents();
  render();
  updateTopStats();
  setTimeout(() => $('#splash').classList.add('gone'), MOCK ? 50 : 350);
  if (!MOCK && api.TourMode && await api.TourMode()) runTour();
})();



// ------------------------------------------------------------------ clips légers
const CL = { timer: 0, st: null, cache: {} };
const CLQ = [['light', 'Léger', 'Le plus petit possible'], ['balanced', 'Équilibré', 'Quasi identique, -85 % environ'], ['beautiful', 'Beau', 'Image au top, un peu plus lourd']];
function viewClips() {
  crumbs(`Clips légers<span class="sub">Tes clips prennent moins de place</span>`);
  CL.cache = {};
  const s = settings();
  return `<div class="page" id="clips">
    <div class="panel clip-hero" id="cl-hero"></div>
    <div class="panel clip-prog" id="cl-prog" hidden></div>
    <div class="clip-grid">
      <div class="panel"><div class="head"><h2>${ico('gear', 'width="16" height="16"')}Réglages</h2></div>
        ${optRow('clipsAuto', 'sparkles', 'Compresser les nouveaux clips tout seul', 'Dès qu\'un clip est fini (taille stable 30 s). Jamais pendant un jeu : il attend que tu le fermes.')}
        <div class="opt"><div class="ic">${ico('palette')}</div><div><b>Qualité</b><p id="cl-qdesc">${CLQ.find(q => q[0] === s.clipQuality)?.[2] || ''}</p></div>
          <div class="seg">${CLQ.map(([k, l]) => `<button class="${s.clipQuality === k ? 'on' : ''}" data-act="clipQ" data-v="${k}">${l}</button>`).join('')}</div></div>
        ${optRow('clipKeepOriginals', 'layers', 'Garder les originaux', 'Crée une copie « _leger » à côté au lieu de mettre l\'original à la Corbeille.')}
        <div class="clip-safe">${ico('check')}<span>Chaque clip est vérifié avec ffprobe (même durée, lisible jusqu'au bout) avant que l'original parte à la <b>Corbeille</b>. Rien n'est supprimé définitivement, rien n'est compressé deux fois.</span></div>
      </div>
      <div class="panel"><div class="head"><h2>${ico('folder', 'width="16" height="16"')}Dossiers surveillés</h2><button class="btn sm" data-act="clipAdd">${ico('plus')}Ajouter</button></div>
        <div id="cl-folders"></div></div>
    </div>
    <div class="panel"><div class="head"><h2>${ico('clock', 'width="16" height="16"')}Derniers clips</h2></div><div id="cl-recent"></div></div>
  </div>`;
}
function setHTML(id, html) { if (CL.cache[id] === html) return; CL.cache[id] = html; const el = $('#' + id); if (el) el.innerHTML = html; }
function clipStatus(st) {
  if (!st.ffmpeg) return ['warn', 'ffmpeg introuvable'];
  if (st.ffError) return ['warn', 'Encodeur indisponible'];
  if (st.paused) return ['pause', `En pause : ${st.paused} est lancé`];
  if (st.current) return ['run', 'Compression en cours'];
  if (!settings().clipsAuto) return ['off', 'Automatique désactivé'];
  return ['ok', 'Surveillance active'];
}
function renderClips(st) {
  CL.st = st;
  const [cls, label] = clipStatus(st);
  const busy = st.bulkActive || st.current || st.queue > 0;
  setHTML('cl-hero', `<div class="ch-ic">${ico('film')}</div>
    <div class="ch-main"><div class="ch-top"><span class="cstat ${cls}"><i></i>${esc(label)}</span>${st.encLabel ? `<span class="pill">${esc(st.encLabel)}</span>` : ''}</div>
      <div class="ch-num">${fmtSize(st.saved)}<small>gagnés</small></div>
      <p>${st.count} clip${st.count > 1 ? 's' : ''} compressé${st.count > 1 ? 's' : ''}${st.queue ? ` · ${st.queue} en attente` : ''}</p></div>
    <div class="ch-act">${!st.ffmpeg || st.ffError
      ? `<div class="ch-warn">${esc(st.ffError || 'ffmpeg introuvable')}<code>winget install Gyan.FFmpeg</code></div><button class="btn" data-act="clipRetry">${ico('refresh')}Réessayer</button>`
      : busy ? `<button class="btn danger" data-act="clipCancel">${ico('x')}Arrêter</button>`
        : `<button class="btn acc big" data-act="clipAll">${ico('down')}Compresser tous les clips existants</button>`}</div>`);
  const prog = $('#cl-prog');
  if (prog) {
    prog.hidden = !(st.bulkActive || st.current);
    const tot = Math.max(st.bulkTotal, 1), cur = st.current;
    const pct = st.bulkActive ? Math.min(100, (st.bulkDone + (cur ? cur.pct / 100 : 0)) / tot * 100) : cur ? cur.pct : 0;
    setHTML('cl-prog', `<div class="cp-row"><b>${st.bulkActive ? `${st.bulkDone} / ${st.bulkTotal} clips` : 'Nouveau clip'}</b><span>${Math.floor(pct)} %</span>${st.bulkActive ? `<span class="cp-gain">${ico('sparkles')}${fmtSize(st.bulkSaved)} gagnés</span>` : ''}</div>
      <div class="cp-bar"><i style="width:${pct.toFixed(1)}%"></i></div>
      ${cur ? `<div class="cp-file">${ico('video')}<span>${esc(cur.name)}</span><em>${Math.floor(cur.pct)} %</em></div>` : st.paused ? `<div class="cp-file">${ico('gamepad')}<span>En pause pendant que tu joues à ${esc(st.paused)}</span></div>` : ''}`);
  }
  setHTML('cl-folders', st.folders.map((f, i) => `<div class="cfold ${f.exists ? '' : 'off'}" style="--i:${i}"><div class="ic">${ico('folder')}</div>
    <div class="pn"><b>${esc(f.label)}</b><span title="${esc(f.path)}">${esc(f.path)}</span></div>
    <span class="kind" style="--c:${f.exists ? '#34d399' : '#94a3b8'}">${f.exists ? 'Surveillé' : 'Absent'}</span>
    ${f.exists ? `<button class="icon-btn" data-act="clipOpen" data-p="${esc(f.path)}" data-tip="Ouvrir">${ico('link')}</button>` : '<span></span>'}
    ${f.extra ? `<button class="icon-btn" data-act="clipRm" data-p="${esc(f.path)}" data-tip="Retirer">${ico('x')}</button>` : '<span></span>'}</div>`).join(''));
  setHTML('cl-recent', st.recent.length ? st.recent.map((r, i) => {
    const err = (r.note || '').startsWith('error');
    const gain = r.before ? Math.round(100 - r.after * 100 / r.before) : 0;
    const note = err ? esc(r.note.slice(7)) : r.note === 'light' ? 'Déjà léger : gardé tel quel' : r.note === 'kept' ? 'Original gardé' : esc(r.enc || '');
    return `<div class="crec ${err ? 'err' : ''}" style="--i:${i}"><div class="ic">${ico(err ? 'info' : 'video')}</div>
      <div class="pn"><b>${esc(r.name)}</b><span>${note}</span></div>
      <span class="sz">${err || r.note === 'light' ? fmtSize(r.before) : `${fmtSize(r.before)} → <b>${fmtSize(r.after)}</b>`}</span>
      <span class="gain ${gain > 0 && !err && r.note !== 'light' ? '' : 'none'}">${gain > 0 && !err && r.note !== 'light' ? `-${gain} %` : '—'}</span>
      <span class="when">${fmtAgo(r.at)}</span></div>`;
  }).join('') : `<div class="empty" style="padding:40px">${ico('film')}<b>Aucun clip compressé pour l'instant</b><span>Les nouveaux clips seront compressés tout seuls. Pour les anciens : « Compresser tous les clips existants ».</span></div>`);
}
async function clipsTick() { if (document.hidden || S.view !== 'clips') return; try { renderClips(await api.GetClips()); } catch (e) { } }
function startClips() { stopClips(); clipsTick(); CL.timer = setInterval(clipsTick, 1000); }
function stopClips() { clearInterval(CL.timer); CL.timer = 0; }

// ------------------------------------------------------------------ guided tour (screenshots on a test machine, LUMEN_TOUR only)
const sleep = ms => new Promise(r => setTimeout(r, ms));
async function waitImgs(ms = 8000) {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    const imgs = [...document.querySelectorAll('#view img, #rail img, #ambient img')].filter(i => i.getBoundingClientRect().top < innerHeight);
    if (imgs.every(i => i.complete)) break;
    await sleep(250);
  }
  await sleep(900);
}
async function runTour() {
  const shot = async (name, wait = 0) => { if (wait) await sleep(wait); await waitImgs(); api.TourLog('shot ' + name); await api.TourShot(name); };
  const step = async (name, fn, wait) => { try { await fn(); await shot(name, wait); } catch (e) { api.TourLog('ERR ' + name + ': ' + (e && e.stack || e)); } };
  window.addEventListener('error', e => api.TourLog('JS ' + e.message + ' @' + e.lineno));
  await sleep(4000);
  for (let i = 0; i < 40 && !S.games.length; i++) { setState(await api.GetState()); render(); await sleep(500); }
  api.TourLog('games ' + S.games.length);
  // warm the art cache: library first, then wait for downloads
  goView('library'); await sleep(12000); goView('home'); await sleep(4000);
  const id = n => (S.games.find(g => g.display === n) || S.games[0] || {}).id;
  await step('01-accueil', () => goView('home'), 1500);
  await step('02-bibliotheque', () => goView('library'), 1500);
  await step('03-bibliotheque-defilee', () => { $('#view .page').scrollTop = 520; }, 800);
  await step('04-recherche', () => { const q = $('#q'); q.value = 're'; q.dispatchEvent(new Event('input', { bubbles: true })); }, 800);
  S.q = '';
  await step('05-jeu-elden-ring', () => goView('game', { id: id('ELDEN RING') }), 1500);
  await step('06-jeu-hades-2', () => goView('game', { id: id('Hades II') }), 1500);
  await step('07-jeu-cyberpunk', () => goView('game', { id: id('Cyberpunk 2077') }), 1500);
  await step('08-menu-clic-droit', async () => { goView('library'); await sleep(1500); const c = $('#grid [data-id]'); const r = c.getBoundingClientRect(); showMenu(c.dataset.id, r.left + r.width * .6, r.top + 60); }, 600);
  $('#ctx').classList.remove('on'); $('#ctx').style.display = '';
  await step('09-statistiques', () => goView('hub', { tab: 'stats' }), 1500);
  await step('10-statistiques-bas', () => { $('#view .page').scrollTop = 99999; }, 800);
  await step('11-captures', () => goView('hub', { tab: 'captures' }), 1500);
  await step('12-jeux-locaux', () => goView('hub', { tab: 'local' }), 1500);
  await step('13-moniteur', async () => { MON.tab = 'overview'; goView('monitor'); await sleep(9000); }, 0);
  await step('14-moniteur-programmes', async () => { switchMonTab('processes'); await sleep(6000); }, 0);
  await step('15-moniteur-programmes-bas', () => { $('#view .page').scrollTop = 700; }, 800);
  await step('16-moniteur-demarrage', async () => { switchMonTab('startup'); await sleep(3000); }, 0);
  await step('17-moniteur-nettoyage', async () => { switchMonTab('cleanup'); await sleep(8000); }, 0);
  await step('18-performance', async () => { goView('hub', { tab: 'performance' }); await sleep(4000); }, 0);
  await step('19-apparence', () => goView('hub', { tab: 'appearance' }), 1200);
  await step('20-systeme', () => goView('hub', { tab: 'system' }), 1200);
  await step('21-mode-performance', async () => { await saveSettings({ perfMode: true }); goView('home'); }, 1500);
  await step('22-mode-performance-biblio', () => goView('library'), 1200);
  await saveSettings({ perfMode: false });
  await step('23-couleur-verte', async () => { await saveSettings({ accent: '#22c55e' }); goView('game', { id: id('Hollow Knight') }); }, 1500);
  await step('24-couleur-rose-grandes-jaquettes', async () => { await saveSettings({ accent: '#ec4899', cardSize: 'l' }); goView('library'); }, 1500);
  await step('25-petites-jaquettes', async () => { await saveSettings({ accent: '#38bdf8', cardSize: 's' }); goView('library'); }, 1500);
  await saveSettings({ accent: '#8b5cf6', cardSize: 'm' });
  await step('26-clips-legers', async () => { goView('clips'); await sleep(1500); api.TourLog('clips avant ' + JSON.stringify(await api.GetClips())); await api.CompressAllClips(); await sleep(7000); }, 0);
  for (let i = 0; i < 300; i++) { const st = await api.GetClips(); if (!st.bulkActive && !st.current && !st.queue) break; await sleep(1000); }
  await step('27-clips-termine', async () => { await clipsTick(); }, 1500);
  api.TourLog('clips après ' + JSON.stringify(await api.GetClips()));
  await step('28-captures-raccourci', () => goView('hub', { tab: 'captures' }), 1500);
  await step('29-dialogue', () => { dialog('Renommer', 'Nouveau nom affiché pour ce jeu :', { input: 'Baldur\'s Gate 3', ok: 'Renommer' }); }, 800);
  $('#modal').classList.remove('on');
  goView('home');
  api.TourLog('done'); api.TourDone();
}

// ------------------------------------------------------------------ browser preview (not used in the app)
function mockArt(g, kind) {
  if (!g.steamAppId) return 'data:,';
  const f = { cover: 'library_600x900.jpg', hero: 'library_hero.jpg', logo: 'logo.png', blur: 'library_hero.jpg' }[kind];
  return `https://shared.cloudflare.steamstatic.com/store_item_assets/steam/apps/${g.steamAppId}/${f}`;
}
let mk = { cpu: 22, gpu: 60, t: 62 };
function mockStats() {
  const w = (v, a, lo, hi) => Math.max(lo, Math.min(hi, v + (Math.random() - .5) * a));
  mk = { cpu: w(mk.cpu, 14, 4, 95), gpu: w(mk.gpu, 16, 10, 99), t: w(mk.t, 3, 45, 84) };
  return { cpu: mk.cpu, cpuFreq: 4.4 + Math.random() * .3, cpuName: 'AMD Ryzen 7 5800X3D 8-Core Processor', threads: 16, ramTotal: 34e9, ramUsed: 19.6e9 + Math.random() * 3e8,
    gpus: [{ name: 'NVIDIA GeForce RTX 4070', temp: Math.round(mk.t), util: mk.gpu, memUsed: 7.1e9, memTotal: 12.8e9, fan: 46, power: 140 + mk.gpu, clock: 2610 }], gpuUtil: mk.gpu, vramUsed: 7.1e9,
    temps: [{ label: 'Capteur carte mère', c: 41 + Math.random() }], disks: [{ root: 'C:', label: 'Windows', total: 1e12, free: 2.1e11 }, { root: 'D:', label: 'Jeux', total: 2e12, free: 1.3e11 }],
    netDown: 1.2e6 * Math.random() * 5, netUp: 2e5 * Math.random(), uptime: 3 * 86400 + 5 * 3600, os: 'Windows 11 Famille 24H2', procs: 287 };
}
function mockProcs() {
  const r = (n, exe, kind, ram, cpu, tip, o = {}) => ({ key: exe, name: n, exe, path: '', pids: Array(o.n || 1).fill(1), ram, cpu: cpu * (0.7 + Math.random() * .6), windowed: !!o.w, kind, tip, killable: !['system', 'self'].includes(kind), suggest: !!o.s });
  return [
    r('Overwatch', 'overwatch.exe', 'game', 3.9e9, 31, 'Jeu en cours', { w: 1 }), r('Google Chrome', 'chrome.exe', 'browser', 1.84e9, 4, 'Navigateur — ferme-le si tu n\'en as pas besoin pendant le jeu', { w: 1, n: 23 }),
    r('Discord', 'discord.exe', 'app', 6.2e8, 1.2, 'Application ouverte', { w: 1, n: 6 }), r('Microsoft Teams', 'teams', 'bloat', 5.4e8, .4, 'Microsoft Teams en arrière-plan — inutile pendant le jeu', { s: 1, n: 4 }),
    r('Epic Games Launcher', 'epic', 'launcher', 4.1e8, .8, 'Launcher en arrière-plan — il se relance tout seul quand tu lances un de ses jeux', { s: 1, n: 3 }),
    r('OneDrive', 'onedrive', 'bloat', 2.3e8, .3, 'Synchronisation OneDrive — inutile pendant le jeu', { s: 1 }), r('Steam', 'steam', 'launcher', 3.6e8, .6, 'Launcher de jeux', { n: 7 }),
    r('Adobe Creative Cloud', 'creative cloud.exe', 'bloat', 3.1e8, .2, 'Adobe Creative Cloud — inutile pendant le jeu', { s: 1, n: 5 }), r('Spotify', 'spotify.exe', 'app', 2.9e8, .7, 'Application ouverte', { w: 1, n: 5 }),
    r('Widgets Windows', 'widgets', 'bloat', 1.4e8, 0, 'Widgets Windows — inutile pendant le jeu', { s: 1, n: 2 }), r('NVIDIA Container', 'nvcontainer.exe', 'driver', 1.1e8, .2, 'Pilote / utilitaire matériel — mieux vaut le laisser', { n: 3 }),
    r('Lumen', 'lumen', 'self', 9.6e7, .3, "C'est moi !", { w: 1, n: 5 }), r('Antimalware Service Executable', 'msmpeng.exe', 'system', 2.4e8, 1.1, 'Processus Windows — nécessaire'),
    r('Explorateur Windows', 'explorer.exe', 'system', 1.6e8, .4, 'Processus Windows — nécessaire', { w: 1 }), r('Razer Synapse', 'razer synapse 3.exe', 'background', 2.0e8, .1, 'Tourne en arrière-plan sans fenêtre', { n: 2 }),
  ];
}
function mockClips() {
  const t = Math.floor(Date.now() / 1000), V = 'C:\\Users\\toi\\Videos\\';
  const f = (rel, label, exists = true, extra = false) => ({ path: V + rel, label, exists, extra });
  const recent = [['VALORANT_12-10-2026_21-14-07.mp4', 248e6, 27e6], ['Apex Legends 2026.12.10 - 20.51.33.02.mp4', 512e6, 61e6], ['Fortnite_clutch.mp4', 23.7e6, 2.7e6], ['Overwatch 2 Replay 2026.12.09.mp4', 331e6, 44e6], ['R.E.P.O._fail.mp4', 88e6, 11e6], ['Clip_discord.mp4', 7.9e6, 7.9e6, 'light']].map(([name, before, after, note], i) => ({ name, before, after, at: t - 600 - i * 5400, enc: 'AV1 · NVIDIA', note: note || '' }));
  return { ffmpeg: 'C:\\ffmpeg\\bin\\ffmpeg.exe', encoder: 'av1_nvenc', encLabel: 'AV1 · NVIDIA', queue: 21, paused: '', current: { name: 'VALORANT_12-09-2026_23-02-41.mp4', pct: 63 }, bulkActive: true, bulkTotal: 37, bulkDone: 15, bulkSaved: 4.6e9, saved: 18.3e9, count: 142, lastError: '', recent,
    folders: [f('Overwolf\\Outplayed', 'Outplayed'), f('NVIDIA', 'NVIDIA'), f('Medal', 'Medal'), f('SteelSeries Moments', 'SteelSeries Moments', false), f('Discord Clips', 'Discord'), f('Captures', 'Captures Windows'), { path: 'D:\\Clips', label: 'Clips', exists: true, extra: true }] };
}
function makeMock() {
  const list = [
    [2357570, 'Overwatch 2', 'steam', 52e9], [1091500, 'Cyberpunk 2077', 'steam', 70e9], [1551360, 'Forza Horizon 5', 'steam', 110e9],
    [1172470, 'Apex Legends', 'steam', 75e9], [632470, 'Disco Elysium', 'steam', 20e9], [431960, 'Wallpaper Engine', 'steam', 1e9],
    [1888930, 'The Last of Us Part I', 'steam', 79e9], [3241660, 'R.E.P.O.', 'steam', 1.2e9], [3527290, 'PEAK', 'steam', 2e9],
    [648800, 'Raft', 'steam', 8e9], [1245620, 'ELDEN RING', 'steam', 60e9], [1086940, "Baldur's Gate 3", 'steam', 122e9],
    [1145350, 'Hades II', 'steam', 10e9], [367520, 'Hollow Knight', 'steam', 9e9], [730, 'Counter-Strike 2', 'steam', 33e9],
    [381210, 'Dead by Daylight', 'steam', 50e9], [0, 'Fortnite', 'epic', 90e9], [0, 'VALORANT', 'riot', 45e9],
    [0, 'League of Legends', 'riot', 25e9], [0, 'Roblox', 'roblox', 0], [0, 'Minecraft', 'minecraft', 0], [252950, 'Rocket League', 'epic', 25e9],
  ];
  const t = Math.floor(Date.now() / 1000);
  const games = list.map(([id, name, source, size], i) => ({ id: source + ':' + (id || name), name, display: name, source, size, steamAppId: id, playtime: 0, lastPlayed: 0, favorite: i % 5 === 0, hidden: false, artV: 0 }));
  const sessions = [];
  let seed = 7; const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
  for (let d = 70; d >= 0; d--) {
    const n = rnd() < .25 ? 0 : 1 + Math.floor(rnd() * 3);
    for (let k = 0; k < n; k++) {
      const g = games[Math.floor(Math.pow(rnd(), 2) * games.length)];
      const start = t - d * 86400 - Math.floor(rnd() * 12 * 3600) - 3 * 3600;
      const dur = 900 + Math.floor(rnd() * 3 * 3600);
      if (start + dur < t) sessions.push({ g: g.id, s: start, e: start + dur });
    }
  }
  sessions.sort((a, b) => a.s - b.s);
  for (const s of sessions) { const g = games.find(x => x.id === s.g); g.playtime += s.e - s.s; g.lastPlayed = Math.max(g.lastPlayed, s.e); }
  games[3].playtime += 400 * 3600;
  const settings = { clipsAuto: true, clipQuality: 'balanced', clipKeepOriginals: false, clipFolders: [], perfMode: false, animations: true, blur: true, ambient: true, ambientStrength: 70, accent: '#8b5cf6', cardSize: 'm', minimizeOnLaunch: true, trimOnLaunch: true, lowerSelf: true, pollSeconds: 5, onlineArt: true, steamGridDbKey: '' };
  const state = { games, sessions, settings, running: { [games[0].id]: t - 2520 }, platform: 'mock', version: '1.0.0', dataDir: 'C:\\Users\\toi\\AppData\\Roaming\\Lumen',
    sources: [['steam', 'Steam', 16], ['epic', 'Epic Games', 2], ['riot', 'Riot Games', 2], ['roblox', 'Roblox', 1], ['battlenet', 'Battle.net', 0], ['gog', 'GOG Galaxy', 0], ['ubisoft', 'Ubisoft Connect', 0], ['minecraft', 'Minecraft', 1]].map(([id, name, count]) => ({ id, name, count, found: count > 0, path: '' })) };
  const ok = async v => v;
  return {
    GetState: () => ok(state), Rescan: () => ok(state), Launch: () => ok(''), ToggleFavorite: async id => { const g = games.find(x => x.id === id); g.favorite = !g.favorite; return g.favorite; },
    SetHidden: ok, Rename: ok, AddGame: () => ok(''), RemoveGame: ok, ChooseArt: () => ok(false), ResetArt: ok, OpenGameFolder: () => ok(''), OpenSourceFolder: ok,
    SaveSettings: async s => s, GetPerf: () => ok({ launcherBytes: 96e6, processes: 5, sysTotal: 17e9, sysAvail: 7.4e9, sysLoad: 56, boosted: false }),
    FreeLauncherRAM: () => ok(42e6), BoostRAM: () => ok(812e6), OpenURL: ok, OpenDataFolder: ok, ClearArtCache: ok, ResetStats: ok,
    GetSysStats: () => ok(mockStats()), GetProcesses: () => ok(mockProcs()), KillProcess: () => ok({ closed: 1, freed: 3e8 }), KillSuggested: () => ok({ closed: 4, freed: 1.6e9 }), RevealProcess: ok,
    GetStartupItems: () => ok([['Discord', 'Discord', 1], ['Steam', 'Steam', 1], ['Microsoft OneDrive', 'OneDrive', 1], ['Spotify', 'Spotify', 0], ['Microsoft Teams', 'com.squirrel.Teams.Teams', 1], ['Epic Games Launcher', 'EpicGamesLauncher', 1], ['NVIDIA Broadcast', 'NvBroadcast', 0]].map(([name, entry, en], i) => ({ id: 'hkcu|' + entry, name, entry, command: `"C:\\Users\\toi\\AppData\\Local\\${entry}\\${entry}.exe" --processStart --minimized`, path: '', location: i % 3 ? 'Utilisateur' : 'Tous les utilisateurs', enabled: !!en }))),
    SetStartupItem: () => ok(''), GetCleanup: () => ok([{ id: 'temp', name: 'Fichiers temporaires', desc: 'Fichiers laissés par Windows et les programmes (plus d\'une heure).', size: 3.4e9, count: 18234 }, { id: 'recycle', name: 'Corbeille', desc: 'Vide la corbeille de tous les disques.', size: 1.2e9, count: 41 }, { id: 'crash', name: 'Rapports de plantage', desc: 'Rapports d\'erreurs Windows et fichiers de crash des jeux.', size: 6.1e8, count: 87 }, { id: 'dx', name: 'Cache des shaders', desc: 'À vider seulement si un jeu a des bugs graphiques : il sera reconstruit.', size: 2.2e9, count: 902 }]), Clean: () => ok(1.2e9),
    GetClips: () => ok(mockClips()), CompressAllClips: () => ok(37), CancelClips: ok, AddClipFolder: () => ok(''), RemoveClipFolder: ok, OpenClipFolder: ok, RetryFFmpeg: () => ok(mockClips()),
    ListCaptures: () => ok([]), OpenCapture: ok, RevealCapture: ok, OpenCaptureFolder: ok,
  };
}
