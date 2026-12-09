// Texas Hold'em – Frontend (H8). Spricht ausschließlich mit der Backend-API (H7).
'use strict';

// Einzige Stelle für die Backend-Adresse.
const API_BASE = 'http://localhost:8080';

const RANKS = ['A', 'K', 'Q', 'J', 'T', '9', '8', '7', '6', '5', '4', '3', '2'];
const SUITS = ['S', 'H', 'D', 'C'];
const SUIT_SYMBOL = { S: '♠', H: '♥', D: '♦', C: '♣' };
const HAND_NAMES = {
  HIGHCARD: 'High Card', ONEPAIR: 'Ein Paar', TWOPAIRS: 'Zwei Paare', THREEOFAKIND: 'Drilling',
  STRAIGHT: 'Straße', FLUSH: 'Flush', FULLHOUSE: 'Full House', POKER: 'Poker',
  STRAIGHTFLUSH: 'Straight Flush', ROYALFLUSH: 'Royal Flush', NOTVALID: 'ungültig',
};
const LIMIT = { player: 2, talon: 5 };
const pct = new Intl.NumberFormat('de-DE', { style: 'percent', minimumFractionDigits: 1, maximumFractionDigits: 1 });

const state = { player: [], talon: [], zone: 'player', players: 2 };
let requestNo = 0;
let debounceTimer;

const $ = (id) => document.getElementById(id);
const isRed = (code) => code[1] === 'H' || code[1] === 'D';
const rankLabel = (r) => (r === 'T' ? '10' : r);

// ---------- API ----------
async function post(path, body) {
  const res = await fetch(API_BASE + path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `Fehler ${res.status}`);
  return data;
}

function setApiStatus(ok) {
  const el = $('apiStatus');
  el.textContent = ok ? 'Backend verbunden' : 'Backend nicht erreichbar';
  el.className = 'api-status ' + (ok ? 'ok' : 'err');
}

// ---------- Rendering ----------
function cardEl(code) {
  const el = document.createElement('div');
  el.className = 'pcard' + (isRed(code) ? ' red' : '');
  el.dataset.code = code;
  el.innerHTML = `<span>${rankLabel(code[0])}</span><span class="suit">${SUIT_SYMBOL[code[1]]}</span>`;
  el.title = code;
  return el;
}

function renderSlots(zone) {
  const box = $(zone + 'Slots');
  box.replaceChildren();
  for (let i = 0; i < LIMIT[zone]; i++) {
    const code = state[zone][i];
    if (code) {
      const el = cardEl(code);
      el.title = 'Klicken zum Entfernen';
      el.addEventListener('click', (e) => { e.stopPropagation(); removeCard(zone, code); });
      box.append(el);
    } else {
      const slot = document.createElement('div');
      slot.className = 'slot';
      box.append(slot);
    }
  }
}

function renderDeck() {
  const used = new Set([...state.player, ...state.talon]);
  for (const el of $('deck').children) el.classList.toggle('used', used.has(el.dataset.code));
}

function render() {
  renderSlots('player');
  renderSlots('talon');
  renderDeck();
  document.querySelectorAll('.zone').forEach((z) => z.classList.toggle('active', z.dataset.zone === state.zone));
  $('players').value = state.players;
  $('pickHint').textContent = state.zone === 'player' ? '→ Meine Karten' : '→ Talon';
}

function miniCards(codes) {
  return codes.map((c) => `<span class="${isRed(c) ? 'red' : ''}">${rankLabel(c[0])}${SUIT_SYMBOL[c[1]]}</span>`).join('');
}

// ---------- Aktionen ----------
function addCard(code) {
  if (state.player.includes(code) || state.talon.includes(code)) return;
  let zone = state.zone;
  if (state[zone].length >= LIMIT[zone]) zone = zone === 'player' ? 'talon' : 'player';
  if (state[zone].length >= LIMIT[zone]) return toast('Alle Plätze belegt – Karte entfernen oder zurücksetzen.');
  state[zone].push(code);
  if (zone === 'player' && state.player.length === LIMIT.player) state.zone = 'talon';
  changed();
}

function removeCard(zone, code) {
  state[zone] = state[zone].filter((c) => c !== code);
  state.zone = zone;
  changed();
}

function shuffledRest() {
  const used = new Set([...state.player, ...state.talon]);
  const rest = [];
  for (const s of SUITS) for (const r of RANKS) if (!used.has(r + s)) rest.push(r + s);
  for (let i = rest.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [rest[i], rest[j]] = [rest[j], rest[i]];
  }
  return rest;
}

function deal() {
  state.player = [];
  state.talon = [];
  const rest = shuffledRest();
  state.player = rest.slice(0, 2);
  state.talon = rest.slice(2, 5);
  state.zone = 'talon';
  changed();
}

// Nächste Straße aufdecken: Preflop → Flop (3) → Turn → River.
function nextCard() {
  const rest = shuffledRest();
  if (state.player.length < 2) state.player.push(...rest.splice(0, 2 - state.player.length));
  else if (state.talon.length < 3) state.talon.push(...rest.splice(0, 3 - state.talon.length));
  else if (state.talon.length < 5) state.talon.push(rest[0]);
  else return toast('River liegt bereits – Zurücksetzen für ein neues Spiel.');
  changed();
}

function reset() {
  state.player = [];
  state.talon = [];
  state.zone = 'player';
  changed();
}

function setPlayers(n) {
  state.players = Math.min(10, Math.max(2, Number(n) || 2));
  changed();
}

function changed() {
  render();
  clearTimeout(debounceTimer);
  debounceTimer = setTimeout(calculate, 150);
}

// ---------- Berechnung über das Backend ----------
async function calculate() {
  const no = ++requestNo;
  const all = [...state.player, ...state.talon];
  const canEval = all.length >= 5;
  const canProb = state.player.length === 2 && [0, 3, 4, 5].includes(state.talon.length);

  $('winProb').closest('.tile').classList.toggle('busy', canProb);
  if (!canProb) {
    $('winProb').textContent = '–';
    $('winProbSub').textContent = state.player.length < 2
      ? '2 eigene Karten wählen'
      : 'Talon braucht 0, 3, 4 oder 5 Karten';
  }
  if (!canEval) {
    $('handVal').textContent = '–';
    $('bestCards').textContent = 'ab 5 Karten';
    $('variants').textContent = '–';
    $('variantsSub').textContent = 'ohne / mit 2-dim. Array';
  }

  try {
    const [ev, wp] = await Promise.all([
      canEval ? post('/api/evaluate', { cards: all }) : null,
      canProb ? post('/api/winprob', { playerCards: state.player, talon: state.talon, noOfPlayers: state.players }) : null,
    ]);
    if (no !== requestNo) return; // veraltete Antwort
    setApiStatus(true);
    if (ev) {
      $('handVal').textContent = HAND_NAMES[ev.handVal] || ev.handVal;
      $('bestCards').innerHTML = miniCards(ev.best);
      $('variants').textContent = `${ev.variantA} / ${ev.variantB}`;
      $('variantsSub').textContent = ev.variantA === ev.variantB ? '✓ beide Varianten gleich' : '✗ Varianten uneinig!';
    }
    if (wp) {
      $('winProb').textContent = pct.format(wp.winProb);
      $('winProbSub').textContent = `gegen ${state.players - 1} Gegner · 100 000 Simulationen`;
    }
  } catch (err) {
    if (no !== requestNo) return;
    if (err instanceof TypeError) setApiStatus(false);
    toast(err instanceof TypeError ? `Backend unter ${API_BASE} nicht erreichbar.` : err.message, true);
  } finally {
    if (no === requestNo) $('winProb').closest('.tile').classList.remove('busy');
  }
}

// ---------- Toast ----------
let toastTimer;
function toast(msg, isError = false) {
  const el = $('toast');
  el.textContent = msg;
  el.className = 'toast show' + (isError ? ' error' : '');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { el.className = 'toast'; }, 3500);
}

// ---------- Start ----------
function init() {
  const deck = $('deck');
  for (const s of SUITS) {
    for (const r of RANKS) {
      const el = cardEl(r + s);
      el.addEventListener('click', () => { if (!el.classList.contains('used')) addCard(el.dataset.code); });
      deck.append(el);
    }
  }
  document.querySelectorAll('.zone').forEach((z) =>
    z.addEventListener('click', () => { state.zone = z.dataset.zone; render(); }));
  $('playersMinus').addEventListener('click', () => setPlayers(state.players - 1));
  $('playersPlus').addEventListener('click', () => setPlayers(state.players + 1));
  $('players').addEventListener('change', (e) => setPlayers(e.target.value));
  $('dealBtn').addEventListener('click', deal);
  $('nextBtn').addEventListener('click', nextCard);
  $('resetBtn').addEventListener('click', reset);

  render();
  // Verbindung prüfen (absichtlich ungültige Anfrage → 400 heißt: Backend läuft).
  fetch(API_BASE + '/api/evaluate', { method: 'POST', body: '{}' })
    .then(() => setApiStatus(true))
    .catch(() => setApiStatus(false));
}

init();
