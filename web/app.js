/* MeshThing kiosk UI — vanilla JS, no build step.
 * Talks to the local daemon over SSE (/api/events) and JSON (/api/*).
 */
(() => {
  'use strict';

  const $ = (id) => document.getElementById(id);
  const els = {
    linkBadge: $('linkBadge'), linkText: $('linkText'), meInfo: $('meInfo'), clock: $('clock'),
    battInfo: $('battInfo'), battFill: $('battFill'), battText: $('battText'),
    viewChats: $('view-chats'), viewNodes: $('view-nodes'), viewRadio: $('view-radio'), viewSettings: $('view-settings'),
    threads: $('threads'), threadHead: $('threadHead'), messages: $('messages'),
    composerBox: $('composerBox'), charCount: $('charCount'), sendBtn: $('sendBtn'), composerInput: $('composerInput'),
    nodesList: $('nodesList'), nodeDetail: $('nodeDetail'), nodesSortBtn: $('nodesSortBtn'),
    nodesFilterBtn: $('nodesFilterBtn'), nodesFilterModal: $('nodesFilterModal'), nodesTitle: $('nodesTitle'),
    nodesPane: $('nodesPane'), nodesMapBtn: $('nodesMapBtn'), mapPane: $('mapPane'), mapCanvas: $('mapCanvas'),
    mapTitle: $('mapTitle'), mapZoomOutBtn: $('mapZoomOutBtn'), mapZoomInBtn: $('mapZoomInBtn'),
    mapFitBtn: $('mapFitBtn'), mapListBtn: $('mapListBtn'), mapFoot: $('mapFoot'),
    mapCoverageBtn: $('mapCoverageBtn'), mapCoverageLegend: $('mapCoverageLegend'),
    mapWaypointsBtn: $('mapWaypointsBtn'), mapHiddenWaypointsBtn: $('mapHiddenWaypointsBtn'), mapWaypointListBtn: $('mapWaypointListBtn'),
    radioConnStatus: $('radioConnStatus'), radioBleControls: $('radioBleControls'), radioMockNote: $('radioMockNote'),
    radioNodeInfo: $('radioNodeInfo'), addrInput: $('addrInput'), pinInput: $('pinInput'),
    scanBtn: $('scanBtn'), connectBtn: $('connectBtn'), disconnectBtn: $('disconnectBtn'),
    scanMsg: $('scanMsg'), scanResults: $('scanResults'),
    tabStatus: $('tabStatus'), tabs: Array.from(document.querySelectorAll('.tab')),
    keyboard: $('keyboard'), kbDraft: $('kbDraft'), kbCount: $('kbCount'), kbAction: $('kbAction'),
    kbClose: $('kbClose'), kbSuggest: $('kbSuggest'), kbRows: $('kbRows'), toast: $('toast'),
    displayUnsupported: $('displayUnsupported'), displayControls: $('displayControls'),
    autoBrightnessBtn: $('autoBrightnessBtn'), ambientInfo: $('ambientInfo'),
    brightnessSlider: $('brightnessSlider'), brightnessDown: $('brightnessDown'), brightnessUp: $('brightnessUp'),
    brightnessValue: $('brightnessValue'), brightnessMode: $('brightnessMode'),
    settingsSystemInfo: $('settingsSystemInfo'),
    forgetNodeBtn: $('forgetNodeBtn'), clearHistoryBtn: $('clearHistoryBtn'), rebootBtn: $('rebootBtn'),
    restartBtBtn: $('restartBtBtn'), reloadUiBtn: $('reloadUiBtn'), factoryResetBtn: $('factoryResetBtn'),
    settingsHint: $('settingsHint'), settingsScroll: $('settingsScroll'), nodeSettingsHost: $('nodeSettingsHost'),
    settingsSearchInput: $('settingsSearchInput'), settingsSearchClearBtn: $('settingsSearchClearBtn'), settingsSearchEmpty: $('settingsSearchEmpty'),
    settingsMenuCard: $('settingsMenuCard'), settingsNodeMenu: $('settingsNodeMenu'),
    settingsSubhead: $('settingsSubhead'), settingsSubheadTitle: $('settingsSubheadTitle'), settingsBackBtn: $('settingsBackBtn'),
    chatsBadge: $('chatsBadge'),
    prefScreenTimeout: $('prefScreenTimeout'), prefSleepTimeout: $('prefSleepTimeout'),
    prefWakeOnMessage: $('prefWakeOnMessage'), prefTheme: $('prefTheme'),
    prefClockFormat: $('prefClockFormat'),
    prefUtcOffset: $('prefUtcOffset'), prefKnobReverse: $('prefKnobReverse'),
    prefFontScale: $('prefFontScale'), prefHistoryLimit: $('prefHistoryLimit'),
    prefAutoConnect: $('prefAutoConnect'), prefShowMetadata: $('prefShowMetadata'),
    prefCompactChat: $('prefCompactChat'),
    channelModal: $('channelModal'),
    pickerOverlay: $('pickerOverlay'), pickerTitle: $('pickerTitle'),
    pickerList: $('pickerList'), pickerClose: $('pickerClose'),
    msgMenuOverlay: $('msgMenuOverlay'), msgMenuPreview: $('msgMenuPreview'),
    msgMenuReactions: $('msgMenuReactions'), msgMenuReplyBtn: $('msgMenuReplyBtn'),
    msgMenuCloseBtn: $('msgMenuCloseBtn'),
    replyBar: $('replyBar'), replyBarRef: $('replyBarRef'), replyCancelBtn: $('replyCancelBtn'),
    kbReply: $('kbReply'), kbReplyText: $('kbReplyText'), kbReplyCancelBtn: $('kbReplyCancelBtn'),
    composerQuickBtn: $('composerQuickBtn'), nodesTopologyBtn: $('nodesTopologyBtn'),
    mapWaypointBtn: $('mapWaypointBtn'), msgMenuResendBtn: $('msgMenuResendBtn'),
    prefWakeMode: $('prefWakeMode'), prefWakeKeepLocked: $('prefWakeKeepLocked'),
    prefQuietHours: $('prefQuietHours'), prefQuietStart: $('prefQuietStart'), prefQuietEnd: $('prefQuietEnd'),
    prefQuickRepliesBtn: $('prefQuickRepliesBtn'), prefQuickRepliesLabel: $('prefQuickRepliesLabel'),
    lockBanner: $('lockBanner'), lockBannerText: $('lockBannerText'),
    quickRepliesModal: $('quickRepliesModal'), topologyModal: $('topologyModal'),
    waypointModal: $('waypointModal'), waypointListModal: $('waypointListModal'), channelDetailModal: $('channelDetailModal'),
    channelShareModal: $('channelShareModal'), infoModal: $('infoModal'), storageModal: $('storageModal'), remoteAdminModal: $('remoteAdminModal'), adminSetupModal: $('adminSetupModal'), adminSetupStartBtn: $('adminSetupStartBtn'), nodeBackupModal: $('nodeBackupModal'), backupCreateBtn: $('backupCreateBtn'), backupRestoreBtn: $('backupRestoreBtn'), backupStatus: $('backupStatus'),
    searchOverlay: $('searchOverlay'), searchInput: $('searchInput'),
    searchSummary: $('searchSummary'), searchResults: $('searchResults'), searchCloseBtn: $('searchCloseBtn'),
    gameOverlay: $('gameOverlay'), gameCanvas: $('gameCanvas'), gameBest: $('gameBest'),
    gameScore: $('gameScore'), gameLives: $('gameLives'), gameElapsed: $('gameElapsed'), gameCombo: $('gameCombo'), gameMsg: $('gameMsg'),
    gameBoardList: $('gameBoardList'), gameSortScoreBtn: $('gameSortScoreBtn'), gameSortTimeBtn: $('gameSortTimeBtn'),
    gameStartBtn: $('gameStartBtn'), gameExitBtn: $('gameExitBtn'), gameFireBtn: $('gameFireBtn'),
    gameLeftBtn: $('gameLeftBtn'), gameRightBtn: $('gameRightBtn'),
  };

  const DEFAULT_PREFS = {
    screen_timeout_secs: 0,
    sleep_timeout_secs: 0,
    wake_on_message: true,
    theme: 'forest',
    clock_format: '24h',
    utc_offset_minutes: 0,
    history_limit: 1000,
    auto_connect: true,
    knob_reverse: false,
    show_metadata: true,
    compact_chat: false,
    font_scale: 'normal',
    nodes_sort: 'recent',
    nodes_heard_secs: 0,
    nodes_direct_only: false,
    nodes_hide_mqtt: false,
    favorite_nodes: [],
    ignored_nodes: [],
    muted_channels: [],
    wake_mode: 'all',
    wake_keep_locked: false,
    quiet_hours_enabled: false,
    quiet_start_min: 22 * 60,
    quiet_end_min: 7 * 60,
    canned_messages: ['On my way', 'Copy that', 'At camp', 'Standing by', 'Need help'],
  };

  let nodesCache = null;
  let nodesCacheAt = 0;

  let state = {
    mode: 'ble', link: 'disconnected', link_error: '', target_addr: '',
    my_node_num: 0, firmware: '', region: '', modem_preset: '', hop_limit: 3, role: '',
    channels: [{ index: 0, name: 'Primary', role: 'primary', primary: true }],
    nodes: [], messages: [], max_message_bytes: 233,
  };

  const ui = {
    tab: 'chats',
    autoRadioChecked: false,
    thread: null,        // "ch:<index>" or "dm:<nodeNum>"
    threadIdx: 0,
    nodeIdx: 0,
    nodeSig: '',
    nodeRenderedIdx: -1,
    nodesWindowKey: '',
    nodesScrollPending: false,
    radioSel: 0,
    extraDmPeers: new Set(),
    composerDraft: '',
    replyTo: null,
    msgMenu: null,
    addrInput: '',
    pinInput: '123456',
    scanDevices: [],
    scanTotal: 0,
    scanFiltered: false,
    scanning: false,
    scanError: '',
    scanDone: false,
    autoScanned: false,
    stickBottom: true,
    lastThreadKey: null,
    kb: null,
    sending: false,
    settingsInfo: null,
    settingsTimer: null,
    confirmAction: null,
    confirmTimer: null,
    brightnessEditing: false,
    prefs: Object.assign({}, DEFAULT_PREFS),
    msgsSeeded: false,
    knownMsgIds: new Set(),
    unread: {},
    nodeDetail: null,
    nodeDetailReturnTab: null,
    unreadOnly: false,
    searchOpen: false,
    searchQuery: '',
    searchHighlightId: null,
    meshPingTaps: [],
    gameLeaderboardSort: 'score',
    game: null,
    drafts: {},
    telemetry: { nodes: {} },
    telemetrySaveTimer: null,
    topologyOpen: false,
    waypointModal: null,
    waypointListOpen: false,
    waypointDrop: false,
    waypointDraft: null,
    showWaypoints: (() => { try { return localStorage.getItem('meshthing.showWaypoints') !== '0'; } catch (e) { return true; } })(),
    channelShare: null,
    channelDetail: null,
    channelDetailTimer: null,
    quickRepliesOpen: false,
    nodeActionConfirm: '',
    nodeActionTimer: null,
    nodeActionBusy: false,
    remoteAdmin: null,
    adminSetup: null,
    nodeBackups: null,
    backupModalOpen: false,
    backupBusy: false,
    backupConfirmId: '',
    backupDeleteId: '',
    backupError: '',
    backupTimer: 0,
    channelModal: null,
    infoModal: null,
    storageModalOpen: false,
    settingsSearch: '',
    settingsPage: '',
    nodesFilterOpen: false,
    mapOpen: false,
    mapFitting: false,
    mapCam: null,
    mapHits: [],
    mapClusterHits: [],
    mapLabelCount: 0,
    mapLabelStats: { countries: 0, states: 0, cities: 0 },
    mapFocusNode: null,
    mapCoverage: false,
    clickGuardUntil: 0,
    picker: null,
    idle: false,
    asleep: false,
    buttonSleep: false,
    lockedUnread: 0,
    lockPreviewText: '',
    previewTimer: null,
    idleTimer: null,
    sleepTimer: null,
    nodeSettings: null,
    nodeSettingsKey: '',
    nodeSettingsLoading: false,
    nodeSettingsSeq: 0,
    settingsDirty: false,
  };

  /* ---------------- utilities ---------------- */

  const ESC_MAP = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
  const esc = (s) => String(s === undefined || s === null ? '' : s).replace(/[&<>"']/g, (c) => ESC_MAP[c]);

  // Wrap emoji sequences in a span so they use Noto Color Emoji without
  // changing the metrics/fallback of surrounding text.
  const EMOJI_SEQ = /([\u{1F000}-\u{1FAFF}\u{2600}-\u{27BF}\u{2B00}-\u{2BFF}\u{2300}-\u{23FF}\u{FE0F}\u{200D}\u{20E3}]+)/gu;
  function emojiHTML(text) {
    return esc(text).replace(EMOJI_SEQ, '<span class="emoji-glyph">$1</span>');
  }

  const MSG_REACTIONS = ['👍', '❤️', '😂', '😮', '😢', '🙏', '🎉', '🔥'];

  function previewText(text, max) {
    const s = String(text || '').replace(/\s+/g, ' ').trim();
    return s.length > max ? s.slice(0, max - 1) + '…' : s;
  }

  function reactionGroups(bySender) {
    const groups = [];
    const byEmoji = {};
    if (!bySender) return groups;
    const list = Object.values(bySender);
    for (let i = 0; i < list.length; i++) {
      const r = list[i];
      const em = String(r.text || '').trim();
      if (!em) continue;
      let g = byEmoji[em];
      if (!g) { g = { emoji: em, count: 0, mine: false }; byEmoji[em] = g; groups.push(g); }
      g.count++;
      if (r.mine || (state && r.from === state.my_node_num)) g.mine = true;
    }
    return groups;
  }
  const clamp = (v, lo, hi) => Math.max(lo, Math.min(hi, v));
  // Swallow the synthetic compatibility click that a touch browser may deliver
  // just after a pointer handler opens/replaces UI under the finger. A fresh
  // pointerdown clears the guard, so deliberate follow-up taps are immediate.
  function guardTap(ms) {
    ui.clickGuardUntil = Math.max(ui.clickGuardUntil || 0, Date.now() + (ms || 600));
  }
  const encoder = new TextEncoder();
  const byteLen = (s) => encoder.encode(s || '').length;
  const hexNum = (n) => ((Number(n) >>> 0).toString(16)).padStart(8, '0');
  const hue = (num) => ((Number(num) >>> 0) * 2654435761 >>> 0) % 360;
  const gapForMarker = (isSelf) => (isSelf ? 9 : 7);

  function normalizeMac(v) {
    const hex = String(v || '').toUpperCase().replace(/[^0-9A-F]/g, '').slice(0, 12);
    if (!hex) return '';
    const parts = hex.match(/.{1,2}/g) || [];
    return parts.join(':');
  }

  function two(n) { return n < 10 ? `0${n}` : String(n); }

  function utcOffsetMs() {
    return (Number(ui.prefs && ui.prefs.utc_offset_minutes) || 0) * 60000;
  }

  function formatClockDate(d) {
    const h24 = d.getUTCHours();
    const m = d.getUTCMinutes();
    if (ui.prefs && ui.prefs.clock_format === '12h') {
      const ap = h24 >= 12 ? 'PM' : 'AM';
      const h = h24 % 12 || 12;
      return `${h}:${two(m)} ${ap}`;
    }
    return `${two(h24)}:${two(m)}`;
  }

  function fmtTime(ts) {
    if (!ts) return '';
    return formatClockDate(new Date(ts * 1000 + utcOffsetMs()));
  }

  function channelName(index) {
    const ch = (state.channels || []).find((c) => c.index === index);
    return (ch && ch.name) || `Channel ${Number(index) + 1}`;
  }

  function relTime(ts) {
    if (!ts) return 'never';
    const diff = Math.floor(Date.now() / 1000) - ts;
    if (diff < -5) return 'just now';
    if (diff < 10) return 'now';
    if (diff < 60) return `${diff}s ago`;
    if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
    if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
    return `${Math.floor(diff / 86400)}d ago`;
  }

  const fmtSnr = (v) => `${v > 0 ? '+' : ''}${Number(v).toFixed(1)} dB`;

  function fmtBytes(bytes) {
    let n = Number(bytes) || 0;
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let i = 0;
    while (n >= 1024 && i < units.length - 1) { n /= 1024; i++; }
    const digits = i >= 3 ? 2 : (i === 2 ? 1 : 0);
    return `${n.toFixed(digits)} ${units[i]}`;
  }

  const nodeByNum = (num) => (state.nodes || []).find((n) => n.num === num) || null;
  const selfNode = () => (state.nodes || []).find((n) => n.is_self) || ((state.my_node_num && nodeByNum(state.my_node_num)) || null);
  const nodeLabel = (num) => {
    const n = nodeByNum(num);
    if (!n) return `!${hexNum(num)}`;
    return n.long_name || n.short_name || `!${hexNum(num)}`;
  };
  const shortLabel = (num) => {
    const n = nodeByNum(num);
    if (n && n.short_name) return n.short_name;
    return hexNum(num).slice(-4).toUpperCase();
  };

  /* ---------------- local favorites, alerts, drafts, geo ---------------- */

  function prefNumberSet(key) {
    const arr = (ui.prefs && ui.prefs[key]) || [];
    const out = new Set();
    for (let i = 0; i < arr.length; i++) out.add(Number(arr[i]));
    return out;
  }

  function isFavoriteNode(num) { return prefNumberSet('favorite_nodes').has(Number(num)); }
  function isIgnoredNode(num) { return prefNumberSet('ignored_nodes').has(Number(num)); }
  function isMutedChannel(index) { return prefNumberSet('muted_channels').has(Number(index)); }

  function togglePrefList(key, value) {
    const arr = ((ui.prefs && ui.prefs[key]) || []).map(Number).filter((v) => Number.isFinite(v) && v >= 0);
    const v = Number(value);
    if (!Number.isFinite(v) || (key !== 'muted_channels' && v <= 0)) return;
    const idx = arr.indexOf(v);
    if (idx >= 0) arr.splice(idx, 1);
    else arr.push(v);
    const patch = {};
    patch[key] = arr;
    return savePrefs(patch);
  }

  function messageThreadKey(m) {
    if (!m) return '';
    if (m.direct) return `dm:${m.mine ? m.to : m.from}`;
    return `ch:${m.channel}`;
  }

  function isSilentMessage(m) {
    if (!m) return true;
    if (isIgnoredNode(m.from)) return true;
    if (!m.direct && isMutedChannel(m.channel)) return true;
    return false;
  }

  function nowLocalMinutes() {
    const d = new Date(Date.now() + utcOffsetMs());
    return d.getUTCHours() * 60 + d.getUTCMinutes();
  }

  function inQuietHours() {
    const p = ui.prefs || {};
    if (!p.quiet_hours_enabled) return false;
    const start = Number(p.quiet_start_min);
    const end = Number(p.quiet_end_min);
    if (!Number.isFinite(start) || !Number.isFinite(end) || start === end) return false;
    const cur = nowLocalMinutes();
    if (start < end) return cur >= start && cur < end;
    return cur >= start || cur < end;
  }

  function wakeMode() {
    const p = ui.prefs || {};
    if (p.wake_mode) return p.wake_mode;
    return p.wake_on_message === false ? 'none' : 'all';
  }

  function shouldWakeForMessage(m) {
    if (!m || isSilentMessage(m) || inQuietHours()) return false;
    const mode = wakeMode();
    if (mode === 'none') return false;
    if (mode === 'direct_favorites') return !!m.direct || isFavoriteNode(m.from);
    return true;
  }

  function saveDrafts() {
    try { localStorage.setItem('meshthing.drafts.v1', JSON.stringify(ui.drafts || {})); } catch (e) { /* ignore */ }
  }

  function loadDrafts() {
    let out = {};
    try {
      const raw = localStorage.getItem('meshthing.drafts.v1');
      if (raw) {
        const parsed = JSON.parse(raw);
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) out = parsed;
      }
    } catch (e) { out = {}; }
    ui.drafts = out;
  }

  function saveActiveDraft() {
    if (!ui.thread) return;
    const key = ui.thread;
    const text = ui.composerDraft || '';
    if (text) ui.drafts[key] = text;
    else delete ui.drafts[key];
    saveDrafts();
  }

  function loadThreadDraft(key) {
    ui.composerDraft = (key && ui.drafts && ui.drafts[key]) || '';
    if (els.composerInput) els.composerInput.value = ui.composerDraft;
  }

  function setActiveThread(key) {
    if (!key) return;
    if (ui.thread && ui.thread !== key) saveActiveDraft();
    const changed = ui.thread !== key;
    ui.thread = key;
    if (ui.unread[key]) delete ui.unread[key];
    if (changed) loadThreadDraft(key);
    ui.stickBottom = true;
  }

  function nodeCoords(n) {
    if (!n || !nodeHasPosition(n)) return null;
    return { lat: Number(n.latitude), lon: Number(n.longitude) };
  }

  function haversineKm(a, b) {
    if (!a || !b) return null;
    const R = 6371.0088;
    const toRad = (d) => d * Math.PI / 180;
    const dLat = toRad(b.lat - a.lat);
    const dLon = toRad(b.lon - a.lon);
    const p1 = toRad(a.lat), p2 = toRad(b.lat);
    const h = Math.sin(dLat / 2) ** 2 + Math.cos(p1) * Math.cos(p2) * Math.sin(dLon / 2) ** 2;
    return 2 * R * Math.asin(Math.min(1, Math.sqrt(h)));
  }

  function bearingDeg(a, b) {
    if (!a || !b) return null;
    const toRad = (d) => d * Math.PI / 180;
    const y = Math.sin(toRad(b.lon - a.lon)) * Math.cos(toRad(b.lat));
    const x = Math.cos(toRad(a.lat)) * Math.sin(toRad(b.lat)) -
      Math.sin(toRad(a.lat)) * Math.cos(toRad(b.lat)) * Math.cos(toRad(b.lon - a.lon));
    return (Math.atan2(y, x) * 180 / Math.PI + 360) % 360;
  }

  function compassLabel(deg) {
    const dirs = ['N', 'NE', 'E', 'SE', 'S', 'SW', 'W', 'NW'];
    return dirs[Math.round(((deg % 360) + 360) % 360 / 45) % 8];
  }

  function fmtDistance(km) {
    if (km === null || km === undefined || !Number.isFinite(km)) return '';
    if (km < 1) return `${Math.round(km * 1000)} m`;
    if (km < 100) return `${km.toFixed(2)} km`;
    return `${km.toFixed(1)} km`;
  }

  function distanceBearingText(from, to) {
    if (!from || !to) return '';
    const km = haversineKm(from, to);
    const brg = bearingDeg(from, to);
    if (km === null || brg === null) return '';
    return `${fmtDistance(km)} ${compassLabel(brg)} (${Math.round(brg)}°)`;
  }

  const canSend = () => state && state.link === 'ready';

  function toast(msg, ms = 2600) {
    if (!els.toast) return;
    els.toast.textContent = msg;
    els.toast.classList.remove('hidden');
    clearTimeout(toast._t);
    toast._t = setTimeout(() => els.toast.classList.add('hidden'), ms);
  }

  async function apiPost(path, body) {
    const res = await fetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body || {}),
    });
    let data = null;
    try { data = await res.json(); } catch { /* ignore */ }
    if (!res.ok) throw new Error((data && data.error) || `Request failed (${res.status})`);
    return data;
  }

  // The Car Thing's physical rotary dial overlaps a circular area in the
  // upper-right of the 800x480 display. On each render/scroll, dynamically
  // move any control that would sit under the dial just far enough left.
  const KNOB_AVOID = { refH: 480, radius: 145, centerY: 132, centerX: 6, margin: 8 };
  const KNOB_PROTECTED = 'button, input, select, textarea, a, [role="button"], .switch, .node, .thread, .scan-device, .composer-box, .me, .batt, .clock';
  const KNOB_TARGETS = '.setting-row, .channel-row, .btn-row, .filter-options, .nodes-toolbar, .map-toolbar, .modal-head, .picker-head, .picker-list, .kb-top, .scan-device, .node, .thread, .kv, .topbar, .settings-search, .settings-menu-row, .settings-subhead';
  const KNOB_WRAP_TARGETS = '.btn-row, .filter-options';
  const KNOB_BOX_TARGETS = '.thread, .scan-device';
  const knobState = { frame: 0, shifted: [], base: new WeakMap() };

  function knobGeometry() {
    const W = window.innerWidth, H = window.innerHeight;
    if (W <= H || W > 900 || H > 600) return null;
    const scale = H / KNOB_AVOID.refH;
    return {
      W: W, H: H, scale: scale,
      r: KNOB_AVOID.radius * scale,
      cx: W + KNOB_AVOID.centerX * scale,
      cy: KNOB_AVOID.centerY * scale,
      margin: KNOB_AVOID.margin
    };
  }

  function resetKnobAvoidance() {
    for (let i = 0; i < knobState.shifted.length; i++) {
      const t = knobState.shifted[i];
      const b = knobState.base.get(t);
      if (b) t.style[b.prop] = b.inline;
    }
    knobState.shifted = [];
  }

  function knobShiftForRect(r, g) {
    if (r.width < 1 || r.height < 1) return 0;
    if (r.bottom <= 0 || r.top >= g.H || r.right <= 0 || r.left >= g.W) return 0;
    if (r.left >= g.cx + g.r || r.right <= g.cx - g.r || r.top >= g.cy + g.r || r.bottom <= g.cy - g.r) return 0;
    const dy = r.bottom < g.cy ? g.cy - r.bottom : (r.top > g.cy ? r.top - g.cy : 0);
    if (dy >= g.r) return 0;
    const limit = g.cx - Math.sqrt(g.r * g.r - dy * dy) - g.margin;
    if (r.right <= limit) return 0;
    return Math.ceil(r.right - limit);
  }

  function applyKnobAvoidance() {
    resetKnobAvoidance();
    const g = knobGeometry();
    if (!g) return;
    const desired = new Map();
    const els = document.querySelectorAll(KNOB_PROTECTED);
    for (let i = 0; i < els.length; i++) {
      const el = els[i];
      if (el.closest('.hidden') || el.closest('.node-detail')) continue;
      const st = getComputedStyle(el);
      if (st.display === 'none' || st.visibility === 'hidden' || Number(st.opacity) === 0) continue;
      const r = el.getBoundingClientRect();
      const elShift = knobShiftForRect(r, g);
      if (!elShift) continue;
      const target = el.closest(KNOB_TARGETS);
      if (!target) continue;
      let shift = elShift;
      if (target.matches(KNOB_WRAP_TARGETS)) {
        // Left-aligned wrapping rows don't move with padding until they wrap;
        // narrow the whole row to the dial boundary so trailing items wrap.
        shift = knobShiftForRect(target.getBoundingClientRect(), g);
        if (!shift) continue;
      }
      if (shift > (desired.get(target) || 0)) desired.set(target, shift);
    }
    desired.forEach((shift, t) => {
      const prop = t.matches(KNOB_BOX_TARGETS) ? 'marginRight' : 'paddingRight';
      let b = knobState.base.get(t);
      if (!b) {
        const cs = getComputedStyle(t);
        b = { prop: prop, inline: t.style[prop], px: parseFloat(cs[prop]) || 0 };
        knobState.base.set(t, b);
      }
      t.style[b.prop] = (b.px + shift) + 'px';
      knobState.shifted.push(t);
    });
  }

  function scheduleKnobAvoidance() {
    if (knobState.frame) return;
    knobState.frame = requestAnimationFrame(() => {
      knobState.frame = 0;
      applyKnobAvoidance();
    });
  }

  function updateKnobSafeArea() {
    if (document.body) document.body.classList.toggle('knob-layout', !!knobGeometry());
    scheduleKnobAvoidance();
  }

  /* ---------------- derived data ---------------- */

  const NODES_SORT_OPTIONS = [
    { value: 'recent', label: 'Recent' },
    { value: 'name', label: 'Name A–Z' },
    { value: 'hops', label: 'Nearest hops' },
    { value: 'battery', label: 'Battery' },
  ];

  function nodesSortLabel(mode) {
    for (let i = 0; i < NODES_SORT_OPTIONS.length; i++) {
      if (NODES_SORT_OPTIONS[i].value === mode) return NODES_SORT_OPTIONS[i].label;
    }
    return 'Recent';
  }

  const NODES_HEARD_OPTIONS = [
    { value: 0, label: 'Any time' },
    { value: 900, label: '15 minutes' },
    { value: 3600, label: '1 hour' },
    { value: 21600, label: '6 hours' },
    { value: 86400, label: '24 hours' },
    { value: 259200, label: '3 days' },
    { value: 604800, label: '7 days' },
    { value: 2592000, label: '30 days' },
  ];

  function nodesHeardLabel(secs) {
    secs = Number(secs) || 0;
    for (let i = 0; i < NODES_HEARD_OPTIONS.length; i++) {
      if (NODES_HEARD_OPTIONS[i].value === secs) return NODES_HEARD_OPTIONS[i].label;
    }
    if (secs % 86400 === 0) return `${secs / 86400} days`;
    if (secs % 3600 === 0) return `${secs / 3600} hours`;
    if (secs % 60 === 0) return `${secs / 60} minutes`;
    return `${secs} seconds`;
  }

  function nodesFilterSummary(p) {
    p = p || {};
    const parts = [];
    const heard = Number(p.nodes_heard_secs) || 0;
    if (heard > 0) parts.push(nodesHeardLabel(heard));
    if (p.nodes_direct_only) parts.push('Direct');
    if (p.nodes_hide_mqtt) parts.push('No MQTT');
    return parts.length ? `Filter: ${parts.join(' · ')}` : 'Filter';
  }

  const SECTION_INFO = {
    'local-display': {
      title: 'Display',
      intro: 'Controls for the Car Thing screen and backlight. These work entirely on the device.',
      rows: [
        ['Auto brightness', 'Adjusts the backlight automatically using the ambient light sensor. Turn off to set brightness manually.'],
        ['Brightness', 'Manual backlight level from 5% to 100%. Use the − and + buttons to step it or drag the slider.'],
      ],
    },
    'local-prefs': {
      title: 'Car Thing preferences',
      intro: 'Personal preferences for this Car Thing, grouped into Chat & Replies, Screen & Wake, and Appearance & Controls. Everything is stored locally and works without Wi-Fi or internet.',
      rows: [
        ['Screen timeout', 'Dims the backlight after a period of inactivity. Off keeps normal brightness until sleep.'],
        ['Sleep', 'Turns the screen off after inactivity. Touch the screen or press a button to wake it.'],
        ['Wake for messages', 'Choose which incoming messages may light the screen: all messages, DMs and favorites only, or never.'],
        ['Keep locked on message wake', 'Lights the screen for a message but keeps controls locked until you unlock with the fifth button.'],
        ['Quiet hours', 'Suppresses wake-ups and toast popups during a daily time window.'],
        ['Quiet start', 'Local time when quiet hours begin each day.'],
        ['Quiet end', 'Local time when quiet hours end each day.'],
        ['Quick replies', 'Short canned messages stored on this Car Thing. They appear in the composer Quick button and the conversation actions menu.'],
        ['Theme', 'Selects the interface colour scheme.'],
        ['Clock format', 'Chooses 12-hour or 24-hour time for the header clock and message timestamps.'],
        ['UTC offset', 'Sets the timezone offset used for clocks and message times without needing network time.'],
        ['Knob direction', 'Normal or reversed rotary wheel and arrow-key navigation.'],
        ['Text size', 'Makes chat and node text normal or larger for easier reading.'],
        ['Message history limit', 'Maximum number of messages kept on this device. Older messages are trimmed when the limit is reached.'],
        ['Auto-connect on boot', 'Automatically reconnect to the saved Meshtastic node when MeshThing starts.'],
        ['Show message details', 'Shows time, SNR, hop count and delivery status under chat messages.'],
        ['Compact chat', 'Uses smaller bubbles with tighter spacing to fit more messages on screen.'],
      ],
    },
    'local-system': {
      title: 'Device & Maintenance',
      intro: 'Auto-connect, status information and local maintenance actions, split between Device & System and Maintenance. No internet connection is required.',
      rows: [
        ['Version', 'MeshThing build currently running on the Car Thing.'],
        ['Mode', 'Whether MeshThing is talking to a real Bluetooth LE radio or using its built-in mock simulator.'],
        ['Uptime', 'How long the MeshThing service has been running since its last start.'],
        ['Adapter link', 'Current Bluetooth connection state and any adapter error.'],
        ['Clock', 'Whether the clock has been synced from the connected Meshtastic node.'],
        ['Saved node', 'The node address MeshThing remembers for automatic reconnection.'],
        ['History', 'Number and size of stored messages on this Car Thing.'],
        ['CPU', 'Current processor usage of the Car Thing.'],
        ['Memory', 'Used and total memory, and the percentage currently in use.'],
        ['Load avg', 'Recent system load average; lower values mean less activity.'],
        ['Temperature', 'Car Thing CPU temperature when available.'],
        ['Storage', 'Overall device storage used and capacity. Tap View for a filesystem breakdown and a graph of storage use over time.'],
        ['Forget node', 'Removes the saved node address so you can pair with another node. Messages and preferences stay.'],
        ['Clear history', 'Deletes stored message history after a second confirmation tap.'],
        ['Restart Bluetooth', 'Restarts the Car Thing Bluetooth adapter and reconnects to the node.'],
        ['Reload UI', 'Refreshes the MeshThing interface without restarting the service.'],
        ['Reboot', 'Reboots the Car Thing after confirmation; the screen and connection restart.'],
        ['Factory reset', 'Erases MeshThing settings and data on the Car Thing after confirmation. This does not reset the Meshtastic radio.'],
      ],
    },
    nodeActions: {
      title: 'Node actions',
      intro: 'One-shot admin commands sent to the connected Meshtastic node over Bluetooth. Tap an action once to arm it, then tap the confirmation button to send it.',
      rows: [
        ['Reboot node', 'Restarts the Meshtastic node. The radio link drops briefly and MeshThing reconnects.'],
        ['Shutdown node', 'Powers the Meshtastic node off; you must power it on again manually.'],
        ['Reset config', 'Resets the node configuration to defaults and restarts the node.'],
        ['Reset node DB', 'Clears the node database of known nodes and routes, then restarts.'],
        ['Factory reset node', 'Restores the node to factory defaults, clears its configuration and Bluetooth pairing, and restarts it.'],
      ],
    },
    channels: {
      title: 'Channels',
      intro: 'Channel slots stored on the Meshtastic node. Saving a channel writes it over Bluetooth and may briefly restart the node.',
      rows: [
        ['Channel name', 'Display name for the channel, up to 11 bytes (for example Ops or Friends).'],
        ['Channel key', 'Encryption key for the channel. Keep the current key, generate a new random key, use the public default key, disable encryption, or enter a custom key.'],
        ['Add channel', 'Creates a new channel in an empty slot, up to the node maximum of 8 channels.'],
        ['Edit channel', 'Changes the name or encryption key of an existing channel.'],
        ['Delete channel', 'Removes a secondary channel after a second confirmation tap. The primary channel cannot be deleted.'],
        ['Share QR', 'Shows a locally generated QR code and share link for one channel so another device can join it.'],
      ],
    },
    'local-backup': {
      title: 'Node config backup',
      intro: 'Local backups of the connected node configuration, stored only on this Car Thing.',
      rows: [
        ['Back up node config', 'Reads the connected radio\'s owner names, editable settings and enabled channels and saves them as a JSON backup on the Car Thing. The radio\'s private key is not copied.'],
        ['Restore backup', 'Opens the backup list. Restoring a backup overwrites the connected node\'s settings and channels and normally restarts it; the radio may drop and reconnect.'],
        ['What is included', 'Owner names, LoRa/device/position/power/display/Bluetooth/security settings, local modules and enabled channels. Backups contain channel encryption keys and admin public keys, so treat them as sensitive.'],
        ['Delete backup', 'Removes the selected backup file from the Car Thing after a second confirmation tap.'],
      ],
    },
  };

  function getSectionInfo(id) {
    if (SECTION_INFO[id]) return SECTION_INFO[id];
    const ns = ui.nodeSettings;
    const sec = ns && (ns.sections || []).find((x) => x.id === id);
    if (!sec) return null;
    const rows = (sec.fields || []).map((f) => [f.label || f.key, f.help || `Changes the ${String(f.label || f.key).toLowerCase()} setting for the node.`]);
    return { title: sec.title || id, intro: sec.help || '', rows };
  }

  function renderInfoModal() {
    if (!els.infoModal) return;
    const info = ui.infoModal;
    if (!info) {
      els.infoModal.classList.add('hidden');
      els.infoModal.innerHTML = '';
      return;
    }
    const rows = (info.rows || []).map((r) =>
      `<div class="info-row"><div class="info-row-title">${esc(r[0])}</div><div class="info-row-desc">${esc(r[1])}</div></div>`).join('');
    els.infoModal.innerHTML = `<div class="modal-card info-card">
      <div class="modal-head">
        <h3>About ${esc(info.title)}</h3>
        <button class="btn" id="infoCloseBtn" type="button">Close</button>
      </div>
      ${info.intro ? `<div class="setting-sub info-intro">${esc(info.intro)}</div>` : ''}
      <div class="info-rows">${rows || '<div class="setting-sub">No additional details.</div>'}</div>
    </div>`;
    els.infoModal.classList.remove('hidden');
    if (els.infoModal.scrollTop) els.infoModal.scrollTop = 0;
  }

  function openSectionInfo(id) {
    guardTap();
    const info = getSectionInfo(id);
    if (!info) return;
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    ui.infoModal = info;
    renderInfoModal();
  }

  function closeInfoModal() {
    guardTap();
    if (!ui.infoModal) return;
    ui.infoModal = null;
    renderInfoModal();
  }

  function openNodesFilterModal() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    ui.nodesFilterOpen = true;
    renderNodesFilterModal();
    if (els.nodesFilterModal) els.nodesFilterModal.scrollTop = 0;
  }

  function closeNodesFilterModal() {
    guardTap();
    if (!ui.nodesFilterOpen) return;
    ui.nodesFilterOpen = false;
    if (els.nodesFilterModal) {
      els.nodesFilterModal.classList.add('hidden');
      els.nodesFilterModal.innerHTML = '';
    }
  }

  function renderNodesFilterModal() {
    if (!els.nodesFilterModal) return;
    if (!ui.nodesFilterOpen) {
      els.nodesFilterModal.classList.add('hidden');
      els.nodesFilterModal.innerHTML = '';
      return;
    }
    const p = ui.prefs || {};
    const heard = Number(p.nodes_heard_secs) || 0;
    const direct = !!p.nodes_direct_only;
    const hideMqtt = !!p.nodes_hide_mqtt;
    els.nodesFilterModal.classList.remove('hidden');
    els.nodesFilterModal.innerHTML = `<div class="modal-card">
      <div class="modal-head">
        <h3>Filter nodes</h3>
        <button class="btn" id="nodesFilterDoneBtn" type="button">Done</button>
      </div>
      <div class="filter-section">
        <div class="filter-label">Heard within</div>
        <div class="filter-options">${NODES_HEARD_OPTIONS.map((o) =>
          `<button class="filter-option${heard === o.value ? ' sel' : ''}" type="button" data-filter-heard="${o.value}">${esc(nodesHeardLabel(o.value))}</button>`).join('')}</div>
      </div>
      <div class="filter-section">
        <div class="filter-label">Nodes</div>
        <div class="filter-options">
          <button class="filter-option${!direct ? ' sel' : ''}" type="button" data-filter-direct="0">All nodes</button>
          <button class="filter-option${direct ? ' sel' : ''}" type="button" data-filter-direct="1">Direct nodes only</button>
        </div>
      </div>
      <div class="filter-section">
        <div class="filter-label">MQTT nodes</div>
        <div class="filter-options">
          <button class="filter-option${!hideMqtt ? ' sel' : ''}" type="button" data-filter-mqtt="0">Show MQTT nodes</button>
          <button class="filter-option${hideMqtt ? ' sel' : ''}" type="button" data-filter-mqtt="1">Hide MQTT nodes</button>
        </div>
      </div>
      <div class="btn-row modal-actions">
        <button class="btn" id="nodesFilterClearBtn" type="button">Clear filters</button>
      </div>
      <div class="hint">The local node is always shown. Filters and sort order are saved with preferences.</div>
    </div>`;
  }

  function compareNodeNames(a, b) {
    const an = String(a.long_name || a.short_name || a.user_id || '').toLowerCase();
    const bn = String(b.long_name || b.short_name || b.user_id || '').toLowerCase();
    if (an < bn) return -1;
    if (an > bn) return 1;
    return 0;
  }

  function compareNodes(a, b) {
    if (!!a.is_self !== !!b.is_self) return a.is_self ? -1 : 1;
    const af = isFavoriteNode(a.num), bf = isFavoriteNode(b.num);
    if (af !== bf) return af ? -1 : 1;
    const mode = (ui.prefs && ui.prefs.nodes_sort) || 'recent';
    if (mode === 'name') {
      const c = compareNodeNames(a, b);
      if (c) return c;
    } else if (mode === 'hops') {
      const ah = typeof a.hops_away === 'number' && a.hops_away >= 0 ? a.hops_away : 9999;
      const bh = typeof b.hops_away === 'number' && b.hops_away >= 0 ? b.hops_away : 9999;
      if (ah !== bh) return ah - bh;
    } else if (mode === 'battery') {
      const av = typeof a.battery === 'number' ? (a.battery > 100 ? 101 : a.battery) : -1;
      const bv = typeof b.battery === 'number' ? (b.battery > 100 ? 101 : b.battery) : -1;
      if (av !== bv) return bv - av;
    }
    const al = Number(a.last_heard) || 0;
    const bl = Number(b.last_heard) || 0;
    if (al !== bl) return bl - al;
    const c = compareNodeNames(a, b);
    if (c) return c;
    return (Number(a.num) || 0) - (Number(b.num) || 0);
  }

  function nodesForDisplay() {
    const now = Date.now();
    if (nodesCache && now - nodesCacheAt < 5000) return nodesCache;
    const p = ui.prefs || {};
    const heardSecs = Number(p.nodes_heard_secs) || 0;
    const cutoff = heardSecs > 0 ? (now / 1000 - heardSecs) : 0;
    const arr = (state.nodes || []).filter((n) => {
      if (n.is_self) return true;
      if (heardSecs > 0) {
        const lh = Number(n.last_heard) || 0;
        if (!lh || lh < cutoff) return false;
      }
      if (p.nodes_direct_only && !(typeof n.hops_away === 'number' && n.hops_away === 0)) return false;
      if (p.nodes_hide_mqtt && n.via_mqtt) return false;
      return true;
    });
    arr.sort(compareNodes);
    nodesCache = arr;
    nodesCacheAt = now;
    return arr;
  }

  function openNodesSortPicker() {
    const cur = (ui.prefs && ui.prefs.nodes_sort) || 'recent';
    openPicker('Sort nodes', NODES_SORT_OPTIONS, cur, (val) => {
      savePrefs({ nodes_sort: val });
    });
  }

  function buildThreads() {
    const lastByKey = {};
    for (const m of state.messages || []) {
      if (m.reaction) continue;
      const key = m.direct ? `dm:${m.mine ? m.to : m.from}` : `ch:${m.channel}`;
      lastByKey[key] = m;
    }
    const threads = [];
    for (const ch of state.channels || []) {
      const key = `ch:${ch.index}`;
      threads.push({ key, kind: 'channel', index: ch.index, title: ch.name || `Channel ${ch.index + 1}`, last: lastByKey[key] });
    }
    const peers = new Set();
    for (const key of Object.keys(lastByKey)) {
      if (key.startsWith('dm:')) peers.add(Number(key.slice(3)));
    }
    for (const p of ui.extraDmPeers) peers.add(p);
    const dms = Array.from(peers).filter((p) => Number.isFinite(p) && p).map((peer) => ({
      key: `dm:${peer}`, kind: 'dm', peer, title: nodeLabel(peer), last: lastByKey[`dm:${peer}`],
    }));
    dms.sort((a, b) => ((b.last && b.last.time) || 0) - ((a.last && a.last.time) || 0));
    return threads.concat(dms);
  }

  function activeThread() {
    return buildThreads().find((t) => t.key === ui.thread) || null;
  }

  function messagesForThread(thread) {
    if (!thread) return [];
    if (thread.kind === 'channel') {
      return (state.messages || []).filter((m) => !m.direct && m.channel === thread.index);
    }
    return (state.messages || []).filter((m) => m.direct && (m.from === thread.peer || m.to === thread.peer));
  }

  function statusLabel(m) {
    switch (m.status) {
      case 'sending': return 'sending…';
      case 'sent': return m.direct ? 'sent' : 'sent';
      case 'delivered': return '✓ delivered';
      case 'no_ack': return 'no ack';
      case 'failed': return m.status_detail ? `failed: ${m.status_detail}` : 'failed';
      default: return m.status || '';
    }
  }

  /* ---------------- tabs ---------------- */

  function switchTab(tab) {
    if (!tab || tab === ui.tab) return;
    guardTap();
    if (ui.infoModal) closeInfoModal();
    if (ui.remoteAdmin) closeRemoteAdmin();
    if (ui.adminSetup && !ui.adminSetup.running) closeAdminSetup();
    if (ui.backupModalOpen) closeNodeBackupModal();
    if (ui.storageModalOpen) closeStorageModal();
    if (ui.waypointListOpen) closeWaypointList();
    if (ui.picker) closePicker();
    if (ui.channelModal) closeChannelModal();
    if (ui.nodesFilterOpen) closeNodesFilterModal();
    if (ui.kb) closeKeyboard(true);
    if (tab !== 'settings') stopSettingsPolling();
    if (ui.tab === 'settings' && tab !== 'settings') resetSettingsSearch();
    if (tab !== 'nodes') { ui.nodeDetail = null; ui.nodeDetailRendered = null; }
    ui.nodeDetailReturnTab = null;
    ui.tab = tab;
    render();
    if (tab === 'radio') maybeAutoScan();
    if (tab === 'settings') { startSettingsPolling(); refreshNodeSettings(true); refreshNodeBackups(); }
  }

  function maybeAutoScan() {
    if (!state || state.mode !== 'ble' || ui.scanning || ui.autoScanned) return;
    if (state.link === 'ready' || state.link === 'connecting' || state.link === 'configuring') return;
    startScan();
  }

  /* ---------------- rendering ---------------- */

  function badgeInfo() {
    const { link, mode } = state;
    if (mode === 'mock') {
      if (link === 'ready') return { text: 'MOCK READY', cls: 'mock ready' };
      if (link === 'error') return { text: 'MOCK ERROR', cls: 'mock error' };
      return { text: 'MOCK', cls: 'mock busy' };
    }
    switch (link) {
      case 'ready': return { text: 'ONLINE', cls: 'ready' };
      case 'connecting': return { text: 'CONNECTING', cls: 'busy' };
      case 'configuring': return { text: 'LINKING', cls: 'busy' };
      case 'error': return { text: 'ERROR', cls: 'error' };
      default: return { text: 'OFFLINE', cls: 'offline' };
    }
  }

  function unreadTotal() {
    let total = 0;
    for (const key in ui.unread) total += Number(ui.unread[key]) || 0;
    return total;
  }

  function updateChatsBadge() {
    if (!els.chatsBadge) return;
    const total = unreadTotal();
    els.chatsBadge.textContent = total > 99 ? '99+' : String(total);
    els.chatsBadge.classList.toggle('hidden', total <= 0);
  }

  function renderBattery() {
    if (!els.battInfo) return;
    const self = selfNode();
    const b = self && typeof self.battery === 'number' ? self.battery : null;
    if (b === null) {
      els.battInfo.classList.add('hidden');
      return;
    }
    const external = b > 100;
    const pct = clamp(b, 0, 100);
    els.battInfo.classList.remove('hidden');
    els.battInfo.classList.toggle('external', external);
    els.battInfo.classList.toggle('low', !external && pct <= 10);
    els.battInfo.classList.toggle('warn', !external && pct > 10 && pct <= 20);
    els.battFill.style.width = `${external ? 100 : pct}%`;
    els.battText.textContent = external ? 'Powered' : `${pct}%`;
    const volts = self && self.voltage ? ` · ${Number(self.voltage).toFixed(2)} V` : '';
    els.battInfo.title = external ? `Node is on external power${volts}` : `Node battery ${pct}%${volts}`;
  }

  function renderHeader() {
    const b = badgeInfo();
    els.linkText.textContent = b.text;
    els.linkBadge.className = `link-badge ${b.cls}`;
    const self = selfNode();
    if (self) {
      els.meInfo.innerHTML = `<b>${esc(self.short_name || '?')}</b> ${esc(self.long_name || '')}`;
    } else if (state.my_node_num) {
      els.meInfo.textContent = `!${hexNum(state.my_node_num)}`;
    } else {
      els.meInfo.textContent = state.link === 'ready' ? 'Connected' : 'Not connected';
    }
    renderBattery();
  }

  function renderTabStatus() {
    if (state.link === 'ready') {
      const n = (state.nodes || []).length;
      const c = (state.channels || []).length;
      els.tabStatus.textContent = `${n} node${n === 1 ? '' : 's'} · ${c} channel${c === 1 ? '' : 's'}`;
    } else if (state.mode === 'mock') {
      els.tabStatus.textContent = 'starting mock node…';
    } else {
      els.tabStatus.textContent = state.target_addr ? `target ${state.target_addr}` : 'not connected';
    }
  }

  function threadPreview(thread) {
    if (!thread.last) return thread.kind === 'channel' ? 'No messages yet' : 'No messages yet';
    const m = thread.last;
    let prefix = '';
    if (m.mine) prefix = 'You: ';
    else if (!m.direct) prefix = `${shortLabel(m.from)}: `;
    return prefix + m.text.replace(/\s+/g, ' ');
  }

  function renderThreads(threads) {
    let html = `<div class="list-head threads-head-row"><span>THREADS${ui.unreadOnly ? ' · UNREAD' : ''}</span>` +
      `<span class="threads-head-actions">` +
      `<button class="mini-btn${ui.unreadOnly ? ' on' : ''}" id="threadUnreadBtn" type="button" title="Show unread threads only">Unread</button>` +
      `<button class="mini-btn" id="threadSearchBtn" type="button" title="Search messages">Search</button>` +
      `</span></div>`;
    const entries = threads.map((t, i) => ({ t, i })).filter(({ t }) =>
      !ui.unreadOnly || t.key === ui.thread || (Number(ui.unread[t.key]) || 0) > 0);
    if (!entries.length) {
      html += '<div class="thread-empty">No unread conversations.<br>Tap Unread again to show all.</div>';
    } else {
      html += entries.map(({ t, i }) => {
        const unread = Number(ui.unread[t.key]) || 0;
        const ignoredThread = t.kind === 'dm' && isIgnoredNode(t.peer);
        const mutedThread = t.kind === 'channel' && isMutedChannel(t.index);
        const silent = ignoredThread || mutedThread;
        const tag = silent ? `<span class="thread-muted-tag">${ignoredThread ? 'ignored' : 'muted'}</span>` : '';
        return `
        <div class="thread${t.key === ui.thread ? ' sel' : ''}${silent ? ' muted' : ''}" data-thread-idx="${i}">
          <div class="thread-top">
            <span class="thread-title"${t.kind === 'channel' ? ` data-channel-index="${t.index}"` : ''}>${t.kind === 'channel' ? '#' : '@'} ${esc(t.title)}</span>
            ${tag}
            ${unread ? `<span class="thread-badge">${unread > 99 ? '99+' : unread}</span>` : ''}
            <span class="thread-time">${t.last ? esc(fmtTime(t.last.time)) : ''}</span>
          </div>
          <div class="thread-prev">${emojiHTML(threadPreview(t))}</div>
        </div>`;
      }).join('');
    }
    els.threads.innerHTML = html;
    const sel = els.threads.querySelector('.thread.sel');
    if (sel) sel.scrollIntoView({ block: 'nearest' });
  }

  function renderMessage(m, ctx) {
    ctx = ctx || {};
    const mine = !!m.mine;
    const knownSender = !mine && !!nodeByNum(m.from);
    const who = mine ? '' : (knownSender
      ? `<button type="button" class="who who-link" data-node-num="${m.from}" style="color:hsl(${hue(m.from)}, 72%, 72%)">${esc(shortLabel(m.from))}</button>`
      : `<div class="who" style="color:hsl(${hue(m.from)}, 72%, 72%)">${esc(shortLabel(m.from))}</div>`);
    const parts = [esc(fmtTime(m.time))];
    if (!mine) {
      if (typeof m.hops === 'number') parts.push(m.hops === 0 ? 'direct' : `${m.hops} hop${m.hops === 1 ? '' : 's'}`);
      if (m.rx_snr) parts.push(esc(fmtSnr(m.rx_snr)));
    } else {
      parts.push(`<span class="status ${esc(m.status || 'sent')}">${esc(statusLabel(m))}</span>`);
    }
    const meta = ui.prefs.show_metadata !== false ? `<div class="meta">${parts.join(' · ')}</div>` : '';
    let replyRef = '';
    if (m.reply_id) {
      const target = ctx.byId ? ctx.byId[m.reply_id] : null;
      const sender = target ? (target.mine ? 'You' : shortLabel(target.from)) : '';
      const senderKnown = target && !target.mine && !!nodeByNum(target.from);
      const preview = target ? previewText(target.text, 72) : 'Earlier message';
      const senderHTML = !sender ? '' : (senderKnown
        ? `<button type="button" class="reply-sender reply-sender-link" data-node-num="${target.from}">${esc(sender)}</button>`
        : `<span class="reply-sender">${esc(sender)}</span>`);
      replyRef = `<div class="reply-ref">${senderHTML}<span class="reply-text">${emojiHTML(preview)}</span></div>`;
    }
    const groups = reactionGroups(ctx.reactions && ctx.reactions[m.id]);
    const reactions = groups.length ? `<div class="reactions">${groups.map((g) =>
      `<span class="reaction-chip${g.mine ? ' mine' : ''}">${emojiHTML(g.emoji)}${g.count > 1 ? `<span class="reaction-count">${g.count}</span>` : ''}</span>`).join('')}</div>` : '';
    return `<div class="msg ${mine ? 'out' : 'in'}" data-msg-id="${m.id}">${who}${replyRef}<div class="txt">${emojiHTML(m.text)}</div>${reactions}${meta}</div>`;
  }

  function renderThreadPane(threads) {
    const thread = threads.find((t) => t.key === ui.thread) || threads[0] || null;
    if (!thread) {
      els.threadHead.innerHTML = '';
      els.messages.innerHTML = '';
      return;
    }
    const changed = ui.lastThreadKey !== thread.key;
    if (changed) {
      ui.lastThreadKey = thread.key;
      ui.stickBottom = true;
    }
    const moreBtn = `<button class="mini-btn thread-more-btn" id="threadMenuBtn" type="button" aria-label="Thread actions" title="Thread actions">⋯</button>`;
    if (thread.kind === 'channel') {
      els.threadHead.innerHTML = `<span class="hash">#</span><span class="channel-title-name" data-channel-index="${thread.index}">${esc(thread.title)}</span>` +
        `<span class="sub">channel ${thread.index}${thread.index === 0 ? ' · primary' : ''}${isMutedChannel(thread.index) ? ' · muted' : ''}</span>` +
        `<span class="head-hint">${state.link === 'ready' ? 'select / tap to type' : ''}</span>` + moreBtn;
    } else {
      const n = nodeByNum(thread.peer);
      els.threadHead.innerHTML = `<span class="hash">@</span><span>${esc(thread.title)}</span>` +
        `<span class="sub">direct · ${esc((n && n.user_id) || `!${hexNum(thread.peer)}`)}${isIgnoredNode(thread.peer) ? ' · ignored' : ''}</span>` +
        `<span class="head-hint">${state.link === 'ready' ? 'direct message' : ''}</span>` + moreBtn;
    }

    const all = messagesForThread(thread);
    const byId = {};
    const reactionsByTarget = {};
    for (let i = 0; i < all.length; i++) {
      const m = all[i];
      if (m.reaction) {
        if (!m.reply_id) continue;
        if (!reactionsByTarget[m.reply_id]) reactionsByTarget[m.reply_id] = {};
        const prev = reactionsByTarget[m.reply_id][m.from];
        if (!prev || (Number(m.time) || 0) >= (Number(prev.time) || 0)) reactionsByTarget[m.reply_id][m.from] = m;
        continue;
      }
      byId[m.id] = m;
    }
    const list = all.filter((m) => !m.reaction);
    const ctx = { byId, reactions: reactionsByTarget };
    const prevHeight = els.messages.scrollHeight;
    const prevTop = els.messages.scrollTop;
    if (!list.length) {
      els.messages.innerHTML = `<div class="empty-state"><div class="big">✦</div>` +
        `${thread.kind === 'channel' ? 'No messages on this channel yet.' : 'No direct messages yet.'}<br>` +
        `${state.link === 'ready' ? 'Select the composer to type a message.' : 'Waiting for the radio link…'}</div>`;
    } else {
      els.messages.innerHTML = list.map((m) => renderMessage(m, ctx)).join('');
    }
    if (changed || ui.stickBottom) {
      els.messages.scrollTop = els.messages.scrollHeight;
    } else {
      els.messages.scrollTop = els.messages.scrollHeight - prevHeight + prevTop;
    }
    updateComposerUI();
  }

  function updateComposerUI() {
    const thread = activeThread();
    const draft = ui.composerDraft || '';
    const ready = canSend();
    let placeholder = 'Message…';
    if (!ready) placeholder = 'Radio not ready…';
    else if (thread) placeholder = thread.kind === 'channel' ? `Message #${thread.title}` : `Message @${thread.title}`;
    if (draft) els.composerBox.innerHTML = emojiHTML(draft);
    else els.composerBox.textContent = placeholder;
    els.composerBox.classList.toggle('placeholder', !draft);
    const bytes = byteLen(draft);
    const max = state.max_message_bytes || 233;
    els.charCount.textContent = draft ? `${bytes}/${max}` : '';
    els.charCount.classList.toggle('over', bytes > max);
    els.sendBtn.disabled = !draft.trim() || !ready || bytes > max || ui.sending;
    els.sendBtn.textContent = ui.sending ? '…' : 'SEND';
    updateReplyUI();
  }

  const NODE_ROW_H = 60; // 54px node row + 6px gap

  function nodesSignature(nodes) {
    let h = nodes.length >>> 0;
    for (let i = 0; i < nodes.length; i++) {
      const n = nodes[i];
      let bat = -1;
      if (n.battery !== undefined && n.battery !== null) bat = n.battery;
      h = (Math.imul(h, 31) + (n.num >>> 0)) >>> 0;
      h = (Math.imul(h, 31) + (n.last_heard >>> 0)) >>> 0;
      h = (Math.imul(h, 31) + bat + 2) >>> 0;
      h = (Math.imul(h, 31) + Math.round((n.snr || 0) * 10) + 1000) >>> 0;
      h = (Math.imul(h, 31) + (n.short_name ? n.short_name.length : 0) +
        (n.long_name ? n.long_name.length : 0) + (n.role ? n.role.length * 7 : 0)) >>> 0;
      h = (Math.imul(h, 31) + (typeof n.hops_away === 'number' ? n.hops_away + 3 : 0)) >>> 0;
      if (typeof n.latitude === 'number' && typeof n.longitude === 'number') {
        h = (Math.imul(h, 31) + Math.round((n.latitude + n.longitude) * 10000)) >>> 0;
      }
      if (n.is_self) h = (Math.imul(h, 31) + 5) >>> 0;
    }
    return h + ':' + nodes.length;
  }

  function nodeRowHTML(n, i) {
    const h = hue(n.num);
    const avatarStyle = `background:hsl(${h}, 42%, 22%);color:hsl(${h}, 82%, 78%);border-color:hsl(${h}, 42%, 34%)`;
    const meta = [];
    if (n.role) meta.push(esc(n.role));
    if (n.battery !== undefined && n.battery !== null) meta.push(esc(n.battery > 100 ? '⚡ powered' : `${n.battery}% battery`));
    if (n.snr) meta.push(`SNR ${esc(fmtSnr(n.snr))}`);
    if (typeof n.hops_away === 'number' && n.hops_away >= 0) {
      meta.push(n.hops_away === 0 ? 'direct' : `${n.hops_away} hop${n.hops_away === 1 ? '' : 's'}`);
    }
    if (typeof n.latitude === 'number' && typeof n.longitude === 'number') {
      meta.push(`${n.latitude.toFixed(4)}, ${n.longitude.toFixed(4)}`);
    }
    meta.push(`<span data-reltime="${Number(n.last_heard) || 0}">${esc(relTime(n.last_heard))}</span>`);
    return `<div class="node ${i === ui.nodeIdx ? 'sel' : ''}" data-node-idx="${i}">
      <div class="avatar" style="${avatarStyle}">${esc(n.short_name || '??')}</div>
      <div class="node-main">
        <div>${isFavoriteNode(n.num) ? '<span class="fav-star" title="Favorite">★</span>' : ''}<span class="node-name">${esc(n.long_name || `!${hexNum(n.num)}`)}</span><span class="node-id">${esc(n.user_id || `!${hexNum(n.num)}`)}${n.is_self ? ' · this node' : ''}</span></div>
        <div class="node-meta">${meta.join('<span class="dot-sep">·</span>')}</div>
      </div>
      <div class="node-side">${n.is_self ? '<span class="tag self">YOU</span>' : (isIgnoredNode(n.num) ? '<span class="tag ignored">IGNORED</span>' : '<span class="dm-hint">Details ›</span>')}</div>
    </div>`;
  }

  function ensureNodeVisible(nodes) {
    const el = els.nodesList;
    const top = 8 + ui.nodeIdx * NODE_ROW_H; // 8px container top padding
    const viewTop = el.scrollTop;
    const viewBottom = viewTop + (el.clientHeight || 384);
    if (top < viewTop + 4) {
      el.scrollTop = Math.max(0, top - 8);
    } else if (top + 54 > viewBottom - 4) {
      el.scrollTop = top + 54 + 12 - (el.clientHeight || 384);
    }
  }

  // Only the visible window of the (often 200+ entry) node roster is in the
  // DOM. This keeps scrolling and knob navigation fast on the Car Thing's
  // Chromium 69 / S905D2.
  function renderNodesWindow(force) {
    const nodes = nodesForDisplay();
    if (!nodes.length) { ui.nodesWindowKey = ''; return; }
    const el = els.nodesList;
    const padTop = 8;
    const scrollTop = el.scrollTop;
    const viewH = el.clientHeight || 384;
    const first = clamp(Math.floor((scrollTop - padTop) / NODE_ROW_H) - 2, 0, Math.max(0, nodes.length - 1));
    const count = Math.ceil(viewH / NODE_ROW_H) + 5;
    const last = Math.min(nodes.length, first + count);
    const key = ui.nodeSig + '|' + first + '|' + last;
    if (!force && key === ui.nodesWindowKey) return;
    ui.nodesWindowKey = key;
    const rows = [];
    for (let i = first; i < last; i++) {
      rows.push(`<div class="v-row">${nodeRowHTML(nodes[i], i)}</div>`);
    }
    const before = first * NODE_ROW_H;
    const after = Math.max(0, (nodes.length - last) * NODE_ROW_H);
    el.innerHTML = `<div class="v-spacer" style="height:${before}px"></div>` + rows.join('') +
      `<div class="v-spacer" style="height:${after}px"></div>`;
    applyKnobAvoidance();
  }

  function renderNodesView() {
    if (ui.nodeDetail && !nodeByNum(ui.nodeDetail)) ui.nodeDetail = null;
    els.nodeDetail.classList.toggle('hidden', !ui.nodeDetail);
    if (ui.nodeDetail) renderNodeDetail();
    else { els.nodeDetail.innerHTML = ''; ui.nodeDetailRendered = null; }
    if (ui.mapOpen) {
      els.nodesPane.classList.add('hidden');
      els.mapPane.classList.remove('hidden');
      if (!ui.mapFitting) renderMap();
    } else {
      els.mapPane.classList.add('hidden');
      els.nodesPane.classList.remove('hidden');
      scheduleMapPrefetch();
      renderNodes(false);
    }
  }

  function renderNodes(force) {
    const allNodes = state.nodes || [];
    const nodes = nodesForDisplay();
    if (els.nodesTitle) {
      els.nodesTitle.textContent = nodes.length === allNodes.length ? 'NODES' : `NODES ${nodes.length}/${allNodes.length}`;
    }
    if (!nodes.length) {
      const msg = allNodes.length
        ? 'No nodes match the current filters.<br>Tap Filter to change them.'
        : 'No nodes yet.<br>Connect a radio to discover the mesh.';
      els.nodesList.innerHTML = `<div class="empty-state"><div class="big">✦</div>${msg}</div>`;
      ui.nodeSig = '';
      ui.nodeRenderedIdx = -1;
      ui.nodesWindowKey = '';
      return;
    }
    ui.nodeIdx = clamp(ui.nodeIdx, 0, nodes.length - 1);
    const sig = nodesSignature(nodes);
    if (!force && sig === ui.nodeSig && ui.nodeIdx === ui.nodeRenderedIdx) return;
    const changed = sig !== ui.nodeSig;
    ui.nodeSig = sig;
    ui.nodeRenderedIdx = ui.nodeIdx;
    if (changed) ensureNodeVisible(nodes);
    renderNodesWindow(true);
  }

  /* ---------------- node map ---------------- */

  let worldTexture = null;
  let mapDrag = null;
  let mapRedrawPending = false;
  let mapLandRings = null;
  let mapLandLoading = false;
  let mapLandFailed = false;
  let mapLabelsData = null;
  let mapLabelsLoading = false;
  let mapDetailSuppressed = false;
  let mapDetailTimer = 0;
  let mapPrefetchTimer = 0;
  let mapPrefetchKey = '';
  const mapRegionData = {};
  const mapNodeLabelWidths = Object.create(null);

  const MAP_MAX_ZOOM = 5000;
  const MAP_DETAIL_ZOOM = 3.0;
  const MAP_REGIONS = {
    'north-america': { lon: [-170, -50], lat: [5, 78] },
    'south-america': { lon: [-90, -30], lat: [-60, 15] },
    'europe': { lon: [-25, 45], lat: [30, 72] },
    'africa': { lon: [-20, 55], lat: [-36, 38] },
    'asia': { lon: [25, 180], lat: [-12, 80] },
    'oceania': { lon: [110, 180], lat: [-50, 5] },
  };

  // Typical direct-range estimates (km) for Meshtastic modem presets. These
  // drive the optional coverage blob overlay; terrain, antennas, height and
  // foliage dominate real coverage, so these are planning estimates only.
  const MAP_RANGE_PRESETS = {
    SHORT_TURBO: { km: 1, label: 'Short Turbo' },
    SHORT_FAST: { km: 3, label: 'Short Fast' },
    SHORT_SLOW: { km: 5, label: 'Short Slow' },
    MEDIUM_FAST: { km: 5, label: 'Medium Fast' },
    MEDIUM_SLOW: { km: 8, label: 'Medium Slow' },
    MEDIUM_TURBO: { km: 5, label: 'Medium Turbo' },
    LONG_TURBO: { km: 10, label: 'Long Turbo' },
    LONG_FAST: { km: 10, label: 'Long Fast' },
    LONG_MODERATE: { km: 20, label: 'Long Moderate' },
    LONG_SLOW: { km: 30, label: 'Long Slow' },
    VERY_LONG_SLOW: { km: 40, label: 'Very Long Slow' },
    LITE_FAST: { km: 5, label: 'Lite Fast' },
    LITE_SLOW: { km: 10, label: 'Lite Slow' },
    NARROW_FAST: { km: 5, label: 'Narrow Fast' },
    NARROW_SLOW: { km: 10, label: 'Narrow Slow' },
    TINY_FAST: { km: 10, label: 'Tiny Fast' },
    TINY_SLOW: { km: 20, label: 'Tiny Slow' },
  };

  let mapCoverageSprite = null;

  function mapCoverageEnabled() {
    return !!ui.mapCoverage;
  }

  function mapCoverageEstimate() {
    const raw = String((state && state.modem_preset) || '').trim();
    const key = raw.toUpperCase().replace(/[^A-Z0-9]+/g, '_');
    const preset = MAP_RANGE_PRESETS[key];
    if (preset) return { km: preset.km, label: preset.label };
    return { km: 10, label: 'Long Fast default' };
  }

  function coverageBlobSprite(color) {
    const key = String(color || '#1ed760');
    if (mapCoverageSprite && mapCoverageSprite.key === key) return mapCoverageSprite.canvas;
    const size = 96;
    const c = document.createElement('canvas');
    c.width = size;
    c.height = size;
    const g = c.getContext('2d');
    if (!g) return null;
    const r = size / 2;
    const grad = g.createRadialGradient(r, r, 0, r, r, r);
    grad.addColorStop(0, 'rgba(255,255,255,0.34)');
    grad.addColorStop(0.45, 'rgba(255,255,255,0.24)');
    grad.addColorStop(0.78, 'rgba(255,255,255,0.085)');
    grad.addColorStop(1, 'rgba(255,255,255,0)');
    g.fillStyle = grad;
    g.fillRect(0, 0, size, size);
    g.globalCompositeOperation = 'source-in';
    g.fillStyle = key;
    g.fillRect(0, 0, size, size);
    mapCoverageSprite = { key, canvas: c };
    return c;
  }

  function drawMapCoverage(ctx, cw, ch, cam, scale, vb, located, pal) {
    if (!mapCoverageEnabled() || !located || !located.length) return;
    const est = mapCoverageEstimate();
    const sprite = coverageBlobSprite(pal.cluster);
    if (!sprite) return;
    const shifts = mapWrapShifts(vb);
    const seen = new Set();
    ctx.save();
    for (let i = 0; i < located.length; i++) {
      const n = located[i];
      if (!nodeHasPosition(n)) continue;
      const lat = Number(n.latitude);
      const lon = Number(n.longitude);
      const key = `${Math.round(lat * 2000)}:${Math.round(lon * 2000)}`;
      if (seen.has(key)) continue;
      seen.add(key);
      const p = mapProject(lat, lon);
      // Approximate geodesic radius in the equirectangular map projection.
      const cos = Math.max(0.12, Math.cos(lat * Math.PI / 180));
      let rx = est.km / (111.32 * cos) * scale / 180;
      let ry = est.km / 110.574 * scale / 180;
      // Keep the overlay readable when zoomed out; once zoomed in the blob
      // expands to its true estimated radius.
      rx = Math.min(Math.max(rx, 30), 6000);
      ry = Math.min(Math.max(ry, 30), 6000);
      for (let si = 0; si < shifts.length; si++) {
        const sx = cw / 2 + (p.wx + shifts[si] - cam.cx) * scale;
        const sy = ch / 2 + (p.wy - cam.cy) * scale;
        if (sx + rx < -4 || sx - rx > cw + 4 || sy + ry < -4 || sy - ry > ch + 4) continue;
        // Soft radial blob: overlapping nodes blend naturally and movement
        // only needs one cached sprite stamp per node.
        ctx.drawImage(sprite, sx - rx, sy - ry, rx * 2, ry * 2);
      }
    }
    ctx.restore();
  }

  function nodeHasPosition(n) {
    if (!n || n.latitude === null || n.latitude === undefined || n.longitude === null || n.longitude === undefined) return false;
    const lat = Number(n.latitude);
    const lon = Number(n.longitude);
    if (!Number.isFinite(lat) || !Number.isFinite(lon)) return false;
    if (lat < -90 || lat > 90 || lon < -180 || lon > 180) return false;
    if (Math.abs(lat) < 0.0001 && Math.abs(lon) < 0.0001) return false;
    return true;
  }

  function mapProject(lat, lon) {
    return {
      wx: (lon + 180) / 360 * 2,
      wy: (90 - lat) / 180,
    };
  }

  function mapPalette() {
    const cs = getComputedStyle(document.body);
    const get = (name, fallback) => {
      const v = cs.getPropertyValue(name);
      return v && v.trim() ? v.trim() : fallback;
    };
    return {
      bg: get('--map-bg', '#08120f'),
      land: get('--map-land', '#12231c'),
      landLine: get('--map-land-line', '#2f4d40'),
      grid: get('--map-grid', 'rgba(78,116,104,0.23)'),
      gridMajor: get('--map-grid-major', 'rgba(100,148,131,0.30)'),
      gridEq: get('--map-grid-eq', 'rgba(110,160,142,0.34)'),
      state: get('--map-state', 'rgba(122,158,143,0.42)'),
      country: get('--map-country', 'rgba(175,205,190,0.34)'),
      river: get('--map-river', 'rgba(86,160,194,0.55)'),
      lake: get('--map-lake', 'rgba(34,90,110,0.55)'),
      lakeLine: get('--map-lake-line', 'rgba(95,170,200,0.6)'),
      label: get('--map-label', '#e2f2e9'),
      labelSub: get('--map-label-sub', '#b9d3c5'),
      road: get('--map-road', 'rgba(205,158,89,0.68)'),
      street: get('--map-street', 'rgba(150,122,80,0.45)'),
      localRoad: get('--map-road-local', 'rgba(170,142,105,0.36)'),
      rail: get('--map-rail', 'rgba(200,190,165,0.34)'),
      urban: get('--map-urban', 'rgba(255,220,150,0.12)'),
      urbanLine: get('--map-urban-line', 'rgba(255,220,150,0.30)'),
      cluster: get('--accent', '#1ed760'),
      clusterInk: get('--accent-ink', '#04150c'),
    };
  }

  function buildWorldTexture() {
    if (worldTexture) return worldTexture;
    const W = 1024;
    const H = 512;
    const c = document.createElement('canvas');
    c.width = W;
    c.height = H;
    const g = c.getContext('2d');
    if (!g) return null;
    const pal = mapPalette();
    const rings = window.WORLD_LAND || [];
    g.lineJoin = 'round';
    g.strokeStyle = pal.landLine;
    g.fillStyle = pal.land;
    g.lineWidth = 1.3;
    for (const shift of [-W, 0, W]) {
      g.beginPath();
      for (let r = 0; r < rings.length; r++) {
        const ring = rings[r];
        if (!ring || !ring.length) continue;
        for (let i = 0; i < ring.length; i++) {
          const lon = ring[i][0];
          const lat = ring[i][1];
          const x = (lon + 180) / 360 * W + shift;
          const y = (90 - lat) / 180 * H;
          if (i === 0) g.moveTo(x, y);
          else g.lineTo(x, y);
        }
        g.closePath();
      }
      g.fill('evenodd');
      g.stroke();
    }
    worldTexture = c;
    return worldTexture;
  }

  function setupMapCanvas() {
    const canvas = els.mapCanvas;
    if (!canvas) return null;
    const rect = canvas.getBoundingClientRect();
    const cw = Math.round(rect.width || canvas.clientWidth || 0);
    const ch = Math.round(rect.height || canvas.clientHeight || 0);
    if (cw < 2 || ch < 2) return null;
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    const pw = Math.max(1, Math.round(cw * dpr));
    const ph = Math.max(1, Math.round(ch * dpr));
    if (canvas.width !== pw || canvas.height !== ph) {
      canvas.width = pw;
      canvas.height = ph;
    }
    const ctx = canvas.getContext('2d');
    if (!ctx) return null;
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    return { cw, ch, ctx };
  }

  function clampMapCam(cw, ch) {
    const cam = ui.mapCam;
    if (!cam) return;
    cw = cw || els.mapCanvas.clientWidth || 1;
    ch = ch || els.mapCanvas.clientHeight || 1;
    const base = Math.min(cw / 2, ch);
    cam.zoom = clamp(Number(cam.zoom) || 1, 1, MAP_MAX_ZOOM);
    cam.cx = ((Number(cam.cx) || 0) % 2 + 2) % 2;
    const scale = base * cam.zoom;
    const halfH = (ch / 2) / scale;
    if (halfH >= 0.5) cam.cy = 0.5;
    else cam.cy = clamp(Number(cam.cy) || 0, halfH, 1 - halfH);
  }

  function fitMap() {
    if (!ui.mapOpen) return;
    const cw = els.mapCanvas.clientWidth || Math.round(els.mapCanvas.getBoundingClientRect().width) || 0;
    const ch = els.mapCanvas.clientHeight || Math.round(els.mapCanvas.getBoundingClientRect().height) || 0;
    if (cw < 2 || ch < 2) return;
    const base = Math.min(cw / 2, ch);
    const located = nodesForDisplay().filter(nodeHasPosition);
    if (!located.length) {
      ui.mapCam = { cx: 1, cy: 0.5, zoom: 1 };
      clampMapCam(cw, ch);
      renderMap();
      return;
    }
    let minX = Infinity;
    let maxX = -Infinity;
    let minY = Infinity;
    let maxY = -Infinity;
    for (let i = 0; i < located.length; i++) {
      const p = mapProject(Number(located[i].latitude), Number(located[i].longitude));
      if (p.wx < minX) minX = p.wx;
      if (p.wx > maxX) maxX = p.wx;
      if (p.wy < minY) minY = p.wy;
      if (p.wy > maxY) maxY = p.wy;
    }
    let spanX = Math.max(maxX - minX, 0.08);
    const spanY = Math.max(maxY - minY, 0.05);
    // If nodes straddle the antimeridian, fall back to a world-ish view.
    if (maxX - minX > 1.2) {
      ui.mapCam = { cx: 0, cy: 0.5, zoom: 1.6 };
      clampMapCam(cw, ch);
      renderMap();
      return;
    }
    const cx = (minX + maxX) / 2;
    const cy = (minY + maxY) / 2;
    const scaleFit = Math.min(cw * 0.82 / spanX, ch * 0.78 / spanY);
    ui.mapCam = { cx, cy, zoom: clamp(scaleFit / base, 1, MAP_MAX_ZOOM) };
    clampMapCam(cw, ch);
    renderMap();
  }

  function pickMapCluster(px, py, maxDist) {
    const hits = ui.mapClusterHits || [];
    let best = null, bestD = Infinity;
    for (let i = 0; i < hits.length; i++) {
      const h = hits[i];
      const d = Math.hypot(px - h.x, py - h.y);
      if (d <= h.r + (maxDist || 2) && d - h.r < bestD) { bestD = d - h.r; best = h; }
    }
    return best;
  }

  function openClusterPicker(cluster) {
    if (!cluster || !cluster.nodes || !cluster.nodes.length) return;
    const nodes = cluster.nodes.map((num) => nodeByNum(num)).filter(Boolean);
    if (!nodes.length) return;
    nodes.sort(compareNodes);
    const options = nodes.map((n) => ({
      value: n.num,
      label: `${nodeLabel(n.num)} · ${shortLabel(n.num)}`,
    }));
    openPicker(`${nodes.length} nodes here`, options, null, (val) => {
      const n = nodeByNum(Number(val));
      if (n) openNodeDetail(n.num);
    });
  }

  function pickMapNode(px, py, maxDist) {
    let best = null;
    let bestD = (maxDist || 18) * (maxDist || 18);
    const hits = ui.mapHits || [];
    for (let i = 0; i < hits.length; i++) {
      const dx = hits[i].x - px;
      const dy = hits[i].y - py;
      const d = dx * dx + dy * dy;
      if (d <= bestD) {
        bestD = d;
        best = hits[i].num;
      }
    }
    return best;
  }

  function prepareMapPathsBuffer(buf) {
    if (!buf || buf.byteLength < 4) return null;
    const dv = new DataView(buf);
    const n = dv.getUint32(0, true);
    if (4 + n * 4 > buf.byteLength) return null;
    const counts = new Uint32Array(n);
    let total = 0;
    for (let i = 0; i < n; i++) {
      const c = dv.getUint32(4 + i * 4, true);
      counts[i] = c;
      total += c;
    }
    const startByte = 4 + n * 4;
    if (startByte + total * 8 > buf.byteLength) return null;
    const points = new Float32Array(buf, startByte, total * 2);
    const starts = new Uint32Array(n + 1);
    const bounds = new Float32Array(n * 4);
    let pos = 0;
    for (let i = 0; i < n; i++) {
      starts[i] = pos;
      const c = counts[i];
      let minx = Infinity, maxx = -Infinity, miny = Infinity, maxy = -Infinity;
      for (let j = 0; j < c; j++) {
        const x = points[pos + j * 2], y = points[pos + j * 2 + 1];
        if (x < minx) minx = x;
        if (x > maxx) maxx = x;
        if (y < miny) miny = y;
        if (y > maxy) maxy = y;
      }
      bounds[i * 4] = minx; bounds[i * 4 + 1] = maxx;
      bounds[i * 4 + 2] = miny; bounds[i * 4 + 3] = maxy;
      pos += c * 2;
    }
    starts[n] = pos;
    return { n, counts, starts, points, bounds };
  }

  function loadMapLand() {
    if (mapLandRings || mapLandLoading || mapLandFailed) return;
    mapLandLoading = true;
    fetch('/map/land.bin')
      .then((r) => (r.ok ? r.arrayBuffer() : null))
      .then((buf) => {
        mapLandLoading = false;
        if (!buf) { mapLandFailed = true; return; }
        mapLandRings = prepareMapPathsBuffer(buf);
        if (ui.mapOpen) renderMap();
      })
      .catch(() => { mapLandLoading = false; mapLandFailed = true; });
  }

  function prepareMapLabels(raw) {
    const out = { countries: [], states: [], cities: [] };
    if (!raw || typeof raw !== 'object') return out;
    const base = (a) => {
      const lat = Number(a[1]), lon = Number(a[2]);
      return {
        name: String(a[0] || '').trim(),
        wx: (lon + 180) / 360 * 2,
        wy: (90 - lat) / 180,
        rank: 9, minZoom: 0, area: 0, type: '', scalerank: 10, pop: 0, capital: false,
      };
    };
    const countries = Array.isArray(raw.countries) ? raw.countries : [];
    for (let i = 0; i < countries.length; i++) {
      const a = countries[i], e = base(a);
      if (!e.name || !Number.isFinite(e.wx) || !Number.isFinite(e.wy)) continue;
      e.rank = Number(a[3]) || 9;
      e.type = String(a[4] || '');
      out.countries.push(e);
    }
    const states = Array.isArray(raw.states) ? raw.states : [];
    for (let i = 0; i < states.length; i++) {
      const a = states[i], e = base(a);
      if (!e.name || !Number.isFinite(e.wx) || !Number.isFinite(e.wy)) continue;
      e.rank = Number(a[4]);
      if (!Number.isFinite(e.rank)) e.rank = 9;
      e.minZoom = Number(a[5]) || 0;
      e.area = Number(a[6]) || 0;
      out.states.push(e);
    }
    const cities = Array.isArray(raw.cities) ? raw.cities : [];
    for (let i = 0; i < cities.length; i++) {
      const a = cities[i], e = base(a);
      if (!e.name || !Number.isFinite(e.wx) || !Number.isFinite(e.wy)) continue;
      e.scalerank = Number(a[3]);
      if (!Number.isFinite(e.scalerank)) e.scalerank = 10;
      e.rank = Number(a[4]);
      if (!Number.isFinite(e.rank)) e.rank = 9;
      e.pop = Number(a[5]) || 0;
      e.capital = !!Number(a[7]);
      out.cities.push(e);
    }
    out.countries.sort((a, b) => (a.rank - b.rank) || (a.name < b.name ? -1 : 1));
    out.states.sort((a, b) => (a.rank - b.rank) || (b.area - a.area) || (a.minZoom - b.minZoom));
    out.cities.sort((a, b) => (a.scalerank - b.scalerank) || (b.pop - a.pop) || (a.name < b.name ? -1 : 1));
    return out;
  }

  function loadMapLabels() {
    if (mapLabelsData || mapLabelsLoading) return;
    mapLabelsLoading = true;
    fetch('/map/labels.json')
      .then((r) => (r.ok ? r.json() : null))
      .then((raw) => {
        mapLabelsLoading = false;
        if (!raw) return;
        mapLabelsData = prepareMapLabels(raw);
        if (ui.mapOpen) renderMap();
      })
      .catch(() => { mapLabelsLoading = false; });
  }

  function loadMapRegion(key) {
    if (mapRegionData[key]) return;
    mapRegionData[key] = {
      states: null, major: null, minor: null, countries: null, rivers: null, lakes: null,
      local: null, rail: null, urban: null,
      loading: {}, failed: {},
    };
  }

  function ensureMapRegionLayer(key, layer) {
    const pack = mapRegionData[key];
    if (!pack) return null;
    if (!pack[layer]) {
      if (!pack.loading) pack.loading = {};
      if (!pack.failed) pack.failed = {};
      if (pack.failed[layer]) return null;
      if (!pack.loading[layer]) {
        pack.loading[layer] = true;
        fetch('/map/region-' + key + '-' + layer + '.bin')
          .then((r) => (r.ok ? r.arrayBuffer() : null))
          .then((buf) => {
            pack.loading[layer] = false;
            if (!buf) { pack.failed[layer] = true; return; }
            pack[layer] = prepareMapPathsBuffer(buf);
            if (ui.mapOpen) renderMap();
          })
          .catch(() => { pack.loading[layer] = false; pack.failed[layer] = true; });
      }
      return null;
    }
    return pack[layer];
  }

  function primaryMapRegion(nodes) {
    const counts = {};
    let best = '';
    let bestN = 0;
    for (let i = 0; i < nodes.length; i++) {
      const lat = Number(nodes[i].latitude);
      const lon = Number(nodes[i].longitude);
      for (const key in MAP_REGIONS) {
        const r = MAP_REGIONS[key];
        if (lat >= r.lat[0] && lat <= r.lat[1] && lon >= r.lon[0] && lon <= r.lon[1]) {
          counts[key] = (counts[key] || 0) + 1;
          if (counts[key] > bestN) { bestN = counts[key]; best = key; }
        }
      }
    }
    return best;
  }

  function scheduleMapPrefetch() {
    if (ui.mapOpen || mapPrefetchTimer) return;
    mapPrefetchTimer = setTimeout(() => {
      mapPrefetchTimer = 0;
      if (ui.mapOpen) return;
      const located = nodesForDisplay().filter(nodeHasPosition);
      const key = primaryMapRegion(located);
      const want = key + ':' + located.length;
      if (want === mapPrefetchKey) return;
      mapPrefetchKey = want;
      buildWorldTexture();
      loadMapLand();
      if (key) loadMapRegion(key);
    }, 320);
  }

  function viewWorldBounds(cw, ch, cam, scale) {
    const halfW = (cw / 2) / scale;
    const halfH = (ch / 2) / scale;
    return { minX: cam.cx - halfW, maxX: cam.cx + halfW, minY: cam.cy - halfH, maxY: cam.cy + halfH };
  }

  function ensureMapDetail(vb) {
    const zoom = ui.mapCam ? ui.mapCam.zoom : 1;
    if (zoom < MAP_DETAIL_ZOOM) {
      for (const key in mapRegionData) delete mapRegionData[key];
      return;
    }
    loadMapLand();
    const latA = 90 - vb.minY * 180;
    const latB = 90 - vb.maxY * 180;
    const latMin = Math.min(latA, latB);
    const latMax = Math.max(latA, latB);
    const lonMin = vb.minX * 180 - 180;
    const lonMax = vb.maxX * 180 - 180;
    const keep = {};
    for (const key in MAP_REGIONS) {
      const r = MAP_REGIONS[key];
      if (latMax < r.lat[0] || latMin > r.lat[1]) continue;
      let hit = false;
      for (let k = -1; k <= 1; k++) {
        const a = r.lon[0] + k * 360;
        const b = r.lon[1] + k * 360;
        if (b >= lonMin && a <= lonMax) { hit = true; break; }
      }
      if (hit) { keep[key] = true; loadMapRegion(key); }
    }
    // Bound memory: drop cached binary layers for regions far outside the view.
    for (const key in mapRegionData) {
      if (!keep[key]) delete mapRegionData[key];
    }
  }

  function mapWrapShifts(vb) {
    const shifts = [0];
    if (vb.minX < 0) shifts.push(2);
    if (vb.maxX > 2) shifts.push(-2);
    return shifts;
  }

  function drawDetailLand(ctx, cw, ch, cam, scale, vb, pal) {
    const land = mapLandRings;
    if (!land || !land.n) return;
    const tx = cw / 2 - cam.cx * scale;
    const ty = ch / 2 - cam.cy * scale;
    const shifts = mapWrapShifts(vb);
    for (let si = 0; si < shifts.length; si++) {
      const shift = shifts[si];
      ctx.save();
      ctx.translate(tx + shift * scale, ty);
      ctx.scale(scale, scale);
      ctx.beginPath();
      let any = false;
      const pts = land.points, starts = land.starts, counts = land.counts, bounds = land.bounds;
      for (let i = 0; i < land.n; i++) {
        const bx = i * 4;
        if (bounds[bx + 1] + shift < vb.minX || bounds[bx] + shift > vb.maxX ||
            bounds[bx + 3] < vb.minY || bounds[bx + 2] > vb.maxY) continue;
        const st = starts[i], en = st + counts[i] * 2;
        ctx.moveTo(pts[st], pts[st + 1]);
        for (let j = st + 2; j < en; j += 2) ctx.lineTo(pts[j], pts[j + 1]);
        ctx.closePath();
        any = true;
      }
      if (any) {
        ctx.fillStyle = pal.land;
        ctx.fill('evenodd');
        ctx.lineJoin = 'round';
        ctx.strokeStyle = pal.landLine;
        ctx.lineWidth = 0.9 / scale;
        ctx.stroke();
      }
      ctx.restore();
    }
  }

  function drawDetailLayer(ctx, layer, style, cw, ch, cam, scale, vb) {
    const tx = cw / 2 - cam.cx * scale;
    const ty = ch / 2 - cam.cy * scale;
    const shifts = mapWrapShifts(vb);
    for (let si = 0; si < shifts.length; si++) {
      const shift = shifts[si];
      ctx.save();
      ctx.translate(tx + shift * scale, ty);
      ctx.scale(scale, scale);
      ctx.beginPath();
      let any = false;
      for (const key in mapRegionData) {
        const pack = mapRegionData[key];
        if (!pack) continue;
        const r = MAP_REGIONS[key];
        // Coarse region reject against the viewport for this wrap copy.
        if (r) {
          const rx0 = (r.lon[0] + 180) / 360 * 2 + shift;
          const rx1 = (r.lon[1] + 180) / 360 * 2 + shift;
          const ry0 = (90 - r.lat[1]) / 180;
          const ry1 = (90 - r.lat[0]) / 180;
          if (rx1 < vb.minX || rx0 > vb.maxX || ry1 < vb.minY || ry0 > vb.maxY) continue;
        }
        const lines = ensureMapRegionLayer(key, layer);
        if (!lines || !lines.n) continue;
        const pts = lines.points, starts = lines.starts, counts = lines.counts, bounds = lines.bounds;
        for (let i = 0; i < lines.n; i++) {
          const bx = i * 4;
          if (bounds[bx + 1] + shift < vb.minX || bounds[bx] + shift > vb.maxX ||
              bounds[bx + 3] < vb.minY || bounds[bx + 2] > vb.maxY) continue;
          const st = starts[i], en = st + counts[i] * 2;
          ctx.moveTo(pts[st], pts[st + 1]);
          for (let j = st + 2; j < en; j += 2) ctx.lineTo(pts[j], pts[j + 1]);
          any = true;
        }
      }
      if (any) {
        if (style.fill) {
          ctx.fillStyle = style.fill;
          ctx.fill('evenodd');
        }
        ctx.lineCap = 'round';
        ctx.lineJoin = 'round';
        ctx.lineWidth = style.width / scale;
        ctx.strokeStyle = style.color;
        ctx.stroke();
      }
      ctx.restore();
    }
  }

  function drawWorldTextureViewport(ctx, cw, ch, cam, scale, tex) {
    if (!tex) return;
    const worldW = 2 * scale;
    const worldH = scale;
    const left = cw / 2 - cam.cx * scale;
    const top = ch / 2 - cam.cy * scale;
    for (let k = -2; k <= 2; k++) {
      const tx = left + k * worldW;
      const ix0 = Math.max(0, -tx);
      const ix1 = Math.min(worldW, cw - tx);
      if (ix1 <= ix0) continue;
      const iy0 = Math.max(0, -top);
      const iy1 = Math.min(worldH, ch - top);
      if (iy1 <= iy0) continue;
      const sx0 = ix0 / worldW * tex.width;
      const sx1 = ix1 / worldW * tex.width;
      const sy0 = iy0 / worldH * tex.height;
      const sy1 = iy1 / worldH * tex.height;
      const sw = Math.max(0.5, sx1 - sx0);
      const sh = Math.max(0.5, sy1 - sy0);
      ctx.drawImage(tex, sx0, sy0, sw, sh, tx + ix0, top + iy0, ix1 - ix0, iy1 - iy0);
    }
  }

  function hideMapDetailWhileMoving() {
    if (mapDetailTimer) { clearTimeout(mapDetailTimer); mapDetailTimer = 0; }
    mapDetailSuppressed = true;
  }

  function restoreMapDetailSoon(delay) {
    if (mapDetailTimer) clearTimeout(mapDetailTimer);
    mapDetailTimer = setTimeout(() => {
      mapDetailTimer = 0;
      if (!mapDetailSuppressed) return;
      mapDetailSuppressed = false;
      if (ui.mapOpen) renderMap();
    }, delay || 140);
  }

  function showMapDetailNow() {
    if (mapDetailTimer) { clearTimeout(mapDetailTimer); mapDetailTimer = 0; }
    if (!mapDetailSuppressed) return;
    mapDetailSuppressed = false;
    if (ui.mapOpen) renderMap();
  }

  function requestMapRedraw() {
    if (mapRedrawPending) return;
    mapRedrawPending = true;
    const raf = window.requestAnimationFrame || ((cb) => setTimeout(cb, 16));
    raf(() => {
      mapRedrawPending = false;
      if (ui.mapOpen) renderMap();
    });
  }

  function drawMapLabels(ctx, cw, ch, cam, scale, vb, pal) {
    const data = mapLabelsData;
    if (!data) return;
    const shifts = mapWrapShifts(vb);
    const placed = [];
    // Choose label detail by how much of the world is visible, not just raw zoom.
    // >40 deg wide: country/state names only; 12-40 deg (~several states): main
    // cities; <=12 deg (about a state or closer): every city/town in the dataset
    // competes for space, with collision avoidance revealing more as you zoom in.
    const viewSpanLon = 360 * cw / (2 * scale);
    const cityMode = viewSpanLon > 40 ? 'none' : (viewSpanLon > 12 ? 'major' : 'all');
    const maxPlaced = cityMode === 'all' ? 160 : 110;
    const tryLabel = (e, font, color, maxW, cacheKey) => {
      if (placed.length >= maxPlaced || !e || !e.name) return false;
      ctx.font = font;
      if (e[cacheKey] === undefined) e[cacheKey] = ctx.measureText(e.name).width;
      const tw = e[cacheKey];
      if (tw > maxW) return false;
      for (let si = 0; si < shifts.length; si++) {
        const sx = cw / 2 + (e.wx + shifts[si] - cam.cx) * scale;
        if (sx < -tw / 2 || sx > cw + tw / 2) continue;
        const sy = ch / 2 + (e.wy - cam.cy) * scale;
        if (sy < 8 || sy > ch - 7) continue;
        const x0 = sx - tw / 2 - 3, x1 = sx + tw / 2 + 3;
        const y0 = sy - 6, y1 = sy + 6;
        let hit = false;
        for (let j = 0; j < placed.length; j++) {
          const r = placed[j];
          if (x0 < r[2] && x1 > r[0] && y0 < r[3] && y1 > r[1]) { hit = true; break; }
        }
        if (hit) continue;
        placed.push([x0, y0, x1, y1]);
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.lineJoin = 'round';
        ctx.lineWidth = 3;
        ctx.globalAlpha = 0.88;
        ctx.strokeStyle = pal.bg;
        ctx.strokeText(e.name, sx, sy);
        ctx.globalAlpha = 1;
        ctx.fillStyle = color;
        ctx.fillText(e.name, sx, sy);
        return true;
      }
      return false;
    };

    // Territory/country names first (lowest priority in collisions). When
    // zoomed into a large country at state level, its own name steps aside so
    // state and city labels stay readable; smaller countries still keep theirs.
    let n = 0;
    const stats = { countries: 0, states: 0, cities: 0 };
    for (let i = 0; i < data.countries.length && n < 22; i++) {
      const e = data.countries[i];
      if (cityMode === 'all' && e.rank <= 3) continue;
      const minZ = e.rank <= 3 ? 0.9 : (e.rank <= 4 ? 1.3 : (e.rank <= 5 ? 2.0 : (e.rank <= 6 ? 3.0 : 4.0)));
      if (cam.zoom < minZ) continue;
      if (tryLabel(e, '700 10px "DejaVu Sans", sans-serif', pal.label, 150, 'wC')) n++;
    }
    stats.countries = n;
    // State/province names appear once regional detail is loaded.
    n = 0;
    const stateLimit = cityMode === 'all' ? 28 : 22;
    for (let i = 0; i < data.states.length && n < stateLimit; i++) {
      const e = data.states[i];
      const minZ = Math.max(1.4, e.minZoom * 0.55);
      if (cam.zoom < minZ) continue;
      if (tryLabel(e, '600 9.5px "DejaVu Sans", sans-serif', pal.labelSub, 145, 'wS')) n++;
    }
    stats.states = n;
    // Cities/towns: none at country scale, main cities at multi-state scale,
    // all named places at state/local scale.
    n = 0;
    if (cityMode !== 'none') {
      const cityZooms = [1.1, 1.2, 1.4, 1.7, 2.2, 3.0, 4.0, 5.5, 7.5, 11.0, 16.0];
      const cityLimit = cityMode === 'all' ? 110 : 45;
      n = 0;
      for (let i = 0; i < data.cities.length && n < cityLimit; i++) {
        const e = data.cities[i];
        if (cityMode === 'major') {
          if (!(e.capital || e.scalerank <= 4 || e.pop >= 100000)) continue;
          const minZ = cityZooms[clamp(e.scalerank, 0, cityZooms.length - 1)];
          if (cam.zoom < minZ) continue;
        }
        const font = e.capital ? '700 9px "DejaVu Sans", sans-serif' : '600 9px "DejaVu Sans", sans-serif';
        if (tryLabel(e, font, pal.labelSub, 140, e.capital ? 'wCap' : 'wCit')) n++;
      }
    }
    stats.cities = n;
    ui.mapLabelStats = stats;
    ui.mapLabelCount = placed.length;
  }

  function renderMap() {
    if (!ui.mapOpen) return;
    const m = setupMapCanvas();
    if (!m) return;
    const cw = m.cw;
    const ch = m.ch;
    const ctx = m.ctx;
    if (!ui.mapCam) ui.mapCam = { cx: 1, cy: 0.5, zoom: 1 };
    clampMapCam(cw, ch);
    const cam = ui.mapCam;
    const base = Math.min(cw / 2, ch);
    const scale = base * cam.zoom;

    const pal = mapPalette();
    ctx.fillStyle = pal.bg;
    ctx.fillRect(0, 0, cw, ch);

    const vb = viewWorldBounds(cw, ch, cam, scale);
    ensureMapDetail(vb);
    let located = nodesForDisplay().filter(nodeHasPosition);
    if (ui.mapFocusNode) {
      const fn = nodeByNum(ui.mapFocusNode);
      if (fn && nodeHasPosition(fn) && !located.some((x) => x.num === fn.num)) located = located.concat([fn]);
    }
    const totalLocated = (state.nodes || []).filter(nodeHasPosition).length;

    // Land: high-detail vector coastlines when zoomed in, cached 110m texture otherwise.
    ctx.lineJoin = 'round';
    if (cam.zoom >= MAP_DETAIL_ZOOM && mapLandRings && mapLandRings.n && !mapDetailSuppressed) {
      drawDetailLand(ctx, cw, ch, cam, scale, vb, pal);
    } else {
      // Fast cached texture while panning/zooming; full coastlines return when still.
      drawWorldTextureViewport(ctx, cw, ch, cam, scale, buildWorldTexture());
    }

    // Graticule (gets finer as the user zooms in)
    let grateStep = 30;
    if (cam.zoom >= 1500) grateStep = 0.05;
    else if (cam.zoom >= 400) grateStep = 0.1;
    else if (cam.zoom >= 120) grateStep = 0.5;
    else if (cam.zoom >= 40) grateStep = 1;
    else if (cam.zoom >= 15) grateStep = 5;
    else if (cam.zoom >= 5) grateStep = 10;
    ctx.lineWidth = 1;
    const gshifts = mapWrapShifts(vb);
    for (let si = 0; si < gshifts.length; si++) {
      const shift = gshifts[si];
      const wxMin = Math.max(0, vb.minX - shift);
      const wxMax = Math.min(2, vb.maxX - shift);
      if (wxMax < 0 || wxMin > 2) continue;
      const k0 = Math.max(0, Math.ceil(wxMin * 180 / grateStep - 1e-9));
      const k1 = Math.min(Math.round(360 / grateStep) - 1, Math.floor(wxMax * 180 / grateStep + 1e-9));
      for (let k = k0; k <= k1; k++) {
        const wx = k * grateStep / 180;
        const sx = cw / 2 + (wx + shift - cam.cx) * scale;
        if (sx < -1 || sx > cw + 1) continue;
        ctx.strokeStyle = Math.abs(wx - 1) < 1e-9 ? pal.gridMajor : pal.grid;
        ctx.beginPath();
        ctx.moveTo(sx, 0);
        ctx.lineTo(sx, ch);
        ctx.stroke();
      }
    }
    const latTop = 90 - vb.minY * 180;
    const latBottom = 90 - vb.maxY * 180;
    const j0 = Math.max(1, Math.ceil((Math.min(latTop, latBottom) + 90) / grateStep - 1e-9));
    const j1 = Math.min(Math.round(180 / grateStep) - 1, Math.floor((Math.max(latTop, latBottom) + 90) / grateStep + 1e-9));
    for (let k = j0; k <= j1; k++) {
      const lat = -90 + k * grateStep;
      const wy = (90 - lat) / 180;
      const sy = ch / 2 + (wy - cam.cy) * scale;
      if (sy < -1 || sy > ch + 1) continue;
      ctx.strokeStyle = Math.abs(lat) < 1e-6 ? pal.gridEq : pal.grid;
      ctx.beginPath();
      ctx.moveTo(0, sy);
      ctx.lineTo(cw, sy);
      ctx.stroke();
    }

    // Optional soft estimated-coverage blobs for located nodes, drawn under
    // map detail labels and above the base land/grid.
    drawMapCoverage(ctx, cw, ch, cam, scale, vb, located, pal);

    // Regional vector layers and labels are suspended while moving so
    // dragging/zooming only pays for the cached texture, grid and markers.
    ui.mapLabelCount = 0;
    ui.mapLabelStats = { countries: 0, states: 0, cities: 0 };
    if (!mapDetailSuppressed) {
      const detailSpanLon = 360 * cw / (2 * scale);
      if (cam.zoom >= 3.0) {
        drawDetailLayer(ctx, 'countries', { width: 0.8, color: pal.country }, cw, ch, cam, scale, vb);
        drawDetailLayer(ctx, 'states', { width: 0.95, color: pal.state }, cw, ch, cam, scale, vb);
      }
      if (detailSpanLon <= 18) {
        drawDetailLayer(ctx, 'urban', { width: 0.55, color: pal.urbanLine, fill: pal.urban }, cw, ch, cam, scale, vb);
      }
      if (detailSpanLon <= 20) {
        drawDetailLayer(ctx, 'rivers', { width: 0.75, color: pal.river }, cw, ch, cam, scale, vb);
        drawDetailLayer(ctx, 'lakes', { width: 0.65, color: pal.lakeLine, fill: pal.lake }, cw, ch, cam, scale, vb);
      }
      if (detailSpanLon <= 35) drawDetailLayer(ctx, 'rail', { width: 0.8, color: pal.rail }, cw, ch, cam, scale, vb);
      if (cam.zoom >= 4.0) drawDetailLayer(ctx, 'major', { width: 1.35, color: pal.road }, cw, ch, cam, scale, vb);
      if (cam.zoom >= 8.0) drawDetailLayer(ctx, 'minor', { width: 0.9, color: pal.street }, cw, ch, cam, scale, vb);
      if (detailSpanLon <= 12) drawDetailLayer(ctx, 'local', { width: 0.7, color: pal.localRoad }, cw, ch, cam, scale, vb);
      drawMapLabels(ctx, cw, ch, cam, scale, vb, pal);
    }

    // Markers: nodes whose dots or labels would overlap at this zoom are
    // grouped into a numbered bubble; bubbles split automatically as the map
    // zooms in and their member boxes stop overlapping.
    const zoomFactor = cam.zoom > 500 ? 0.55 : cam.zoom > 150 ? 0.7 : cam.zoom > 50 ? 0.85 : 1;
    const copies = [];
    ctx.font = '600 10px "DejaVu Sans", sans-serif';
    ctx.textBaseline = 'middle';
    for (let i = 0; i < located.length; i++) {
      const n = located[i];
      const p = mapProject(Number(n.latitude), Number(n.longitude));
      for (const shift of [-2, 0, 2]) {
        const sx = cw / 2 + (p.wx + shift - cam.cx) * scale;
        const sy = ch / 2 + (p.wy - cam.cy) * scale;
        if (sx < -18 || sx > cw + 18 || sy < -18 || sy > ch + 18) continue;
        const isSelf = !!n.is_self;
        const r = Math.max(2.2, (isSelf ? 6.5 : (n.hops_away === 0 ? 5 : 4)) * zoomFactor);
        const halo = r + (zoomFactor < 1 ? 1.5 : 2.5);
        const label = n.short_name || shortLabel(n.num);
        if (mapNodeLabelWidths[label] === undefined) mapNodeLabelWidths[label] = ctx.measureText(label).width;
        const tw = mapNodeLabelWidths[label];
        const gap = gapForMarker(isSelf);
        let tx = sx + gap;
        if (tx + tw > cw - 4) tx = sx - gap - tw;
        if (tx < 4) tx = 4;
        const ty = clamp(sy, 10, ch - 8);
        const x0 = Math.min(sx - halo - 2, tx - 2);
        const x1 = Math.max(sx + halo + 2, tx + tw + 2);
        const y0 = Math.min(sy - halo - 2, ty - 6);
        const y1 = Math.max(sy + halo + 2, ty + 6);
        copies.push({
          n, sx, sy, isSelf, r, halo, label, tw, tx, ty,
          box: [x0, y0, x1, y1],
        });
      }
    }

    const parent = new Array(copies.length);
    for (let i = 0; i < parent.length; i++) parent[i] = i;
    const find = (x) => {
      while (parent[x] !== x) { parent[x] = parent[parent[x]]; x = parent[x]; }
      return x;
    };
    const union = (a, b) => {
      const ra = find(a), rb = find(b);
      if (ra !== rb) parent[rb] = ra;
    };
    for (let i = 0; i < copies.length; i++) {
      const a = copies[i].box;
      for (let j = i + 1; j < copies.length; j++) {
        if (copies[i].n.num === copies[j].n.num) continue;
        const b = copies[j].box;
        if (a[0] <= b[2] && a[2] >= b[0] && a[1] <= b[3] && a[3] >= b[1]) union(i, j);
      }
    }
    const groups = new Map();
    for (let i = 0; i < copies.length; i++) {
      const root = find(i);
      let g = groups.get(root);
      if (!g) { g = []; groups.set(root, g); }
      g.push(copies[i]);
    }

    ui.mapHits = [];
    ui.mapClusterHits = [];
    const markers = [];
    ctx.font = '600 10px "DejaVu Sans", sans-serif';
    ctx.textBaseline = 'middle';
    groups.forEach((group) => {
      const byNum = new Map();
      for (let i = 0; i < group.length; i++) {
        if (!byNum.has(group[i].n.num)) byNum.set(group[i].n.num, group[i]);
      }
      const members = Array.from(byNum.values());
      if (members.length > 1) {
        let cx = 0, cy = 0, hasFocus = false;
        for (let i = 0; i < members.length; i++) {
          cx += members[i].sx; cy += members[i].sy;
          if (members[i].n.num === ui.mapFocusNode) hasFocus = true;
        }
        cx /= members.length; cy /= members.length;
        const radius = 10 + Math.min(10, Math.sqrt(members.length) * 2.2);
        ctx.beginPath();
        ctx.arc(cx, cy, radius + 2.5, 0, Math.PI * 2);
        ctx.fillStyle = 'rgba(6,14,11,0.86)';
        ctx.fill();
        ctx.beginPath();
        ctx.arc(cx, cy, radius, 0, Math.PI * 2);
        ctx.fillStyle = pal.cluster;
        ctx.fill();
        ctx.lineWidth = 1.6;
        ctx.strokeStyle = pal.clusterInk;
        ctx.stroke();
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.font = '800 10px "DejaVu Sans", sans-serif';
        ctx.fillStyle = pal.clusterInk;
        ctx.fillText(String(members.length), cx, cy + 0.5);
        if (hasFocus) {
          ctx.beginPath();
          ctx.arc(cx, cy, radius + 5, 0, Math.PI * 2);
          ctx.lineWidth = 1.8;
          ctx.strokeStyle = '#ffd166';
          ctx.stroke();
        }
        ui.mapClusterHits.push({
          x: cx, y: cy, r: radius,
          nodes: members.map((m) => m.n.num),
        });
      } else {
        const c = members[0];
        ctx.beginPath();
        ctx.arc(c.sx, c.sy, c.halo, 0, Math.PI * 2);
        ctx.fillStyle = 'rgba(6,14,11,0.82)';
        ctx.fill();
        ctx.beginPath();
        ctx.arc(c.sx, c.sy, c.r, 0, Math.PI * 2);
        ctx.fillStyle = c.isSelf ? '#1ed760' : `hsl(${hue(c.n.num)},64%,62%)`;
        ctx.fill();
        ctx.lineWidth = c.isSelf ? 2 : 1;
        ctx.strokeStyle = c.isSelf ? '#04150c' : 'rgba(4,12,9,0.9)';
        ctx.stroke();
        if (c.n.num === ui.mapFocusNode) {
          ctx.beginPath();
          ctx.arc(c.sx, c.sy, c.r + 5.5, 0, Math.PI * 2);
          ctx.lineWidth = 1.8;
          ctx.strokeStyle = '#ffd166';
          ctx.stroke();
        }
        ui.mapHits.push({ x: c.sx, y: c.sy, num: c.n.num });
        markers.push(c);
      }
    });

    // Labels (on top of dots) — left-aligned beside each single marker, with
    // the bounds precomputed above so labels never overlap marker dots.
    if (!mapDetailSuppressed && markers.length) {
      ctx.font = '600 10px "DejaVu Sans", sans-serif';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'middle';
      for (let i = 0; i < markers.length; i++) {
        const mk = markers[i];
        ctx.lineWidth = 3;
        ctx.strokeStyle = 'rgba(4,10,8,0.88)';
        ctx.strokeText(mk.label, mk.tx, mk.ty);
        ctx.fillStyle = mk.isSelf ? '#d9ffe8' : '#e2eeea';
        ctx.fillText(mk.label, mk.tx, mk.ty);
      }
    }

    // Waypoint markers (diamonds) drawn above node labels.
    const allWps = allActiveWaypoints();
    const hiddenWps = allWps.filter(isWaypointHidden);
    const wps = ui.showWaypoints === false ? [] : allWps.filter((w) => !isWaypointHidden(w));
    ui.mapWpHits = [];
    const wpMarkers = [];
    for (let i = 0; i < wps.length; i++) {
      const wp = wps[i];
      const p = mapProject(Number(wp.latitude), Number(wp.longitude));
      for (const shift of [-2, 0, 2]) {
        const sx = cw / 2 + (p.wx + shift - cam.cx) * scale;
        const sy = ch / 2 + (p.wy - cam.cy) * scale;
        if (sx < -14 || sx > cw + 14 || sy < -14 || sy > ch + 14) continue;
        ctx.save();
        ctx.translate(sx, sy);
        ctx.rotate(Math.PI / 4);
        const sz = 4.2;
        ctx.fillStyle = '#ffd166';
        ctx.strokeStyle = 'rgba(5,10,8,0.92)';
        ctx.lineWidth = 2;
        ctx.fillRect(-sz, -sz, sz * 2, sz * 2);
        ctx.strokeRect(-sz, -sz, sz * 2, sz * 2);
        ctx.restore();
        ui.mapWpHits.push({ x: sx, y: sy, wp });
        wpMarkers.push({ x: sx, y: sy, label: wp.name || 'Waypoint' });
      }
    }
    if (!mapDetailSuppressed && wpMarkers.length) {
      ctx.font = '700 10px "DejaVu Sans", sans-serif';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'middle';
      for (let i = 0; i < wpMarkers.length; i++) {
        const mk = wpMarkers[i];
        const tw = ctx.measureText(mk.label).width;
        let tx = mk.x + 9;
        if (tx + tw > cw - 4) tx = mk.x - 9 - tw;
        if (tx < 4) tx = 4;
        const ty = clamp(mk.y, 10, ch - 8);
        ctx.lineWidth = 3;
        ctx.strokeStyle = 'rgba(4,10,8,0.88)';
        ctx.strokeText(mk.label, tx, ty);
        ctx.fillStyle = '#ffe9a8';
        ctx.fillText(mk.label, tx, ty);
      }
    }

    if (els.mapWaypointBtn) els.mapWaypointBtn.classList.toggle('active', !!ui.waypointDrop);
    if (els.mapWaypointsBtn) {
      const on = ui.showWaypoints !== false;
      els.mapWaypointsBtn.classList.toggle('active', on);
      els.mapWaypointsBtn.setAttribute('aria-pressed', on ? 'true' : 'false');
    }
    if (els.mapHiddenWaypointsBtn) {
      els.mapHiddenWaypointsBtn.classList.toggle('hidden', hiddenWps.length === 0);
      els.mapHiddenWaypointsBtn.textContent = hiddenWps.length ? `Hidden ${hiddenWps.length}` : 'Hidden';
    }
    if (els.mapCoverageBtn) {
      const on = mapCoverageEnabled();
      els.mapCoverageBtn.classList.toggle('active', on);
      els.mapCoverageBtn.setAttribute('aria-pressed', on ? 'true' : 'false');
    }
    if (els.mapCoverageLegend) {
      const on = mapCoverageEnabled() && located.length > 0;
      els.mapCoverageLegend.classList.toggle('hidden', !on);
      if (on) {
        const est = mapCoverageEstimate();
        els.mapCoverageLegend.textContent = `Coverage ~${est.km} km direct est. · ${est.label}`;
      }
    }
    if (els.mapTitle) {
      const suffix = wps.length ? ` · ${wps.length} WP` : '';
      els.mapTitle.textContent = (located.length ? `NODE MAP · ${located.length} LOCATED` : 'NODE MAP') + suffix;
    }
    if (els.mapFoot) {
      const hidden = Math.max(0, totalLocated - located.length);
      const wpNote = wps.length ? ` · ${wps.length} waypoint${wps.length === 1 ? '' : 's'}` : '';
      const dropNote = ui.waypointDrop ? ' · tap map to place waypoint' : '';
      if (located.length) {
        els.mapFoot.textContent = `${located.length} located${hidden ? ` · ${hidden} hidden by filters` : ''}${wpNote} · tap marker for details · wheel/knob zooms · drag pans${dropNote}`;
      } else if (totalLocated) {
        els.mapFoot.textContent = `No located nodes match the active filters.${wpNote}${dropNote}`;
      } else {
        els.mapFoot.textContent = `No nodes with position reported yet — drag to pan the world map.${wpNote}${dropNote}`;
      }
    }
  }

  function mapAction(act) {
    if (!ui.mapCam) return;
    const cw = els.mapCanvas.clientWidth || 1;
    const ch = els.mapCanvas.clientHeight || 1;
    const base = Math.min(cw / 2, ch);
    const scale = base * ui.mapCam.zoom;
    const step = 70 / scale;
    if (act === 'up') { zoomMap(0.8, true); return; }
    else if (act === 'down') { zoomMap(1.25, true); return; }
    else if (act === 'left') ui.mapCam.cx -= step;
    else if (act === 'right') ui.mapCam.cx += step;
    else if (act === 'select') {
      const cluster = pickMapCluster(cw / 2, ch / 2, 80);
      if (cluster) { openClusterPicker(cluster); return; }
      const num = pickMapNode(cw / 2, ch / 2, 80);
      if (num) { openNodeDetail(num); return; }
    } else {
      return;
    }
    clampMapCam(cw, ch);
    if (act === 'left' || act === 'right') {
      hideMapDetailWhileMoving();
      renderMap();
      restoreMapDetailSoon(130);
    } else {
      renderMap();
    }
  }

  function zoomMap(factor, transient) {
    if (!ui.mapCam) return;
    ui.mapCam.zoom = clamp(ui.mapCam.zoom * factor, 1, MAP_MAX_ZOOM);
    clampMapCam();
    if (transient) {
      hideMapDetailWhileMoving();
      renderMap();
      restoreMapDetailSoon(130);
    } else {
      if (mapDetailTimer) { clearTimeout(mapDetailTimer); mapDetailTimer = 0; }
      mapDetailSuppressed = false;
      renderMap();
    }
  }

  function openMap() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    if (ui.channelModal) closeChannelModal();
    if (ui.nodesFilterOpen) closeNodesFilterModal();
    ui.nodeDetail = null;
    ui.mapOpen = true;
    ui.mapFocusNode = null;
    ui.mapCam = null;
    if (mapPrefetchTimer) { clearTimeout(mapPrefetchTimer); mapPrefetchTimer = 0; }
    if (mapLandRings === null) loadMapLand();
    loadMapLabels();
    buildWorldTexture();
    ui.mapFitting = true;
    render();
    ui.mapFitting = false;
    fitMap();
  }

  function closeMap() {
    guardTap();
    ui.mapOpen = false;
    ui.mapFocusNode = null;
    ui.waypointDrop = false;
    mapDrag = null;
    if (mapDetailTimer) { clearTimeout(mapDetailTimer); mapDetailTimer = 0; }
    mapDetailSuppressed = false;
    render();
  }

  /* ---------------- waypoints & map helpers ---------------- */

  const WAYPOINT_NEVER_EXPIRE = 0x7FFFFFFF;
  const WAYPOINT_EXPIRY_OPTIONS = [
    { key: 'never', label: 'Never', seconds: 0 },
    { key: '1h', label: '1 hour', seconds: 3600 },
    { key: '8h', label: '8 hours', seconds: 8 * 3600 },
    { key: '1d', label: '1 day', seconds: 86400 },
    { key: '3d', label: '3 days', seconds: 3 * 86400 },
    { key: '7d', label: '7 days', seconds: 7 * 86400 },
    { key: '30d', label: '30 days', seconds: 30 * 86400 },
  ];
  const HIDDEN_WAYPOINTS_KEY = 'meshthing.hiddenWaypoints.v1';
  const hiddenWaypointIds = (() => {
    try {
      const raw = JSON.parse(localStorage.getItem(HIDDEN_WAYPOINTS_KEY) || '[]');
      return new Set((Array.isArray(raw) ? raw : []).map((v) => String(v)));
    } catch (e) {
      return new Set();
    }
  })();

  function saveHiddenWaypoints() {
    try { localStorage.setItem(HIDDEN_WAYPOINTS_KEY, JSON.stringify(Array.from(hiddenWaypointIds))); } catch (e) { /* ignore */ }
  }

  function isWaypointHidden(wp) {
    return !!wp && hiddenWaypointIds.has(String(wp.id));
  }

  function waypointExpiryIsNever(expire) {
    const e = Number(expire) || 0;
    return e === 0 || e >= WAYPOINT_NEVER_EXPIRE;
  }

  function waypointExpiryText(wp) {
    return waypointExpiryIsNever(wp && wp.expire) ? 'Never expires' : `Expires ${fmtTime(wp.expire)}`;
  }

  function waypointExpiryOption(key) {
    return WAYPOINT_EXPIRY_OPTIONS.find((o) => o.key === key) || WAYPOINT_EXPIRY_OPTIONS.find((o) => o.key === '7d');
  }

  function waypointDefaultExpiryKey() {
    try {
      const key = localStorage.getItem('meshthing.waypointExpiryKey') || '7d';
      return WAYPOINT_EXPIRY_OPTIONS.some((o) => o.key === key) ? key : '7d';
    } catch (e) { return '7d'; }
  }

  function allActiveWaypoints() {
    const now = Math.floor(Date.now() / 1000);
    return ((state && state.waypoints) || []).filter((w) => {
      if (!w || !Number.isFinite(Number(w.latitude)) || !Number.isFinite(Number(w.longitude))) return false;
      if (Number(w.expire) > 0 && !waypointExpiryIsNever(w.expire) && Number(w.expire) < now) return false;
      return true;
    });
  }

  function activeWaypoints() {
    return allActiveWaypoints().filter((w) => !isWaypointHidden(w));
  }

  function visibleWaypoints() {
    return ui.showWaypoints === false ? [] : activeWaypoints();
  }

  function toggleWaypointsDisplay() {
    ui.showWaypoints = ui.showWaypoints === false;
    try { localStorage.setItem('meshthing.showWaypoints', ui.showWaypoints ? '1' : '0'); } catch (e) { /* ignore */ }
    if (ui.mapOpen) renderMap();
    toast(ui.showWaypoints ? 'Waypoints shown' : 'Waypoints hidden', 1800);
  }

  function unhideAllWaypoints() {
    if (!hiddenWaypointIds.size) return;
    hiddenWaypointIds.clear();
    saveHiddenWaypoints();
    if (ui.mapOpen) renderMap();
    toast('Hidden waypoints shown', 1800);
  }

  function hideWaypoint(wp) {
    if (!wp) return;
    hiddenWaypointIds.add(String(wp.id));
    saveHiddenWaypoints();
    ui.waypointModal = null;
    renderWaypointModal();
    if (ui.mapOpen) renderMap();
    toast('Waypoint hidden on this Car Thing', 2200);
  }

  function findWaypointById(id) {
    return allActiveWaypoints().find((w) => String(w.id) === String(id)) || null;
  }

  function setWaypointHidden(wp, hidden) {
    if (!wp) return;
    if (hidden) hiddenWaypointIds.add(String(wp.id));
    else hiddenWaypointIds.delete(String(wp.id));
    saveHiddenWaypoints();
    if (ui.mapOpen) renderMap();
    if (ui.waypointListOpen) renderWaypointListModal();
  }

  function openWaypointList() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    ui.waypointListOpen = true;
    renderWaypointListModal();
  }

  function closeWaypointList() {
    guardTap();
    ui.waypointListOpen = false;
    if (els.waypointListModal) {
      els.waypointListModal.classList.add('hidden');
      els.waypointListModal.innerHTML = '';
    }
  }

  function waypointChannelText(index) {
    const ch = waypointChannels().find((c) => Number(c.index) === Number(index));
    return ch ? waypointChannelLabel(ch) : `Channel #${Number(index) || 0}`;
  }

  function renderWaypointListModal() {
    if (!els.waypointListModal) return;
    if (!ui.waypointListOpen) {
      els.waypointListModal.classList.add('hidden');
      els.waypointListModal.innerHTML = '';
      return;
    }
    const waypoints = allActiveWaypoints();
    const selfN = selfNode();
    const from = nodeCoords(selfN);
    let rows = '';
    for (let i = 0; i < waypoints.length; i++) {
      const wp = waypoints[i];
      const hidden = isWaypointHidden(wp);
      const to = { lat: Number(wp.latitude), lon: Number(wp.longitude) };
      const rel = distanceBearingText(from, to);
      const meta = [
        waypointChannelText(wp.channel),
        wp.description || '',
        waypointExpiryText(wp),
        rel ? `${rel} from connected node` : ''
      ].filter(Boolean).join(' · ');
      rows += `<div class="waypoint-list-row" data-waypoint-list-id="${esc(wp.id)}" role="button" tabindex="0">
          <div class="waypoint-list-main">
            <div class="wp-name"><span class="emoji-glyph">${esc(waypointIconText(wp))}</span> ${esc(wp.name || 'Waypoint')}${hidden ? ' <span class="sync">hidden</span>' : ''}</div>
            <div class="wp-meta">${esc(meta)}</div>
          </div>
          <button class="btn" type="button" data-waypoint-list-hide="${esc(wp.id)}">${hidden ? 'Show' : 'Hide'}</button>
        </div>`;
    }
    const inner = `<div class="modal-head">
        <h3>Waypoints (${waypoints.length})</h3>
        <button class="btn" id="waypointListCloseBtn" type="button">Close</button>
      </div>
      <div class="setting-sub section-help">Tap a waypoint to close this list and center the map on it.</div>
      ${waypoints.length ? `<div class="waypoint-list">${rows}</div>` : '<div class="hint">No active waypoints.</div>'}`;
    els.waypointListModal.classList.remove('hidden');
    els.waypointListModal.innerHTML = `<div class="modal-card waypoint-list-card">${inner}</div>`;
  }

  function centerMapOnWaypoint(wp) {
    if (!wp) return;
    if (isWaypointHidden(wp)) {
      hiddenWaypointIds.delete(String(wp.id));
      saveHiddenWaypoints();
    }
    ui.tab = 'nodes';
    ui.mapOpen = true;
    ui.mapFocusNode = null;
    const p = mapProject(Number(wp.latitude), Number(wp.longitude));
    const zoom = Math.max(40, Number(ui.mapCam && ui.mapCam.zoom) || 1);
    ui.mapCam = { cx: p.wx, cy: p.wy, zoom };
    closeWaypointList();
    render();
    const cw = els.mapCanvas.clientWidth || 1;
    const ch = els.mapCanvas.clientHeight || 1;
    clampMapCam(cw, ch);
    renderMap();
    toast('Centered on ' + (wp.name || 'Waypoint'), 1800);
  }

  function waypointIconText(wp) {
    const code = Number(wp && wp.icon) || 0x1F4CD;
    try { return String.fromCodePoint(code); } catch (e) { return '📍'; }
  }

  function mapScreenToLatLon(px, py) {
    if (!ui.mapCam) return null;
    const cw = els.mapCanvas.clientWidth || 1;
    const ch = els.mapCanvas.clientHeight || 1;
    const scale = Math.min(cw / 2, ch) * ui.mapCam.zoom;
    const wx = ui.mapCam.cx + (px - cw / 2) / scale;
    const wy = ui.mapCam.cy + (py - ch / 2) / scale;
    let lon = wx * 180 - 180;
    lon = ((lon + 180) % 360 + 360) % 360 - 180;
    const lat = clamp(90 - wy * 180, -90, 90);
    return { lat: Math.round(lat * 1e5) / 1e5, lon: Math.round(lon * 1e5) / 1e5 };
  }

  function pickMapWaypoint(px, py, maxDist) {
    const hits = ui.mapWpHits || [];
    let best = null, bestD = (maxDist || 18) * (maxDist || 18);
    for (let i = 0; i < hits.length; i++) {
      const dx = hits[i].x - px, dy = hits[i].y - py;
      const d = dx * dx + dy * dy;
      if (d <= bestD) { bestD = d; best = hits[i].wp; }
    }
    return best;
  }

  function openWaypointView(wp) {
    guardTap();
    if (!wp) return;
    if (ui.kb) closeKeyboard(true);
    ui.waypointModal = { mode: 'view', wp, busy: false, error: '', confirmDelete: false };
    renderWaypointModal();
  }

  function waypointChannels() {
    const list = Array.isArray(state && state.channels) ? state.channels.slice() : [];
    list.sort((a, b) => Number(a.index) - Number(b.index));
    if (!list.length) list.push({ index: 0, name: 'Primary', role: 'primary', primary: true });
    return list;
  }

  function waypointChannelLabel(ch) {
    if (!ch) return 'Primary (#0)';
    const name = ch.name || `Channel ${Number(ch.index) + 1}`;
    return `${name} (#${Number(ch.index)})${ch.primary ? ' · primary' : ''}`;
  }

  function openWaypointComposer(lat, lon) {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    const chs = waypointChannels();
    let channel = 0;
    for (let i = 0; i < chs.length; i++) {
      if (chs[i].primary || Number(chs[i].index) === 0) { channel = Number(chs[i].index); break; }
    }
    ui.waypointModal = { mode: 'new', lat, lon, name: 'Waypoint', description: '', channel, expireKey: waypointDefaultExpiryKey(), busy: false, error: '' };
    renderWaypointModal();
  }

  function closeWaypointModal() {
    guardTap();
    if (!ui.waypointModal) return;
    if (ui.kb && ui.kb.target === 'field' && !ui.kb.el) closeKeyboard(false);
    ui.waypointModal = null;
    if (els.waypointModal) {
      els.waypointModal.classList.add('hidden');
      els.waypointModal.innerHTML = '';
    }
  }

  function renderWaypointModal() {
    if (!els.waypointModal) return;
    const m = ui.waypointModal;
    if (!m) {
      els.waypointModal.classList.add('hidden');
      els.waypointModal.innerHTML = '';
      return;
    }
    let inner = '';
    if (m.mode === 'view') {
      const wp = m.wp;
      const selfN = selfNode();
      const from = nodeCoords(selfN), to = { lat: Number(wp.latitude), lon: Number(wp.longitude) };
      const distKm = haversineKm(from, to);
      const brg = bearingDeg(from, to);
      const distText = distKm === null ? 'Unavailable' : fmtDistance(distKm);
      const headingText = brg === null ? '—' : `${compassLabel(brg)} (${Math.round(brg)}°)`;
      const expire = waypointExpiryText(wp);
      const busy = !!m.busy;
      inner = `<div class="modal-head">
          <h3>Waypoint</h3>
          <button class="btn" id="waypointCloseBtn" type="button"${busy ? ' disabled' : ''}>Close</button>
        </div>
        <div class="setting-title"><span class="emoji-glyph">${esc(waypointIconText(wp))}</span> ${esc(wp.name || 'Waypoint')}</div>
        ${wp.description ? `<div class="waypoint-desc">${esc(wp.description)}</div>` : ''}
        <div class="waypoint-coords">${Number(wp.latitude).toFixed(5)}, ${Number(wp.longitude).toFixed(5)}</div>
        <div class="waypoint-nav">
          <div class="kv"><span class="k">Distance to pin</span><span class="v">${esc(distText)}</span></div>
          <div class="kv"><span class="k">Heading to pin</span><span class="v">${esc(headingText)}</span></div>
        </div>
        ${from ? '' : '<div class="hint">Connected node has no position report, so distance and heading are unavailable.</div>'}
        <div class="hint">Shared by ${esc(wp.from ? nodeLabel(wp.from) : 'mesh node')} · ${esc(wp.time ? fmtTime(wp.time) : '')}${wp.time ? ` · ${esc(relTime(wp.time))}` : ''} · ${esc(expire)}</div>
        <div class="btn-row modal-actions">
          <button class="btn" id="waypointHideBtn" type="button"${busy ? ' disabled' : ''}>Hide</button>
          <button class="btn danger" id="waypointDeleteBtn" type="button"${busy ? ' disabled' : ''}>${busy ? 'Deleting…' : (m.confirmDelete ? 'Confirm delete' : 'Delete')}</button>
        </div>
        <div class="hint${m.error ? ' error' : ''}">${esc(m.error || (m.confirmDelete ? "Tap Confirm delete to broadcast removal on this waypoint's channel." : 'Hide removes it only on this Car Thing. Delete broadcasts removal to the mesh.'))}</div>`;
    } else {
      const busy = !!m.busy;
      const chs = waypointChannels();
      let curCh = null;
      for (let i = 0; i < chs.length; i++) {
        if (Number(chs[i].index) === Number(m.channel || 0)) { curCh = chs[i]; break; }
      }
      if (!curCh) curCh = chs[0];
      const chLabel = waypointChannelLabel(curCh);
      const exp = waypointExpiryOption(m.expireKey);
      inner = `<div class="modal-head">
          <h3>Drop waypoint</h3>
          <button class="btn" id="waypointCancelBtn" type="button"${busy ? ' disabled' : ''}>Cancel</button>
        </div>
        <div class="setting-sub section-help">Broadcast this location to the mesh as a shared waypoint.</div>
        <div class="waypoint-coords">${Number(m.lat).toFixed(5)}, ${Number(m.lon).toFixed(5)}</div>
        <div class="setting-row">
          <div class="node-field-label"><div class="setting-title">Name</div><div class="setting-sub">Up to 30 characters</div></div>
          <input class="text-input node-input waypoint-input" id="waypointNameInput" type="text" readonly value="${esc(m.name || '')}">
        </div>
        <div class="setting-row">
          <div class="node-field-label"><div class="setting-title">Description</div><div class="setting-sub">Optional, up to 100 characters</div></div>
          <input class="text-input node-input waypoint-input" id="waypointDescInput" type="text" readonly value="${esc(m.description || '')}">
        </div>
        <div class="setting-row">
          <div class="node-field-label"><div class="setting-title">Channel</div><div class="setting-sub">Broadcast this waypoint on a specific channel</div></div>
          <button class="select-input picker-btn waypoint-channel-btn" id="waypointChannelBtn" type="button"${busy ? ' disabled' : ''}><span class="waypoint-channel-label">${esc(chLabel)}</span></button>
        </div>
        <div class="setting-row">
          <div class="node-field-label"><div class="setting-title">Expires</div><div class="setting-sub">Auto-remove after this duration</div></div>
          <button class="select-input picker-btn waypoint-channel-btn" id="waypointExpireBtn" type="button"${busy ? ' disabled' : ''}><span class="waypoint-channel-label">${esc(exp.label)}</span></button>
        </div>
        <div class="btn-row modal-actions">
          <button class="btn primary" id="waypointSendBtn" type="button"${busy ? ' disabled' : ''}>${busy ? 'Sending…' : 'Send waypoint'}</button>
        </div>
        <div class="hint${m.error ? ' error' : ''}" id="waypointError">${esc(m.error || `Broadcast on ${chLabel}, expires ${exp.label.toLowerCase()}. Nearby mesh nodes on that channel can see it on their maps.`)}</div>`;
    }
    els.waypointModal.classList.remove('hidden');
    els.waypointModal.innerHTML = `<div class="modal-card">${inner}</div>`;
  }

  async function sendWaypointModal() {
    const m = ui.waypointModal;
    if (!m || m.mode !== 'new' || m.busy) return;
    m.busy = true;
    m.error = '';
    renderWaypointModal();
    const expiry = waypointExpiryOption(m.expireKey);
    const expire = expiry.seconds > 0 ? Math.floor(Date.now() / 1000) + expiry.seconds : WAYPOINT_NEVER_EXPIRE;
    try {
      await apiPost('/api/waypoint', {
        name: String(m.name || '').trim() || 'Waypoint',
        description: String(m.description || '').trim(),
        latitude: Number(m.lat),
        longitude: Number(m.lon),
        channel: Number(m.channel) || 0,
        expire,
      });
      ui.waypointModal = null;
      renderWaypointModal();
      toast('Waypoint sent');
      fetch('/api/state').then((r) => (r.ok ? r.json() : null)).then((st) => { if (st) applyState(st); }).catch(() => {});
    } catch (e) {
      const cur = ui.waypointModal || m;
      cur.busy = false;
      cur.error = e.message || 'Could not send waypoint';
      ui.waypointModal = cur;
      renderWaypointModal();
      toast(cur.error, 4000);
    }
  }

  async function deleteWaypointModal() {
    const m = ui.waypointModal;
    if (!m || m.mode !== 'view' || m.busy) return;
    if (!m.confirmDelete) {
      m.confirmDelete = true;
      m.error = '';
      renderWaypointModal();
      return;
    }
    m.busy = true;
    m.error = '';
    renderWaypointModal();
    try {
      await apiPost('/api/waypoint/delete', {
        id: Number(m.wp.id),
        channel: Number(m.wp.channel) || 0,
      });
      hiddenWaypointIds.delete(String(m.wp.id));
      saveHiddenWaypoints();
      ui.waypointModal = null;
      renderWaypointModal();
      toast('Waypoint deleted');
      if (ui.mapOpen) renderMap();
      fetch('/api/state').then((r) => (r.ok ? r.json() : null)).then((st) => { if (st) applyState(st); }).catch(() => {});
    } catch (e) {
      const cur = ui.waypointModal || m;
      cur.busy = false;
      cur.confirmDelete = false;
      cur.error = e.message || 'Could not delete waypoint';
      ui.waypointModal = cur;
      renderWaypointModal();
      toast(cur.error, 4000);
    }
  }

  function toggleWaypointDrop() {
    ui.waypointDrop = !ui.waypointDrop;
    if (ui.waypointDrop) toast('Tap the map to place a waypoint', 2500);
    if (ui.mapOpen) renderMap();
  }

  function toggleMapCoverage() {
    ui.mapCoverage = !mapCoverageEnabled();
    if (ui.mapOpen) renderMap();
  }

  /* ---------------- node detail & tools ---------------- */

  const NODE_TOOL_LABELS = {
    position: 'position',
    device: 'device telemetry',
    environment: 'environment telemetry',
    air: 'air quality',
    traceroute: 'traceroute',
  };

  function kvRowsHTML(rows) {
    return rows.map(([k, v]) =>
      `<div class="kv"><span class="k">${esc(k)}</span><span class="v">${esc(v)}</span></div>`).join('');
  }

  function fmtOpt(v, digits, unit) {
    if (v === undefined || v === null) return '';
    const n = Number(v);
    if (!Number.isFinite(n)) return '';
    return `${n.toFixed(digits)}${unit ? ` ${unit}` : ''}`;
  }

  function snrQ4(v) {
    if (v === undefined || v === null) return '';
    const n = Number(v);
    if (n === -128) return '?';
    return `${(n / 4).toFixed(1)} dB`;
  }

  function tracerouteHTML(n) {
    const t = n.traceroute;
    if (!t) return '';
    const route = Array.isArray(t.route) ? t.route : [];
    const routeBack = Array.isArray(t.route_back) ? t.route_back : [];
    const st = Array.isArray(t.snr_towards) ? t.snr_towards : [];
    const sb = Array.isArray(t.snr_back) ? t.snr_back : [];
    const fmtPath = (nums, snrs) => {
      if (!nums.length) return '<span class="setting-sub">no hops recorded</span>';
      return nums.map((num, i) => {
        const snr = i < snrs.length ? ` <small>${esc(snrQ4(snrs[i]))}</small>` : '';
        return `<span class="route-hop">${esc(nodeLabel(num))}${snr}</span>`;
      }).join('<span class="route-arrow"> → </span>');
    };
    const html = `<div class="node-detail-section">
      <h4>Traceroute</h4>
      ${kvRowsHTML([['Updated', `${fmtTime(t.time)} · ${relTime(t.time)}`]])}
      <div class="route-line"><span class="k">Route</span><div class="route-path">${fmtPath(route, st)}</div></div>
      <div class="route-line"><span class="k">Back</span><div class="route-path">${fmtPath(routeBack, sb)}</div></div>
    </div>`;
    return html;
  }


  /* ---------------- telemetry history, neighbors, lock helpers ---------------- */

  const TELEMETRY_KEY = 'meshthing.telemetry.v1';
  const TELEMETRY_SAMPLES = 96;
  const TELEMETRY_METRICS = [
    { key: 'battery', label: 'Battery', unit: '%', digits: 0, get: (n) => (typeof n.battery === 'number' && n.battery >= 0 && n.battery <= 100 ? n.battery : null) },
    { key: 'voltage', label: 'Voltage', unit: 'V', digits: 2, get: (n) => (n.voltage ? Number(n.voltage) : null) },
    { key: 'snr', label: 'SNR', unit: 'dB', digits: 1, get: (n) => (n.snr ? Number(n.snr) : null) },
    { key: 'temp', label: 'Temperature', unit: '°C', digits: 1, get: (n) => (n.env_temperature !== undefined && n.env_temperature !== null ? Number(n.env_temperature) : null) },
    { key: 'humidity', label: 'Humidity', unit: '%', digits: 1, get: (n) => (n.env_humidity !== undefined && n.env_humidity !== null ? Number(n.env_humidity) : null) },
    { key: 'pressure', label: 'Pressure', unit: 'hPa', digits: 1, get: (n) => (n.env_pressure !== undefined && n.env_pressure !== null ? Number(n.env_pressure) : null) },
    { key: 'air', label: 'PM2.5', unit: 'µg/m³', digits: 0, get: (n) => (n.air_pm25 !== undefined && n.air_pm25 !== null ? Number(n.air_pm25) : null) },
    { key: 'iaq', label: 'IAQ', unit: '', digits: 0, get: (n) => (n.env_iaq !== undefined && n.env_iaq !== null ? Number(n.env_iaq) : null) },
  ];

  function loadTelemetryHistory() {
    let out = { nodes: {} };
    try {
      const raw = localStorage.getItem(TELEMETRY_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (parsed && parsed.nodes && typeof parsed.nodes === 'object' && !Array.isArray(parsed.nodes)) out = parsed;
      }
    } catch (e) { out = { nodes: {} }; }
    return out;
  }

  function saveTelemetryHistory() {
    try { localStorage.setItem(TELEMETRY_KEY, JSON.stringify(ui.telemetry || { nodes: {} })); } catch (e) { /* ignore quota errors */ }
  }

  function sampleTelemetry() {
    if (!state || !Array.isArray(state.nodes) || !state.nodes.length) return;
    if (!ui.telemetry || !ui.telemetry.nodes) ui.telemetry = { nodes: {} };
    const now = Math.floor(Date.now() / 1000);
    const store = ui.telemetry.nodes;
    let dirty = false;
    for (let ni = 0; ni < state.nodes.length; ni++) {
      const n = state.nodes[ni];
      if (!n || !n.num) continue;
      let rec = store[n.num];
      if (!rec) { rec = {}; store[n.num] = rec; }
      for (let mi = 0; mi < TELEMETRY_METRICS.length; mi++) {
        const metric = TELEMETRY_METRICS[mi];
        const val = metric.get(n);
        if (val === null || val === undefined || !Number.isFinite(val)) continue;
        let arr = rec[metric.key];
        if (!Array.isArray(arr)) arr = rec[metric.key] = [];
        const last = arr[arr.length - 1];
        if (!Array.isArray(last) || now - Number(last[0]) >= 20 || (Number(last[1]) !== val && now - Number(last[0]) >= 2)) {
          arr.push([now, Math.round(val * 1000) / 1000]);
          if (arr.length > TELEMETRY_SAMPLES) arr.shift();
          dirty = true;
        }
      }
    }
    if (dirty) saveTelemetryHistory();
  }

  function sparklineSVG(values) {
    if (!values.length) return '';
    const w = 200, h = 26, pad = 4;
    let min = values[0], max = values[0];
    for (let i = 1; i < values.length; i++) { if (values[i] < min) min = values[i]; if (values[i] > max) max = values[i]; }
    const span = max - min || 1;
    const xAt = (i) => values.length === 1 ? w / 2 : pad + i * (w - pad * 2) / (values.length - 1);
    const yAt = (v) => h - pad - (v - min) / span * (h - pad * 2);
    const pts = values.map((v, i) => `${xAt(i).toFixed(1)},${yAt(v).toFixed(1)}`).join(' ');
    const endpoint = `<circle cx="${xAt(values.length - 1).toFixed(1)}" cy="${yAt(values[values.length - 1]).toFixed(1)}" r="2.2" fill="var(--accent)" />`;
    if (values.length === 1) return `<svg viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" aria-hidden="true">${endpoint}</svg>`;
    return `<svg viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" aria-hidden="true"><polyline points="${pts}" fill="none" stroke="var(--accent)" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke" />${endpoint}</svg>`;
  }

  function telemetryTrendsHTML(n) {
    const rec = (ui.telemetry && ui.telemetry.nodes && ui.telemetry.nodes[n.num]) || {};
    const rows = [];
    for (let i = 0; i < TELEMETRY_METRICS.length; i++) {
      const metric = TELEMETRY_METRICS[i];
      const raw = rec[metric.key];
      if (!Array.isArray(raw) || !raw.length) continue;
      const vals = raw.map((p) => Number(Array.isArray(p) ? p[1] : p)).filter((v) => Number.isFinite(v));
      if (!vals.length) continue;
      const latest = vals[vals.length - 1];
      const min = Math.min.apply(null, vals), max = Math.max.apply(null, vals);
      const fmt = (v) => `${Number(v).toFixed(metric.digits)}${metric.unit ? ` ${metric.unit}` : ''}`;
      rows.push(`<div class="trend-row"><span class="trend-label">${esc(metric.label)}</span>` +
        `<span class="trend-spark">${sparklineSVG(vals)}</span>` +
        `<span class="trend-value">${esc(fmt(latest))}</span>` +
        `<span class="trend-range">${esc(fmt(min))} – ${esc(fmt(max))}</span></div>`);
    }
    if (!rows.length) return '';
    return `<div class="node-detail-section telemetry-trends"><h4>Telemetry trends</h4><div class="trends-list">${rows.join('')}</div></div>`;
  }

  function neighborsHTML(n) {
    if (!n) return '';
    const list = Array.isArray(n.neighbors) ? n.neighbors.slice() : [];
    if (!list.length && !n.neighbor_time) return '';
    list.sort((a, b) => Number(b.snr) - Number(a.snr));
    const updated = n.neighbor_time
      ? `<div class="kv"><span class="k">Updated</span><span class="v">${esc(fmtTime(n.neighbor_time))} · ${esc(relTime(n.neighbor_time))}</span></div>`
      : '';
    const rows = list.map((nb) => {
      const known = nodeByNum(nb.node_id);
      const label = known ? (known.long_name || known.short_name || nodeLabel(nb.node_id)) : `!${hexNum(nb.node_id)}`;
      return `<button type="button" class="neighbor-row" data-node-num="${Number(nb.node_id)}">` +
        `<span class="neighbor-name">${esc(label)}</span><span class="neighbor-snr">${esc(fmtSnr(Number(nb.snr)))}</span></button>`;
    }).join('');
    return `<div class="node-detail-section"><h4>Neighbors</h4>${updated}` +
      `<div class="neighbor-list">${rows || '<div class="trend-empty">No neighbors reported.</div>'}</div></div>`;
  }

  function renderNodeDetail() {
    const n = ui.nodeDetail ? nodeByNum(ui.nodeDetail) : null;
    if (!n) return;
    const same = ui.nodeDetailRendered === n.num;
    const prevScroll = els.nodeDetail.scrollTop;
    const h = hue(n.num);
    const avatarStyle = `background:hsl(${h}, 42%, 22%);color:hsl(${h}, 82%, 78%);border-color:hsl(${h}, 42%, 34%)`;
    const rows = [];
    const add = (k, v) => { if (v !== undefined && v !== null && v !== '') rows.push([k, v]); };
    add('Node ID', n.user_id || `!${hexNum(n.num)}`);
    add('Hardware', n.hw_model || '');
    add('Role', n.role || '');
    add('Last heard', n.last_heard ? `${fmtTime(n.last_heard)} · ${relTime(n.last_heard)}` : 'never');
    if (typeof n.hops_away === 'number' && n.hops_away >= 0) {
      add('Hops', n.hops_away === 0 ? 'direct' : `${n.hops_away} hop${n.hops_away === 1 ? '' : 's'}`);
    }
    if (n.snr) add('SNR', fmtSnr(n.snr));
    if (typeof n.battery === 'number') add('Battery', n.battery > 100 ? 'external power' : `${n.battery}%`);
    if (n.voltage) add('Voltage', fmtOpt(n.voltage, 2, 'V'));
    if (n.channel_utilization !== undefined && n.channel_utilization !== null) add('Channel utilization', fmtOpt(n.channel_utilization, 1, '%'));
    if (n.air_util_tx !== undefined && n.air_util_tx !== null) add('TX air utilization', fmtOpt(n.air_util_tx, 1, '%'));
    if (n.uptime_seconds) add('Node uptime', fmtUptime(n.uptime_seconds));
    if (n.via_mqtt) add('Via MQTT', 'yes');
    if (typeof n.latitude === 'number' && typeof n.longitude === 'number') {
      let pos = `${n.latitude.toFixed(5)}, ${n.longitude.toFixed(5)}`;
      if (typeof n.altitude === 'number' && n.altitude) pos += ` · ${n.altitude} m`;
      add('Position', pos);
    }
    if (!n.is_self) {
      const selfN = selfNode();
      const from = nodeCoords(selfN), to = nodeCoords(n);
      const rel = distanceBearingText(from, to);
      if (rel) add('From Car Thing', rel);
    }
    if (n.telemetry_time) add('Telemetry updated', `${fmtTime(n.telemetry_time)} · ${relTime(n.telemetry_time)}`);

    const env = [];
    if (n.env_temperature !== undefined) env.push(['Temperature', fmtOpt(n.env_temperature, 1, '°C')]);
    if (n.env_humidity !== undefined) env.push(['Humidity', fmtOpt(n.env_humidity, 1, '%')]);
    if (n.env_pressure !== undefined) env.push(['Pressure', fmtOpt(n.env_pressure, 1, 'hPa')]);
    if (n.env_gas_resistance !== undefined) env.push(['Gas resistance', fmtOpt(n.env_gas_resistance, 1, 'Ω')]);
    if (n.env_lux !== undefined) env.push(['Lux', fmtOpt(n.env_lux, 1, 'lx')]);
    if (n.env_voltage !== undefined) env.push(['Sensor voltage', fmtOpt(n.env_voltage, 2, 'V')]);
    if (n.env_current !== undefined) env.push(['Sensor current', fmtOpt(n.env_current, 3, 'A')]);
    if (n.env_iaq !== undefined) env.push(['IAQ', String(n.env_iaq)]);

    const air = [];
    if (n.air_pm25 !== undefined) air.push(['PM2.5', String(n.air_pm25)]);
    if (n.air_pm10 !== undefined) air.push(['PM10', String(n.air_pm10)]);
    if (n.air_pm100 !== undefined) air.push(['PM100', String(n.air_pm100)]);

    let body = `<div class="node-detail-head">
        <div class="avatar" style="${avatarStyle}">${esc(n.short_name || '??')}</div>
        <div class="node-detail-title">
          <div class="node-name">${esc(n.long_name || `!${hexNum(n.num)}`)}</div>
          <div class="node-id">${esc(n.user_id || `!${hexNum(n.num)}`)}${n.is_self ? ' · this node' : ''}</div>
        </div>
        <button class="btn" data-node-action="back" type="button">Back</button>
      </div>`;
    const hasMapPos = nodeHasPosition(n);
    if (!n.is_self) {
      const fav = isFavoriteNode(n.num), ign = isIgnoredNode(n.num);
      body += `<div class="btn-row node-flags-row">
          <button class="btn${fav ? ' primary' : ''}" data-node-action="favorite" type="button">${fav ? '★ Favorite' : '☆ Favorite'}</button>
          <button class="btn${ign ? ' danger' : ''}" data-node-action="ignore" type="button">${ign ? 'Unignore' : 'Ignore'}</button>` +
          (hasMapPos ? '<button class="btn primary" data-node-action="map" type="button">View on map</button>' : '') +
        `</div>`;
      body += `<div class="btn-row node-detail-actions">
          <button class="btn primary" data-node-action="message" type="button">Message</button>
          <button class="btn" data-node-action="position" type="button">Position</button>
          <button class="btn" data-node-action="device" type="button">Device telemetry</button>
          <button class="btn" data-node-action="environment" type="button">Environment</button>
          <button class="btn" data-node-action="air" type="button">Air quality</button>
          <button class="btn" data-node-action="traceroute" type="button">Traceroute</button>
          <button class="btn" data-node-action="remote_admin" type="button" title="Manage this remote node over the mesh with encrypted admin messages">Remote admin</button>
        </div>`;
    } else if (hasMapPos) {
      body += `<div class="btn-row node-flags-row"><button class="btn primary" data-node-action="map" type="button">View on map</button></div>`;
    }
    body += `<div class="node-detail-section"><h4>Node info</h4>${kvRowsHTML(rows)}</div>`;
    if (env.length) body += `<div class="node-detail-section"><h4>Environment telemetry</h4>${kvRowsHTML(env)}</div>`;
    if (air.length) body += `<div class="node-detail-section"><h4>Air quality</h4>${kvRowsHTML(air)}</div>`;
    body += telemetryTrendsHTML(n);
    body += neighborsHTML(n);
    body += tracerouteHTML(n);
    els.nodeDetail.innerHTML = `<div class="node-detail-card">${body}</div>`;
    els.nodeDetail.scrollTop = same ? prevScroll : 0;
    ui.nodeDetailRendered = n.num;
  }

  function openNodeDetail(num) {
    guardTap();
    if (!num) return;
    if (ui.tab !== 'nodes') {
      ui.nodeDetailReturnTab = ui.tab;
      if (ui.kb) closeKeyboard(true);
      if (ui.picker) closePicker();
      if (ui.msgMenu) closeMsgMenu();
      ui.tab = 'nodes';
      if (ui.tab !== 'settings') stopSettingsPolling();
    } else {
      ui.nodeDetailReturnTab = null;
    }
    ui.nodeDetail = num;
    ui.nodeDetailRendered = null;
    els.nodeDetail.scrollTop = 0;
    render();
  }

  function closeNodeDetail() {
    guardTap();
    if (!ui.nodeDetail) return;
    const backTab = ui.nodeDetailReturnTab;
    ui.nodeDetail = null;
    ui.nodeDetailReturnTab = null;
    if (backTab && backTab !== 'nodes') {
      ui.tab = backTab;
      if (backTab === 'settings') startSettingsPolling();
    }
    render();
  }

  function viewNodeOnMap(n) {
    if (!n || !nodeHasPosition(n)) { toast('No position reported for this node'); return; }
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    if (ui.msgMenu) closeMsgMenu();
    if (ui.channelModal) closeChannelModal();
    if (ui.nodesFilterOpen) closeNodesFilterModal();
    ui.nodeDetail = null;
    ui.nodeDetailRendered = null;
    ui.nodeDetailReturnTab = null;
    ui.tab = 'nodes';
    stopSettingsPolling();
    const p = mapProject(Number(n.latitude), Number(n.longitude));
    ui.mapOpen = true;
    ui.mapFocusNode = n.num;
    ui.mapCam = { cx: p.wx, cy: p.wy, zoom: 40 };
    mapDetailSuppressed = false;
    if (mapDetailTimer) { clearTimeout(mapDetailTimer); mapDetailTimer = 0; }
    if (mapPrefetchTimer) { clearTimeout(mapPrefetchTimer); mapPrefetchTimer = 0; }
    if (mapLandRings === null) loadMapLand();
    loadMapLabels();
    buildWorldTexture();
    render();
  }

  async function requestNodeTool(num, tool) {
    const label = NODE_TOOL_LABELS[tool] || tool;
    if (!canSend()) {
      toast('Radio is not ready yet');
      return;
    }
    try {
      await apiPost('/api/node/tool', { node_num: num, action: tool });
      toast(`Requested ${label} from ${shortLabel(num)}`);
    } catch (e) {
      toast(e.message || `Could not request ${label}`);
    }
  }

  function dotClass(s) {
    if (s.link === 'ready') return 'ready';
    if (s.link === 'connecting' || s.link === 'configuring') return s.link;
    if (s.link === 'error') return 'error';
    return '';
  }

  function renderRadio() {
    const s = state;
    if (s.mode === 'ble' && s.target_addr && !ui.addrInput) ui.addrInput = s.target_addr;
    const labels = {
      disconnected: 'Disconnected', connecting: 'Connecting…', configuring: 'Linking & syncing…',
      ready: 'Connected', error: 'Connection error',
    };
    let html = `<div class="conn-line"><span class="conn-dot ${dotClass(s)}"></span><b>${esc(labels[s.link] || s.link)}</b>`;
    if (s.mode === 'ble' && s.target_addr) html += `<span class="mono">${esc(s.target_addr)}</span>`;
    html += '</div>';
    if (s.link_error) html += `<div class="banner error">${esc(s.link_error)}</div>`;
    els.radioConnStatus.innerHTML = html;

    const mock = s.mode === 'mock';
    els.radioBleControls.classList.toggle('hidden', mock);
    els.radioMockNote.classList.toggle('hidden', !mock);

    if (document.activeElement !== els.addrInput && els.addrInput.value !== ui.addrInput) els.addrInput.value = ui.addrInput;
    if (document.activeElement !== els.pinInput && els.pinInput.value !== ui.pinInput) els.pinInput.value = ui.pinInput;

    els.scanBtn.disabled = ui.scanning;
    els.scanBtn.textContent = ui.scanning ? 'Scanning…' : 'Scan';
    els.disconnectBtn.disabled = s.link === 'disconnected' && !s.target_addr;

    let msg = '';
    if (ui.scanning) msg = 'Scanning for nearby Bluetooth devices…';
    else if (ui.scanError) msg = ui.scanError;
    else if (ui.scanDone && !ui.scanDevices.length) msg = 'No devices found. Make sure the node is powered on and advertising.';
    else if (ui.scanDevices.length && ui.scanFiltered) msg = `Found ${ui.scanDevices.length} Meshtastic node${ui.scanDevices.length === 1 ? '' : 's'}. Tap one — or highlight with the knob and press — to connect. PIN is usually 123456.`;
    else if (ui.scanDevices.length) msg = `No Meshtastic-advertising nodes found, showing all ${ui.scanDevices.length} nearby Bluetooth device${ui.scanDevices.length === 1 ? '' : 's'}. Tap your node to connect.`;
    els.scanMsg.textContent = msg;
    els.scanMsg.classList.toggle('error', !!ui.scanError && !ui.scanning);

    if (ui.scanDevices.length) {
      els.scanResults.innerHTML = ui.scanDevices.map((d, i) => `
        <div class="scan-device ${i === ui.radioSel ? 'sel' : ''}" data-scan-idx="${i}">
          ${d.meshtastic ? '<span class="tag">MESH</span>' : ''}
          <span class="sname">${esc(d.name || 'Unknown device')}</span>
          <span class="saddr">${esc(d.address)}</span>
          <span class="rssi">${d.rssi ? `${esc(d.rssi)} dBm` : ''}</span>
        </div>`).join('');
    } else {
      els.scanResults.innerHTML = '';
    }

    const self = selfNode();
    if (!self && !s.my_node_num && !(s.nodes || []).length) {
      els.radioNodeInfo.innerHTML = '<div class="empty-state" style="padding:8px 0">No node data yet.<br>Connect a radio or use mock mode.</div>';
    } else {
      const rows = [
        ['Name', self ? `${self.long_name || '—'} (${self.short_name || '?'})` : '—'],
        ['Node ID', self ? (self.user_id || `!${hexNum(self.num)}`) : (s.my_node_num ? `!${hexNum(s.my_node_num)}` : '—')],
        ['Firmware', s.firmware || '—'],
        ['Role', s.role || (self && self.role) || '—'],
        ['Region', s.region || '—'],
        ['Modem preset', s.modem_preset || '—'],
        ['Hop limit', s.hop_limit ? String(s.hop_limit) : '—'],
        ['Channels', (s.channels || []).map((c) => c.name).join(', ') || '—'],
        ['Nodes heard', String((s.nodes || []).length)],
      ];
      els.radioNodeInfo.innerHTML = rows.map(([k, v]) =>
        `<div class="kv"><span class="k">${esc(k)}</span><span class="v">${esc(v)}</span></div>`).join('');
    }
  }

  function render() {
    if (!state) return;
    renderHeader();
    for (const tab of els.tabs) tab.classList.toggle('active', tab.dataset.tab === ui.tab);
    els.viewChats.classList.toggle('hidden', ui.tab !== 'chats');
    els.viewNodes.classList.toggle('hidden', ui.tab !== 'nodes');
    els.viewRadio.classList.toggle('hidden', ui.tab !== 'radio');
    els.viewSettings.classList.toggle('hidden', ui.tab !== 'settings');
    renderTabStatus();
    updateChatsBadge();

    // Only refresh the visible tab; hidden views are rebuilt when switched to.
    if (ui.tab === 'chats') {
      const threads = buildThreads();
      if (!ui.thread || !threads.some((t) => t.key === ui.thread)) {
        const nextKey = threads[0] ? threads[0].key : 'ch:0';
        if (ui.thread && ui.thread !== nextKey) saveActiveDraft();
        ui.thread = nextKey;
        loadThreadDraft(nextKey);
        if (ui.unread[nextKey]) delete ui.unread[nextKey];
      }
      ui.threadIdx = Math.max(0, threads.findIndex((t) => t.key === ui.thread));
      updateChatsBadge();
      renderThreads(threads);
      renderThreadPane(threads);
    } else if (ui.tab === 'nodes') {
      renderNodesView();
    } else if (ui.tab === 'radio') {
      renderRadio();
    } else if (ui.tab === 'settings') {
      renderSettings();
    }
    if (ui.kb) renderKeyboard();
    if (ui.channelDetail) renderChannelDetail();
    if (ui.waypointListOpen) renderWaypointListModal();
  }

  /* ---------------- actions ---------------- */

  function selectThread(idx) {
    const threads = buildThreads();
    const t = threads[idx];
    if (!t) return;
    ui.threadIdx = idx;
    setActiveThread(t.key);
    if (ui.unread[t.key]) delete ui.unread[t.key];
    render();
  }

  function openDm(num) {
    guardTap();
    if (!num) return;
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    if (ui.channelModal) closeChannelModal();
    ui.nodeDetail = null;
    ui.nodeDetailRendered = null;
    ui.extraDmPeers.add(num);
    ui.nodeDetailReturnTab = null;
    setActiveThread(`dm:${num}`);
    if (ui.unread[ui.thread]) delete ui.unread[ui.thread];
    ui.stickBottom = true;
    stopSettingsPolling();
    ui.tab = 'chats';
    render();
  }

  async function clearThread(key) {
    if (!key) return;
    const msgs = (state && state.messages) || [];
    state.messages = msgs.filter((m) => messageThreadKey(m) !== key);
    delete ui.unread[key];
    if (ui.drafts && ui.drafts[key]) { delete ui.drafts[key]; saveDrafts(); }
    if (ui.replyTo && ui.replyTo.thread === key) ui.replyTo = null;
    if (ui.thread === key) { ui.composerDraft = ''; els.composerInput.value = ''; updateComposerUI(); }
    render();
    try {
      await apiPost('/api/maintenance', { action: 'clear_thread', thread: key });
      toast('Conversation cleared');
    } catch (e) {
      toast(e.message || 'Could not clear conversation');
      fetch('/api/state').then((r) => (r.ok ? r.json() : null)).then((st) => { if (st) applyState(st); }).catch(() => {});
    }
  }

  function openThreadMenu() {
    const thread = activeThread();
    if (!thread) return;
    const key = thread.key;
    const hasUnread = (Number(ui.unread[key]) || 0) > 0;
    const options = [
      { value: hasUnread ? 'read' : 'unread', label: hasUnread ? 'Mark read' : 'Mark unread' },
    ];
    if (thread.kind === 'channel') {
      options.push({ value: 'mute', label: isMutedChannel(thread.index) ? 'Unmute channel' : 'Mute channel' });
    } else {
      options.push({ value: 'ignore', label: isIgnoredNode(thread.peer) ? 'Unignore node' : 'Ignore node' });
    }
    options.push({ value: 'quick', label: 'Send quick reply' });
    options.push({ value: 'clear', label: 'Clear conversation' });
    openPicker('Conversation actions', options, '', (val) => {
      if (val === 'unread') { ui.unread[key] = 1; ui.unreadOnly = false; render(); toast('Marked unread', 1600); }
      else if (val === 'read') { delete ui.unread[key]; render(); }
      else if (val === 'mute') { togglePrefList('muted_channels', thread.index); }
      else if (val === 'ignore') { togglePrefList('ignored_nodes', thread.peer); }
      else if (val === 'quick') { openQuickRepliesPicker(); }
      else if (val === 'clear') {
        openPicker('Clear conversation?', [
          { value: 'cancel', label: 'Cancel' },
          { value: 'clear', label: 'Clear conversation' },
        ], 'cancel', (choice) => { if (choice === 'clear') clearThread(key); });
      }
    });
  }

  async function sendQuickReply(text) {
    const thread = activeThread();
    if (!thread || !text) return;
    if (!canSend()) { toast('Radio is not ready yet'); return; }
    const max = state.max_message_bytes || 233;
    if (byteLen(text) > max) { toast(`Message is longer than ${max} bytes`); return; }
    const payload = {
      text,
      channel: thread.kind === 'channel' ? thread.index : 0,
      dest: thread.kind === 'dm' ? thread.peer : 0,
    };
    try {
      await apiPost('/api/send', payload);
      toast('Quick reply sent', 1800);
    } catch (e) {
      toast(e.message || 'Send failed');
    }
  }

  function openQuickRepliesPicker() {
    const list = ((ui.prefs && ui.prefs.canned_messages) || []).filter((x) => String(x || '').trim());
    if (!list.length) { toast('No quick replies yet — add them in Settings'); return; }
    const options = list.map((text, i) => ({ value: String(i), label: text }));
    openPicker('Quick replies', options, null, (val) => {
      const text = list[Number(val)];
      if (text) sendQuickReply(text);
    });
  }

  function openSearch() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    ui.searchOpen = true;
    ui.searchQuery = '';
    if (els.searchInput) els.searchInput.value = '';
    if (els.searchOverlay) els.searchOverlay.classList.remove('hidden');
    renderSearchResults();
    openFieldKeyboard(els.searchInput, { maxLen: 60, layer: 'abc', onDone: () => {} });
  }

  function closeSearch() {
    guardTap();
    if (ui.kb && ui.kb.target === 'field' && ui.kb.el === els.searchInput) closeKeyboard(false);
    ui.searchOpen = false;
    if (els.searchOverlay) els.searchOverlay.classList.add('hidden');
    if (els.searchResults) els.searchResults.innerHTML = '';
    if (els.searchSummary) els.searchSummary.textContent = '';
  }

  function renderSearchResults() {
    if (!ui.searchOpen || !els.searchResults) return;
    const q = String(ui.searchQuery || '').trim().toLowerCase();
    const msgs = ((state && state.messages) || []).filter((m) => !m.reaction);
    const matches = [];
    for (let i = msgs.length - 1; i >= 0 && matches.length < 80; i--) {
      const m = msgs[i];
      if (!q) { matches.push(m); continue; }
      const peer = m.direct ? (m.mine ? m.to : m.from) : 0;
      const hay = [
        m.text || '',
        m.mine ? 'you' : nodeLabel(m.from),
        m.mine ? 'you' : shortLabel(m.from),
        m.direct ? `direct ${nodeLabel(peer)} ${shortLabel(peer)}` : `# ${channelName(m.channel)} ${channelName(m.channel)}`,
      ].join(' ').toLowerCase();
      if (hay.indexOf(q) >= 0) matches.push(m);
    }
    if (els.searchSummary) {
      els.searchSummary.textContent = q
        ? `${matches.length} result${matches.length === 1 ? '' : 's'} for “${ui.searchQuery.trim()}”`
        : `${msgs.length} message${msgs.length === 1 ? '' : 's'} · type to filter by sender, channel, or text`;
    }
    if (!matches.length) {
      els.searchResults.innerHTML = `<div class="search-empty">No messages match “${esc(ui.searchQuery.trim())}”.</div>`;
      return;
    }
    els.searchResults.innerHTML = matches.map((m) => {
      const key = messageThreadKey(m);
      const peer = m.direct ? (m.mine ? m.to : m.from) : 0;
      const where = m.direct ? `@ ${nodeLabel(peer)}` : `# ${channelName(m.channel)}`;
      const who = m.mine ? 'You' : shortLabel(m.from);
      return `<button type="button" class="search-result" data-thread-key="${esc(key)}" data-msg-id="${Number(m.id)}">` +
        `<div class="search-result-top"><span class="search-result-where">${esc(where)} · ${esc(who)}</span><span>${esc(fmtTime(m.time))}</span></div>` +
        `<div class="search-result-text">${emojiHTML(previewText(m.text, 120))}</div></button>`;
    }).join('');
  }

  function openSearchResult(threadKey, msgId) {
    if (!threadKey) return;
    closeSearch();
    ui.tab = 'chats';
    stopSettingsPolling();
    if (threadKey.indexOf('dm:') === 0) ui.extraDmPeers.add(Number(threadKey.slice(3)));
    setActiveThread(threadKey);
    delete ui.unread[threadKey];
    render();
    if (msgId) {
      setTimeout(() => {
        const el = els.messages.querySelector(`.msg[data-msg-id="${Number(msgId)}"]`);
        if (!el) return;
        try { el.scrollIntoView({ block: 'center' }); } catch (e) { /* ignore */ }
        el.classList.add('msg-highlight');
        setTimeout(() => el.classList.remove('msg-highlight'), 1400);
      }, 80);
    }
  }

  function openComposer() {
    guardTap();
    if (ui.tab !== 'chats') {
      stopSettingsPolling();
      ui.tab = 'chats';
      render();
    }
    if (!canSend()) { toast('Radio is not ready yet'); return; }
    openKeyboard('composer');
  }

  async function sendMessage() {
    if (ui.sending) return;
    const thread = activeThread();
    const text = (ui.composerDraft || '').trim();
    if (!thread) return;
    if (!text) { toast('Type a message first'); return; }
    if (!canSend()) { toast('Radio is not ready yet'); return; }
    const max = state.max_message_bytes || 233;
    if (byteLen(text) > max) { toast(`Message is longer than ${max} bytes`); return; }

    const replyTarget = ui.replyTo && ui.replyTo.thread === thread.key ? ui.replyTo : null;
    const payload = {
      text,
      channel: thread.kind === 'channel' ? thread.index : 0,
      dest: thread.kind === 'dm' ? thread.peer : 0,
    };
    if (replyTarget && replyTarget.id) payload.reply_id = replyTarget.id;
    ui.sending = true;
    updateComposerUI();
    try {
      await apiPost('/api/send', payload);
      ui.composerDraft = '';
      els.composerInput.value = '';
      delete ui.drafts[thread.key];
      saveDrafts();
      if (replyTarget) ui.replyTo = null;
      ui.stickBottom = true;
      if (ui.kb && ui.kb.target === 'composer') closeKeyboard(false);
      render();
    } catch (e) {
      toast(e.message || 'Send failed');
    } finally {
      ui.sending = false;
      updateComposerUI();
    }
  }

  async function startScan() {
    if (ui.scanning) return;
    if (state.mode === 'mock') return;
    ui.autoScanned = true;
    ui.scanning = true;
    ui.scanError = '';
    ui.scanDone = false;
    ui.scanDevices = [];
    renderRadio();
    try {
      const res = await fetch('/api/scan?timeout=6');
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || `Scan failed (${res.status})`);
      const all = Array.isArray(data.devices) ? data.devices : [];
      const meshDevs = all.filter((d) => d && d.meshtastic);
      ui.scanFiltered = meshDevs.length > 0;
      ui.scanDevices = ui.scanFiltered ? meshDevs : all;
      ui.scanTotal = all.length;
      ui.radioSel = 0;
      if (ui.scanDevices.length && !ui.addrInput) ui.addrInput = ui.scanDevices[0].address;
    } catch (e) {
      ui.scanDevices = [];
      ui.scanError = e.message || 'Scan failed';
    }
    ui.scanning = false;
    ui.scanDone = true;
    renderRadio();
  }

  async function doConnect(address, pin) {
    const addr = normalizeMac(address || ui.addrInput);
    const p = String(pin === undefined ? ui.pinInput : pin || '').trim() || '123456';
    if (!addr) { toast('Scan and pick a node, or enter its Bluetooth address'); return; }
    if (!/^[0-9A-F]{2}(:[0-9A-F]{2}){5}$/.test(addr)) { toast('Bluetooth address should look like AA:BB:CC:DD:EE:FF'); return; }
    ui.addrInput = addr;
    ui.pinInput = p;
    try {
      await apiPost('/api/connect', { address: addr, pin: p });
      ui.autoScanned = false;
      if (ui.kb) closeKeyboard(true);
      render();
      toast(`Connecting to ${addr}`);
    } catch (e) {
      toast(e.message || 'Connect failed');
    }
  }

  async function doDisconnect() {
    try {
      await apiPost('/api/disconnect');
      if (ui.kb) closeKeyboard(true);
      ui.autoScanned = false;
      render();
      toast('Disconnected');
    } catch (e) {
      toast(e.message || 'Disconnect failed');
    }
  }

  function chatsAction(act) {
    const threads = buildThreads();
    if (!threads.length) {
      if (act === 'select' || act === 'right') openComposer();
      return;
    }
    let idx = threads.findIndex((t) => t.key === ui.thread);
    if (idx < 0) idx = 0;
    if (act === 'up' || act === 'down') {
      idx = (idx + (act === 'down' ? 1 : -1) + threads.length) % threads.length;
      selectThread(idx);
    } else if (act === 'select' || act === 'right') {
      openComposer();
    }
  }

  function nodesAction(act) {
    if (ui.nodeDetail) {
      if (act === 'back' || act === 'left') { closeNodeDetail(); return; }
      if (act === 'up' || act === 'down') {
        els.nodeDetail.scrollTop += act === 'down' ? 80 : -80;
      }
      return;
    }
    if (ui.mapOpen) {
      mapAction(act);
      return;
    }
    const nodes = nodesForDisplay();
    if (!nodes.length) return;
    if (act === 'up' || act === 'down') {
      ui.nodeIdx = (clamp(ui.nodeIdx, 0, nodes.length - 1) + (act === 'down' ? 1 : -1) + nodes.length) % nodes.length;
      ensureNodeVisible(nodes);
      renderNodes(true);
    } else if (act === 'select' || act === 'right') {
      const n = nodes[clamp(ui.nodeIdx, 0, nodes.length - 1)];
      if (n) openNodeDetail(n.num);
    }
  }

  function radioAction(act) {
    if (!state || state.mode === 'mock') return;
    if (ui.scanning) return;
    if (!ui.scanDevices.length) {
      if (act === 'select' || act === 'down' || act === 'up') startScan();
      return;
    }
    if (act === 'up' || act === 'down') {
      const n = ui.scanDevices.length;
      ui.radioSel = (clamp(ui.radioSel, 0, n - 1) + (act === 'down' ? 1 : -1) + n) % n;
      const d = ui.scanDevices[ui.radioSel];
      if (d) ui.addrInput = d.address;
      renderRadio();
    } else if (act === 'select') {
      const d = ui.scanDevices[clamp(ui.radioSel, 0, ui.scanDevices.length - 1)];
      if (d) doConnect(d.address, ui.pinInput);
    }
  }

  function settingsAction(act) {
    const sc = els.settingsScroll || document.querySelector('#view-settings .settings');
    if (!sc) return;
    if (act === 'up') sc.scrollTop -= 70;
    else if (act === 'down') sc.scrollTop += 70;
    else if (act === 'left') sc.scrollTop -= 260;
    else if (act === 'right') sc.scrollTop += 260;
  }

  function updateReplyUI() {
    const thread = activeThread();
    if (ui.replyTo && (!thread || ui.replyTo.thread !== thread.key)) ui.replyTo = null;
    const r = ui.replyTo;
    const show = !!r;
    if (els.replyBar) els.replyBar.classList.toggle('hidden', !show);
    if (els.kbReply) els.kbReply.classList.toggle('hidden', !show);
    if (els.keyboard) els.keyboard.classList.toggle('has-reply', show && !!ui.kb);
    if (show) {
      const who = r.mine ? 'You' : shortLabel(r.from);
      const html = `<span class="reply-sender">${esc(who)}</span><span class="reply-text">${emojiHTML(previewText(r.text, 70))}</span>`;
      if (els.replyBarRef) els.replyBarRef.innerHTML = html;
      if (els.kbReplyText) els.kbReplyText.innerHTML = html;
    }
  }

  function renderMsgMenu() {
    const menu = ui.msgMenu;
    if (!els.msgMenuOverlay) return;
    if (!menu) {
      els.msgMenuOverlay.classList.add('hidden');
      if (els.msgMenuReactions) els.msgMenuReactions.innerHTML = '';
      if (els.msgMenuPreview) els.msgMenuPreview.textContent = '';
      if (els.msgMenuReplyBtn) els.msgMenuReplyBtn.classList.remove('focus');
      if (els.msgMenuResendBtn) { els.msgMenuResendBtn.classList.remove('focus'); els.msgMenuResendBtn.classList.add('hidden'); }
      return;
    }
    els.msgMenuOverlay.classList.remove('hidden');
    const m = menu.msg;
    const who = m.mine ? 'You' : shortLabel(m.from);
    if (els.msgMenuPreview) els.msgMenuPreview.innerHTML = `<span class="msg-menu-who">${esc(who)}</span>${emojiHTML(previewText(m.text, 96))}`;
    if (els.msgMenuReactions) {
      els.msgMenuReactions.innerHTML = MSG_REACTIONS.map((em, i) =>
        `<button type="button" class="msg-menu-reaction${i === menu.focus ? ' focus' : ''}" data-reaction-idx="${i}" aria-label="React">${emojiHTML(em)}</button>`).join('');
    }
    if (els.msgMenuResendBtn) {
      els.msgMenuResendBtn.classList.toggle('hidden', !menu.canResend);
      els.msgMenuResendBtn.classList.toggle('focus', !!menu.canResend && menu.focus === MSG_REACTIONS.length + 1);
    }
    if (els.msgMenuReplyBtn) els.msgMenuReplyBtn.classList.toggle('focus', menu.focus === MSG_REACTIONS.length);
  }

  function closeMsgMenu() {
    guardTap();
    if (!ui.msgMenu) return;
    ui.msgMenu = null;
    renderMsgMenu();
  }

  function openMsgMenu(msgId) {
    guardTap();
    if (!msgId) return;
    if (ui.kb) closeKeyboard(true);
    const m = (state.messages || []).find((x) => !x.reaction && x.id === msgId);
    if (!m) return;
    ui.msgMenu = {
      focus: 0,
      canResend: !!m.mine && (m.status === 'failed' || m.status === 'no_ack'),
      msg: { id: m.id, from: m.from, to: m.to, mine: !!m.mine, direct: !!m.direct, channel: m.channel, text: m.text },
    };
    renderMsgMenu();
  }

  async function sendReaction(msg, emoji) {
    if (!msg || !emoji) return;
    const req = {
      text: emoji,
      channel: msg.direct ? 0 : msg.channel,
      dest: msg.direct ? (msg.mine ? msg.to : msg.from) : 0,
      reply_id: msg.id,
      reaction: true,
    };
    closeMsgMenu();
    try {
      await apiPost('/api/send', req);
      toast(`Reacted ${emoji}`, 1800);
    } catch (e) {
      toast(e.message || 'Reaction failed', 3500);
    }
  }

  async function resendFromMsgMenu() {
    if (!ui.msgMenu) return;
    const id = ui.msgMenu.msg.id;
    closeMsgMenu();
    try {
      await apiPost('/api/resend', { id });
      toast('Resending…', 1800);
    } catch (e) {
      toast(e.message || 'Resend failed', 3500);
    }
  }

  function replyFromMsgMenu() {
    if (!ui.msgMenu) return;
    const m = ui.msgMenu.msg;
    ui.replyTo = { id: m.id, from: m.from, mine: !!m.mine, text: m.text, thread: ui.thread };
    closeMsgMenu();
    updateReplyUI();
    openComposer();
  }

  function action(act) {
    if (!act) return;
    if (act === 'sleep') { toggleScreenSleep(); return; }
    // Button-sleep is touch-locked: ignore knob, presets and back until unlocked.
    if (ui.buttonSleep) return;
    if (ui.backupModalOpen) {
      if (act === 'back' || act === 'left') closeNodeBackupModal();
      else if (act === 'up' || act === 'down') {
        if (els.nodeBackupModal) els.nodeBackupModal.scrollTop += act === 'down' ? 70 : -70;
      }
      return;
    }
    if (ui.adminSetup) {
      if (!ui.adminSetup.running) {
        if (act === 'back' || act === 'left') closeAdminSetup();
        else if (act === 'up' || act === 'down') {
          if (els.adminSetupModal) els.adminSetupModal.scrollTop += act === 'down' ? 70 : -70;
        }
      }
      return;
    }
    if (ui.remoteAdmin) {
      if (act === 'back' || act === 'left') closeRemoteAdmin();
      else if (act === 'up' || act === 'down') {
        if (els.remoteAdminModal) els.remoteAdminModal.scrollTop += act === 'down' ? 70 : -70;
      }
      return;
    }
    if (ui.storageModalOpen) {
      if (act === 'back' || act === 'left') closeStorageModal();
      else if (act === 'up' || act === 'down') {
        if (els.storageModal) els.storageModal.scrollTop += act === 'down' ? 70 : -70;
      }
      return;
    }
    if (ui.infoModal) {
      if (act === 'back' || act === 'left') closeInfoModal();
      else if (act === 'up' || act === 'down') {
        if (els.infoModal) els.infoModal.scrollTop += act === 'down' ? 70 : -70;
      }
      return;
    }
    if (ui.waypointListOpen) {
      if (act === 'back' || act === 'left') { closeWaypointList(); return; }
      if (act === 'up' || act === 'down') {
        if (els.waypointListModal) els.waypointListModal.scrollTop += act === 'down' ? 70 : -70;
      }
      return;
    }
    if (act === 'back') {
      if (ui.picker) { closePicker(); return; }
      if (ui.searchOpen) { closeSearch(); return; }
      if (ui.quickRepliesOpen) { closeQuickRepliesModal(); return; }
      if (ui.topologyOpen) { closeTopology(); return; }
      if (ui.waypointModal) { closeWaypointModal(); return; }
      if (ui.channelShare) { closeShareModal(); return; }
      if (ui.channelDetail) { closeChannelDetail(); return; }
    }
    touchActivity();
    if (ui.prefs && ui.prefs.knob_reverse) {
      if (act === 'up') act = 'down';
      else if (act === 'down') act = 'up';
      else if (act === 'left') act = 'right';
      else if (act === 'right') act = 'left';
    }
    if (ui.game) { gameAction(act); return; }
    if (ui.msgMenu) {
      const total = MSG_REACTIONS.length + 1 + (ui.msgMenu.canResend ? 1 : 0);
      if (act === 'back') { closeMsgMenu(); return; }
      if (act === 'left' || act === 'up') { ui.msgMenu.focus = (ui.msgMenu.focus - 1 + total) % total; renderMsgMenu(); return; }
      if (act === 'right' || act === 'down') { ui.msgMenu.focus = (ui.msgMenu.focus + 1) % total; renderMsgMenu(); return; }
      if (act === 'select') {
        if (ui.msgMenu.focus === MSG_REACTIONS.length) replyFromMsgMenu();
        else if (ui.msgMenu.canResend && ui.msgMenu.focus === MSG_REACTIONS.length + 1) resendFromMsgMenu();
        else sendReaction(ui.msgMenu.msg, MSG_REACTIONS[ui.msgMenu.focus]);
        return;
      }
      return;
    }
    if (ui.kb) { kbAction(act); return; }
    if (ui.picker) {
      if (act === 'back' || act === 'left') closePicker();
      else if (act === 'up' || act === 'down') {
        if (els.pickerList) els.pickerList.scrollTop += act === 'down' ? 80 : -80;
      }
      return;
    }
    if (ui.channelModal) {
      if (act === 'back' || act === 'left') closeChannelModal();
      else if (act === 'up' || act === 'down') {
        if (els.channelModal) els.channelModal.scrollTop += act === 'down' ? 80 : -80;
      }
      return;
    }
    if (ui.nodesFilterOpen) {
      if (act === 'back' || act === 'left') closeNodesFilterModal();
      else if (act === 'up' || act === 'down') {
        if (els.nodesFilterModal) els.nodesFilterModal.scrollTop += act === 'down' ? 80 : -80;
      }
      return;
    }
    if (act === 'preset1') { switchTab('chats'); return; }
    if (act === 'preset2') { switchTab('nodes'); return; }
    if (act === 'preset3') { switchTab('radio'); return; }
    if (act === 'preset4') {
      if (ui.tab === 'settings' && (ui.settingsPage || ui.settingsSearch)) { openSettingsPage('', true); return; }
      switchTab('settings'); return;
    }
    if (act === 'back') {
      if (ui.tab === 'settings') {
        if (ui.settingsSearch) {
          ui.settingsSearch = '';
          if (els.settingsSearchInput) els.settingsSearchInput.value = '';
          applySettingsSearch();
          return;
        }
        if (ui.settingsPage) { openSettingsPage('', true); return; }
      }
      if (ui.tab === 'nodes' && ui.nodeDetail) { closeNodeDetail(); return; }
      if (ui.tab === 'nodes' && ui.mapOpen) { closeMap(); return; }
      if (ui.tab !== 'chats') { switchTab('chats'); return; }
      if (toast._t) { els.toast.classList.add('hidden'); }
      return;
    }
    if (ui.tab === 'chats') chatsAction(act);
    else if (ui.tab === 'nodes') nodesAction(act);
    else if (ui.tab === 'radio') radioAction(act);
    else if (ui.tab === 'settings') settingsAction(act);
  }

  /* ---------------- MeshPing mini game ---------------- */

  const GAME_SECTORS = 12;
  const GAME_LIVES = 3;
  const GAME_CX = 190, GAME_CY = 190, GAME_R = 170;
  const GAME_BOARD_KEY = 'meshthing.meshping.leaderboard.v1';
  const GAME_BOARD_MAX = 10;
  const GAME_BOARD_SHOW = 4;

  function readGameColors() {
    const cs = getComputedStyle(document.body);
    const pick = (name, fallback) => {
      const v = cs.getPropertyValue(name);
      return v && v.trim() ? v.trim() : fallback;
    };
    return {
      accent: pick('--accent', '#1ed760'),
      accentInk: pick('--accent-ink', '#04150c'),
      bg: pick('--bg-deep', '#07110d'),
      panel: pick('--panel-2', '#10201a'),
      text: pick('--text-bright', '#f2fff7'),
      muted: pick('--muted', '#7fa08f'),
      line: pick('--line-strong', '#2a4a3a'),
      danger: pick('--danger', '#ff6b6b'),
    };
  }

  function loadGameBest() {
    try { return parseInt(localStorage.getItem('meshthing.meshping.best') || '0', 10) || 0; } catch (e) { return 0; }
  }

  function saveGameBest(v) {
    try { localStorage.setItem('meshthing.meshping.best', String(Number(v) || 0)); } catch (e) { /* ignore */ }
  }

  function fmtGameTime(sec) {
    sec = Math.max(0, Number(sec) || 0);
    if (sec < 60) return `${sec.toFixed(1)}s`;
    const m = Math.floor(sec / 60);
    const s = Math.floor(sec % 60);
    return `${m}:${two(s)}`;
  }

  function sortGameBoard(entries, mode) {
    const list = (Array.isArray(entries) ? entries : []).filter((e) => e && Number.isFinite(Number(e.score)) && Number.isFinite(Number(e.time))).map((e) => ({
      score: Math.max(0, Math.round(Number(e.score) || 0)),
      time: Math.max(0, Math.round((Number(e.time) || 0) * 10) / 10),
      caught: Math.max(0, Math.round(Number(e.caught) || 0)),
      lost: Math.max(0, Math.round(Number(e.lost) || 0)),
      ts: Number(e.ts) || 0,
    }));
    if (mode === 'time') {
      list.sort((a, b) => (b.time - a.time) || (b.score - a.score) || (b.ts - a.ts));
    } else {
      list.sort((a, b) => (b.score - a.score) || (b.time - a.time) || (b.ts - a.ts));
    }
    return list;
  }

  function loadGameLeaderboard() {
    try {
      const raw = localStorage.getItem(GAME_BOARD_KEY);
      if (!raw) return [];
      const parsed = JSON.parse(raw);
      return sortGameBoard(parsed, 'score').slice(0, GAME_BOARD_MAX);
    } catch (e) { return []; }
  }

  function saveGameLeaderboard(entries) {
    try { localStorage.setItem(GAME_BOARD_KEY, JSON.stringify(entries.slice(0, GAME_BOARD_MAX))); } catch (e) { /* ignore */ }
  }

  function recordGameRun(g) {
    if (!g || g.recorded) return;
    g.recorded = true;
    if (!(g.caught > 0) || !(g.score > 0)) return;
    const entries = loadGameLeaderboard();
    const entry = {
      score: Math.round(g.score || 0),
      time: Math.round((g.elapsed || 0) * 10) / 10,
      caught: g.caught || 0,
      lost: g.dropped || 0,
      ts: Date.now(),
    };
    entries.push(entry);
    const top = sortGameBoard(entries, 'score').slice(0, GAME_BOARD_MAX);
    saveGameLeaderboard(top);
    g.leaderboard = top;
    g.lastRunTs = entry.ts;
    if (entry.score > g.best || g.best < entry.score) {
      g.best = entry.score;
      saveGameBest(g.best);
    }
  }

  function renderGameLeaderboard() {
    const g = ui.game;
    if (!g || !els.gameBoardList) return;
    const mode = ui.gameLeaderboardSort === 'time' ? 'time' : 'score';
    if (els.gameSortScoreBtn) els.gameSortScoreBtn.classList.toggle('on', mode === 'score');
    if (els.gameSortTimeBtn) els.gameSortTimeBtn.classList.toggle('on', mode === 'time');
    const sorted = sortGameBoard(g.leaderboard || [], mode);
    const shown = sorted.slice(0, GAME_BOARD_SHOW);
    const key = mode + '|' + (g.lastRunTs || 0) + '|' + shown.map((e) => `${e.ts}:${e.score}:${e.time}`).join(',');
    if (g.boardKey === key) return;
    g.boardKey = key;
    if (!shown.length) {
      els.gameBoardList.innerHTML = '<div class="game-board-empty">No runs yet — catch packets to set a record.</div>';
      return;
    }
    els.gameBoardList.innerHTML = shown.map((e, i) =>
      `<div class="game-board-row${e.ts && e.ts === g.lastRunTs ? ' me' : ''}">` +
      `<span class="rank">#${i + 1}</span>` +
      `<span class="pts">${Number(e.score) || 0} pts</span>` +
      `<span class="time">${esc(fmtGameTime(e.time))}</span></div>`
    ).join('');
  }

  function gameSectorAngle(sector) {
    return -Math.PI / 2 + (Number(sector) || 0) * (Math.PI * 2 / GAME_SECTORS);
  }

  function openMeshPing() {
    guardTap();
    if (ui.game) return;
    if (els.gameOverlay && els.gameOverlay.classList.contains('hidden') === false) return;
    ui.meshPingTaps = [];
    const g = {
      state: 'ready', score: 0, best: loadGameBest(), combo: 0, lives: GAME_LIVES,
      sector: 0, packets: [], particles: [], pulses: [], spawnTimer: 0.25, elapsed: 0,
      caught: 0, dropped: 0, lastFire: 0, raf: 0, lastTs: 0, hudTimer: 0,
      leaderboard: loadGameLeaderboard(), recorded: false, lastRunTs: 0, boardKey: '',
      colors: readGameColors(),
      msg: 'Turn the dial to aim the beam. Press the knob or preset 1 to ACK packets before they reach the core. You have 3 lives.',
    };
    ui.game = g;
    if (els.gameOverlay) els.gameOverlay.classList.remove('hidden');
    if (els.gameCanvas) {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      els.gameCanvas.width = Math.round(380 * dpr);
      els.gameCanvas.height = Math.round(380 * dpr);
    }
    renderGameHud(true);
    drawGame(0);
    g.raf = requestAnimationFrame(gameLoop);
  }

  function closeMeshPing() {
    guardTap();
    if (!ui.game) return;
    if (ui.game.raf) cancelAnimationFrame(ui.game.raf);
    ui.game = null;
    if (els.gameOverlay) els.gameOverlay.classList.add('hidden');
    if (els.gameCanvas) {
      const ctx = els.gameCanvas.getContext('2d');
      if (ctx) ctx.clearRect(0, 0, els.gameCanvas.width, els.gameCanvas.height);
    }
  }

  function startGameRound() {
    const g = ui.game;
    if (!g) return;
    g.state = 'playing';
    g.score = 0;
    g.combo = 0;
    g.lives = GAME_LIVES;
    g.packets = [];
    g.particles = [];
    g.pulses = [];
    g.spawnTimer = 0.25;
    g.elapsed = 0;
    g.caught = 0;
    g.dropped = 0;
    g.lastFire = 0;
    g.recorded = false;
    g.lastRunTs = 0;
    g.msg = 'Packets incoming! Line one up with the beam, then press the knob or preset 1 to ACK it. You have 3 lives.';
    renderGameHud(true);
    drawGame(0);
  }

  function gameRotate(delta) {
    const g = ui.game;
    if (!g) return;
    g.sector = (g.sector + Number(delta) + GAME_SECTORS) % GAME_SECTORS;
    drawGame(g.elapsed);
  }

  function gameFire() {
    const g = ui.game;
    if (!g) return;
    if (g.state !== 'playing') { startGameRound(); return; }
    const now = Date.now();
    if (now - (g.lastFire || 0) < 150) return;
    g.lastFire = now;
    g.pulses.push({ sector: g.sector, life: 1 });
    let gained = 0, hits = 0;
    const kept = [];
    for (let i = 0; i < g.packets.length; i++) {
      const p = g.packets[i];
      if (p.sector === g.sector) {
        hits++;
        g.combo++;
        const pts = 10 + Math.min(10, g.combo - 1) * 2;
        gained += pts;
        g.caught++;
        g.particles.push({ angle: p.angle, radius: p.radius, text: `+${pts}`, life: 1 });
      } else {
        kept.push(p);
      }
    }
    g.packets = kept;
    if (hits > 0) {
      g.score += gained;
      if (g.score > g.best) {
        g.best = g.score;
        saveGameBest(g.best);
      }
      g.msg = `ACK! +${gained} · combo ×${g.combo}`;
    } else {
      g.msg = 'Pulse missed — turn the dial to line up a packet, then ACK again.';
    }
    renderGameHud(true);
    drawGame(g.elapsed);
  }

  function gameAction(act) {
    const g = ui.game;
    if (!g) return;
    if (act === 'back') { closeMeshPing(); return; }
    if (act === 'select' || act === 'preset1') {
      if (g.state === 'playing') gameFire();
      else startGameRound();
      return;
    }
    if (act === 'up' || act === 'left') { gameRotate(-1); return; }
    if (act === 'down' || act === 'right') { gameRotate(1); return; }
  }

  function renderGameHud() {
    const g = ui.game;
    if (!g) return;
    if (els.gameScore) els.gameScore.textContent = String(g.score);
    if (els.gameLives) {
      const l = Math.max(0, Math.min(GAME_LIVES, Number(g.lives) || 0));
      els.gameLives.textContent = '♥'.repeat(l) + '♡'.repeat(GAME_LIVES - l);
    }
    if (els.gameElapsed) els.gameElapsed.textContent = fmtGameTime(g.elapsed || 0);
    if (els.gameCombo) els.gameCombo.textContent = `×${g.combo}`;
    if (els.gameBest) {
      let bestScore = Number(g.best) || 0;
      let bestTime = 0;
      const board = g.leaderboard || [];
      for (let i = 0; i < board.length; i++) {
        if (Number(board[i].score) > bestScore) bestScore = Number(board[i].score);
        if (Number(board[i].time) > bestTime) bestTime = Number(board[i].time);
      }
      els.gameBest.textContent = `BEST ${bestScore}` + (bestTime > 0 ? ` · ${fmtGameTime(bestTime)}` : '');
    }
    renderGameLeaderboard();
    if (els.gameMsg) {
      const text = g.msg + (g.state === 'over' ? ' Press the knob or preset 1 to play again.' : '');
      els.gameMsg.textContent = text;
    }
    if (els.gameStartBtn) els.gameStartBtn.textContent = g.state === 'playing' ? 'Restart round' : (g.state === 'over' ? 'Play again' : 'Start round');
  }

  function drawGame(elapsed) {
    const g = ui.game;
    const canvas = els.gameCanvas;
    if (!g || !canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    const W = 380, H = 380;
    const scale = canvas.width / W;
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.setTransform(scale, 0, 0, scale, 0, 0);
    const col = g.colors;
    const step = Math.PI * 2 / GAME_SECTORS;

    // Background
    ctx.fillStyle = col.bg;
    ctx.fillRect(0, 0, W, H);
    // Subtle outer radar glow
    const grad = ctx.createRadialGradient(GAME_CX, GAME_CY, 20, GAME_CX, GAME_CY, GAME_R + 8);
    grad.addColorStop(0, 'rgba(30,215,96,0.08)');
    grad.addColorStop(1, 'rgba(0,0,0,0)');
    ctx.fillStyle = grad;
    ctx.beginPath();
    ctx.arc(GAME_CX, GAME_CY, GAME_R + 6, 0, Math.PI * 2);
    ctx.fill();

    // Rings
    ctx.lineWidth = 1;
    for (let r = 1; r <= 3; r++) {
      ctx.strokeStyle = r === 3 ? col.line : 'rgba(127,160,143,0.28)';
      ctx.beginPath();
      ctx.arc(GAME_CX, GAME_CY, GAME_R * r / 3, 0, Math.PI * 2);
      ctx.stroke();
    }
    // Spokes
    for (let i = 0; i < GAME_SECTORS; i++) {
      const a = gameSectorAngle(i);
      ctx.strokeStyle = 'rgba(127,160,143,0.16)';
      ctx.beginPath();
      ctx.moveTo(GAME_CX, GAME_CY);
      ctx.lineTo(GAME_CX + Math.cos(a) * GAME_R, GAME_CY + Math.sin(a) * GAME_R);
      ctx.stroke();
    }

    // Aimed beam wedge
    const beam = gameSectorAngle(g.sector);
    ctx.save();
    ctx.globalAlpha = 0.20 + 0.06 * Math.sin((elapsed || 0) * 4);
    ctx.fillStyle = col.accent;
    ctx.beginPath();
    ctx.moveTo(GAME_CX, GAME_CY);
    ctx.arc(GAME_CX, GAME_CY, GAME_R, beam - step / 2, beam + step / 2);
    ctx.closePath();
    ctx.fill();
    ctx.restore();
    ctx.strokeStyle = col.accent;
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(GAME_CX, GAME_CY);
    ctx.lineTo(GAME_CX + Math.cos(beam - step / 2) * GAME_R, GAME_CY + Math.sin(beam - step / 2) * GAME_R);
    ctx.moveTo(GAME_CX, GAME_CY);
    ctx.lineTo(GAME_CX + Math.cos(beam + step / 2) * GAME_R, GAME_CY + Math.sin(beam + step / 2) * GAME_R);
    ctx.stroke();

    // Center dish / station
    ctx.save();
    ctx.translate(GAME_CX, GAME_CY);
    ctx.rotate(beam);
    ctx.fillStyle = col.accent;
    ctx.beginPath();
    ctx.moveTo(20, 0);
    ctx.lineTo(-2, -10);
    ctx.lineTo(-2, 10);
    ctx.closePath();
    ctx.fill();
    ctx.strokeStyle = col.accent;
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(0, 0, 24, -0.62, 0.62);
    ctx.stroke();
    ctx.restore();
    ctx.fillStyle = col.bg;
    ctx.beginPath();
    ctx.arc(GAME_CX, GAME_CY, 10, 0, Math.PI * 2);
    ctx.fill();
    ctx.strokeStyle = col.accent;
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(GAME_CX, GAME_CY, 10, 0, Math.PI * 2);
    ctx.stroke();
    ctx.fillStyle = col.accent;
    ctx.beginPath();
    ctx.arc(GAME_CX, GAME_CY, 3.5, 0, Math.PI * 2);
    ctx.fill();

    // Pulse sweeps from ACK
    for (let i = 0; i < g.pulses.length; i++) {
      const p = g.pulses[i];
      const a = gameSectorAngle(p.sector);
      ctx.save();
      ctx.globalAlpha = Math.max(0, p.life) * 0.65;
      ctx.strokeStyle = col.accent;
      ctx.lineWidth = 2;
      const rr = 26 + (1 - p.life) * (GAME_R - 26);
      ctx.beginPath();
      ctx.arc(GAME_CX, GAME_CY, rr, a - step / 2, a + step / 2);
      ctx.stroke();
      ctx.restore();
    }

    // Incoming packets
    for (let i = 0; i < g.packets.length; i++) {
      const p = g.packets[i];
      const x = GAME_CX + Math.cos(p.angle) * p.radius;
      const y = GAME_CY + Math.sin(p.angle) * p.radius;
      const near = p.radius < GAME_R * 0.34;
      const pc = near ? col.danger : '#ffd166';
      ctx.save();
      ctx.globalAlpha = 0.24;
      ctx.fillStyle = pc;
      ctx.beginPath();
      ctx.arc(x, y, 14, 0, Math.PI * 2);
      ctx.fill();
      ctx.globalAlpha = 1;
      ctx.translate(x, y);
      ctx.rotate(p.angle + Math.PI / 2);
      ctx.fillStyle = pc;
      ctx.strokeStyle = 'rgba(4,10,8,0.9)';
      ctx.lineWidth = 1.4;
      ctx.beginPath();
      ctx.rect(-6, -5, 12, 10);
      ctx.fill();
      ctx.stroke();
      ctx.strokeStyle = 'rgba(4,10,8,0.75)';
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.moveTo(-5, -4);
      ctx.lineTo(0, 1);
      ctx.lineTo(5, -4);
      ctx.stroke();
      ctx.restore();
    }

    // Floating score particles
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    for (let i = 0; i < g.particles.length; i++) {
      const p = g.particles[i];
      const x = GAME_CX + Math.cos(p.angle) * p.radius;
      const y = GAME_CY + Math.sin(p.angle) * p.radius - (1 - p.life) * 18;
      ctx.save();
      ctx.globalAlpha = Math.min(1, p.life);
      ctx.fillStyle = '#ffe9a8';
      ctx.font = '800 13px "DejaVu Sans", sans-serif';
      ctx.fillText(p.text, x, y);
      ctx.restore();
    }

    // Ready/over cue in the radar center
    if (g.state !== 'playing') {
      ctx.save();
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillStyle = 'rgba(4,10,8,0.68)';
      ctx.beginPath();
      ctx.arc(GAME_CX, GAME_CY, 78, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = col.accent;
      ctx.font = '800 15px "DejaVu Sans", sans-serif';
      ctx.fillText(g.state === 'ready' ? 'READY' : 'GAME OVER', GAME_CX, GAME_CY - 8);
      ctx.fillStyle = col.muted;
      ctx.font = '600 10px "DejaVu Sans", sans-serif';
      ctx.fillText(g.state === 'ready' ? 'knob / 1 to start' : 'knob / 1 to retry', GAME_CX, GAME_CY + 12);
      ctx.restore();
    }
  }

  function gameLoop(ts) {
    const g = ui.game;
    if (!g) return;
    if (!g.lastTs) g.lastTs = ts;
    let dt = (ts - g.lastTs) / 1000;
    g.lastTs = ts;
    if (dt < 0) dt = 0;
    if (dt > 0.12) dt = 0.12;
    if (ui.asleep) {
      g.raf = requestAnimationFrame(gameLoop);
      return;
    }
    if (g.state === 'playing') {
      g.elapsed += dt;
      // Spawn packets
      g.spawnTimer -= dt;
      if (g.spawnTimer <= 0 && g.packets.length < 6) {
        const sector = Math.floor(Math.random() * GAME_SECTORS);
        const jitter = (Math.random() - 0.5) * 0.24;
        const speed = 27 + Math.random() * 14 + Math.min(10, g.elapsed * 0.3);
        g.packets.push({
          sector,
          angle: gameSectorAngle(sector) + jitter,
          radius: GAME_R - 4,
          speed,
        });
        g.spawnTimer = Math.max(0.62, 0.98 - g.elapsed * 0.008) + Math.random() * 0.28;
      }
      // Move packets inward; packets reaching the core cost one life.
      const kept = [];
      for (let i = 0; i < g.packets.length; i++) {
        const p = g.packets[i];
        p.radius -= p.speed * dt;
        if (p.radius <= 26) {
          g.dropped++;
          g.lives = Math.max(0, (Number(g.lives) || 0) - 1);
          g.combo = 0;
          if (g.lives > 0) {
            g.msg = `Packet lost — ${g.lives} ${g.lives === 1 ? 'life' : 'lives'} left. Keep ACKing!`;
          }
        } else {
          kept.push(p);
        }
      }
      g.packets = kept;
      if (g.lives <= 0) {
        g.lives = 0;
        g.state = 'over';
        g.combo = 0;
        recordGameRun(g);
        g.msg = `Game over! Score ${g.score} · ${fmtGameTime(g.elapsed)} · caught ${g.caught} · lost ${g.dropped} · best ${g.best}.`;
        renderGameHud(true);
      } else {
        g.hudTimer += dt;
        if (g.hudTimer >= 0.12) { g.hudTimer = 0; renderGameHud(false); }
      }
    }
    for (let i = 0; i < g.pulses.length; i++) g.pulses[i].life -= dt * 2.8;
    g.pulses = g.pulses.filter((p) => p.life > 0);
    for (let i = 0; i < g.particles.length; i++) g.particles[i].life -= dt * 1.15;
    g.particles = g.particles.filter((p) => p.life > 0);
    drawGame(g.elapsed);
    g.raf = requestAnimationFrame(gameLoop);
  }

  function trackMeshPingTap(e) {
    if (ui.game || (e && e.button !== undefined && e.button !== 0)) return;
    if (ui.asleep || ui.buttonSleep || ui.idle) return;
    if (ui.kb || ui.picker || ui.msgMenu || ui.channelModal || ui.nodesFilterOpen || ui.channelDetail ||
        ui.channelShare || ui.topologyOpen || ui.waypointModal || ui.quickRepliesOpen || ui.searchOpen) return;
    const x = Number(e.clientX) || 0, y = Number(e.clientY) || 0;
    if (x > 118 || y > 52) return;
    const now = Date.now();
    const taps = (ui.meshPingTaps || []).filter((t) => now - t <= 3500);
    taps.push(now);
    ui.meshPingTaps = taps;
    if (taps.length >= 5) {
      ui.meshPingTaps = [];
      openMeshPing();
    }
  }

  /* ---------------- on-screen keyboard ---------------- */

  const KB_LAYOUTS = {
    abc: [
      ['q', 'w', 'e', 'r', 't', 'y', 'u', 'i', 'o', 'p'],
      ['a', 's', 'd', 'f', 'g', 'h', 'j', 'k', 'l'],
      ['shift', 'z', 'x', 'c', 'v', 'b', 'n', 'm', 'back'],
      ['123', 'emoji', 'comma', 'space', 'dot', 'send'],
    ],
    num: [
      ['1', '2', '3', '4', '5', '6', '7', '8', '9', '0'],
      ['-', '_', '=', '+', '/', ':', ';', '(', ')'],
      ['@', '#', '$', '%', '&', '*', '?', '!', 'back'],
      ['abc', 'emoji', 'comma', 'space', 'dot', 'send'],
    ],
  };

  const KB_EMOJI_ROWS = [
    ['😀', '😂', '🙂', '😊', '😍', '😎', '🤔', '😢'],
    ['😭', '😡', '👍', '👎', '👌', '🙏', '👋', '💪'],
    ['💖', '🔥', '🎉', '✅', '❌', '🚨', '🚗', '📍'],
    ['🔋', '⚡', '🌙', '⭐', '🌞', '📡', 'emoji-abc', 'back'],
  ];

  let predictCache = null;
  let predictSig = '';

  function wordTokens(text) {
    return String(text || '').toLowerCase().match(/[a-z][a-z']*/g) || [];
  }

  function buildPredictionData() {
    const msgs = (state && state.messages) || [];
    const last = msgs.length ? msgs[msgs.length - 1] : null;
    const sig = msgs.length + ':' + (last && last.id ? last.id : '');
    if (predictCache && predictSig === sig) return predictCache;
    const learned = Object.create(null);
    const bigrams = Object.create(null);
    for (let i = 0; i < msgs.length; i++) {
      const m = msgs[i];
      if (!m || m.reaction) continue;
      const toks = wordTokens(m.text);
      for (let j = 0; j < toks.length; j++) {
        const w = toks[j];
        if (w.length < 2) continue;
        learned[w] = (learned[w] || 0) + 1;
        if (j > 0) {
          const prev = toks[j - 1];
          if (!bigrams[prev]) bigrams[prev] = Object.create(null);
          bigrams[prev][w] = (bigrams[prev][w] || 0) + 1;
        }
      }
    }
    predictCache = { learned: learned, bigrams: bigrams };
    predictSig = sig;
    return predictCache;
  }

  function computeSuggestions(kb) {
    if (!kb || !kb.target) return [];
    if (kb.target !== 'composer' && !(kb.target === 'field' && !kb.numeric)) return [];
    if (kb.layer !== 'abc') return [];
    const src = window.MESH_PREDICT || { words: [], bigrams: {} };
    const data = buildPredictionData();
    const draft = kb.draft || '';
    const m = draft.match(/[A-Za-z']*$/);
    const prefix = m ? m[0] : '';
    const before = draft.slice(0, draft.length - prefix.length);
    const toks = wordTokens(before);
    const prev = toks.length ? toks[toks.length - 1] : '';
    const out = [];
    const seen = Object.create(null);
    const add = (word) => { if (!word || seen[word]) return; seen[word] = true; out.push(word); };
    const applyCase = (word, pfx) => {
      if (pfx) {
        if (pfx === pfx.toUpperCase() && pfx.length > 1) return word.toUpperCase();
        if (pfx.charAt(0) === pfx.charAt(0).toUpperCase()) return word.charAt(0).toUpperCase() + word.slice(1);
        return word;
      }
      return word;
    };
    if (prefix) {
      const p = prefix.toLowerCase();
      const scores = Object.create(null);
      const staticWords = src.words || [];
      for (let i = 0; i < staticWords.length; i++) {
        const w = staticWords[i];
        if (w.indexOf(p) === 0 && w.length >= p.length) scores[w] = Math.max(scores[w] || 0, staticWords.length - i);
      }
      for (const w in data.learned) {
        if (w.indexOf(p) === 0 && w.length >= p.length) scores[w] = (scores[w] || 0) + data.learned[w] * 500;
      }
      if (p.length >= 2 && scores[p]) scores[p] += 3000;
      const arr = Object.keys(scores).sort((a, b) => scores[b] - scores[a] || a.length - b.length || (a < b ? -1 : 1));
      for (let i = 0; i < arr.length && out.length < 3; i++) add(applyCase(arr[i], prefix));
    } else {
      const scores = Object.create(null);
      const addCounts = (map, mult) => {
        if (!map) return;
        if (Array.isArray(map)) {
          for (let i = 0; i < map.length; i++) {
            const w = map[i];
            scores[w] = (scores[w] || 0) + mult * (map.length - i);
          }
          return;
        }
        for (const w in map) scores[w] = (scores[w] || 0) + map[w] * mult;
      };
      if (prev) {
        addCounts(src.bigrams && src.bigrams[prev], 1000);
        addCounts(data.bigrams[prev], 5000);
      }
      const arr = Object.keys(scores).sort((a, b) => scores[b] - scores[a]);
      const sentenceStart = !before.trim() || /[.!?]\s*$/.test(before);
      for (let i = 0; i < arr.length && out.length < 3; i++) {
        let w = arr[i];
        if (sentenceStart && w) w = w.charAt(0).toUpperCase() + w.slice(1);
        add(w);
      }
      const fallback = sentenceStart ? ['The', 'And', 'To'] : ['the', 'and', 'to'];
      for (let i = 0; i < fallback.length && out.length < 3; i++) add(fallback[i]);
    }
    return out;
  }

  function acceptSuggestion(idx) {
    const kb = ui.kb;
    if (!kb) return;
    const list = kb.suggestions || [];
    const word = list[idx];
    if (!word) return;
    const draft = kb.draft || '';
    const m = draft.match(/[A-Za-z']*$/);
    const prefix = m ? m[0] : '';
    const before = draft.slice(0, draft.length - prefix.length);
    let next = before + word + ' ';
    if (kb.target === 'field' && kb.maxLen) next = Array.from(next).slice(0, kb.maxLen).join('');
    else if (next.length > 400) next = next.slice(0, 400);
    kb.draft = next;
    if (kb.shift === 1) kb.shift = 0;
    syncKbDraft();
    renderKeyboard();
  }

  function currentKbRows() {
    const kb = ui.kb;
    if (!kb) return [];
    if (kb.layer === 'emoji') return KB_EMOJI_ROWS;
    return KB_LAYOUTS[kb.layer] || KB_LAYOUTS.abc;
  }

  function keyLabel(k) {
    if (k === 'shift') return ui.kb && ui.kb.shift === 2 ? 'CAPS' : '⇧';
    if (k === 'back') return '⌫';
    if (k === 'space') return 'space';
    if (k === 'send') return ui.kb && ui.kb.target === 'field' ? 'Done' : 'Send';
    if (k === 'comma') return ',';
    if (k === 'dot') return '.';
    if (k === 'emoji') return '😀';
    if (k === 'emoji-abc') return 'ABC';
    if (/^[a-z]$/.test(k)) return ui.kb && ui.kb.shift ? k.toUpperCase() : k;
    return k;
  }

  function kbInputEl(target) {
    if (target === 'composer') return els.composerInput;
    if (target === 'addr') return els.addrInput;
    if (target === 'pin') return els.pinInput;
    return null;
  }

  function renderKeyboard() {
    if (!ui.kb) {
      els.keyboard.classList.add('hidden');
      els.keyboard.classList.remove('has-reply');
      document.body.classList.remove('kb-open');
      return;
    }
    const kb = ui.kb;
    els.keyboard.classList.remove('hidden');
    document.body.classList.add('kb-open');
    updateReplyUI();

    const draft = kb.draft || '';
    const max = state.max_message_bytes || 233;
    const bytes = byteLen(draft);
    const over = kb.target === 'composer' && bytes > max;
    const placeholder = kb.target === 'composer' ? 'Type a message…' :
      (kb.target === 'field' ? (kb.numeric ? 'Enter a number…' : 'Type here…') : '');
    if (draft) els.kbDraft.innerHTML = emojiHTML(draft);
    else els.kbDraft.textContent = placeholder;
    els.kbDraft.classList.toggle('placeholder', !draft);
    els.kbAction.textContent = kb.target === 'composer' ? 'Send' : 'Done';
    els.kbAction.classList.toggle('disabled', kb.target === 'composer' && (!draft.trim() || over));
    if (kb.target === 'field' && kb.maxLen) {
      els.kbCount.textContent = `${Array.from(draft).length}/${kb.maxLen}`;
    } else {
      els.kbCount.textContent = kb.target === 'composer' ? `${bytes}/${max}` : '';
    }
    els.kbCount.classList.toggle('over', over);

    const suggestions = computeSuggestions(kb);
    kb.suggestions = suggestions;
    if (els.kbSuggest) {
      els.kbSuggest.classList.toggle('hidden', !suggestions.length);
      els.kbSuggest.innerHTML = suggestions.map((w, i) =>
        `<button type="button" class="kb-suggest-btn" data-suggest-idx="${i}">${esc(w)}</button>`).join('');
    }

    const rows = currentKbRows();
    if (!kb.focus) kb.focus = { row: 0, col: 0 };
    kb.focus.row = clamp(kb.focus.row, 0, rows.length - 1);
    kb.focus.col = clamp(kb.focus.col, 0, rows[kb.focus.row].length - 1);
    const emojiPanel = kb.layer === 'emoji';
    els.kbRows.innerHTML = rows.map((row, r) => `<div class="kb-row">${row.map((k, c) => {
      let cls = 'key';
      const isEmojiChar = emojiPanel && k !== 'emoji-abc' && k !== 'back';
      if (k === 'space') cls += ' wide-space';
      else if (k === 'shift' || k === 'back' || k === '123' || k === 'abc' || k === 'emoji' || k === 'emoji-abc') cls += ' special';
      if (isEmojiChar || k === 'emoji') cls += ' emoji';
      if (k === 'shift' && kb.shift === 1) cls += ' active';
      if (k === 'shift' && kb.shift === 2) cls += ' active caps';
      if (k === 'send') cls += ' accent';
      if (r === kb.focus.row && c === kb.focus.col) cls += ' focus';
      return `<button type="button" class="${cls}" data-key="${esc(k)}">${esc(keyLabel(k))}</button>`;
    }).join('')}</div>`).join('');
  }

  function openKeyboard(target) {
    guardTap();
    if (!target) return;
    if (target === 'composer' && !canSend()) { toast('Radio is not ready yet'); return; }
    const el = kbInputEl(target);
    if (!el) return;
    if (ui.kb) closeKeyboard(true);
    let draft = '';
    if (target === 'composer') draft = ui.composerDraft || '';
    else if (target === 'addr') draft = ui.addrInput || '';
    else if (target === 'pin') draft = ui.pinInput || '';
    ui.kb = { target, draft, layer: target === 'pin' ? 'num' : 'abc', shift: 0, focus: { row: 0, col: 0 } };
    try { el.focus({ preventScroll: true }); } catch { /* ignore */ }
    try { el.setSelectionRange(el.value.length, el.value.length); } catch { /* ignore */ }
    renderKeyboard();
  }

  function openFieldKeyboard(el, opts) {
    guardTap();
    opts = opts || {};
    if (ui.kb) closeKeyboard(true);
    let draft = '';
    if (el && typeof el.value === 'string') draft = el.value;
    else if (opts.value !== undefined) draft = String(opts.value);
    ui.kb = {
      target: 'field',
      el: el || null,
      draft,
      maxLen: opts.maxLen || 60,
      numeric: !!opts.numeric,
      layer: opts.layer || (opts.numeric ? 'num' : 'abc'),
      shift: 0,
      focus: { row: 0, col: 0 },
      onDone: opts.onDone || null,
      onChange: opts.onChange || null,
    };
    if (el && typeof el.scrollIntoView === 'function') {
      try { el.scrollIntoView({ block: 'center' }); } catch { /* ignore */ }
    }
    renderKeyboard();
  }

  function closeKeyboard(commit = true) {
    guardTap();
    const kb = ui.kb;
    if (!kb) return;
    if (commit) {
      if (kb.target === 'composer') {
        ui.composerDraft = kb.draft || '';
        els.composerInput.value = ui.composerDraft;
        saveActiveDraft();
      } else if (kb.target === 'addr') {
        ui.addrInput = normalizeMac(kb.draft || '');
        els.addrInput.value = ui.addrInput;
      } else if (kb.target === 'pin') {
        ui.pinInput = (kb.draft || '').replace(/\D/g, '').slice(0, 6);
        els.pinInput.value = ui.pinInput;
      } else if (kb.target === 'field') {
        if (kb.el && typeof kb.el === 'object') kb.el.value = kb.draft || '';
        if (kb.onDone) kb.onDone(kb.draft || '');
      }
    }
    ui.kb = null;
    if (document.activeElement && typeof document.activeElement.blur === 'function') {
      document.activeElement.blur();
    }
    renderKeyboard();
    updateComposerUI();
    if (els.addrInput && document.activeElement !== els.addrInput) els.addrInput.value = ui.addrInput;
    if (els.pinInput && document.activeElement !== els.pinInput) els.pinInput.value = ui.pinInput;
  }

  function syncKbDraft() {
    const kb = ui.kb;
    if (!kb) return;
    if (kb.target === 'composer') {
      ui.composerDraft = kb.draft;
      els.composerInput.value = kb.draft;
      updateComposerUI();
    } else if (kb.target === 'addr') {
      ui.addrInput = kb.draft;
      els.addrInput.value = kb.draft;
    } else if (kb.target === 'pin') {
      ui.pinInput = kb.draft;
      els.pinInput.value = kb.draft;
    } else if (kb.target === 'field') {
      if (kb.el && typeof kb.el.value === 'string') kb.el.value = kb.draft;
      if (kb.el === els.searchInput) {
        ui.searchQuery = kb.draft || '';
        renderSearchResults();
      }
      if (kb.onChange) kb.onChange(kb.draft || '');
    }
  }

  function pressKey(k) {
    const kb = ui.kb;
    if (!kb || !k) return;
    if (k === 'shift') {
      // 0 = off, 1 = shift one letter, 2 = caps lock. Cycle off -> once -> caps -> off.
      kb.shift = kb.shift === 2 ? 0 : (kb.shift === 1 ? 2 : 1);
      renderKeyboard();
      return;
    }
    if (k === '123') { kb.layer = 'num'; kb.shift = 0; kb.focus = { row: 0, col: 0 }; renderKeyboard(); return; }
    if (k === 'abc') { kb.layer = 'abc'; kb.shift = 0; kb.focus = { row: 0, col: 0 }; renderKeyboard(); return; }
    if (k === 'emoji') { kb.layer = 'emoji'; kb.shift = 0; kb.focus = { row: 0, col: 0 }; renderKeyboard(); return; }
    if (k === 'emoji-abc') { kb.layer = 'abc'; kb.shift = 0; kb.focus = { row: 3, col: 1 }; renderKeyboard(); return; }
    if (k === 'back') {
      kb.draft = Array.from(kb.draft || '').slice(0, -1).join('');
      syncKbDraft();
      renderKeyboard();
      return;
    }
    if (k === 'send') { kbDone(); return; }

    let ch = k;
    if (k === 'space') ch = ' ';
    else if (k === 'comma') ch = ',';
    else if (k === 'dot') ch = '.';
    else if (/^[a-z]$/.test(k) && kb.shift) ch = k.toUpperCase();

    let draft = (kb.draft || '') + ch;
    if (kb.target === 'pin') draft = draft.replace(/\D/g, '').slice(0, 6);
    else if (kb.target === 'addr') draft = draft.toUpperCase().replace(/[^0-9A-F:]/g, '').slice(0, 17);
    else if (kb.target === 'field' && kb.numeric) draft = draft.replace(/\D/g, '').slice(0, kb.maxLen || 6);
    else if (kb.target === 'field' && kb.maxLen) draft = Array.from(draft).slice(0, kb.maxLen).join('');
    else if (draft.length > 400) draft = draft.slice(0, 400);
    kb.draft = draft;
    if (/^[a-z]$/.test(k) && kb.shift === 1) kb.shift = 0; // one-shot shift; caps stays on
    syncKbDraft();
    renderKeyboard();
  }

  // Advance/retreat one key in reading order: left-to-right across a row,
  // then to the start of the next row (wrapping at the end/beginning).
  function kbStep(delta) {
    const kb = ui.kb;
    if (!kb) return;
    const rows = currentKbRows();
    const counts = rows.map((r) => r.length);
    let total = 0;
    for (const n of counts) total += n;
    if (!total) return;
    const f = kb.focus || { row: 0, col: 0 };
    const curRow = clamp(f.row, 0, rows.length - 1);
    const curCol = clamp(f.col, 0, rows[curRow].length - 1);
    let idx = curCol;
    for (let r = 0; r < curRow; r++) idx += counts[r];
    idx = ((idx + delta) % total + total) % total;
    let row = 0;
    while (row < counts.length - 1 && idx >= counts[row]) {
      idx -= counts[row];
      row++;
    }
    kb.focus = { row, col: idx };
    renderKeyboard();
  }

  function pressFocusedKey() {
    const kb = ui.kb;
    if (!kb) return;
    const rows = currentKbRows();
    const f = kb.focus || { row: 0, col: 0 };
    const row = rows[clamp(f.row, 0, rows.length - 1)];
    const k = row[clamp(f.col, 0, row.length - 1)];
    pressKey(k);
  }

  function kbAction(act) {
    if (!ui.kb) return;
    if (act === 'back') { closeKeyboard(true); return; }
    if (act === 'select') { pressFocusedKey(); return; }
    // Rotary wheel (up/down) walks keys left-to-right then onto the next row.
    if (act === 'up' || act === 'left') { kbStep(-1); return; }
    if (act === 'down' || act === 'right') { kbStep(1); return; }
  }

  function kbDone() {
    const kb = ui.kb;
    if (!kb) return;
    if (kb.target === 'composer') {
      ui.composerDraft = kb.draft || '';
      els.composerInput.value = ui.composerDraft;
      sendMessage();
    } else if (kb.target === 'field') {
      closeKeyboard(true);
    } else {
      closeKeyboard(true);
      renderRadio();
    }
  }

  /* ---------------- settings ---------------- */

  function fmtUptime(sec) {
    sec = Math.max(0, Math.floor(Number(sec) || 0));
    const d = Math.floor(sec / 86400);
    const h = Math.floor((sec % 86400) / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    if (d) return `${d}d ${h}h ${m}m`;
    if (h) return `${h}h ${m}m`;
    if (m) return `${m}m ${s}s`;
    return `${s}s`;
  }

  function utcOffsetLabel(mins) {
    const n = Number(mins) || 0;
    const sign = n < 0 ? '-' : '+';
    const a = Math.abs(n);
    return `UTC${sign}${two(Math.floor(a / 60))}:${two(a % 60)}`;
  }

  function formatMinuteOfDay(mins) {
    let n = Number(mins) || 0;
    n = ((Math.round(n) % 1440) + 1440) % 1440;
    return `${two(Math.floor(n / 60))}:${two(n % 60)}`;
  }

  function prefLabel(key, val) {
    switch (key) {
      case 'screen_timeout_secs':
        if (val === 0) return 'Off';
        if (val === 30) return '30 seconds';
        if (val === 60) return '1 minute';
        if (val === 300) return '5 minutes';
        return `${val} seconds`;
      case 'sleep_timeout_secs':
        if (val === 0) return 'Off';
        if (val === 30) return '30 seconds';
        if (val === 60) return '1 minute';
        if (val === 300) return '5 minutes';
        if (val === 600) return '10 minutes';
        if (val === 1800) return '30 minutes';
        if (val === 3600) return '1 hour';
        return `${val} seconds`;
      case 'theme':
        if (val === 'ocean') return 'Ocean';
        if (val === 'ember') return 'Ember';
        if (val === 'violet') return 'Violet';
        if (val === 'daylight') return 'Daylight';
        return 'Forest';
      case 'clock_format': return val === '12h' ? '12-hour' : '24-hour';
      case 'utc_offset_minutes': return utcOffsetLabel(val);
      case 'knob_reverse': return val ? 'Reversed' : 'Normal';
      case 'font_scale': return val === 'large' ? 'Large' : 'Normal';
      case 'history_limit': return `${val} messages`;
      case 'wake_mode':
        if (val === 'direct_favorites') return 'DMs & favorites';
        if (val === 'none') return 'Never';
        return 'All messages';
      case 'quiet_start_min':
      case 'quiet_end_min':
        return formatMinuteOfDay(val);
      default: return String(val);
    }
  }

  function prefOptions(key, current) {
    let opts = [];
    switch (key) {
      case 'screen_timeout_secs':
        opts = [
          { value: 0, label: 'Off' }, { value: 30, label: '30 seconds' },
          { value: 60, label: '1 minute' }, { value: 300, label: '5 minutes' },
        ];
        break;
      case 'sleep_timeout_secs':
        opts = [
          { value: 0, label: 'Off' }, { value: 30, label: '30 seconds' },
          { value: 60, label: '1 minute' }, { value: 300, label: '5 minutes' },
          { value: 600, label: '10 minutes' }, { value: 1800, label: '30 minutes' },
          { value: 3600, label: '1 hour' },
        ];
        break;
      case 'theme':
        opts = [
          { value: 'forest', label: 'Forest' },
          { value: 'ocean', label: 'Ocean' },
          { value: 'ember', label: 'Ember' },
          { value: 'violet', label: 'Violet' },
          { value: 'daylight', label: 'Daylight' },
        ];
        break;
      case 'clock_format':
        opts = [{ value: '24h', label: '24-hour' }, { value: '12h', label: '12-hour' }];
        break;
      case 'utc_offset_minutes':
        for (let m = -720; m <= 840; m += 30) opts.push({ value: m, label: utcOffsetLabel(m) });
        break;
      case 'knob_reverse':
        opts = [{ value: false, label: 'Normal' }, { value: true, label: 'Reversed' }];
        break;
      case 'font_scale':
        opts = [{ value: 'normal', label: 'Normal' }, { value: 'large', label: 'Large' }];
        break;
      case 'history_limit':
        opts = [
          { value: 250, label: '250 messages' }, { value: 500, label: '500 messages' },
          { value: 1000, label: '1000 messages' }, { value: 2000, label: '2000 messages' },
          { value: 5000, label: '5000 messages' }, { value: 10000, label: '10,000 messages' },
          { value: 25000, label: '25,000 messages' }, { value: 50000, label: '50,000 messages' },
        ];
        break;
      case 'wake_mode':
        opts = [
          { value: 'all', label: 'All messages' },
          { value: 'direct_favorites', label: 'DMs & favorites only' },
          { value: 'none', label: 'Never' },
        ];
        break;
      case 'quiet_start_min':
      case 'quiet_end_min':
        for (let m = 0; m < 1440; m += 30) opts.push({ value: m, label: formatMinuteOfDay(m) });
        break;
      default:
        break;
    }
    let found = false;
    for (let i = 0; i < opts.length; i++) {
      if (String(opts[i].value) === String(current)) { found = true; break; }
    }
    if (!found) opts.push({ value: current, label: prefLabel(key, current) });
    return opts;
  }

  const PREF_TITLES = {
    screen_timeout_secs: 'Screen timeout',
    sleep_timeout_secs: 'Sleep',
    theme: 'Theme',
    clock_format: 'Clock format',
    utc_offset_minutes: 'UTC offset',
    knob_reverse: 'Knob direction',
    font_scale: 'Text size',
    history_limit: 'Message history limit',
    wake_mode: 'Wake for messages',
    quiet_start_min: 'Quiet hours start',
    quiet_end_min: 'Quiet hours end',
  };

  const PREF_BUTTONS = [
    ['prefScreenTimeout', 'screen_timeout_secs'],
    ['prefSleepTimeout', 'sleep_timeout_secs'],
    ['prefWakeMode', 'wake_mode'],
    ['prefTheme', 'theme'],
    ['prefClockFormat', 'clock_format'],
    ['prefUtcOffset', 'utc_offset_minutes'],
    ['prefQuietStart', 'quiet_start_min'],
    ['prefQuietEnd', 'quiet_end_min'],
    ['prefKnobReverse', 'knob_reverse'],
    ['prefFontScale', 'font_scale'],
    ['prefHistoryLimit', 'history_limit'],
  ];

  /* ---------------- custom picker (no native <select> on Chromium 69) ---------------- */

  function renderPicker() {
    const p = ui.picker;
    if (!els.pickerOverlay) return;
    if (!p) {
      els.pickerOverlay.classList.add('hidden');
      els.pickerList.innerHTML = '';
      return;
    }
    els.pickerOverlay.classList.remove('hidden');
    els.pickerTitle.textContent = p.title || 'Choose';
    els.pickerList.innerHTML = p.options.map((o, i) =>
      `<button class="picker-option${String(o.value) === String(p.value) ? ' sel' : ''}" type="button" data-picker-idx="${i}">${esc(o.label)}</button>`).join('');
    const sel = els.pickerList.querySelector('.picker-option.sel');
    if (sel && sel.scrollIntoView) {
      try { sel.scrollIntoView({ block: 'nearest' }); } catch (e) { /* ignore */ }
    }
  }

  function openPicker(title, options, value, onSelect) {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    ui.picker = { title, options: options || [], value, onSelect };
    renderPicker();
  }

  function closePicker() {
    guardTap();
    if (!ui.picker) return;
    ui.picker = null;
    renderPicker();
  }

  function choosePicker(idx) {
    const p = ui.picker;
    if (!p) return;
    const o = p.options[idx];
    if (!o) return;
    ui.picker = null;
    renderPicker();
    if (p.onSelect) p.onSelect(o.value);
  }

  function openPrefPicker(btn) {
    const key = btn.dataset.pref;
    if (!key) return;
    const cur = ui.prefs[key];
    openPicker(PREF_TITLES[key] || key, prefOptions(key, cur), cur, (val) => {
      const patch = {};
      patch[key] = val;
      savePrefs(patch);
    });
  }

  function setSwitch(btn, on) {
    if (!btn) return;
    btn.classList.toggle('on', !!on);
    btn.setAttribute('aria-checked', on ? 'true' : 'false');
  }

  function setSettingRowHidden(el, hidden) {
    if (!el) return;
    const row = el.closest ? el.closest('.setting-row') : null;
    if (row) row.classList.toggle('hidden', !!hidden);
  }

  function updateLocalSettingsVisibility() {
    const info = ui.settingsInfo;
    const auto = !!(info && info.supported && info.auto_brightness);
    if (els.brightnessSlider) {
      const manualRow = els.brightnessSlider.closest('.setting-row');
      if (manualRow) manualRow.classList.toggle('hidden', auto);
    }
    if (els.brightnessValue) {
      const readout = els.brightnessValue.closest('.brightness-readout');
      if (readout) readout.classList.toggle('hidden', auto);
    }
    const p = ui.prefs || {};
    setSettingRowHidden(els.prefWakeKeepLocked, (p.wake_mode || 'all') === 'none');
    setSettingRowHidden(els.prefQuietStart, !p.quiet_hours_enabled);
    setSettingRowHidden(els.prefQuietEnd, !p.quiet_hours_enabled);
  }

  function syncPrefsUI(p) {
    if (!p) return;
    PREF_BUTTONS.forEach(([id, key]) => {
      const btn = els[id];
      if (!btn) return;
      const val = p[key];
      btn.dataset.pref = key;
      btn.dataset.value = String(val);
      btn.textContent = prefLabel(key, val);
    });
    setSwitch(els.prefAutoConnect, p.auto_connect);
    setSwitch(els.prefShowMetadata, p.show_metadata);
    setSwitch(els.prefCompactChat, p.compact_chat);
    setSwitch(els.prefWakeKeepLocked, p.wake_keep_locked);
    setSwitch(els.prefQuietHours, p.quiet_hours_enabled);
    if (els.prefQuickRepliesLabel) {
      const count = (p.canned_messages || []).length;
      els.prefQuickRepliesLabel.textContent = count ? `${count} saved quick repl${count === 1 ? 'y' : 'ies'}` : 'No quick replies yet';
    }
    if (els.nodesSortBtn) {
      const sort = p.nodes_sort || 'recent';
      els.nodesSortBtn.dataset.value = sort;
      els.nodesSortBtn.textContent = nodesSortLabel(sort);
    }
    if (els.nodesFilterBtn) {
      els.nodesFilterBtn.dataset.value = nodesFilterSummary(p);
      els.nodesFilterBtn.textContent = nodesFilterSummary(p);
    }
    updateLocalSettingsVisibility();
  }

  function clearPowerTimers() {
    clearTimeout(ui.idleTimer);
    clearTimeout(ui.sleepTimer);
    clearTimeout(ui.previewTimer);
    ui.idleTimer = null;
    ui.sleepTimer = null;
    ui.previewTimer = null;
  }

  function readButtonSleepFlag() {
    try { return sessionStorage.getItem('mtButtonAsleep') === '1'; } catch { return false; }
  }

  function setButtonSleepFlag(on) {
    try {
      if (on) sessionStorage.setItem('mtButtonAsleep', '1');
      else sessionStorage.removeItem('mtButtonAsleep');
    } catch {}
  }

  function syncButtonSleep() {
    const locked = !!ui.buttonSleep;
    document.body.classList.toggle('button-asleep', locked);
    document.body.classList.toggle('lock-preview', locked && !ui.asleep);
    if (els.lockBannerText) {
      const n = Number(ui.lockedUnread) || 0;
      const msg = ui.lockPreviewText ? ` · ${ui.lockPreviewText}` : '';
      els.lockBannerText.textContent = n > 0
        ? `${n} new message${n === 1 ? '' : 's'} waiting${msg}. Press the fifth top button to unlock.`
        : 'Press the fifth top button to unlock';
    }
  }

  function schedulePreviewOff() {
    clearTimeout(ui.previewTimer);
    ui.previewTimer = setTimeout(() => {
      ui.previewTimer = null;
      if (ui.buttonSleep && !ui.asleep) {
        ui.asleep = true;
        ui.idle = false;
        syncButtonSleep();
        apiPost('/api/display/sleep', { asleep: true }).catch(() => {});
      }
    }, 15000);
  }

  function updateIdleTimer() {
    clearPowerTimers();
    if (ui.asleep) return;
    if (!ui.idle) {
      const dimSecs = Number(ui.prefs && ui.prefs.screen_timeout_secs) || 0;
      if (dimSecs > 0) ui.idleTimer = setTimeout(goIdle, dimSecs * 1000);
    }
    const sleepSecs = Number(ui.prefs && ui.prefs.sleep_timeout_secs) || 0;
    if (sleepSecs > 0) ui.sleepTimer = setTimeout(goSleep, sleepSecs * 1000);
  }

  function goIdle() {
    ui.idleTimer = null;
    if (ui.asleep) return;
    ui.idle = true;
    apiPost('/api/display/idle', { idle: true }).catch(() => {});
  }

  function goSleep() {
    clearPowerTimers();
    if (ui.asleep) return;
    ui.asleep = true;
    ui.idle = false;
    ui.buttonSleep = false;
    ui.lockedUnread = 0;
    ui.lockPreviewText = '';
    setButtonSleepFlag(false);
    syncButtonSleep();
    apiPost('/api/display/sleep', { asleep: true }).catch(() => {});
  }

  function wakeDisplay() {
    let changed = false;
    clearTimeout(ui.previewTimer);
    ui.previewTimer = null;
    if (ui.asleep || ui.buttonSleep) {
      const wasAsleep = ui.asleep;
      ui.asleep = false;
      ui.buttonSleep = false;
      ui.lockedUnread = 0;
      ui.lockPreviewText = '';
      setButtonSleepFlag(false);
      syncButtonSleep();
      if (wasAsleep) apiPost('/api/display/sleep', { asleep: false }).catch(() => {});
      changed = true;
    }
    if (ui.idle) {
      ui.idle = false;
      apiPost('/api/display/idle', { idle: false }).catch(() => {});
      changed = true;
    }
    return changed;
  }

  function toggleScreenSleep() {
    if (ui.asleep || ui.buttonSleep) {
      wakeDisplay();
      updateIdleTimer();
      return;
    }
    clearPowerTimers();
    ui.idle = false;
    ui.asleep = true;
    // Sleep requested with the fifth button: stay dark on touch/knob bumps
    // until the fifth button is pressed again (or a message wakes us when
    // Wake for messages allows it).
    ui.buttonSleep = true;
    ui.lockedUnread = 0;
    ui.lockPreviewText = '';
    setButtonSleepFlag(true);
    syncButtonSleep();
    apiPost('/api/display/sleep', { asleep: true }).catch(() => {});
  }

  function touchActivity() {
    if (ui.buttonSleep) return;
    wakeDisplay();
    updateIdleTimer();
  }

  function wakeForNewMessage(m) {
    if (!m || !shouldWakeForMessage(m)) return;
    if (!ui.asleep && !ui.idle && !ui.buttonSleep) return;
    if (ui.buttonSleep && ui.prefs && ui.prefs.wake_keep_locked) {
      const wasAsleep = ui.asleep;
      if (wasAsleep) {
        ui.asleep = false;
        ui.idle = false;
        apiPost('/api/display/sleep', { asleep: false }).catch(() => {});
      }
      if (ui.idle) {
        ui.idle = false;
        apiPost('/api/display/idle', { idle: false }).catch(() => {});
      }
      ui.lockedUnread = (Number(ui.lockedUnread) || 0) + 1;
      ui.lockPreviewText = `${shortLabel(m.from)}: ${previewText(m.text, 48)}`;
      syncButtonSleep();
      schedulePreviewOff();
      return;
    }
    wakeDisplay();
    updateIdleTimer();
  }

  function applyPrefs(p, opts) {
    opts = opts || {};
    const next = Object.assign({}, DEFAULT_PREFS, ui.prefs || {}, p || {});
    const changed = JSON.stringify(next) !== JSON.stringify(ui.prefs || {});
    const prev = ui.prefs || {};
    const prevNodeView = `${prev.nodes_sort}|${prev.nodes_heard_secs}|${prev.nodes_direct_only}|${prev.nodes_hide_mqtt}`;
    const nextNodeView = `${next.nodes_sort}|${next.nodes_heard_secs}|${next.nodes_direct_only}|${next.nodes_hide_mqtt}`;
    const prevTheme = prev.theme || 'forest';
    const nextTheme = next.theme || 'forest';
    ui.prefs = next;
    document.body.classList.toggle('font-large', next.font_scale === 'large');
    document.body.dataset.theme = nextTheme;
    if (nextTheme !== prevTheme) {
      worldTexture = null;
      if (ui.mapOpen) renderMap();
    }
    if (els.messages) els.messages.classList.toggle('compact', !!next.compact_chat);
    if (changed || opts.force) {
      syncPrefsUI(next);
      tickClock();
      if (changed) {
        nodesCache = null;
        nodesCacheAt = 0;
        updateIdleTimer();
        if (nextNodeView !== prevNodeView) {
          ui.nodeIdx = 0;
          if (els.nodesList) els.nodesList.scrollTop = 0;
        }
        if (state && state.messages && ui.tab === 'chats') render();
        else if (state && ui.tab === 'nodes') render();
      }
    }
    if (!ui.asleep && ui.idleTimer === null && ui.sleepTimer === null) updateIdleTimer();
    else if (!ui.asleep && ui.idleTimer === null && !ui.idle) updateIdleTimer();
  }

  async function savePrefs(patch) {
    try {
      const p = await apiPost('/api/prefs', patch);
      if (ui.settingsInfo) ui.settingsInfo.prefs = p;
      applyPrefs(p, {});
      syncPrefsUI(p);
      if (ui.nodesFilterOpen) renderNodesFilterModal();
      return p;
    } catch (e) {
      toast(e.message || 'Could not save preference');
      syncPrefsUI(ui.prefs);
      return null;
    }
  }

  function togglePrefButton(btn, key) {
    if (!btn) return;
    btn.addEventListener('click', () => {
      const patch = {};
      patch[key] = !(ui.prefs && ui.prefs[key]);
      savePrefs(patch);
    });
  }

  function refreshSettings() {
    return fetch('/api/settings')
      .then((r) => (r.ok ? r.json() : null))
      .then((info) => {
        if (!info) return;
        if (!ui.brightnessEditing) ui.settingsInfo = info;
        if (info.prefs) applyPrefs(info.prefs, {});
        if (!ui.brightnessEditing && ui.tab === 'settings') renderSettings();
        if (ui.tab === 'settings') refreshNodeSettings(false);
      })
      .catch(() => {});
  }

  function startSettingsPolling() {
    stopSettingsPolling();
    refreshSettings();
    ui.settingsTimer = setInterval(() => { if (ui.tab === 'settings') refreshSettings(); }, 1500);
  }

  function stopSettingsPolling() {
    if (ui.settingsTimer) { clearInterval(ui.settingsTimer); ui.settingsTimer = null; }
  }

  async function updateDisplay(patch) {
    try {
      const info = await apiPost('/api/settings', patch);
      if (info) {
        ui.settingsInfo = info;
        if (info.prefs) applyPrefs(info.prefs, {});
        renderSettings();
      }
    } catch (e) {
      toast(e.message || 'Display settings unavailable');
      refreshSettings();
    }
  }

  function renderSettingsButtons() {
    const defs = {
      forget_node: ['forgetNodeBtn', 'Forget node'],
      clear_history: ['clearHistoryBtn', 'Clear history'],
      restart_bluetooth: ['restartBtBtn', 'Restart Bluetooth'],
      reboot: ['rebootBtn', 'Reboot'],
      factory_reset: ['factoryResetBtn', 'Factory reset'],
    };
    for (const action of Object.keys(defs)) {
      const btn = els[defs[action][0]];
      if (!btn) continue;
      const on = ui.confirmAction === action;
      btn.textContent = on ? 'Confirm?' : defs[action][1];
      btn.classList.toggle('confirming', on);
    }
    const hints = {
      forget_node: 'Tap again to forget the saved node and remove its Bluetooth pairing.',
      clear_history: 'Tap again to delete all stored messages from this device.',
      restart_bluetooth: 'Tap again to restart the Bluetooth adapter and reconnect to the node.',
      reboot: 'Tap again to reboot the Car Thing.',
      factory_reset: 'Tap again to erase pairing, message history and all settings, then reboot.',
    };
    if (ui.confirmAction) {
      els.settingsHint.textContent = hints[ui.confirmAction] || '';
      els.settingsHint.classList.add('warn');
    } else {
      els.settingsHint.textContent = 'Tap a maintenance button once to confirm.';
      els.settingsHint.classList.remove('warn');
    }
  }

  function closeQuickRepliesModal() {
    guardTap();
    if (!ui.quickRepliesOpen) return;
    if (ui.kb && ui.kb.target === 'field' && !ui.kb.el) closeKeyboard(false);
    ui.quickRepliesOpen = false;
    if (els.quickRepliesModal) {
      els.quickRepliesModal.classList.add('hidden');
      els.quickRepliesModal.innerHTML = '';
    }
  }

  function openQuickRepliesModal() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    ui.quickRepliesOpen = true;
    renderQuickRepliesModal();
  }

  function renderQuickRepliesModal() {
    if (!els.quickRepliesModal) return;
    if (!ui.quickRepliesOpen) {
      els.quickRepliesModal.classList.add('hidden');
      els.quickRepliesModal.innerHTML = '';
      return;
    }
    const list = (ui.prefs && ui.prefs.canned_messages) || [];
    const rows = list.map((text, i) =>
      `<div class="quick-reply-row"><span class="quick-reply-text">${esc(text)}</span>` +
      `<button class="btn" type="button" data-quick-edit="${i}">Edit</button>` +
      `<button class="btn danger" type="button" data-quick-del="${i}">Delete</button></div>`).join('');
    els.quickRepliesModal.classList.remove('hidden');
    els.quickRepliesModal.innerHTML = `<div class="modal-card">
      <div class="modal-head">
        <h3>Quick replies</h3>
        <button class="btn" id="quickRepliesCloseBtn" type="button">Close</button>
      </div>
      <div class="setting-sub section-help">Short canned messages appear in the composer's Quick button and the conversation actions menu. Stored locally on this Car Thing.</div>
      ${rows || '<div class="trend-empty">No quick replies yet.</div>'}
      <div class="btn-row modal-actions">
        <button class="btn primary" id="quickAddReplyBtn" type="button"${list.length >= 12 ? ' disabled' : ''}>Add quick reply</button>
      </div>
      <div class="hint">Up to 12 replies, each up to 120 characters. Tap a reply to edit it.</div>
    </div>`;
  }

  function addOrEditQuickReply(index, initial) {
    openFieldKeyboard(null, {
      value: initial || '',
      maxLen: 120,
      layer: 'abc',
      onDone: async (draft) => {
        const text = String(draft || '').trim();
        if (!text) return;
        const list = ((ui.prefs && ui.prefs.canned_messages) || []).slice();
        if (index === null || index === undefined) {
          if (list.length >= 12) { toast('Up to 12 quick replies'); return; }
          list.push(text);
        } else if (list[index] !== undefined) {
          list[index] = text;
        }
        await savePrefs({ canned_messages: list });
        renderQuickRepliesModal();
      },
    });
  }

  /* ---------------- Meshtastic node actions ---------------- */

  const NODE_ACTIONS = [
    { action: 'reboot', label: 'Reboot node', confirm: 'Confirm reboot', toast: 'Reboot requested — node will restart' },
    { action: 'shutdown', label: 'Shutdown node', confirm: 'Confirm shutdown', toast: 'Shutdown requested — node will power off' },
    { action: 'reset_config', label: 'Reset config', confirm: 'Confirm reset config', toast: 'Config reset requested — node will restart' },
    { action: 'reset_nodedb', label: 'Reset node DB', confirm: 'Confirm reset node DB', toast: 'Node DB reset requested' },
    { action: 'factory_reset', label: 'Factory reset node', confirm: 'Confirm factory reset', toast: 'Factory reset requested — node will restart and clear pairing' },
  ];

  function nodeActionsCardHTML() {
    const busy = !!ui.nodeActionBusy;
    const btns = NODE_ACTIONS.map((a) => {
      const armed = ui.nodeActionConfirm === a.action;
      const cls = a.action === 'reboot' || a.action === 'reset_nodedb' ? 'btn' : 'btn danger';
      return `<button class="${cls}${armed ? ' primary' : ''}" type="button" data-node-admin-action="${a.action}"${busy ? ' disabled' : ''}>${esc(armed ? a.confirm : a.label)}</button>`;
    }).join('');
    const hint = ui.nodeActionConfirm
      ? `Tap “${esc((NODE_ACTIONS.find((a) => a.action === ui.nodeActionConfirm) || {}).confirm || 'Confirm')}” again to send this admin action.`
      : 'Admin actions are sent to the connected node with confirmation. Reboot, reset config and factory reset can briefly drop Bluetooth; factory reset also clears the node\'s BLE pairing.';
    return `<div class="card node-actions-card" id="nodeActionsCard" data-settings-page="node-actions">
      <h3>Node actions <button class="info-btn" type="button" data-info-section="nodeActions" aria-label="About Node actions">i</button></h3>
      <div class="setting-sub section-help">One-shot admin commands for the connected Meshtastic node.</div>
      <div class="btn-row modal-actions">${btns}</div>
      <div class="hint${busy ? ' error' : ''}">${busy ? 'Sending admin action…' : hint}</div>
    </div>`;
  }

  async function sendNodeAction(action) {
    if (ui.nodeActionBusy) return;
    const def = NODE_ACTIONS.find((a) => a.action === action);
    if (!def) return;
    ui.nodeActionBusy = true;
    ui.nodeActionConfirm = '';
    clearTimeout(ui.nodeActionTimer);
    renderNodeSettings();
    try {
      await apiPost('/api/node/action', { action });
      toast(def.toast, 4500);
      ui.nodeSettingsKey = '';
      setTimeout(() => { if (ui.tab === 'settings') refreshNodeSettings(true); }, 2500);
    } catch (e) {
      toast(e.message || 'Node action failed', 4500);
    } finally {
      ui.nodeActionBusy = false;
      if (ui.tab === 'settings') renderNodeSettings();
    }
  }

  function nodeActionTap(action) {
    if (ui.nodeActionBusy) return;
    if (ui.nodeActionConfirm !== action) {
      ui.nodeActionConfirm = action;
      clearTimeout(ui.nodeActionTimer);
      ui.nodeActionTimer = setTimeout(() => {
        ui.nodeActionConfirm = '';
        if (ui.tab === 'settings') renderNodeSettings();
      }, 4000);
      renderNodeSettings();
      return;
    }
    clearTimeout(ui.nodeActionTimer);
    sendNodeAction(action);
  }

  /* ---------------- storage overview & history ---------------- */

  function storageSummaryFromInfo(info) {
    if (!info) return null;
    const sum = info.storage_summary;
    if (sum && Number(sum.total_bytes) > 0) {
      return {
        used_bytes: Number(sum.used_bytes) || 0,
        free_bytes: Number(sum.free_bytes) || 0,
        total_bytes: Number(sum.total_bytes) || 0,
        used_percent: Number(sum.used_percent) || 0,
      };
    }
    const parts = Array.isArray(info.storage) ? info.storage : [];
    if (!parts.length) return null;
    let used = 0, free = 0, total = 0;
    for (let i = 0; i < parts.length; i++) {
      const p = parts[i];
      used += Number(p.used_bytes) || 0;
      free += Number(p.free_bytes) || 0;
      total += Number(p.total_bytes) || 0;
    }
    if (!total) return null;
    return { used_bytes: used, free_bytes: free, total_bytes: total, used_percent: used * 100 / total };
  }

  function fmtStorageUsed(bytes) {
    const b = Math.max(0, Number(bytes) || 0);
    if (b >= 1073741824) return `${(b / 1073741824).toFixed(1)} GB`;
    if (b >= 1048576) return `${b >= 10485760 ? (b / 1048576).toFixed(0) : (b / 1048576).toFixed(1)} MB`;
    return `${Math.round(b / 1024)} KB`;
  }

  function fmtStorageCapacity(totalBytes) {
    const giB = Math.max(0, Number(totalBytes) || 0) / 1073741824;
    return `${Math.max(1, Math.round(giB))} GB`;
  }

  function storageSummaryLine(sum) {
    return `${fmtStorageUsed(sum.used_bytes)} / ${fmtStorageCapacity(sum.total_bytes)}`;
  }

  function storageAxisTime(ts, spanSec) {
    const d = new Date(Number(ts) * 1000);
    if (!isFinite(d.getTime())) return '';
    const two = (n) => String(n).padStart(2, '0');
    if (spanSec <= 2 * 86400) return `${two(d.getHours())}:${two(d.getMinutes())}`;
    if (spanSec <= 40 * 86400) return `${d.getMonth() + 1}/${d.getDate()} ${two(d.getHours())}:${two(d.getMinutes())}`;
    return `${d.getMonth() + 1}/${d.getDate()}`;
  }

  function compactStorageSamples(samples, maxPoints) {
    if (samples.length <= maxPoints) return samples.slice();
    const out = [];
    const last = samples.length - 1;
    for (let i = 0; i < maxPoints; i++) {
      out.push(samples[Math.round(i * last / (maxPoints - 1))]);
    }
    return out;
  }

  function storageSamplesForInfo(info) {
    const raw = Array.isArray(info && info.storage_history) ? info.storage_history : [];
    const now = Math.floor(Date.now() / 1000);
    const cutoff = now - 30 * 86400;
    const out = [];
    for (let i = 0; i < raw.length; i++) {
      const s = raw[i];
      const t = Number(s && s.time) || 0;
      const used = Number(s && s.used_bytes);
      if (t <= 0 || t < cutoff || !isFinite(used) || used < 0) continue;
      out.push({ time: t, used_bytes: used, total_bytes: Number(s && s.total_bytes) || 0 });
    }
    out.sort((a, b) => a.time - b.time);
    const sum = storageSummaryFromInfo(info);
    if (sum) {
      const live = { time: now, used_bytes: sum.used_bytes, total_bytes: sum.total_bytes };
      if (!out.length) out.push(live);
      else if (now - out[out.length - 1].time > 60) out.push(live);
      else out[out.length - 1] = live;
    }
    return out;
  }

  function storageChartHTML(samples) {
    if (!samples || !samples.length) return '<div class="setting-sub">No storage history yet.</div>';
    const pts = compactStorageSamples(samples, 160);
    const W = 620, H = 158, L = 58, R = 12, T = 12, B = 26;
    let minV = pts[0].used_bytes, maxV = pts[0].used_bytes;
    for (let i = 1; i < pts.length; i++) {
      if (pts[i].used_bytes < minV) minV = pts[i].used_bytes;
      if (pts[i].used_bytes > maxV) maxV = pts[i].used_bytes;
    }
    const pad = Math.max((maxV - minV) * 0.35, 32 * 1048576);
    const lo = Math.max(0, Math.floor((minV - pad) / 1048576) * 1048576);
    let hi = Math.ceil((maxV + pad) / 1048576) * 1048576;
    if (hi <= lo) hi = lo + 1048576;
    const single = pts.length === 1;
    const t0 = pts[0].time;
    const t1 = pts[pts.length - 1].time;
    const span = Math.max(1, t1 - t0);
    const plotW = W - L - R;
    const xAt = (t) => single ? (L + plotW / 2) : (L + (t - t0) / span * plotW);
    const yAt = (v) => T + (1 - (v - lo) / (hi - lo)) * (H - T - B);
    let grid = '';
    const marks = [lo, (lo + hi) / 2, hi];
    for (let i = 0; i < marks.length; i++) {
      const yy = yAt(marks[i]).toFixed(1);
      grid += `<line x1="${L}" y1="${yy}" x2="${W - R}" y2="${yy}" stroke="var(--line)" stroke-width="1"/>` +
        `<text x="${L - 6}" y="${(Number(yy) + 3).toFixed(1)}" text-anchor="end" class="storage-axis-text">${esc(fmtStorageUsed(marks[i]))}</text>`;
    }
    let xLabels = '';
    if (single) {
      xLabels = `<text x="${xAt(t0).toFixed(1)}" y="${H - 7}" text-anchor="middle" class="storage-axis-text">${esc(storageAxisTime(t0, 3600))}</text>`;
    } else {
      xLabels = `<text x="${L}" y="${H - 7}" class="storage-axis-text">${esc(storageAxisTime(t0, span))}</text>` +
        `<text x="${W - R}" y="${H - 7}" text-anchor="end" class="storage-axis-text">${esc(storageAxisTime(t1, span))}</text>`;
    }
    let line = '';
    let dots = '';
    if (!single) {
      line = pts.map((p, i) => `${i ? 'L' : 'M'}${xAt(p.time).toFixed(1)} ${yAt(p.used_bytes).toFixed(1)}`).join(' ');
      const last = pts[pts.length - 1];
      dots = `<circle cx="${xAt(last.time).toFixed(1)}" cy="${yAt(last.used_bytes).toFixed(1)}" r="3" fill="var(--accent)"/>`;
    } else {
      dots = `<circle cx="${xAt(t0).toFixed(1)}" cy="${yAt(pts[0].used_bytes).toFixed(1)}" r="3.2" fill="var(--accent)"/>`;
    }
    const area = single ? '' : `<path d="M${xAt(t0).toFixed(1)} ${(H - B).toFixed(1)} ${pts.map((p) => `L${xAt(p.time).toFixed(1)} ${yAt(p.used_bytes).toFixed(1)}`).join(' ')} L${xAt(t1).toFixed(1)} ${(H - B).toFixed(1)} Z" fill="var(--accent)" opacity="0.13"/>`;
    return `<div class="storage-chart"><svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Storage used over time">` +
      `${area}${grid}${xLabels}<path d="${line}" fill="none" stroke="var(--accent)" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>${dots}</svg></div>`;
  }

  function renderStorageModal() {
    if (!els.storageModal) return;
    if (!ui.storageModalOpen) {
      els.storageModal.classList.add('hidden');
      els.storageModal.innerHTML = '';
      return;
    }
    const info = ui.settingsInfo || {};
    const sum = storageSummaryFromInfo(info) || { used_bytes: 0, free_bytes: 0, total_bytes: 0, used_percent: 0 };
    const samples = storageSamplesForInfo(info);
    const pct = clamp(Number(sum.used_percent) || (sum.total_bytes ? sum.used_bytes * 100 / sum.total_bytes : 0), 0, 100);
    const parts = Array.isArray(info.storage) ? info.storage : [];
    const partRows = parts.map((p) => {
      const pp = clamp(Number(p.used_percent) || 0, 0, 100);
      return `<div class="storage-part"><div class="storage-part-head"><span>${esc(p.label || p.key || 'Storage')}</span>` +
        `<span>${esc(fmtBytes(p.used_bytes))} / ${esc(fmtBytes(p.total_bytes))}</span></div>` +
        `<div class="storage-mini-bar"><div style="width:${pp.toFixed(1)}%"></div></div>` +
        `<div class="storage-part-sub">${esc(fmtBytes(p.free_bytes))} free${p.path ? ` · ${esc(p.path)}` : ''}</div></div>`;
    }).join('');
    let low = 0, high = 0;
    if (samples.length) {
      low = samples[0].used_bytes;
      high = low;
      for (let i = 1; i < samples.length; i++) {
        if (samples[i].used_bytes < low) low = samples[i].used_bytes;
        if (samples[i].used_bytes > high) high = samples[i].used_bytes;
      }
    }
    const latest = samples.length ? samples[samples.length - 1] : null;
    const first = samples.length ? samples[0] : null;
    const change = latest && first ? latest.used_bytes - first.used_bytes : 0;
    const changeText = samples.length > 1 ? `${change > 0 ? '+' : (change < 0 ? '−' : '')}${fmtStorageUsed(Math.abs(change))}` : '—';
    const updatedText = latest ? `${fmtStorageUsed(latest.used_bytes)} · ${esc(fmtStorageTime(latest.time))}` : '—';
    const meta = samples.length > 1
      ? `<span>Change ${esc(changeText)}</span><span>Low ${esc(fmtStorageUsed(low))}</span><span>High ${esc(fmtStorageUsed(high))}</span><span>Latest ${updatedText}</span>`
      : `<span>Latest ${updatedText}</span>`;
    els.storageModal.innerHTML = `<div class="modal-card storage-modal-card">
      <div class="modal-head">
        <h3>Storage use</h3>
        <button class="btn" id="storageCloseBtn" type="button">Close</button>
      </div>
      <div class="storage-hero"><div class="storage-big">${esc(storageSummaryLine(sum))}</div>` +
        `<div class="storage-sub">${pct.toFixed(0)}% used · ${esc(fmtBytes(sum.free_bytes))} free</div></div>` +
      `<div class="storage-bar"><div style="width:${pct.toFixed(1)}%"></div></div>` +
      `<div class="storage-section-title"><span>Used over time</span><span class="storage-muted">Last 30 days · sampled every 30 min</span></div>` +
      storageChartHTML(samples) +
      `<div class="storage-chart-meta">${meta}</div>` +
      (samples.length <= 1 ? '<div class="hint">History is just starting — leave MeshThing running and check back later to see the trend.</div>' : '') +
      `<div class="storage-section-title"><span>Filesystems</span></div>` +
      (partRows || '<div class="setting-sub">No filesystem details reported.</div>') +
    '</div>';
    els.storageModal.classList.remove('hidden');
  }

  function fmtStorageTime(ts) {
    const d = new Date(Number(ts) * 1000);
    if (!isFinite(d.getTime())) return '—';
    const two = (n) => String(n).padStart(2, '0');
    return `${d.getMonth() + 1}/${d.getDate()} ${two(d.getHours())}:${two(d.getMinutes())}`;
  }

  function openStorageModal() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    ui.storageModalOpen = true;
    renderStorageModal();
    if (els.storageModal) els.storageModal.scrollTop = 0;
    refreshSettings().then(() => { if (ui.storageModalOpen) renderStorageModal(); }).catch(() => {});
  }

  function closeStorageModal() {
    guardTap();
    if (!ui.storageModalOpen) return;
    ui.storageModalOpen = false;
    renderStorageModal();
  }

  function settingsMenuRow(page, title, sub) {
    return `<button class="settings-menu-row" type="button" data-settings-page="${esc(page)}">` +
      `<span class="settings-menu-text"><span class="setting-title">${esc(title)}</span>` +
      (sub ? `<span class="setting-sub">${esc(sub)}</span>` : '') +
      `</span><span class="settings-menu-chevron" aria-hidden="true">›</span></button>`;
  }

  function renderSettingsMenu() {
    const host = els.settingsNodeMenu;
    if (!host) return;
    const ns = ui.nodeSettings;
    let html = settingsMenuRow('node-actions', 'Node actions', 'Reboot, shutdown and admin commands');
    if (!ns) {
      let msg = 'Loading node settings…';
      if (state && state.link && state.link !== 'ready' && state.link !== 'connecting' && state.link !== 'configuring') {
        msg = 'Connect to a Meshtastic node to view its settings.';
      }
      html += `<div class="setting-sub settings-menu-empty">${esc(msg)}</div>`;
    } else if (!ns.available) {
      html += `<div class="setting-sub settings-menu-empty">${esc(ns.reason || 'Connect to a Meshtastic node to view its settings.')}</div>`;
    } else {
      const sections = ns.sections || [];
      const channels = ns.channels || [];
      if (!sections.length && !channels.length) {
        html += '<div class="setting-sub settings-menu-empty">This node did not report any configurable settings.</div>';
      } else {
        for (let i = 0; i < sections.length; i++) {
          const sec = sections[i];
          const n = (sec.fields || []).length;
          const sub = n
            ? `${n} setting${n === 1 ? '' : 's'}${sec.reboot ? ' · may restart node' : ''}`
            : (sec.reboot ? 'May restart node' : 'Open section');
          html += settingsMenuRow(`node-section-${sec.id}`, sec.title, sub);
        }
        if (channels.length || ns.max_channels) {
          html += settingsMenuRow('node-channels', 'Channels', `${channels.length} channel${channels.length === 1 ? '' : 's'} · add, edit, share`);
        }
      }
    }
    host.innerHTML = html;
    const page = ui.settingsPage || '';
    if (ns && ns.available && page.indexOf('node-') === 0 && page !== 'node-actions') {
      let ok = false;
      if (page === 'node-channels') {
        ok = !!((ns.channels || []).length || ns.max_channels);
      } else if (page.indexOf('node-section-') === 0) {
        const sid = page.slice('node-section-'.length);
        ok = (ns.sections || []).some((sec) => sec.id === sid);
      }
      if (!ok) ui.settingsPage = '';
    }
  }

  function settingsPageLabel(page) {
    const labels = {
      display: 'Display',
      chat: 'Chat & Replies',
      screen: 'Screen & Wake',
      appearance: 'Appearance & Controls',
      system: 'Device & System',
      maintenance: 'Maintenance',
      backup: 'Backup & Restore',
      'node-actions': 'Node actions',
      'node-channels': 'Channels',
    };
    if (labels[page]) return labels[page];
    if (page.indexOf('node-section-') === 0) {
      const sid = page.slice('node-section-'.length);
      const ns = ui.nodeSettings;
      const sections = (ns && ns.sections) || [];
      for (let i = 0; i < sections.length; i++) {
        if (sections[i].id === sid) return sections[i].title;
      }
    }
    return 'Settings';
  }

  function applySettingsPageVisibility(searching) {
    const scroll = els.settingsScroll;
    if (!scroll) return;
    const host = els.nodeSettingsHost;
    const page = ui.settingsPage || '';
    const isNodePage = page.indexOf('node-') === 0;
    const menu = els.settingsMenuCard;
    if (menu) {
      menu.classList.toggle('search-hidden', !!searching);
      menu.classList.toggle('settings-page-hidden', !searching && !!page);
    }
    const sub = els.settingsSubhead;
    if (sub) {
      const showSub = !!page && !searching;
      sub.classList.toggle('hidden', !showSub);
      if (showSub && els.settingsSubheadTitle) els.settingsSubheadTitle.textContent = settingsPageLabel(page);
    }
    const cards = Array.from(scroll.querySelectorAll('.card')).filter((card) => card.parentElement === scroll || (host && card.parentElement === host));
    for (let ci = 0; ci < cards.length; ci++) {
      const card = cards[ci];
      if (card.id === 'settingsMenuCard') continue;
      if (searching) { card.classList.remove('settings-page-hidden'); continue; }
      const cp = card.getAttribute('data-settings-page') || '';
      let show = false;
      if (cp) show = !!page && cp === page;
      else if (host && card.parentElement === host) show = isNodePage;
      card.classList.toggle('settings-page-hidden', !show);
    }
    if (host) {
      host.classList.toggle('settings-page-hidden', !searching && !isNodePage);
      Array.from(host.children).forEach((ch) => {
        if (!ch.classList.contains('card')) ch.classList.toggle('settings-page-hidden', !searching && !isNodePage);
      });
    }
  }

  function openSettingsPage(page, fromAction) {
    if (!fromAction) guardTap();
    if (ui.kb) closeKeyboard(true);
    ui.settingsPage = page || '';
    if (ui.settingsSearch) {
      ui.settingsSearch = '';
      if (els.settingsSearchInput) els.settingsSearchInput.value = '';
    }
    applySettingsSearch();
    if (els.settingsScroll) els.settingsScroll.scrollTop = 0;
    scheduleKnobAvoidance();
  }

  function applySettingsSearch() {
    const scroll = els.settingsScroll;
    if (!scroll) return;
    const q = String(ui.settingsSearch || '').trim();
    const ql = q.toLowerCase();
    const tokens = ql.split(/\s+/).filter(Boolean);
    if (els.settingsSearchInput && els.settingsSearchInput.value !== q) els.settingsSearchInput.value = q;
    if (els.settingsSearchClearBtn) els.settingsSearchClearBtn.classList.toggle('hidden', !q);
    scroll.querySelectorAll('.search-hidden').forEach((el) => el.classList.remove('search-hidden'));
    if (!tokens.length) {
      if (els.settingsSearchEmpty) {
        els.settingsSearchEmpty.classList.add('hidden');
        els.settingsSearchEmpty.textContent = '';
      }
      applySettingsPageVisibility(false);
      scheduleKnobAvoidance();
      return;
    }
    applySettingsPageVisibility(true);
    const matches = (text) => tokens.every((t) => text.indexOf(t) >= 0);
    const host = els.nodeSettingsHost;
    const cards = Array.from(scroll.querySelectorAll('.card')).filter((card) => card.parentElement === scroll || (host && card.parentElement === host));
    let anyVisible = false;
    for (let ci = 0; ci < cards.length; ci++) {
      const card = cards[ci];
      if (card.id === 'settingsMenuCard') continue;
      let units = [];
      if (card.classList.contains('node-settings-card')) {
        units = Array.from(card.querySelectorAll('.node-field'));
      } else if (card.classList.contains('channel-card')) {
        units = Array.from(card.querySelectorAll('.channel-row, .btn-row > .btn'));
      } else if (card.classList.contains('node-actions-card')) {
        units = Array.from(card.querySelectorAll('.btn-row > .btn'));
      } else {
        units = Array.from(card.querySelectorAll('.setting-row, .node-field, .kv, .btn-row > .btn'));
      }
      const h3 = card.querySelector('h3');
      const sectionHelp = card.querySelector('.section-help');
      const header = ((h3 && h3.textContent) || '') + ' ' + ((sectionHelp && sectionHelp.textContent) || '');
      const headerHit = matches(header.toLowerCase());
      let any = false;
      for (let ui2 = 0; ui2 < units.length; ui2++) {
        const unit = units[ui2];
        const depHidden = unit.classList.contains('hidden');
        let text = (unit.textContent || '').toLowerCase();
        const inputs = unit.querySelectorAll ? unit.querySelectorAll('input') : [];
        for (let ii = 0; ii < inputs.length; ii++) text += ' ' + String(inputs[ii].value || '').toLowerCase();
        const hit = !depHidden && (headerHit || matches(text));
        unit.classList.toggle('search-hidden', !hit);
        if (hit) any = true;
      }
      if (!units.length) any = headerHit;
      card.classList.toggle('search-hidden', !any);
      if (any) anyVisible = true;
    }
    if (host) {
      Array.from(host.children).forEach((ch) => {
        if (!ch.classList.contains('card')) ch.classList.toggle('search-hidden', true);
      });
    }
    if (els.settingsSearchEmpty) {
      els.settingsSearchEmpty.textContent = anyVisible ? '' : `No settings match “${q}”.`;
      els.settingsSearchEmpty.classList.toggle('hidden', anyVisible);
    }
    scheduleKnobAvoidance();
  }

  function resetSettingsSearch() {
    ui.settingsSearch = '';
    ui.settingsPage = '';
    if (els.settingsSearchInput) els.settingsSearchInput.value = '';
    if (els.settingsSearchEmpty) {
      els.settingsSearchEmpty.classList.add('hidden');
      els.settingsSearchEmpty.textContent = '';
    }
    if (els.settingsSearchClearBtn) els.settingsSearchClearBtn.classList.add('hidden');
    const scroll = els.settingsScroll;
    if (scroll) scroll.querySelectorAll('.search-hidden').forEach((el) => el.classList.remove('search-hidden'));
    scheduleKnobAvoidance();
  }

  function updateSettingsSearchDraft(draft) {
    const q = String(draft || '').trim();
    ui.settingsSearch = q;
    if (els.settingsSearchInput) els.settingsSearchInput.value = q;
    applySettingsSearch();
  }

  function openSettingsSearch() {
    guardTap();
    openFieldKeyboard(null, {
      value: ui.settingsSearch || '',
      maxLen: 48,
      layer: 'abc',
      onChange: updateSettingsSearchDraft,
      onDone: updateSettingsSearchDraft,
    });
  }

  function renderSettings() {
    const info = ui.settingsInfo;
    const supported = !!(info && info.supported);
    els.displayUnsupported.classList.toggle('hidden', !info || supported);
    els.displayControls.classList.toggle('hidden', !info || !supported);
    if (supported) {
      const auto = !!info.auto_brightness;
      els.autoBrightnessBtn.classList.toggle('on', auto);
      els.autoBrightnessBtn.setAttribute('aria-checked', auto ? 'true' : 'false');
      els.autoBrightnessBtn.disabled = !info.has_ambient;
      if (!info.has_ambient) {
        els.ambientInfo.textContent = 'No ambient light sensor on this device';
      } else if (auto) {
        els.ambientInfo.textContent = 'Auto · ambient raw ' + (info.ambient !== undefined && info.ambient !== null ? info.ambient : '—');
      } else {
        els.ambientInfo.textContent = 'Manual brightness' + (info.idle ? ' (screen dimmed)' : '');
      }
      els.brightnessSlider.disabled = auto;
      els.brightnessDown.disabled = auto;
      els.brightnessUp.disabled = auto;
      const shown = clamp(auto ? (info.current !== undefined ? info.current : info.brightness) : info.brightness, 5, 100);
      if (!ui.brightnessEditing) els.brightnessSlider.value = String(shown);
      els.brightnessValue.textContent = `${shown}%`;
      els.brightnessMode.textContent = info.idle ? 'dimmed' : (auto ? 'auto' : 'manual');
    }
    updateLocalSettingsVisibility();
    if (info) {
      const saved = info.saved_address
        ? info.saved_address
        : (info.mode === 'mock' ? 'mock mode' : 'none');
      const linkText = info.link || 'unknown';
      const memText = info.memory_total_mb
        ? `${Number(info.memory_used_mb) || 0} / ${Number(info.memory_total_mb)} MB (${Number(info.memory_percent || 0).toFixed(0)}%)`
        : '—';
      const rows = [
        ['MeshThing', info.version || 'dev'],
        ['Mode', info.mode === 'mock' ? 'Mock simulator' : 'Bluetooth LE'],
        ['Uptime', fmtUptime(info.uptime_seconds)],
        ['Adapter link', linkText + (info.link_error ? ` · ${info.link_error}` : '')],
        ['Clock', info.clock_synced ? 'Synced from node' : 'Not synced'],
        ['Saved node', saved],
        ['History', `${Number(info.history_count) || 0} messages${info.history_bytes ? ` · ${fmtBytes(info.history_bytes)}` : ''}`],
        ['CPU', `${Number(info.cpu_percent || 0).toFixed(0)}%`],
        ['Memory', memText],
        ['Load avg', `${Number(info.load1 || 0).toFixed(2)}`],
      ];
      if (info.temperature_c !== undefined && info.temperature_c !== null) {
        rows.push(['Temperature', `${Number(info.temperature_c).toFixed(1)} °C`]);
      }
      const storageSum = storageSummaryFromInfo(info);
      rows.push(['Storage', storageSum || null]);
      rows.push(['Backlight', info.supported ? ((info.backlight || 'sysfs') + (info.max_brightness ? ` · max ${info.max_brightness}` : '')) : 'not available']);
      els.settingsSystemInfo.innerHTML = rows.map(([k, v]) => {
        if (k === 'Storage') {
          const text = v ? storageSummaryLine(v) : '—';
          return `<div class="kv storage-summary-row"><span class="k">Storage</span><span class="v storage-summary-value"><span>${esc(text)}</span>` +
            `<button class="btn storage-view-btn" id="storageViewBtn" type="button"${v ? '' : ' disabled'}>View</button></span></div>`;
        }
        return `<div class="kv"><span class="k">${esc(k)}</span><span class="v">${esc(v)}</span></div>`;
      }).join('');
    }
    renderSettingsButtons();
    applySettingsSearch();
  }

  async function runMaintenance(action) {
    if (action === 'reload_ui') {
      window.location.reload();
      return;
    }
    if (action === 'reboot' || action === 'factory_reset') {
      try {
        await apiPost('/api/maintenance', { action });
        stopSettingsPolling();
        const msg = action === 'factory_reset' ? 'Factory reset — rebooting…' : 'Rebooting…';
        els.settingsHint.textContent = msg;
        els.settingsHint.classList.add('warn');
        toast(action === 'factory_reset' ? 'Factory reset — rebooting the Car Thing…' : 'Rebooting the Car Thing…', 5000);
      } catch (e) { toast(e.message || 'Action failed'); }
      return;
    }
    try {
      await apiPost('/api/maintenance', { action });
      const msgs = {
        forget_node: 'Node forgotten',
        clear_history: 'Message history cleared',
        restart_bluetooth: 'Restarting Bluetooth adapter…',
      };
      toast(msgs[action] || 'Done');
      if (action === 'clear_history') {
        ui.msgsSeeded = false;
        ui.knownMsgIds = new Set();
        ui.unread = {};
        updateChatsBadge();
        fetch('/api/state').then((r) => (r.ok ? r.json() : null)).then((st) => { if (st) applyState(st); }).catch(() => {});
      }
      refreshSettings();
      if (action === 'restart_bluetooth') {
        ui.nodeSettingsKey = '';
        setTimeout(() => { if (ui.tab === 'settings') { refreshSettings(); refreshNodeSettings(true); } }, 2200);
      }
      if (action === 'forget_node') ui.nodeSettingsKey = '';
    } catch (e) {
      toast(e.message || 'Action failed');
    }
  }

  function maintenanceTap(action) {
    if (action === 'reload_ui') { runMaintenance(action); return; }
    if (ui.confirmAction !== action) {
      ui.confirmAction = action;
      clearTimeout(ui.confirmTimer);
      ui.confirmTimer = setTimeout(() => {
        ui.confirmAction = null;
        renderSettingsButtons();
      }, 4000);
      renderSettingsButtons();
      return;
    }
    clearTimeout(ui.confirmTimer);
    ui.confirmAction = null;
    renderSettingsButtons();
    runMaintenance(action);
  }

  function stepBrightness(delta) {
    const info = ui.settingsInfo;
    if (!info || !info.supported || info.auto_brightness) return;
    const base = clamp(parseInt(els.brightnessSlider.value, 10) || info.brightness || 70, 5, 100);
    updateDisplay({ brightness: clamp(base + delta, 5, 100) });
  }

  /* ---------------- Meshtastic node settings ---------------- */

  function nodeFieldHTML(f) {
    const help = f.help ? `<div class="setting-sub">${esc(f.help)}</div>` : '';
    let control = '';
    if (f.readonly) {
      control = `<div class="node-readonly">${esc(f.value === undefined || f.value === null ? '' : String(f.value))}</div>`;
    } else if (f.type === 'toggle') {
      control = `<button class="switch node-switch ${f.value ? 'on' : ''}" type="button" role="switch" aria-checked="${f.value ? 'true' : 'false'}" data-field-key="${esc(f.key)}" data-type="toggle"><span class="knob"></span></button>`;
    } else if (f.type === 'select') {
      const cur = Number(f.value);
      let curLabel = String(cur);
      const opts = f.options || [];
      for (let i = 0; i < opts.length; i++) {
        if (Number(opts[i].value) === cur) { curLabel = opts[i].label; break; }
      }
      control = `<button class="select-input picker-btn node-input" type="button" data-field-key="${esc(f.key)}" data-type="select" data-value="${cur}">${esc(curLabel)}</button>`;
    } else if (f.type === 'number') {
      const val = Number(f.value) || 0;
      const min = typeof f.min === 'number' ? f.min : 0;
      const max = typeof f.max === 'number' ? f.max : 999999;
      const step = Number(f.step) || 1;
      const unit = f.unit || '';
      const unitHTML = unit ? ` <small>${esc(unit)}</small>` : '';
      control = `<div class="num-stepper" data-field-key="${esc(f.key)}" data-type="number" data-value="${val}" data-min="${min}" data-max="${max}" data-step="${step}" data-unit="${esc(unit)}">` +
        `<button class="btn step-btn num-btn" type="button" data-delta="-1" aria-label="Decrease">−</button>` +
        `<span class="num-value editable" role="button" tabindex="0" title="Tap to type a value">${esc(String(val))}${unitHTML}</span>` +
        `<button class="btn step-btn num-btn" type="button" data-delta="1" aria-label="Increase">+</button></div>`;
    } else if (f.type === 'text') {
      const maxLens = {
        short_name: 4, long_name: 39, wifi_ssid: 32, wifi_psk: 64, ntp_server: 64,
        rsyslog_server: 64, address: 64, username: 64, password: 64, root: 32,
        allow_input_source: 32, name: 20, ipv4_ip: 15, ipv4_gateway: 15, ipv4_subnet: 15, ipv4_dns: 15,
        admin_key_1: 64, admin_key_2: 64, admin_key_3: 64,
      };
      const maxLen = maxLens[f.key] || 80;
      const v = f.value === undefined || f.value === null ? '' : String(f.value);
      control = `<input class="text-input node-text node-input" type="text" readonly data-field-key="${esc(f.key)}" data-type="text" data-maxlen="${maxLen}" value="${esc(v)}">`;
    } else {
      control = `<span class="setting-sub">${esc(String(f.value))}</span>`;
    }
    return `<div class="setting-row node-field"><div class="node-field-label"><div class="setting-title">${esc(f.label)}</div>${help}</div>${control}</div>`;
  }

  // Dependent node options stay hidden until their parent setting is enabled.
  // Conditions receive the current field values from the unsaved form; hidden
  // inputs are still submitted so turning a parent off never wipes child values.
  const NODE_FIELD_SHOW = {
    lora: {
      modem_preset: (v) => !!v.use_preset,
      tx_power: (v) => !!v.tx_enabled,
    },
    position: {
      position_broadcast_smart_enabled: (v) => Number(v.position_broadcast_secs) > 0,
      gps_enabled: (v) => !v.fixed_position,
      gps_update_interval: (v) => !v.fixed_position && !!v.gps_enabled,
    },
    bluetooth: {
      mode: (v) => !!v.enabled,
      fixed_pin: (v) => !!v.enabled && Number(v.mode) === 1,
    },
    telemetry: {
      device_update_interval: (v) => !!v.device_telemetry_enabled,
      environment_update_interval: (v) => !!v.environment_measurement_enabled,
      environment_screen_enabled: (v) => !!v.environment_measurement_enabled,
      environment_display_fahrenheit: (v) => !!v.environment_measurement_enabled && !!v.environment_screen_enabled,
      air_quality_interval: (v) => !!v.air_quality_enabled,
      air_quality_screen_enabled: (v) => !!v.air_quality_enabled,
      power_update_interval: (v) => !!v.power_measurement_enabled,
      power_screen_enabled: (v) => !!v.power_measurement_enabled,
    },
    store_forward: {
      is_server: (v) => !!v.enabled,
      heartbeat: (v) => !!v.enabled && !!v.is_server,
      records: (v) => !!v.enabled && !!v.is_server,
      history_return_max: (v) => !!v.enabled && !!v.is_server,
      history_return_window: (v) => !!v.enabled && !!v.is_server,
    },
    range_test: {
      sender: (v) => !!v.enabled,
      save: (v) => !!v.enabled,
      clear_on_reboot: (v) => !!v.enabled,
    },
    canned_message: {
      rotary1_enabled: (v) => !!v.enabled,
      updown1_enabled: (v) => !!v.enabled,
      send_bell: (v) => !!v.enabled,
      allow_input_source: (v) => !!v.enabled,
    },
    neighbor_info: {
      update_interval: (v) => !!v.enabled,
      transmit_over_lora: (v) => !!v.enabled,
    },
    detection_sensor: {
      name: (v) => !!v.enabled,
      monitor_pin: (v) => !!v.enabled,
      detection_trigger_type: (v) => !!v.enabled,
      use_pullup: (v) => !!v.enabled,
      minimum_broadcast_secs: (v) => !!v.enabled,
      state_broadcast_secs: (v) => !!v.enabled,
      send_bell: (v) => !!v.enabled,
    },
    paxcounter: {
      paxcounter_update_interval: (v) => !!v.enabled,
      wifi_threshold: (v) => !!v.enabled,
      ble_threshold: (v) => !!v.enabled,
    },
  };

  function nodeCardValues(card) {
    const values = {};
    if (!card) return values;
    card.querySelectorAll('[data-field-key]').forEach((el) => {
      const key = el.dataset.fieldKey;
      const type = el.dataset.type;
      if (!key) return;
      if (type === 'toggle') values[key] = el.getAttribute('aria-checked') === 'true';
      else if (type === 'number' || type === 'select') values[key] = parseInt(el.dataset.value, 10) || 0;
      else values[key] = el.value;
    });
    return values;
  }

  function applyNodeDependencies(card) {
    if (!card) return;
    const rules = NODE_FIELD_SHOW[card.dataset.section] || {};
    const values = nodeCardValues(card);
    card.querySelectorAll('.node-field').forEach((row) => {
      const el = row.querySelector('[data-field-key]');
      if (!el) return;
      const rule = rules[el.dataset.fieldKey];
      const show = rule ? !!rule(values) : true;
      row.classList.toggle('hidden', !show);
    });
  }

  function nodeSectionCardHTML(sec) {
    const fields = (sec.fields || []).map(nodeFieldHTML).join('');
    const help = sec.help ? `<div class="setting-sub section-help">${esc(sec.help)}</div>` : '';
    const reboot = sec.reboot ? '<div class="banner warn-banner">Saving these settings can restart the node and briefly drop the Bluetooth link.</div>' : '';
    return `<div class="card node-settings-card" data-section="${esc(sec.id)}" data-settings-page="node-section-${esc(sec.id)}">` +
      `<h3>${esc(sec.title)} <button class="info-btn" type="button" data-info-section="${esc(sec.id)}" aria-label="About ${esc(sec.title)} settings">i</button></h3>${help}${reboot}` +
      `<div class="node-fields">${fields}</div>` +
      `<div class="btn-row node-save-row"><button class="btn primary node-save-btn" type="button" data-section="${esc(sec.id)}">Save</button>` +
      `<span class="node-save-status" data-status="${esc(sec.id)}"></span></div></div>`;
  }

  function channelKeyDesc(kind, bytes) {
    if (kind === 'none') return 'no encryption';
    if (kind === 'default') return 'default public key';
    if (kind === 'custom') return `custom key (${Number(bytes) || 0} bytes)`;
    return 'unknown';
  }

  function nodeChannelsCardHTML(ns) {
    const chs = ns.channels || [];
    const maxCh = Number(ns.max_channels) || 8;
    const rows = chs.map((ch) => `
      <div class="channel-row" data-channel-index="${ch.index}">
        <div class="channel-info">
          <div><span class="channel-hash">#</span> <b>${esc(ch.name)}</b> <span class="channel-role">${esc(ch.role)}</span></div>
          <div class="setting-sub">channel ${ch.index} · key: ${esc(channelKeyDesc(ch.psk_kind, ch.psk_bytes))}</div>
        </div>
        <button class="btn channel-edit-btn" type="button" data-channel-edit="${ch.index}">Edit</button>
      </div>`).join('');
    return `<div class="card channel-card" data-settings-page="node-channels">
      <h3>Channels <button class="info-btn" type="button" data-info-section="channels" aria-label="About Channels">i</button></h3>
      <div class="setting-sub section-help">Rename channels, set keys, add secondary channels or delete them. Only share custom keys with nodes that should join the channel.</div>
      ${rows || '<div class="setting-sub">No channels reported.</div>'}
      <div class="btn-row"><button class="btn primary" id="channelAddBtn" type="button"${chs.length >= maxCh ? ' disabled' : ''}>Add channel</button><button class="btn" id="channelShareBtn" type="button">Share QR</button></div>
    </div>`;
  }

  function randomChannelKey() {
    const b = new Uint8Array(32);
    if (window.crypto && window.crypto.getRandomValues) window.crypto.getRandomValues(b);
    else for (let i = 0; i < b.length; i++) b[i] = Math.floor(Math.random() * 256);
    let raw = '';
    for (let i = 0; i < b.length; i++) raw += String.fromCharCode(b[i]);
    return btoa(raw);
  }

  function openNodeFieldPicker(btn) {
    const card = btn.closest('.node-settings-card');
    const section = card ? card.dataset.section : '';
    const key = btn.dataset.fieldKey;
    const ns = btn.closest('#remoteAdminModal') ? (ui.remoteAdmin && ui.remoteAdmin.info) : ui.nodeSettings;
    let field = null;
    if (ns && ns.sections) {
      for (let i = 0; i < ns.sections.length; i++) {
        const sec = ns.sections[i];
        if (sec.id !== section) continue;
        const fs = sec.fields || [];
        for (let j = 0; j < fs.length; j++) if (fs[j].key === key) { field = fs[j]; break; }
      }
    }
    if (!field) return;
    const options = (field.options || []).map((o) => ({ value: Number(o.value), label: o.label }));
    const cur = Number(btn.dataset.value);
    openPicker(field.label || key, options, cur, (val) => {
      const n = Number(val);
      btn.dataset.value = String(n);
      let label = String(n);
      for (let i = 0; i < options.length; i++) if (options[i].value === n) { label = options[i].label; break; }
      btn.textContent = label;
      applyNodeDependencies(btn.closest('.node-settings-card'));
    });
  }

  function openChannelModal(mode, ch) {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (mode === 'edit' && ch) {
      ui.channelModal = {
        mode: 'edit', index: ch.index, name: ch.name || '',
        pskMode: 'keep', pskBase64: ch.psk_base64 || '',
        currentKind: ch.psk_kind || 'none', currentBytes: ch.psk_bytes || 0,
        uplink: !!ch.uplink_enabled, downlink: !!ch.downlink_enabled,
        busy: false, error: '', confirmDelete: false,
      };
    } else {
      ui.channelModal = {
        mode: 'add', index: -1, name: 'New Channel',
        pskMode: 'custom', pskBase64: randomChannelKey(),
        currentKind: '', currentBytes: 0,
        uplink: false, downlink: false,
        busy: false, error: '', confirmDelete: false,
      };
    }
    renderChannelModal();
    if (els.channelModal) els.channelModal.scrollTop = 0;
  }

  function closeChannelModal() {
    guardTap();
    if (!ui.channelModal) return;
    if (ui.kb) closeKeyboard(false);
    ui.channelModal = null;
    if (els.channelModal) {
      els.channelModal.classList.add('hidden');
      els.channelModal.innerHTML = '';
    }
  }

  function channelModalKeyText(m) {
    if (m.pskMode === 'none') return 'No encryption';
    if (m.pskMode === 'default') return 'Default public key';
    if (m.pskMode === 'keep') {
      let s = channelKeyDesc(m.currentKind, m.currentBytes);
      if (m.currentKind === 'custom' && m.pskBase64) s += ` — ${m.pskBase64}`;
      return s;
    }
    return m.pskBase64 ? m.pskBase64 : 'No key entered yet';
  }

  function renderChannelModal() {
    const m = ui.channelModal;
    if (!els.channelModal) return;
    if (!m) {
      els.channelModal.classList.add('hidden');
      els.channelModal.innerHTML = '';
      return;
    }
    els.channelModal.classList.remove('hidden');
    const busy = !!m.busy;
    const dis = busy ? ' disabled' : '';
    const canDelete = m.mode === 'edit' && m.index > 0;
    const keepBtn = m.mode === 'edit'
      ? `<button class="btn key-mode-btn${m.pskMode === 'keep' ? ' primary' : ''}" type="button" data-channel-key="keep"${dis}>Keep current</button>`
      : '';
    const keyText = channelModalKeyText(m);
    const keyIsCustom = m.pskMode === 'custom';
    els.channelModal.innerHTML = `<div class="modal-card">
        <div class="modal-head">
          <h3>${m.mode === 'add' ? 'Add channel' : `Edit channel #${m.index}`}</h3>
          <button class="btn" id="channelCancelBtn" type="button"${dis}>Cancel</button>
        </div>
        <div class="setting-row">
          <div class="node-field-label"><div class="setting-title">Channel name</div><div class="setting-sub">Less than 12 bytes (e.g. Ops, Friends)</div></div>
          <input class="text-input channel-name-input" id="channelNameInput" type="text" readonly value="${esc(m.name || '')}">
        </div>
        <div class="setting-row key-row">
          <div class="node-field-label">
            <div class="setting-title">Channel key</div>
            <div class="setting-sub">${esc(m.pskMode === 'keep' ? 'Keeping the current key' : m.pskMode === 'custom' ? 'Share this key with other nodes on the channel' : m.pskMode === 'default' ? 'Public default key — anyone can join' : 'No encryption')}</div>
          </div>
        </div>
        <div class="channel-key-box${keyIsCustom ? ' custom' : ''}">${esc(keyText)}</div>
        <div class="btn-row key-mode-row">
          ${keepBtn}
          <button class="btn" type="button" data-channel-key="random"${dis}>New random key</button>
          <button class="btn key-mode-btn${m.pskMode === 'default' ? ' primary' : ''}" type="button" data-channel-key="default"${dis}>Default key</button>
          <button class="btn key-mode-btn${m.pskMode === 'none' ? ' primary' : ''}" type="button" data-channel-key="none"${dis}>No encryption</button>
          <button class="btn key-mode-btn${keyIsCustom ? ' primary' : ''}" type="button" data-channel-key="custom"${dis}>Enter key…</button>
        </div>
        <div class="btn-row modal-actions">
          <button class="btn primary" id="channelSaveBtn" type="button"${dis}>${busy ? 'Saving…' : 'Save channel'}</button>
          ${canDelete ? `<button class="btn danger" id="channelDeleteBtn" type="button"${dis}>${m.confirmDelete ? 'Confirm delete' : 'Delete channel'}</button>` : ''}
        </div>
        <div class="hint${m.error ? ' error' : ''}" id="channelModalError">${esc(m.error || 'Saving a channel writes it to the node over Bluetooth; the node may restart and MeshThing will reconnect.')}</div>
      </div>`;
  }

  async function saveChannelModal() {
    const m = ui.channelModal;
    if (!m || m.busy) return;
    const nameInput = els.channelModal.querySelector('#channelNameInput');
    if (nameInput) m.name = nameInput.value;
    m.name = String(m.name || '').trim();
    if (!m.name) {
      m.error = 'Enter a channel name';
      renderChannelModal();
      return;
    }
    m.busy = true;
    m.error = '';
    renderChannelModal();
    const payload = {
      action: m.mode === 'add' ? 'add' : 'save',
      index: m.index,
      name: m.name,
      psk_mode: m.pskMode,
      psk_base64: m.pskMode === 'custom' ? (m.pskBase64 || '') : '',
      uplink_enabled: !!m.uplink,
      downlink_enabled: !!m.downlink,
    };
    try {
      const info = await apiPost('/api/node-channels', payload);
      ui.nodeSettings = info;
      const adding = m.mode === 'add';
      closeChannelModal();
      renderNodeSettings();
      if (ui.channelDetail) {
        ui.channelDetail.ns = info;
        ui.channelDetail.loading = false;
        renderChannelDetail();
      }
      toast(adding ? 'Channel added — node may restart' : 'Channel saved — node may restart', 4000);
    } catch (e) {
      const cur = ui.channelModal || m;
      cur.busy = false;
      cur.error = e.message || 'Save failed';
      ui.channelModal = cur;
      renderChannelModal();
      toast(cur.error, 4500);
    }
  }

  async function deleteChannelModal() {
    const m = ui.channelModal;
    if (!m || m.busy || m.mode !== 'edit') return;
    if (!m.confirmDelete) {
      m.confirmDelete = true;
      renderChannelModal();
      return;
    }
    m.busy = true;
    m.error = '';
    renderChannelModal();
    try {
      const idx = m.index;
      const info = await apiPost('/api/node-channels', { action: 'delete', index: idx });
      ui.nodeSettings = info;
      closeChannelModal();
      renderNodeSettings();
      if (ui.channelDetail) {
        if (Number(ui.channelDetail.index) === Number(idx)) closeChannelDetail();
        else { ui.channelDetail.ns = info; renderChannelDetail(); }
      }
      toast('Channel deleted — node may restart', 4000);
    } catch (e) {
      const cur = ui.channelModal || m;
      cur.busy = false;
      cur.confirmDelete = false;
      cur.error = e.message || 'Delete failed';
      ui.channelModal = cur;
      renderChannelModal();
      toast(cur.error, 4500);
    }
  }

  /* ---------------- mesh links / topology ---------------- */

  function topologyData() {
    const reports = [];
    const links = [];
    const allNodes = new Set();
    for (const n of state.nodes || []) {
      if (!n || !Array.isArray(n.neighbors) || !n.neighbors.length) continue;
      reports.push(n);
      allNodes.add(n.num);
      for (const nb of n.neighbors) {
        if (!nb || !nb.node_id) continue;
        const to = Number(nb.node_id);
        allNodes.add(to);
        links.push({ from: n.num, to, snr: Number(nb.snr) || 0, time: Number(n.neighbor_time) || 0 });
      }
    }
    const degree = {};
    links.forEach((l) => { degree[l.from] = (degree[l.from] || 0) + 1; degree[l.to] = (degree[l.to] || 0) + 1; });
    let graphNodes = Array.from(allNodes).sort((a, b) => (degree[b] || 0) - (degree[a] || 0));
    let truncated = false;
    if (graphNodes.length > 14) { graphNodes = graphNodes.slice(0, 14); truncated = true; }
    const allowed = new Set(graphNodes);
    const graphLinks = links.filter((l) => allowed.has(l.from) && allowed.has(l.to));
    return { reports, links, graphNodes, graphLinks, truncated };
  }

  function topologyGraphSVG(data) {
    const nums = data.graphNodes;
    if (!nums.length) return '';
    const W = 720, H = 220, cx = W / 2, cy = H / 2 + 2, rx = 292, ry = 80;
    const pos = {};
    nums.forEach((num, i) => {
      if (nums.length === 1) pos[num] = { x: cx, y: cy };
      else {
        const ang = -Math.PI / 2 + i * Math.PI * 2 / nums.length;
        pos[num] = { x: cx + Math.cos(ang) * rx, y: cy + Math.sin(ang) * ry };
      }
    });
    const selfNum = state.my_node_num;
    const lines = data.graphLinks.map((l) => {
      const a = pos[l.from], b = pos[l.to];
      if (!a || !b) return '';
      const strong = l.snr >= 3;
      return `<line x1="${a.x.toFixed(1)}" y1="${a.y.toFixed(1)}" x2="${b.x.toFixed(1)}" y2="${b.y.toFixed(1)}" stroke="${strong ? 'var(--accent)' : 'var(--line-strong)'}" stroke-width="${strong ? 1.8 : 1.1}" stroke-opacity="${strong ? 0.75 : 0.8}" />`;
    }).join('');
    const dots = nums.map((num) => {
      const p = pos[num];
      const label = shortLabel(num);
      const self = num === selfNum;
      return `<circle cx="${p.x.toFixed(1)}" cy="${p.y.toFixed(1)}" r="${self ? 6 : 4.5}" fill="${self ? 'var(--accent)' : 'var(--panel-3)'}" stroke="var(--accent)" stroke-width="1.2" />` +
        `<text x="${p.x.toFixed(1)}" y="${(p.y + (p.y < cy ? -11 : 16)).toFixed(1)}" text-anchor="middle" font-size="10" font-weight="700" fill="var(--text-soft)">${esc(label)}</text>`;
    }).join('');
    return `<svg viewBox="0 0 ${W} ${H}" role="img" aria-label="Mesh links topology">${lines}${dots}</svg>`;
  }

  function openTopology() {
    guardTap();
    ui.topologyOpen = true;
    renderTopology();
  }

  function closeTopology() {
    guardTap();
    if (!ui.topologyOpen) return;
    ui.topologyOpen = false;
    if (els.topologyModal) {
      els.topologyModal.classList.add('hidden');
      els.topologyModal.innerHTML = '';
    }
  }

  function renderTopology() {
    if (!els.topologyModal) return;
    if (!ui.topologyOpen) {
      els.topologyModal.classList.add('hidden');
      els.topologyModal.innerHTML = '';
      return;
    }
    const data = topologyData();
    let content = '';
    if (!data.links.length) {
      content = `<div class="search-empty">No neighbor info reports yet.<br>Enable the Neighbor Info module on a node (Settings → Modules) to share directly-heard neighbors.</div>`;
    } else {
      const list = data.links.slice().sort((a, b) => b.snr - a.snr).slice(0, 80).map((l) => {
        const rep = nodeByNum(l.from), nb = nodeByNum(l.to);
        const fromLabel = rep ? (rep.long_name || rep.short_name || `!${hexNum(l.from)}`) : `!${hexNum(l.from)}`;
        const toLabel = nb ? (nb.long_name || nb.short_name || `!${hexNum(l.to)}`) : `!${hexNum(l.to)}`;
        return `<div class="topology-link-row"><span class="topology-link-names">${esc(fromLabel)} → ${esc(toLabel)}</span>` +
          `<span class="topology-link-snr">${esc(fmtSnr(l.snr))}</span>` +
          `<span class="topology-link-time">${esc(l.time ? relTime(l.time) : '')}</span></div>`;
      }).join('');
      content = `<div class="topology-summary">${data.reports.length} report${data.reports.length === 1 ? '' : 's'} · ${data.links.length} direct link${data.links.length === 1 ? '' : 's'}${data.truncated ? ' · diagram shows the busiest 14 nodes' : ''}</div>` +
        `<div class="topology-graph">${topologyGraphSVG(data)}</div>` +
        `<div class="topology-list">${list}</div>`;
    }
    els.topologyModal.classList.remove('hidden');
    els.topologyModal.innerHTML = `<div class="modal-card topology-card">
      <div class="modal-head">
        <h3>Mesh links</h3>
        <button class="btn" id="topologyCloseBtn" type="button">Close</button>
      </div>
      ${content}
    </div>`;
  }

  /* ---------------- channel detail & analytics ---------------- */

  function channelInfoForDetail(index) {
    const idx = Number(index);
    const d = ui.channelDetail;
    const ns = (d && d.ns) || ui.nodeSettings;
    if (ns && Array.isArray(ns.channels)) {
      for (let i = 0; i < ns.channels.length; i++) {
        if (Number(ns.channels[i].index) === idx) return ns.channels[i];
      }
    }
    const st = (state && state.channels) || [];
    for (let i = 0; i < st.length; i++) {
      if (Number(st[i].index) === idx) {
        return { index: st[i].index, name: st[i].name || `Channel ${idx + 1}`, role: st[i].role || (st[i].primary ? 'primary' : 'secondary') };
      }
    }
    return { index: idx, name: `Channel ${idx + 1}`, role: idx === 0 ? 'primary' : 'secondary' };
  }

  function channelAnalytics(index) {
    const idx = Number(index);
    const all = ((state && state.messages) || []).filter((m) => !m.direct && Number(m.channel) === idx);
    const msgs = all.filter((m) => !m.reaction);
    const reactions = all.length - msgs.length;
    const replies = msgs.filter((m) => !!m.reply_id).length;
    const now = Math.floor(Date.now() / 1000);
    let last24 = 0;
    const senders = {};
    const buckets = [0, 0, 0, 0, 0, 0, 0];
    let lastTs = 0;
    for (let i = 0; i < msgs.length; i++) {
      const m = msgs[i];
      const ts = Number(m.time) || 0;
      if (ts) {
        if (now - ts <= 86400) last24++;
        if (ts > lastTs) lastTs = ts;
        const days = Math.floor((now - ts) / 86400);
        if (days >= 0 && days < 7) buckets[6 - days]++;
      } else {
        buckets[6]++;
      }
      const num = m.mine ? state.my_node_num : m.from;
      if (num) senders[num] = (senders[num] || 0) + 1;
    }
    const topSenders = Object.keys(senders).map((k) => ({ num: Number(k), count: senders[k] }))
      .sort((a, b) => b.count - a.count).slice(0, 5);
    const incoming = msgs.filter((m) => !m.mine);
    const snrs = incoming.map((m) => Number(m.rx_snr)).filter((v) => Number.isFinite(v) && v !== 0);
    const hops = incoming.map((m) => Number(m.hops)).filter((v) => Number.isFinite(v) && v >= 0);
    const avg = (arr) => arr.length ? arr.reduce((a, b) => a + b, 0) / arr.length : null;
    return {
      total: msgs.length, reactions, replies, last24, unread: Number(ui.unread[`ch:${idx}`]) || 0,
      participants: Object.keys(senders).length, topSenders, buckets, lastTs,
      avgSnr: avg(snrs), bestSnr: snrs.length ? Math.max.apply(null, snrs) : null,
      avgHops: avg(hops),
    };
  }

  function channelActivitySVG(buckets) {
    const W = 380, H = 86, pad = 4, dayW = (W - pad * 2) / 7;
    const max = Math.max.apply(null, buckets.concat([1]));
    const bars = [];
    for (let i = 0; i < buckets.length; i++) {
      const c = buckets[i];
      const h = c ? Math.max(3, Math.round(c / max * 50)) : 1;
      const x = pad + i * dayW + dayW * 0.16;
      const bw = dayW * 0.68;
      const y = 62 - h;
      const cx = x + bw / 2;
      bars.push(`<rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${bw.toFixed(1)}" height="${h}" rx="2" fill="var(--accent)" opacity="${c ? 0.85 : 0.25}"></rect>` +
        (c ? `<text x="${cx.toFixed(1)}" y="${(y - 2).toFixed(1)}" text-anchor="middle" font-size="8" fill="var(--muted)">${c}</text>` : '') +
        `<text x="${cx.toFixed(1)}" y="76" text-anchor="middle" font-size="8" fill="var(--faint)">${i === 6 ? 'Today' : `-${6 - i}d`}</text>`);
    }
    return `<svg viewBox="0 0 ${W} ${H}" preserveAspectRatio="none" role="img" aria-label="Channel messages per day for the last 7 days">${bars.join('')}</svg>`;
  }

  function closeChannelDetail() {
    guardTap();
    if (!ui.channelDetail) return;
    clearTimeout(ui.channelDetailTimer);
    ui.channelDetailTimer = null;
    ui.channelDetail = null;
    if (els.channelDetailModal) {
      els.channelDetailModal.classList.add('hidden');
      els.channelDetailModal.innerHTML = '';
    }
  }

  function openChannelDetail(index) {
    guardTap();
    const idx = Number(index);
    if (!Number.isFinite(idx) || idx < 0) return;
    if (ui.kb) closeKeyboard(true);
    ui.channelDetail = { index: idx, ns: ui.nodeSettings || null, loading: !ui.nodeSettings, error: '', confirmClear: false };
    renderChannelDetail();
    fetch('/api/node-settings')
      .then((r) => (r.ok ? r.json() : null))
      .then((ns) => {
        if (!ui.channelDetail || Number(ui.channelDetail.index) !== idx) return;
        ui.channelDetail.loading = false;
        if (ns && ns.available) {
          ui.nodeSettings = ns;
          ui.channelDetail.ns = ns;
        } else {
          ui.channelDetail.ns = null;
          ui.channelDetail.error = (ns && ns.reason) || 'Channel settings unavailable while disconnected.';
        }
        renderChannelDetail();
      })
      .catch(() => {
        if (!ui.channelDetail || Number(ui.channelDetail.index) !== idx) return;
        ui.channelDetail.loading = false;
        ui.channelDetail.error = 'Channel settings unavailable while disconnected.';
        renderChannelDetail();
      });
  }

  function renderChannelDetail() {
    const modal = els.channelDetailModal;
    if (!modal) return;
    const d = ui.channelDetail;
    if (!d) {
      modal.classList.add('hidden');
      modal.innerHTML = '';
      return;
    }
    const prevScroll = modal.scrollTop;
    const ch = channelInfoForDetail(d.index);
    const a = channelAnalytics(d.index);
    const muted = isMutedChannel(d.index);
    const keyText = d.loading ? 'Reading…' : (ch.psk_kind ? channelKeyDesc(ch.psk_kind, ch.psk_bytes) : (d.error || 'Not reported by node'));
    const infoRows = [
      ['Channel', `# ${ch.name || `Channel ${d.index + 1}`}`],
      ['Index', `${d.index}${Number(d.index) === 0 || ch.role === 'primary' ? ' · primary' : ' · secondary'}`],
      ['Key', keyText],
      ['Alerts', muted ? 'Muted' : 'On'],
    ];
    const stats = [
      ['Messages', String(a.total)],
      ['Last 24h', String(a.last24)],
      ['Participants', String(a.participants)],
      ['Unread', String(a.unread)],
      ['Reactions', String(a.reactions)],
      ['Replies', String(a.replies)],
      ['Avg SNR', a.avgSnr === null ? '—' : fmtSnr(a.avgSnr)],
      ['Best SNR', a.bestSnr === null ? '—' : fmtSnr(a.bestSnr)],
      ['Avg hops', a.avgHops === null ? '—' : `${a.avgHops.toFixed(1)}`],
      ['Last message', a.lastTs ? `${fmtTime(a.lastTs)} · ${relTime(a.lastTs)}` : 'None'],
    ];
    const sendersHTML = a.topSenders.length ? a.topSenders.map((s) => {
      const label = Number(s.num) === Number(state.my_node_num) ? 'You' : nodeLabel(s.num);
      return `<button type="button" class="channel-sender-row" data-sender-num="${Number(s.num)}">` +
        `<span class="channel-sender-name">${esc(label)}</span><span class="channel-sender-count">${s.count} msg${s.count === 1 ? '' : 's'}</span></button>`;
    }).join('') : '<div class="channel-detail-empty">No messages on this channel yet.</div>';
    modal.classList.remove('hidden');
    modal.innerHTML = `<div class="modal-card channel-detail-card">
      <div class="modal-head">
        <h3>Channel details</h3>
        <button class="btn" id="channelDetailCloseBtn" type="button">Back</button>
      </div>
      <div class="channel-detail-hero">
        <span class="hash">#</span>
        <div class="channel-detail-hero-title">
          <div class="channel-detail-hero-name">${esc(ch.name || `Channel ${d.index + 1}`)}</div>
          <div class="channel-detail-hero-sub">channel ${d.index} · ${esc(ch.role || 'secondary')}${muted ? ' · muted' : ''}</div>
        </div>
      </div>
      <div class="btn-row channel-detail-actions">
        <button class="btn primary" type="button" data-ch-detail-action="edit"${d.loading ? ' disabled' : ''}>Edit channel</button>
        <button class="btn" type="button" data-ch-detail-action="share">Share channel</button>
        <button class="btn" type="button" data-ch-detail-action="mute">${muted ? 'Unmute channel' : 'Mute channel'}</button>
        <button class="btn" type="button" data-ch-detail-action="unread">${a.unread > 0 ? 'Mark read' : 'Mark unread'}</button>
        <button class="btn danger" type="button" data-ch-detail-action="clear">${d.confirmClear ? 'Confirm clear messages' : 'Clear messages'}</button>
      </div>
      ${d.error ? `<div class="hint error">${esc(d.error)}</div>` : ''}
      <div class="channel-detail-section">
        <h4>Channel settings</h4>
        ${kvRowsHTML(infoRows)}
      </div>
      <div class="channel-detail-section">
        <h4>Activity</h4>
        <div class="channel-analytics-grid">${stats.map(([k, v]) => `<div class="channel-stat"><span class="k">${esc(k)}</span><span class="v">${esc(v)}</span></div>`).join('')}</div>
        <div class="channel-activity-chart">${channelActivitySVG(a.buckets)}</div>
      </div>
      <div class="channel-detail-section">
        <h4>Top senders</h4>
        <div class="channel-sender-list">${sendersHTML}</div>
      </div>
      <div class="hint">${d.confirmClear ? 'Tap “Confirm clear messages” again to remove this channel\'s local history.' : 'Hold a channel name in Chats or the thread header to open these details and analytics. Analytics are computed on this Car Thing from local message history.'}</div>
    </div>`;
    modal.scrollTop = prevScroll;
  }

  /* ---------------- channel share QR ---------------- */

  function closeShareModal() {
    guardTap();
    ui.channelShare = null;
    if (els.channelShareModal) {
      els.channelShareModal.classList.add('hidden');
      els.channelShareModal.innerHTML = '';
    }
  }

  async function openShareModal(index) {
    if (ui.kb) closeKeyboard(true);
    const hasIndex = index !== undefined && index !== null;
    ui.channelShare = { loading: true, index: hasIndex ? Number(index) : null };
    renderShareModal();
    try {
      const url = hasIndex ? `/api/channel-share?index=${encodeURIComponent(Number(index))}` : '/api/channel-share';
      const r = await fetch(url);
      let data = {};
      try { data = await r.json(); } catch (e) { data = {}; }
      if (!r.ok) throw new Error(data.error || 'Could not create share code');
      ui.channelShare = { loading: false, index: hasIndex ? Number(index) : null, data };
    } catch (e) {
      ui.channelShare = { loading: false, index: hasIndex ? Number(index) : null, error: e.message || 'Could not create share code' };
    }
    renderShareModal();
  }

  function renderShareModal() {
    if (!els.channelShareModal) return;
    const st = ui.channelShare;
    if (!st) {
      els.channelShareModal.classList.add('hidden');
      els.channelShareModal.innerHTML = '';
      return;
    }
    const d = st.data || {};
    const isSingle = st.index !== null && st.index !== undefined;
    const title = isSingle
      ? `Share channel${d.channels && d.channels[0] ? ` · #${d.channels[0]}` : ''}`
      : 'Share channels';
    let body = '';
    if (st.loading) {
      body = '<div class="search-empty">Building channel share code…</div>';
    } else if (st.error) {
      body = `<div class="hint error">${esc(st.error)}</div>`;
    } else {
      const channels = (d.channels || []).join(', ') || 'Channels';
      body = `<div class="share-body">
          <div class="share-qr-wrap"><img class="share-qr" alt="Channel share QR code" src="data:image/png;base64,${esc(d.qr_png_base64 || '')}"></div>
          <div class="share-info">
            <div class="setting-title">Channels</div>
            <div class="share-channels">${esc(channels)}</div>
            <div class="share-url-label">Share link / text</div>
            <div class="share-url" id="channelShareUrl">${esc(d.url || '')}</div>
          </div>
        </div>
        <div class="hint">Scan this QR code with the Meshtastic app, or copy the link as text. The code includes the enabled channels and current LoRa config; share it only with people you trust to join the mesh.</div>`;
    }
    els.channelShareModal.classList.remove('hidden');
    els.channelShareModal.innerHTML = `<div class="modal-card share-modal-card">
      <div class="modal-head">
        <h3>${esc(title)}</h3>
        <button class="btn" id="shareCloseBtn" type="button">Close</button>
      </div>
      ${body}
    </div>`;
  }

  function renderNodeSettings() {
    const host = els.nodeSettingsHost;
    if (!host) return;
    const ns = ui.nodeSettings;
    if (!ns) {
      host.innerHTML = '<div class="card"><h3>Meshtastic Node Settings</h3><div class="setting-sub">Loading node settings…</div></div>';
      renderSettingsMenu();
      applySettingsSearch();
      return;
    }
    if (state && state.link !== 'ready') {
      const reason = state.link === 'configuring' ? 'Reading the node configuration…' :
        (state.link === 'connecting' ? 'Connecting to the node…' : 'Connect to a Meshtastic node to view and edit its settings.');
      host.innerHTML = `<div class="card"><h3>Meshtastic Node Settings</h3><div class="setting-sub">${esc(reason)}</div></div>`;
      renderSettingsMenu();
      applySettingsSearch();
      return;
    }
    if (!ns.available) {
      host.innerHTML = `<div class="card"><h3>Meshtastic Node Settings</h3><div class="setting-sub">${esc(ns.reason || 'Connect to a Meshtastic node to view and edit its settings.')}</div></div>`;
      renderSettingsMenu();
      applySettingsSearch();
      return;
    }
    const sections = ns.sections || [];
    const channels = ns.channels || [];
    if (!sections.length && !channels.length) {
      host.innerHTML = '<div class="card"><h3>Meshtastic Node Settings</h3><div class="setting-sub">This node did not report any configurable settings.</div></div>';
      renderSettingsMenu();
      applySettingsSearch();
      return;
    }
    const note = '<div class="banner warn-banner node-settings-note">Changes are sent to the node over Bluetooth admin messages. The node usually restarts to apply them, so the link may drop and MeshThing reconnects automatically.</div>';
    host.innerHTML = note + nodeActionsCardHTML() + sections.map(nodeSectionCardHTML).join('') + nodeChannelsCardHTML(ns);
    host.querySelectorAll('.node-settings-card').forEach(applyNodeDependencies);
    renderSettingsMenu();
    applySettingsSearch();
  }

  function refreshNodeSettings(force) {
    if (!state) return;
    const key = `${state.link}|${state.my_node_num}`;
    if (!force && ui.nodeSettingsKey === key && (ui.nodeSettings || ui.nodeSettingsLoading)) return;
    ui.nodeSettingsKey = key;
    ui.nodeSettingsLoading = true;
    ui.nodeSettingsSeq = (ui.nodeSettingsSeq || 0) + 1;
    const seq = ui.nodeSettingsSeq;
    fetch('/api/node-settings')
      .then((r) => (r.ok ? r.json() : null))
      .then((ns) => {
        if (seq !== ui.nodeSettingsSeq) return;
        ui.nodeSettingsLoading = false;
        if (ns) {
          ui.nodeSettings = ns;
          if (ui.tab === 'settings') renderNodeSettings();
        }
      })
      .catch(() => {
        if (seq === ui.nodeSettingsSeq) ui.nodeSettingsLoading = false;
      });
  }

  function updateNumberStepper(container, val) {
    if (!container) return;
    const min = Number(container.dataset.min);
    const max = Number(container.dataset.max);
    let n = Math.round(Number(val) || 0);
    if (!isNaN(min)) n = Math.max(min, n);
    if (!isNaN(max)) n = Math.min(max, n);
    container.dataset.value = String(n);
    const span = container.querySelector('.num-value');
    if (span) {
      const unit = container.dataset.unit || '';
      span.innerHTML = esc(String(n)) + (unit ? ` <small>${esc(unit)}</small>` : '');
    }
    applyNodeDependencies(container.closest('.node-settings-card'));
  }

  function openNumberStepper(container) {
    if (!container) return;
    openFieldKeyboard(container.querySelector('.num-value'), {
      value: container.dataset.value || '',
      maxLen: 6,
      numeric: true,
      layer: 'num',
      onDone: (draft) => {
        if (draft === '') return;
        const v = parseInt(draft, 10);
        if (!isNaN(v)) updateNumberStepper(container, v);
      },
    });
  }

  async function saveNodeSection(btn) {
    if (!btn || btn.disabled) return;
    if (btn.closest('#remoteAdminModal')) { saveRemoteNodeSection(btn); return; }
    const card = btn.closest('.node-settings-card');
    if (!card) return;
    const section = card.dataset.section;
    const values = {};
    card.querySelectorAll('[data-field-key]').forEach((el) => {
      const key = el.dataset.fieldKey;
      const type = el.dataset.type;
      if (!key) return;
      if (type === 'toggle') values[key] = el.getAttribute('aria-checked') === 'true';
      else if (type === 'select') values[key] = parseInt(el.dataset.value, 10);
      else if (type === 'number') values[key] = parseInt(el.dataset.value, 10);
      else if (type === 'text') values[key] = el.value;
    });
    const status = card.querySelector('.node-save-status');
    const oldText = btn.textContent;
    btn.disabled = true;
    btn.textContent = 'Saving…';
    if (status) { status.textContent = ''; status.classList.remove('error'); }
    try {
      const info = await apiPost('/api/node-settings', { section, values });
      ui.nodeSettings = info;
      const sec = (info.sections || []).find((x) => x.id === section);
      if (sec) {
        const tmp = document.createElement('div');
        tmp.innerHTML = nodeSectionCardHTML(sec);
        const fresh = tmp.firstElementChild;
        if (fresh && card.parentNode) {
          card.parentNode.replaceChild(fresh, card);
          applyNodeDependencies(fresh);
        }
      } else {
        renderNodeSettings();
      }
      const rebootSections = ['lora', 'network', 'security', 'mqtt'];
      if (rebootSections.indexOf(section) >= 0) {
        toast(`${sec ? sec.title : 'Settings'} saved — the node may restart`, 4000);
        ui.nodeSettingsKey = '';
        setTimeout(() => { if (ui.tab === 'settings') refreshNodeSettings(true); }, 2500);
      } else if (section === 'bluetooth') {
        toast('Bluetooth settings saved — reconnect may be needed', 4000);
      } else {
        toast('Settings saved');
      }
    } catch (e) {
      btn.disabled = false;
      btn.textContent = oldText;
      if (status) { status.textContent = e.message || 'Save failed'; status.classList.add('error'); }
      toast(e.message || 'Could not save node settings', 4500);
    }
  }

  /* ---------------- node config backup & restore ---------------- */

  function backupDateLabel(ts) {
    const d = new Date((Number(ts) || 0) * 1000);
    if (!isFinite(d.getTime())) return '—';
    const two = (n) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())} ${two(d.getHours())}:${two(d.getMinutes())}`;
  }

  function updateBackupStatus() {
    if (!els.backupStatus) return;
    const list = Array.isArray(ui.nodeBackups) ? ui.nodeBackups : null;
    if (!list) {
      els.backupStatus.textContent = 'Checking stored backups…';
    } else if (!list.length) {
      els.backupStatus.textContent = 'No backups yet.';
    } else {
      const latest = list[0];
      els.backupStatus.textContent = `${list.length} backup${list.length === 1 ? '' : 's'} stored · latest ${backupDateLabel(latest.created_at)} (${latest.long_name || latest.short_name || 'node'})`;
    }
    if (els.backupCreateBtn) els.backupCreateBtn.disabled = ui.backupBusy || state.link !== 'ready';
    if (els.backupRestoreBtn) els.backupRestoreBtn.disabled = ui.backupBusy;
  }

  async function refreshNodeBackups() {
    try {
      const res = await fetch('/api/node-backups');
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
      ui.nodeBackups = Array.isArray(data.backups) ? data.backups : [];
    } catch (e) {
      ui.nodeBackups = null;
      if (els.backupStatus) els.backupStatus.textContent = e.message || 'Could not list backups';
    }
    updateBackupStatus();
    if (ui.backupModalOpen) renderNodeBackupModal();
  }

  async function createNodeBackup() {
    if (ui.backupBusy) return;
    ui.backupBusy = true;
    updateBackupStatus();
    try {
      const meta = await apiPost('/api/node-backups', {});
      toast('Node config backed up', 3000);
      await refreshNodeBackups();
    } catch (e) {
      toast(e.message || 'Backup failed', 4500);
    } finally {
      ui.backupBusy = false;
      updateBackupStatus();
    }
  }

  function openNodeBackupModal() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    ui.backupModalOpen = true;
    ui.backupError = '';
    ui.backupConfirmId = '';
    ui.backupDeleteId = '';
    renderNodeBackupModal();
    if (els.nodeBackupModal) els.nodeBackupModal.scrollTop = 0;
    refreshNodeBackups();
  }

  function closeNodeBackupModal() {
    guardTap();
    if (ui.backupTimer) { clearTimeout(ui.backupTimer); ui.backupTimer = 0; }
    ui.backupModalOpen = false;
    ui.backupConfirmId = '';
    ui.backupDeleteId = '';
    ui.backupError = '';
    renderNodeBackupModal();
  }

  function renderNodeBackupModal() {
    if (!els.nodeBackupModal) return;
    if (!ui.backupModalOpen) {
      els.nodeBackupModal.classList.add('hidden');
      els.nodeBackupModal.innerHTML = '';
      return;
    }
    const list = Array.isArray(ui.nodeBackups) ? ui.nodeBackups : null;
    let rows = '';
    if (list === null) {
      rows = '<div class="remote-loading">Loading backups…</div>';
    } else if (!list.length) {
      rows = '<div class="setting-sub">No backups yet. Close this popup and tap <b>Back up node config</b> first.</div>';
    } else {
      rows = list.map((b) => {
        const confirming = ui.backupConfirmId === b.id;
        const deleting = ui.backupDeleteId === b.id;
        return `<div class="backup-row">
          <div class="backup-row-info">
            <div class="backup-row-title">${esc(b.long_name || b.short_name || 'Node config')} ${b.short_name ? `<span class="muted">(${esc(b.short_name)})</span>` : ''}</div>
            <div class="backup-row-sub">${esc(backupDateLabel(b.created_at))} · ${Number(b.sections) || 0} sections · ${Number(b.channels) || 0} channels · ${esc(fmtBytes(b.size_bytes))}</div>
          </div>
          <div class="backup-row-actions">
            <button class="btn${confirming ? ' primary' : ''}" type="button" data-backup-restore="${esc(b.id)}"${ui.backupBusy ? ' disabled' : ''}>${confirming ? 'Confirm restore' : 'Restore'}</button>
            <button class="btn danger${deleting ? ' confirming' : ''}" type="button" data-backup-delete="${esc(b.id)}"${ui.backupBusy ? ' disabled' : ''}>${deleting ? 'Confirm delete' : 'Delete'}</button>
          </div>
        </div>`;
      }).join('');
    }
    els.nodeBackupModal.innerHTML = `<div class="modal-card remote-admin-card">
      <div class="modal-head">
        <h3>Node config backups</h3>
        <button class="btn" id="backupModalCloseBtn" type="button"${ui.backupBusy ? ' disabled' : ''}>Close</button>
      </div>
      <div class="setting-sub remote-admin-intro">Restoring overwrites the connected radio's settings and channels and normally restarts it. Backups contain channel encryption keys and admin public keys.</div>
      ${ui.backupError ? `<div class="banner error">${esc(ui.backupError)}</div>` : ''}
      <div class="backup-list">${rows}</div>
      <div class="hint">Tap Restore twice to confirm. The radio may disconnect briefly while it restarts.</div>
    </div>`;
    els.nodeBackupModal.classList.remove('hidden');
  }

  async function confirmBackupRestore(id) {
    const m = ui;
    if (!id || ui.backupBusy) return;
    if (ui.backupConfirmId !== id) {
      ui.backupConfirmId = id;
      ui.backupDeleteId = '';
      if (ui.backupTimer) clearTimeout(ui.backupTimer);
      ui.backupTimer = setTimeout(() => {
        if (ui.backupConfirmId === id) { ui.backupConfirmId = ''; ui.backupTimer = 0; renderNodeBackupModal(); }
      }, 4500);
      renderNodeBackupModal();
      return;
    }
    if (ui.backupTimer) { clearTimeout(ui.backupTimer); ui.backupTimer = 0; }
    ui.backupConfirmId = '';
    ui.backupBusy = true;
    ui.backupError = '';
    renderNodeBackupModal();
    try {
      await apiPost('/api/node-backups/apply', { id });
      ui.backupBusy = false;
      closeNodeBackupModal();
      toast('Backup applied — node may restart', 4500);
      setTimeout(() => { if (ui.tab === 'settings') { refreshSettings(); refreshNodeSettings(true); refreshNodeBackups(); } }, 2500);
    } catch (e) {
      ui.backupBusy = false;
      ui.backupError = e.message || 'Could not apply backup';
      renderNodeBackupModal();
      toast(ui.backupError, 5000);
    }
  }

  async function confirmBackupDelete(id) {
    if (!id || ui.backupBusy) return;
    if (ui.backupDeleteId !== id) {
      ui.backupDeleteId = id;
      ui.backupConfirmId = '';
      if (ui.backupTimer) clearTimeout(ui.backupTimer);
      ui.backupTimer = setTimeout(() => {
        if (ui.backupDeleteId === id) { ui.backupDeleteId = ''; ui.backupTimer = 0; renderNodeBackupModal(); }
      }, 4500);
      renderNodeBackupModal();
      return;
    }
    if (ui.backupTimer) { clearTimeout(ui.backupTimer); ui.backupTimer = 0; }
    ui.backupDeleteId = '';
    ui.backupBusy = true;
    ui.backupError = '';
    renderNodeBackupModal();
    try {
      await apiPost('/api/node-backups/delete', { id });
      toast('Backup deleted', 2500);
      await refreshNodeBackups();
    } catch (e) {
      ui.backupError = e.message || 'Could not delete backup';
      toast(ui.backupError, 4500);
    } finally {
      ui.backupBusy = false;
      renderNodeBackupModal();
    }
  }

  /* ---------------- setup admin wizard ---------------- */

  function openAdminSetup() {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    ui.adminSetup = {
      info: null,
      loadingInfo: true,
      error: '',
      devices: null,
      scanned: false,
      scanning: false,
      targetAddr: '',
      targetPin: '123456',
      running: false,
      result: null,
      reconnected: false,
    };
    renderAdminSetupModal();
    if (els.adminSetupModal) els.adminSetupModal.scrollTop = 0;
    fetch('/api/admin-setup/info')
      .then((r) => r.json().then((d) => ({ ok: r.ok, d })))
      .then(({ ok, d }) => {
        const m = ui.adminSetup;
        if (!m) return;
        m.loadingInfo = false;
        if (!ok) throw new Error((d && d.error) || 'Could not read current radio');
        m.info = d;
        renderAdminSetupModal();
      })
      .catch((e) => {
        const m = ui.adminSetup;
        if (!m) return;
        m.loadingInfo = false;
        m.error = e.message || 'Could not read current radio';
        renderAdminSetupModal();
      });
  }

  function closeAdminSetup() {
    guardTap();
    if (!ui.adminSetup || ui.adminSetup.running) return;
    ui.adminSetup = null;
    if (els.adminSetupModal) {
      els.adminSetupModal.classList.add('hidden');
      els.adminSetupModal.innerHTML = '';
    }
  }

  function renderAdminSetupModal() {
    if (!els.adminSetupModal) return;
    const m = ui.adminSetup;
    if (!m) {
      els.adminSetupModal.classList.add('hidden');
      els.adminSetupModal.innerHTML = '';
      return;
    }
    let body = '';
    if (m.result) {
      const r = m.result;
      const statusCls = r.added || r.already ? '' : ' error';
      body = `<div class="banner${statusCls}">${esc(r.message || (r.already ? 'Admin key already present.' : 'Admin key added.'))}</div>
        <div class="setting-row"><div class="node-field-label"><div class="setting-title">Target node</div><div class="setting-sub">${esc(r.target_name || '')}</div></div><div class="node-readonly">${esc(r.target_address || '')}</div></div>
        <div class="setting-row"><div class="node-field-label"><div class="setting-title">Original radio</div><div class="setting-sub">${m.reconnected ? 'Reconnected' : 'Reconnecting…'}</div></div><div class="node-readonly">${esc(r.original_address || '')}</div></div>
        <div class="setting-row"><div class="node-field-label"><div class="setting-title">Admin public key</div><div class="setting-sub">Authorized on the target node</div></div><div class="node-readonly">${esc(r.public_key || '')}</div></div>
        <div class="hint">${esc((r.added ? 'Added' : (r.already ? 'Already present' : 'Not added')) + ' · ' + (r.target_name || r.target_address || 'target'))}</div>`;
    } else if (m.running) {
      body = `<div class="admin-setup-progress">
          <div class="setting-title">Running setup walkthrough…</div>
          <div class="setting-sub">1. Disconnect current radio<br>2. Connect to the target node over Bluetooth<br>3. Read and update its Security admin keys<br>4. Reconnect the original radio</div>
          <div class="hint">This can take a minute or two over Bluetooth LE. Keep the target node powered and nearby.</div>
        </div>`;
    } else if (m.loadingInfo) {
      body = '<div class="remote-loading">Reading current radio address and public key…</div>';
    } else {
      const info = m.info || {};
      const devList = Array.isArray(m.devices) ? m.devices.map((d, i) =>
        `<button class="btn scan-device-btn" type="button" data-setup-device="${i}"><span class="sname">${esc(d.name || 'Meshtastic node')}</span><span class="saddr">${esc(d.address || '')}</span>${d.rssi !== undefined ? `<span class="rssi">${esc(String(d.rssi))} dBm</span>` : ''}</button>`).join('') : '';
      body = `
        ${m.error ? `<div class="banner error">${esc(m.error)}</div>` : ''}
        <div class="setting-row"><div class="node-field-label"><div class="setting-title">Current radio</div><div class="setting-sub">${esc(info.long_name || info.short_name || 'Connected node')}</div></div><div class="node-readonly">${esc(info.address || '')}</div></div>
        <div class="setting-row"><div class="node-field-label"><div class="setting-title">Admin public key</div><div class="setting-sub">This key will be added to the target node</div></div><div class="node-readonly">${esc(info.public_key || '')}</div></div>
        <div class="setting-row"><div class="node-field-label"><div class="setting-title">Target node address</div><div class="setting-sub">Bluetooth LE address of the other node</div></div><input class="text-input node-input admin-setup-input" id="adminSetupAddrInput" type="text" readonly value="${esc(m.targetAddr || '')}" placeholder="AA:BB:CC:DD:EE:FF"></div>
        <div class="setting-row"><div class="node-field-label"><div class="setting-title">Target PIN</div><div class="setting-sub">Meshtastic pairing PIN (default 123456)</div></div><input class="text-input node-input admin-setup-input" id="adminSetupPinInput" type="text" readonly value="${esc(m.targetPin || '')}"></div>
        <div class="btn-row modal-actions">
          <button class="btn" id="adminSetupScanBtn" type="button"${m.scanning ? ' disabled' : ''}>${m.scanning ? 'Scanning…' : 'Scan nearby nodes'}</button>
          <button class="btn primary" id="adminSetupRunBtn" type="button"${(!m.targetAddr || m.scanning || m.loadingInfo) ? ' disabled' : ''}>Start setup</button>
        </div>
        ${m.scanning ? '<div class="hint">Temporarily disconnecting the current radio to scan; it will reconnect automatically afterward.</div>' : ''}
        ${devList ? `<div class="admin-setup-devices"><div class="filter-label">Nearby BLE nodes</div>${devList}</div>` : (m.scanned && !m.scanning ? '<div class="setting-sub">No nearby Bluetooth nodes found.</div>' : '')}
        <div class="hint">The walkthrough disconnects the current radio, pairs to the target node, adds this radio's public key to the target's Security admin keys, then reconnects the original radio. The target node must be nearby over Bluetooth LE.</div>`;
    }
    els.adminSetupModal.innerHTML = `<div class="modal-card remote-admin-card">
      <div class="modal-head">
        <h3>Setup admin on another node</h3>
        <button class="btn" id="adminSetupCloseBtn" type="button"${m.running ? ' disabled' : ''}>Close</button>
      </div>
      ${body}
    </div>`;
    els.adminSetupModal.classList.remove('hidden');
  }

  async function scanAdminSetupTargets() {
    const m = ui.adminSetup;
    if (!m || m.scanning || m.running) return;
    m.scanning = true;
    m.error = '';
    m.devices = null;
    m.scanned = false;
    renderAdminSetupModal();
    try {
      const res = await fetch('/api/admin-setup/scan', { method: 'POST' });
      const data = await res.json().catch(() => ({}));
      if (ui.adminSetup !== m) return;
      if (!res.ok) throw new Error(data.error || `Scan failed (${res.status})`);
      const all = Array.isArray(data.devices) ? data.devices : [];
      const meshDevs = all.filter((d) => d && d.meshtastic);
      m.devices = meshDevs.length ? meshDevs : all;
      m.scanned = true;
      if (m.devices.length && !m.targetAddr) m.targetAddr = normalizeMac(m.devices[0].address || '');
    } catch (e) {
      if (ui.adminSetup !== m) return;
      m.error = e.message || 'Scan failed';
    } finally {
      if (ui.adminSetup === m) {
        m.scanning = false;
        renderAdminSetupModal();
      }
    }
  }

  async function pollAdminSetupReconnect(m, originalAddr) {
    for (let i = 0; i < 90; i++) {
      if (ui.adminSetup !== m) return;
      try {
        const st = await fetch('/api/state').then((r) => r.json());
        if (st && st.link === 'ready' && String(st.target_addr || '').toUpperCase() === String(originalAddr || '').toUpperCase()) {
          m.reconnected = true;
          m.result.message = 'Admin key saved on target node. Reconnected to the original radio.';
          renderAdminSetupModal();
          toast('Admin setup complete — original radio reconnected', 4500);
          return;
        }
      } catch (e) { /* keep polling */ }
      await new Promise((r) => setTimeout(r, 1000));
    }
    if (ui.adminSetup === m) {
      m.error = 'Original radio did not come back online yet — check the Radio tab.';
      renderAdminSetupModal();
    }
  }

  async function runAdminSetup() {
    const m = ui.adminSetup;
    if (!m || m.running) return;
    const addr = normalizeMac(m.targetAddr || '');
    const pin = String(m.targetPin || '').trim() || '123456';
    if (!/^[0-9A-F]{2}(:[0-9A-F]{2}){5}$/.test(addr)) {
      m.error = 'Enter a target Bluetooth address or scan for a nearby node.';
      renderAdminSetupModal();
      return;
    }
    if (addr === String((m.info && m.info.address) || '').toUpperCase()) {
      m.error = 'Target node is the currently connected radio.';
      renderAdminSetupModal();
      return;
    }
    m.targetAddr = addr;
    m.targetPin = pin;
    m.running = true;
    m.error = '';
    renderAdminSetupModal();
    try {
      const res = await fetch('/api/admin-setup/run', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ address: addr, pin }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.error || `Setup failed (${res.status})`);
      if (ui.adminSetup !== m) return;
      m.result = data;
      m.running = false;
      m.reconnected = false;
      renderAdminSetupModal();
      toast(data.message || 'Admin key saved — reconnecting original radio', 4500);
      pollAdminSetupReconnect(m, data.original_address);
    } catch (e) {
      if (ui.adminSetup !== m) return;
      m.running = false;
      m.error = e.message || 'Admin setup failed';
      renderAdminSetupModal();
      toast(m.error, 5000);
    }
  }

  /* ---------------- remote node management ---------------- */

  const REMOTE_SETTING_SECTIONS = [
    ['owner', 'Node identity'], ['lora', 'LoRa radio'], ['device', 'Device'],
    ['position', 'Position'], ['power', 'Power'], ['display', 'Node display'],
    ['bluetooth', 'Node Bluetooth'], ['security', 'Security'],
    ['telemetry', 'Telemetry module'], ['store_forward', 'Store & Forward'],
    ['range_test', 'Range Test'], ['canned_message', 'Canned Messages'],
    ['neighbor_info', 'Neighbor Info'], ['detection_sensor', 'Detection Sensor'],
    ['paxcounter', 'Pax Counter'],
  ];

  const REMOTE_ACTION_LABELS = {
    reboot: ['Reboot node', 'Confirm reboot', 'Remote reboot requested — node will restart'],
    shutdown: ['Shutdown node', 'Confirm shutdown', 'Remote shutdown requested — node will power off'],
    reset_config: ['Reset config', 'Confirm reset config', 'Remote config reset requested — node will restart'],
    reset_nodedb: ['Reset node DB', 'Confirm reset node DB', 'Remote node DB reset requested'],
    factory_reset: ['Factory reset node', 'Confirm factory reset', 'Remote factory reset requested — node will restart'],
  };

  function remoteSectionLabel(id) {
    for (let i = 0; i < REMOTE_SETTING_SECTIONS.length; i++) {
      if (REMOTE_SETTING_SECTIONS[i][0] === id) return REMOTE_SETTING_SECTIONS[i][1];
    }
    return id || 'Choose a section…';
  }

  function openRemoteAdmin(num) {
    guardTap();
    if (ui.kb) closeKeyboard(true);
    if (ui.picker) closePicker();
    ui.remoteAdmin = {
      nodeNum: num,
      section: '',
      loading: false,
      info: null,
      error: '',
      actionConfirm: '',
      actionBusy: false,
      actionTimer: 0,
      actionMsg: '',
    };
    renderRemoteAdminModal();
    if (els.remoteAdminModal) els.remoteAdminModal.scrollTop = 0;
  }

  function closeRemoteAdmin() {
    guardTap();
    if (!ui.remoteAdmin) return;
    if (ui.remoteAdmin.actionTimer) clearTimeout(ui.remoteAdmin.actionTimer);
    ui.remoteAdmin = null;
    if (els.remoteAdminModal) {
      els.remoteAdminModal.classList.add('hidden');
      els.remoteAdminModal.innerHTML = '';
    }
  }

  function renderRemoteAdminModal() {
    if (!els.remoteAdminModal) return;
    const m = ui.remoteAdmin;
    if (!m) {
      els.remoteAdminModal.classList.add('hidden');
      els.remoteAdminModal.innerHTML = '';
      return;
    }
    const n = nodeByNum(m.nodeNum);
    const label = n ? (n.long_name || n.short_name || nodeLabel(m.nodeNum)) : nodeLabel(m.nodeNum);
    const actionBtns = NODE_ACTIONS.map((a) => {
      const def = REMOTE_ACTION_LABELS[a.action] || [a.label, a.confirm, a.toast];
      const armed = m.actionConfirm === a.action;
      const cls = a.action === 'reboot' || a.action === 'reset_nodedb' ? 'btn' : 'btn danger';
      return `<button class="${cls}${armed ? ' primary' : ''}" type="button" data-remote-admin-action="${a.action}"${m.actionBusy ? ' disabled' : ''}>${esc(armed ? def[1] : def[0])}</button>`;
    }).join('');
    const actionHint = m.actionBusy
      ? 'Sending remote admin command over the mesh…'
      : (m.actionConfirm
        ? `Tap “${esc((REMOTE_ACTION_LABELS[m.actionConfirm] || ['', 'Confirm'])[1])}” again to send this remote admin action.`
        : 'Remote actions are sent over LoRa with PKI encryption. The remote node must list the connected radio’s public key in its Security admin keys.');
    let sectionBody = '';
    if (m.loading) {
      sectionBody = `<div class="remote-loading">Reading ${esc(remoteSectionLabel(m.section))} from ${esc(shortLabel(m.nodeNum))} over the mesh…</div>`;
    } else if (m.error) {
      sectionBody = `<div class="banner error">${esc(m.error)}</div>`;
    } else if (m.section && m.info) {
      const sec = (m.info.sections || []).find((x) => x.id === m.section);
      if (sec) {
        sectionBody = `<div class="remote-section-host">${nodeSectionCardHTML(sec)}</div>`;
      } else {
        sectionBody = `<div class="banner warn-banner">The remote node did not report ${esc(remoteSectionLabel(m.section))} settings.</div>`;
      }
    } else {
      sectionBody = '<div class="setting-sub">Choose a configuration section to read it from the remote node. Only the selected section is fetched, to keep LoRa traffic low.</div>';
    }
    els.remoteAdminModal.innerHTML = `<div class="modal-card remote-admin-card">
      <div class="modal-head">
        <h3>Remote admin · ${esc(label)}</h3>
        <button class="btn" id="remoteAdminCloseBtn" type="button">Close</button>
      </div>
      <div class="setting-sub remote-admin-intro">Manage <b>${esc(shortLabel(m.nodeNum))}</b> over the mesh. The remote node must list the connected radio’s public key under <b>Security → Admin keys</b>; remote saves and actions may briefly restart that node and drop it from the mesh.</div>
      <div class="card node-actions-card" id="remoteActionsCard">
        <h3>Remote node actions</h3>
        <div class="btn-row modal-actions">${actionBtns}</div>
        <div class="hint${m.actionMsg && /error|fail|denied|unauthorized|timed out|not authorized/i.test(m.actionMsg) ? ' error' : ''}">${esc(m.actionMsg || actionHint)}</div>
      </div>
      <div class="card">
        <h3>Remote settings</h3>
        <div class="remote-section-picker-row">
          <div class="setting-sub">Read and edit one configuration section at a time over LoRa.</div>
          <button class="select-input picker-btn remote-section-btn" id="remoteSectionBtn" type="button"${m.loading ? ' disabled' : ''}><span class="waypoint-channel-label">${esc(m.section ? remoteSectionLabel(m.section) : 'Choose a section…')}</span></button>
        </div>
        ${sectionBody}
      </div>
    </div>`;
    els.remoteAdminModal.classList.remove('hidden');
  }

  async function loadRemoteSection(section, force) {
    const m = ui.remoteAdmin;
    if (!m || !section) return;
    m.section = section;
    m.loading = true;
    m.error = '';
    m.info = null;
    renderRemoteAdminModal();
    try {
      const url = `/api/remote-node-settings?node_num=${encodeURIComponent(m.nodeNum)}&section=${encodeURIComponent(section)}${force ? '&force=1' : ''}`;
      const res = await fetch(url);
      let data = null;
      try { data = await res.json(); } catch (e) { data = null; }
      if (ui.remoteAdmin !== m) return;
      if (!res.ok) throw new Error((data && data.error) || `HTTP ${res.status}`);
      m.info = data;
    } catch (e) {
      if (ui.remoteAdmin !== m) return;
      m.error = e.message || 'Could not read remote settings';
    } finally {
      if (ui.remoteAdmin === m) {
        m.loading = false;
        renderRemoteAdminModal();
      }
    }
  }

  function remoteActionTap(action) {
    const m = ui.remoteAdmin;
    if (!m || m.actionBusy) return;
    if (m.actionConfirm !== action) {
      m.actionConfirm = action;
      if (m.actionTimer) clearTimeout(m.actionTimer);
      m.actionTimer = setTimeout(() => {
        if (ui.remoteAdmin && ui.remoteAdmin.actionConfirm === action) {
          ui.remoteAdmin.actionConfirm = '';
          ui.remoteAdmin.actionTimer = 0;
          renderRemoteAdminModal();
        }
      }, 4000);
      renderRemoteAdminModal();
      return;
    }
    if (m.actionTimer) { clearTimeout(m.actionTimer); m.actionTimer = 0; }
    m.actionConfirm = '';
    sendRemoteNodeAction(action);
  }

  async function sendRemoteNodeAction(action) {
    const m = ui.remoteAdmin;
    if (!m || m.actionBusy) return;
    const def = REMOTE_ACTION_LABELS[action] || ['Action', 'Confirm', 'Remote action sent'];
    m.actionBusy = true;
    m.actionMsg = 'Sending remote admin command over the mesh…';
    renderRemoteAdminModal();
    try {
      await apiPost('/api/remote-node/action', { node_num: m.nodeNum, action });
      if (ui.remoteAdmin !== m) return;
      m.actionMsg = def[2];
      toast(def[2], 4500);
    } catch (e) {
      if (ui.remoteAdmin !== m) return;
      m.actionMsg = e.message || 'Remote action failed';
      toast(m.actionMsg, 4500);
    } finally {
      if (ui.remoteAdmin === m) {
        m.actionBusy = false;
        renderRemoteAdminModal();
      }
    }
  }

  async function saveRemoteNodeSection(btn) {
    const m = ui.remoteAdmin;
    if (!m || btn.disabled) return;
    const card = btn.closest('.node-settings-card');
    if (!card) return;
    const section = card.dataset.section || m.section;
    const values = {};
    card.querySelectorAll('[data-field-key]').forEach((el) => {
      const key = el.dataset.fieldKey;
      const type = el.dataset.type;
      if (!key) return;
      if (type === 'toggle') values[key] = el.getAttribute('aria-checked') === 'true';
      else if (type === 'select') values[key] = parseInt(el.dataset.value, 10);
      else if (type === 'number') values[key] = parseInt(el.dataset.value, 10);
      else if (type === 'text') values[key] = el.value;
    });
    const status = card.querySelector('.node-save-status');
    const oldText = btn.textContent;
    btn.disabled = true;
    btn.textContent = 'Saving over mesh…';
    if (status) { status.textContent = ''; status.classList.remove('error'); }
    try {
      const info = await apiPost('/api/remote-node-settings', { node_num: m.nodeNum, section, values });
      if (ui.remoteAdmin !== m) return;
      m.info = info;
      m.error = '';
      renderRemoteAdminModal();
      const rebootSections = ['lora', 'security', 'bluetooth'];
      if (rebootSections.indexOf(section) >= 0) toast(`${remoteSectionLabel(section)} saved — remote node may restart`, 4500);
      else toast('Remote settings saved', 3500);
    } catch (e) {
      if (ui.remoteAdmin !== m) return;
      btn.disabled = false;
      btn.textContent = oldText;
      if (status) { status.textContent = e.message || 'Save failed'; status.classList.add('error'); }
      toast(e.message || 'Could not save remote settings', 5000);
    }
  }

  /* ---------------- state / events ---------------- */

  function msgKey(m) {
    return `${m.from}:${m.id}:${m.time || 0}:${m.mine ? '1' : '0'}`;
  }

  function processIncoming(next) {
    const msgs = (next && next.messages) || [];
    if (!next || next.link !== 'ready') return; // wait for a live snapshot before judging messages
    if (!ui.msgsSeeded) {
      // Seed the seen-set from the first ready snapshot (including persisted
      // history after a reboot) so existing messages are not shown as unread.
      ui.knownMsgIds = new Set(msgs.map(msgKey));
      ui.msgsSeeded = true;
      return;
    }
    if (!msgs.length) return; // clear-history resets the sets explicitly
    for (const m of msgs) {
      const k = msgKey(m);
      if (ui.knownMsgIds.has(k)) continue;
      ui.knownMsgIds.add(k);
      if (m.mine) continue;
      if (isSilentMessage(m)) continue;
      wakeForNewMessage(m);
      if (m.reaction) continue;
      const key = m.direct ? `dm:${m.from}` : `ch:${m.channel}`;
      if (ui.tab === 'chats' && ui.thread === key) continue;
      ui.unread[key] = (Number(ui.unread[key]) || 0) + 1;
      if (inQuietHours()) continue;
      const where = m.direct ? nodeLabel(m.from) : `# ${channelName(m.channel)}`;
      const preview = String(m.text || '').replace(/\s+/g, ' ').slice(0, 64);
      toast(`New message · ${where}: ${preview}`, 4000);
    }
    ui.knownMsgIds = new Set(msgs.map(msgKey));
  }

  function applyState(next) {
    if (!next) return;
    if (!ui.autoRadioChecked) {
      ui.autoRadioChecked = true;
      // First run on a freshly flashed image: no saved node yet, so open the
      // Radio tab and start scanning instead of showing an empty chat list.
      if (next.mode === 'ble' && next.link === 'disconnected' && !next.target_addr) {
        ui.tab = 'radio';
      }
    }
    // Keep the last known chats/nodes visible during brief reconnects rather
    // than flashing an empty UI while the node resyncs.
    if (next.link !== 'ready' && state && ui.msgsSeeded) {
      if ((!next.messages || !next.messages.length) && state.messages && state.messages.length) next.messages = state.messages;
      if ((!next.nodes || !next.nodes.length) && state.nodes && state.nodes.length) next.nodes = state.nodes;
      if ((!next.channels || !next.channels.length) && state.channels && state.channels.length) next.channels = state.channels;
    }
    processIncoming(next);
    state = next;
    sampleTelemetry();
    nodesCache = null;
    nodesCacheAt = 0;
    render();
    if (ui.tab === 'radio') maybeAutoScan();
    if (ui.tab === 'settings') refreshNodeSettings(false);
  }

  function connectEvents() {
    fetch('/api/state').then((r) => (r.ok ? r.json() : null)).then(applyState).catch(() => {});
    const es = new EventSource('/api/events');
    es.onmessage = (e) => {
      let ev;
      try { ev = JSON.parse(e.data); } catch { return; }
      if (ev.type === 'state') applyState(ev.state);
      else if (ev.type === 'input') action(ev.action);
    };
  }

  function tickClock() {
    const now = new Date(Date.now() + utcOffsetMs());
    els.clock.textContent = formatClockDate(now);
    document.querySelectorAll('[data-reltime]').forEach((el) => {
      const ts = Number(el.getAttribute('data-reltime'));
      if (ts) el.textContent = relTime(ts);
    });
  }

  /* ---------------- event wiring ---------------- */

  window.addEventListener('pointerdown', () => {
    ui.clickGuardUntil = 0;
  }, true);
  window.addEventListener('click', (e) => {
    if (ui.clickGuardUntil && Date.now() < ui.clickGuardUntil && e.isTrusted !== false) {
      e.preventDefault();
      e.stopImmediatePropagation();
    }
  }, true);
  document.addEventListener('click', (e) => {
    const infoBtn = e.target.closest && e.target.closest('[data-info-section]');
    if (infoBtn) { openSectionInfo(infoBtn.dataset.infoSection); return; }
    if (e.target.closest && e.target.closest('#infoCloseBtn')) { closeInfoModal(); return; }
    if (els.infoModal && e.target === els.infoModal) closeInfoModal();
  });
  // Touch and mouse clicks can leave Chromium's focus ring on a button after
  // a settings toggle or picker closes. Drop pointer focus once the click is
  // handled, while leaving text inputs focused for the on-screen keyboard.
  document.addEventListener('click', () => {
    const active = document.activeElement;
    if (!active || active === document.body) return;
    const tag = active.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
    if (tag === 'BUTTON' || active.getAttribute('role') === 'button') {
      try { active.blur({ preventScroll: true }); } catch (e) { active.blur(); }
    }
  });

  let channelLongPress = null;
  let suppressChannelClickUntil = 0;
  function cancelChannelLongPress() {
    if (!channelLongPress) return;
    clearTimeout(channelLongPress.timer);
    channelLongPress = null;
  }
  function startChannelLongPress(e) {
    if (e.button !== undefined && e.button !== 0) return;
    const target = e.target.closest ? e.target.closest('[data-channel-index]') : null;
    if (!target) return;
    const index = Number(target.dataset.channelIndex);
    if (!Number.isFinite(index) || index < 0) return;
    cancelChannelLongPress();
    const rec = { x: e.clientX, y: e.clientY, index, timer: 0 };
    rec.timer = setTimeout(() => {
      if (channelLongPress !== rec) return;
      channelLongPress = null;
      suppressChannelClickUntil = Date.now() + 700;
      openChannelDetail(index);
    }, 550);
    channelLongPress = rec;
  }
  function channelLongPressMove(e) {
    if (!channelLongPress) return;
    if (Math.abs(e.clientX - channelLongPress.x) > 10 || Math.abs(e.clientY - channelLongPress.y) > 10) cancelChannelLongPress();
  }
  [els.threads, els.threadHead].forEach((host) => {
    if (!host) return;
    host.addEventListener('pointerdown', startChannelLongPress);
    host.addEventListener('pointermove', channelLongPressMove);
    host.addEventListener('pointerup', cancelChannelLongPress);
    host.addEventListener('pointercancel', cancelChannelLongPress);
    host.addEventListener('pointerleave', cancelChannelLongPress);
  });

  window.addEventListener('pointerdown', trackMeshPingTap, { passive: true });
  if (els.gameStartBtn) els.gameStartBtn.addEventListener('click', () => { if (ui.game) startGameRound(); });
  if (els.gameFireBtn) els.gameFireBtn.addEventListener('click', () => {
    if (!ui.game) return;
    if (ui.game.state === 'playing') gameFire();
    else startGameRound();
  });
  if (els.gameLeftBtn) els.gameLeftBtn.addEventListener('click', () => gameRotate(-1));
  if (els.gameRightBtn) els.gameRightBtn.addEventListener('click', () => gameRotate(1));
  if (els.gameExitBtn) els.gameExitBtn.addEventListener('click', closeMeshPing);
  if (els.gameSortScoreBtn) els.gameSortScoreBtn.addEventListener('click', () => {
    ui.gameLeaderboardSort = 'score';
    if (ui.game) { ui.game.boardKey = ''; renderGameHud(true); }
  });
  if (els.gameSortTimeBtn) els.gameSortTimeBtn.addEventListener('click', () => {
    ui.gameLeaderboardSort = 'time';
    if (ui.game) { ui.game.boardKey = ''; renderGameHud(true); }
  });

  for (const tab of els.tabs) tab.addEventListener('click', () => {
    const target = tab.dataset.tab;
    if (target === 'settings' && ui.tab === 'settings') { openSettingsPage(''); return; }
    switchTab(target);
  });
  els.linkBadge.addEventListener('click', () => switchTab('radio'));
  if (els.nodesSortBtn) els.nodesSortBtn.addEventListener('click', openNodesSortPicker);
  if (els.nodesFilterBtn) els.nodesFilterBtn.addEventListener('click', openNodesFilterModal);
  if (els.nodesMapBtn) els.nodesMapBtn.addEventListener('click', openMap);
  if (els.mapListBtn) els.mapListBtn.addEventListener('click', closeMap);
  if (els.nodesTopologyBtn) els.nodesTopologyBtn.addEventListener('click', openTopology);
  if (els.mapCoverageBtn) els.mapCoverageBtn.addEventListener('click', toggleMapCoverage);
  if (els.mapWaypointsBtn) els.mapWaypointsBtn.addEventListener('click', toggleWaypointsDisplay);
  if (els.mapHiddenWaypointsBtn) els.mapHiddenWaypointsBtn.addEventListener('click', unhideAllWaypoints);
  if (els.mapWaypointListBtn) els.mapWaypointListBtn.addEventListener('click', openWaypointList);
  if (els.mapWaypointBtn) els.mapWaypointBtn.addEventListener('click', toggleWaypointDrop);
  if (els.composerQuickBtn) els.composerQuickBtn.addEventListener('click', openQuickRepliesPicker);
  if (els.mapFitBtn) els.mapFitBtn.addEventListener('click', fitMap);
  if (els.mapZoomInBtn) els.mapZoomInBtn.addEventListener('click', () => zoomMap(1.4));
  if (els.mapZoomOutBtn) els.mapZoomOutBtn.addEventListener('click', () => zoomMap(1 / 1.4));
  if (els.mapCanvas) {
    els.mapCanvas.addEventListener('pointerdown', (e) => {
      if (!ui.mapOpen || !ui.mapCam) return;
      if (e.button !== undefined && e.button !== 0) return;
      mapDrag = { id: e.pointerId, x: e.clientX, y: e.clientY, camx: ui.mapCam.cx, camy: ui.mapCam.cy, moved: false };
      try { els.mapCanvas.setPointerCapture(e.pointerId); } catch (err) { /* ignore */ }
      e.preventDefault();
    });
    els.mapCanvas.addEventListener('pointermove', (e) => {
      if (!mapDrag || e.pointerId !== mapDrag.id || !ui.mapOpen || !ui.mapCam) return;
      const dx = e.clientX - mapDrag.x;
      const dy = e.clientY - mapDrag.y;
      if (!mapDrag.moved && dx * dx + dy * dy > 16) mapDrag.moved = true;
      if (mapDrag.moved) {
        const cw = els.mapCanvas.clientWidth || 1;
        const ch = els.mapCanvas.clientHeight || 1;
        const scale = Math.min(cw / 2, ch) * ui.mapCam.zoom;
        ui.mapCam.cx = mapDrag.camx - dx / scale;
        ui.mapCam.cy = mapDrag.camy - dy / scale;
        clampMapCam(cw, ch);
        hideMapDetailWhileMoving();
        requestMapRedraw();
        restoreMapDetailSoon(260);
      }
      e.preventDefault();
    });
    const endMapPointer = (e) => {
      if (!mapDrag || e.pointerId !== mapDrag.id) return;
      const drag = mapDrag;
      mapDrag = null;
      try { els.mapCanvas.releasePointerCapture(e.pointerId); } catch (err) { /* ignore */ }
      if (drag.moved) showMapDetailNow();
      if (!drag.moved && e.type !== 'pointercancel') {
        const rect = els.mapCanvas.getBoundingClientRect();
        const px = e.clientX - rect.left, py = e.clientY - rect.top;
        if (ui.waypointDrop) {
          const ll = mapScreenToLatLon(px, py);
          ui.waypointDrop = false;
          if (ui.mapOpen) renderMap();
          if (ll) openWaypointComposer(ll.lat, ll.lon);
          return;
        }
        const wp = pickMapWaypoint(px, py, 20);
        if (wp) { openWaypointView(wp); return; }
        const cluster = pickMapCluster(px, py, 2);
        if (cluster) { openClusterPicker(cluster); return; }
        const num = pickMapNode(px, py, 20);
        if (num) openNodeDetail(num);
      }
    };
    els.mapCanvas.addEventListener('pointerup', endMapPointer);
    els.mapCanvas.addEventListener('pointercancel', endMapPointer);
    els.mapCanvas.addEventListener('wheel', (e) => {
      if (!ui.mapOpen) return;
      e.preventDefault();
      zoomMap(e.deltaY < 0 ? 1 / 1.2 : 1.2, true);
    }, { passive: false });
  }
  window.addEventListener('resize', () => {
    updateKnobSafeArea();
    if (ui.mapOpen) {
      clampMapCam();
      renderMap();
    }
  });
  if (els.nodesFilterModal) {
    els.nodesFilterModal.addEventListener('click', (e) => {
      if (e.target.closest('#nodesFilterDoneBtn')) { closeNodesFilterModal(); return; }
      if (e.target.closest('#nodesFilterClearBtn')) {
        savePrefs({ nodes_heard_secs: 0, nodes_direct_only: false, nodes_hide_mqtt: false });
        return;
      }
      const heard = e.target.closest('[data-filter-heard]');
      if (heard) { savePrefs({ nodes_heard_secs: parseInt(heard.dataset.filterHeard, 10) || 0 }); return; }
      const direct = e.target.closest('[data-filter-direct]');
      if (direct) { savePrefs({ nodes_direct_only: direct.dataset.filterDirect === '1' }); return; }
      const mqtt = e.target.closest('[data-filter-mqtt]');
      if (mqtt) { savePrefs({ nodes_hide_mqtt: mqtt.dataset.filterMqtt === '1' }); return; }
    });
  }

  els.threads.addEventListener('click', (e) => {
    if (Date.now() < suppressChannelClickUntil) return;
    if (e.target.closest('#threadUnreadBtn')) {
      ui.unreadOnly = !ui.unreadOnly;
      render();
      return;
    }
    if (e.target.closest('#threadSearchBtn')) { openSearch(); return; }
    const el = e.target.closest('.thread');
    if (!el) return;
    selectThread(Number(el.dataset.threadIdx));
  });
  if (els.threadHead) {
    els.threadHead.addEventListener('click', (e) => {
      if (e.target.closest('#threadMenuBtn')) openThreadMenu();
    });
  }
  if (els.searchOverlay) {
    els.searchOverlay.addEventListener('click', (e) => {
      if (e.target === els.searchOverlay || e.target.closest('#searchCloseBtn')) { closeSearch(); return; }
      const r = e.target.closest('.search-result');
      if (r) openSearchResult(r.dataset.threadKey, Number(r.dataset.msgId));
    });
    if (els.searchInput) {
      els.searchInput.addEventListener('click', () => {
        if (!ui.searchOpen) return;
        if (!ui.kb || ui.kb.el !== els.searchInput) {
          openFieldKeyboard(els.searchInput, { maxLen: 60, layer: 'abc', onDone: () => {} });
        }
      });
    }
  }

  els.messages.addEventListener('scroll', () => {
    ui.stickBottom = els.messages.scrollHeight - els.messages.scrollTop - els.messages.clientHeight < 48;
  });

  // Long-press (touch or mouse) on a message opens the tapback/reply menu.
  let msgLongPress = null;
  let msgSuppressClickUntil = 0;
  const cancelMsgLongPress = () => {
    if (!msgLongPress) return;
    clearTimeout(msgLongPress.timer);
    msgLongPress = null;
  };
  els.messages.addEventListener('click', (e) => {
    if (Date.now() < msgSuppressClickUntil) return;
    const link = e.target.closest ? e.target.closest('[data-node-num]') : null;
    if (!link) return;
    const num = Number(link.dataset.nodeNum);
    if (num) openNodeDetail(num);
  });
  els.messages.addEventListener('pointerdown', (e) => {
    if (e.button !== undefined && e.button !== 0) return;
    const el = e.target.closest ? e.target.closest('.msg[data-msg-id]') : null;
    if (!el) return;
    const id = Number(el.dataset.msgId);
    if (!id) return;
    cancelMsgLongPress();
    const rec = { x: e.clientX, y: e.clientY, id, timer: 0 };
    rec.timer = setTimeout(() => {
      if (msgLongPress !== rec) return;
      msgLongPress = null;
      msgSuppressClickUntil = Date.now() + 600;
      openMsgMenu(id);
    }, 550);
    msgLongPress = rec;
  });
  els.messages.addEventListener('pointermove', (e) => {
    if (!msgLongPress) return;
    if (Math.abs(e.clientX - msgLongPress.x) > 10 || Math.abs(e.clientY - msgLongPress.y) > 10) cancelMsgLongPress();
  });
  els.messages.addEventListener('pointerup', cancelMsgLongPress);
  els.messages.addEventListener('pointercancel', cancelMsgLongPress);
  els.messages.addEventListener('pointerleave', cancelMsgLongPress);

  els.nodesList.addEventListener('click', (e) => {
    const el = e.target.closest('.node');
    if (!el) return;
    const idx = Number(el.dataset.nodeIdx);
    const nodes = nodesForDisplay();
    const n = nodes[clamp(idx, 0, nodes.length - 1)];
    ui.nodeIdx = idx;
    if (n) openNodeDetail(n.num);
  });

  if (els.nodeDetail) {
    els.nodeDetail.addEventListener('click', (e) => {
      const link = e.target.closest('[data-node-num]');
      if (link) {
        const num = Number(link.dataset.nodeNum);
        if (num) openNodeDetail(num);
        return;
      }
      const btn = e.target.closest('[data-node-action]');
      if (!btn) return;
      const n = ui.nodeDetail ? nodeByNum(ui.nodeDetail) : null;
      if (!n) return;
      const act = btn.dataset.nodeAction;
      if (act === 'back') { closeNodeDetail(); return; }
      if (act === 'message') { openDm(n.num); return; }
      if (act === 'favorite') { togglePrefList('favorite_nodes', n.num); return; }
      if (act === 'ignore') { togglePrefList('ignored_nodes', n.num); return; }
      if (act === 'map') { viewNodeOnMap(n); return; }
      if (act === 'remote_admin') { openRemoteAdmin(n.num); return; }
      requestNodeTool(n.num, act);
    });
  }

  els.nodesList.addEventListener('scroll', () => {
    if (ui.tab !== 'nodes' || ui.nodesScrollPending) return;
    ui.nodesScrollPending = true;
    const raf = window.requestAnimationFrame || ((cb) => setTimeout(cb, 50));
    raf(() => {
      ui.nodesScrollPending = false;
      if (ui.tab === 'nodes') renderNodesWindow(false);
    });
  }, { passive: true });

  els.composerBox.addEventListener('click', openComposer);
  els.sendBtn.addEventListener('click', sendMessage);

  if (els.msgMenuOverlay) {
    els.msgMenuOverlay.addEventListener('click', (e) => {
      if (e.target === els.msgMenuOverlay || e.target.closest('#msgMenuCloseBtn')) { closeMsgMenu(); return; }
      if (e.target.closest('#msgMenuReplyBtn')) { replyFromMsgMenu(); return; }
      if (e.target.closest('#msgMenuResendBtn')) { resendFromMsgMenu(); return; }
      const rb = e.target.closest('[data-reaction-idx]');
      if (rb && ui.msgMenu) {
        const idx = parseInt(rb.dataset.reactionIdx, 10);
        const em = MSG_REACTIONS[idx];
        if (em) sendReaction(ui.msgMenu.msg, em);
      }
    });
  }
  [els.replyCancelBtn, els.kbReplyCancelBtn].forEach((btn) => {
    if (btn) btn.addEventListener('click', () => { ui.replyTo = null; updateReplyUI(); });
  });

  els.composerInput.addEventListener('input', () => {
    let v = els.composerInput.value;
    if (v.length > 400) { v = v.slice(0, 400); els.composerInput.value = v; }
    ui.composerDraft = v;
    if (ui.kb && ui.kb.target === 'composer') { ui.kb.draft = v; renderKeyboard(); }
    updateComposerUI();
  });

  els.addrInput.addEventListener('focus', () => {
    if (!ui.kb || ui.kb.target !== 'addr') openKeyboard('addr');
  });
  els.addrInput.addEventListener('input', () => {
    let v = els.addrInput.value.toUpperCase().replace(/[^0-9A-F:]/g, '').slice(0, 17);
    if (v !== els.addrInput.value) els.addrInput.value = v;
    ui.addrInput = v;
    if (ui.kb && ui.kb.target === 'addr') { ui.kb.draft = v; renderKeyboard(); }
  });

  els.pinInput.addEventListener('focus', () => {
    if (!ui.kb || ui.kb.target !== 'pin') openKeyboard('pin');
  });
  els.pinInput.addEventListener('input', () => {
    let v = els.pinInput.value.replace(/\D/g, '').slice(0, 6);
    if (v !== els.pinInput.value) els.pinInput.value = v;
    ui.pinInput = v;
    if (ui.kb && ui.kb.target === 'pin') { ui.kb.draft = v; renderKeyboard(); }
  });

  els.scanBtn.addEventListener('click', () => { ui.autoScanned = true; startScan(); });
  if (els.adminSetupStartBtn) els.adminSetupStartBtn.addEventListener('click', openAdminSetup);
  if (els.backupCreateBtn) els.backupCreateBtn.addEventListener('click', createNodeBackup);
  if (els.backupRestoreBtn) els.backupRestoreBtn.addEventListener('click', openNodeBackupModal);
  els.connectBtn.addEventListener('click', () => doConnect(ui.addrInput, ui.pinInput));
  els.disconnectBtn.addEventListener('click', doDisconnect);

  els.scanResults.addEventListener('click', (e) => {
    const el = e.target.closest('.scan-device');
    if (!el) return;
    const idx = Number(el.dataset.scanIdx);
    const d = ui.scanDevices[clamp(idx, 0, ui.scanDevices.length - 1)];
    if (!d) return;
    ui.radioSel = idx;
    ui.addrInput = d.address;
    renderRadio();
  });

  // Keep focus on the hidden input while tapping on-screen keys.
  const keepFocus = (e) => e.preventDefault();
  els.kbRows.addEventListener('mousedown', keepFocus);
  els.kbAction.addEventListener('mousedown', keepFocus);
  els.kbClose.addEventListener('mousedown', keepFocus);

  els.kbRows.addEventListener('click', (e) => {
    const el = e.target.closest('.key');
    if (!el) return;
    pressKey(el.dataset.key);
  });
  if (els.kbSuggest) {
    els.kbSuggest.addEventListener('click', (e) => {
      const btn = e.target.closest('[data-suggest-idx]');
      if (btn) acceptSuggestion(Number(btn.dataset.suggestIdx));
    });
  }
  els.kbAction.addEventListener('click', kbDone);
  els.kbClose.addEventListener('click', () => closeKeyboard(true));

  els.autoBrightnessBtn.addEventListener('click', () => {
    const info = ui.settingsInfo;
    if (!info || !info.supported) return;
    updateDisplay({ auto_brightness: !info.auto_brightness });
  });
  els.brightnessDown.addEventListener('click', () => stepBrightness(-5));
  els.brightnessUp.addEventListener('click', () => stepBrightness(5));

  let brightnessSendTimer = null;
  let brightnessEditTimer = null;
  els.brightnessSlider.addEventListener('input', () => {
    const v = clamp(parseInt(els.brightnessSlider.value, 10) || 5, 5, 100);
    ui.brightnessEditing = true;
    els.brightnessValue.textContent = `${v}%`;
    els.brightnessMode.textContent = 'manual';
    clearTimeout(brightnessEditTimer);
    brightnessEditTimer = setTimeout(() => { ui.brightnessEditing = false; }, 900);
    clearTimeout(brightnessSendTimer);
    brightnessSendTimer = setTimeout(() => { updateDisplay({ brightness: v }); }, 160);
  });
  els.brightnessSlider.addEventListener('change', () => {
    const v = clamp(parseInt(els.brightnessSlider.value, 10) || 5, 5, 100);
    clearTimeout(brightnessSendTimer);
    clearTimeout(brightnessEditTimer);
    ui.brightnessEditing = false;
    updateDisplay({ brightness: v });
  });

  if (els.settingsSystemInfo) {
    els.settingsSystemInfo.addEventListener('click', (e) => {
      if (e.target.closest && e.target.closest('#storageViewBtn')) openStorageModal();
    });
  }
  if (els.settingsMenuCard) {
    els.settingsMenuCard.addEventListener('click', (e) => {
      const row = e.target.closest ? e.target.closest('[data-settings-page]') : null;
      if (row) openSettingsPage(row.getAttribute('data-settings-page'));
    });
  }
  if (els.settingsBackBtn) els.settingsBackBtn.addEventListener('click', () => openSettingsPage(''));
  if (els.settingsSearchInput) els.settingsSearchInput.addEventListener('click', openSettingsSearch);
  if (els.settingsSearchClearBtn) {
    els.settingsSearchClearBtn.addEventListener('click', () => {
      ui.settingsSearch = '';
      applySettingsSearch();
    });
  }
  if (els.storageModal) {
    els.storageModal.addEventListener('click', (e) => {
      if (e.target === els.storageModal || (e.target.closest && e.target.closest('#storageCloseBtn'))) closeStorageModal();
    });
  }
  if (els.nodeBackupModal) {
    els.nodeBackupModal.addEventListener('click', (e) => {
      if (e.target === els.nodeBackupModal || e.target.closest('#backupModalCloseBtn')) { closeNodeBackupModal(); return; }
      const restore = e.target.closest('[data-backup-restore]');
      if (restore) { confirmBackupRestore(restore.dataset.backupRestore); return; }
      const del = e.target.closest('[data-backup-delete]');
      if (del) { confirmBackupDelete(del.dataset.backupDelete); return; }
    });
  }
  if (els.adminSetupModal) {
    els.adminSetupModal.addEventListener('click', (e) => {
      if (e.target === els.adminSetupModal || e.target.closest('#adminSetupCloseBtn')) { closeAdminSetup(); return; }
      const m = ui.adminSetup;
      if (!m || m.running) return;
      if (e.target.closest('#adminSetupScanBtn')) { scanAdminSetupTargets(); return; }
      if (e.target.closest('#adminSetupRunBtn')) { runAdminSetup(); return; }
      const devBtn = e.target.closest('[data-setup-device]');
      if (devBtn) {
        const idx = Number(devBtn.dataset.setupDevice);
        const d = m.devices && m.devices[idx];
        if (d) {
          m.targetAddr = normalizeMac(d.address || '');
          m.error = '';
          renderAdminSetupModal();
        }
        return;
      }
      if (e.target.closest('#adminSetupAddrInput')) {
        openFieldKeyboard(null, {
          value: m.targetAddr || '',
          maxLen: 17,
          layer: 'abc',
          onDone: (draft) => {
            const cur = ui.adminSetup;
            if (!cur) return;
            cur.targetAddr = normalizeMac(draft || '');
            renderAdminSetupModal();
          },
        });
        return;
      }
      if (e.target.closest('#adminSetupPinInput')) {
        openFieldKeyboard(null, {
          value: m.targetPin || '',
          maxLen: 6,
          numeric: true,
          layer: 'num',
          onDone: (draft) => {
            const cur = ui.adminSetup;
            if (!cur) return;
            cur.targetPin = String(draft || '').replace(/\D/g, '').slice(0, 6) || '123456';
            renderAdminSetupModal();
          },
        });
        return;
      }
    });
  }
  if (els.remoteAdminModal) {
    els.remoteAdminModal.addEventListener('click', (e) => {
      if (e.target === els.remoteAdminModal || e.target.closest('#remoteAdminCloseBtn')) { closeRemoteAdmin(); return; }
      const m = ui.remoteAdmin;
      if (!m) return;
      const remoteAct = e.target.closest('[data-remote-admin-action]');
      if (remoteAct) { remoteActionTap(remoteAct.dataset.remoteAdminAction); return; }
      if (e.target.closest('#remoteSectionBtn')) {
        if (m.loading) return;
        openPicker(`Remote settings · ${shortLabel(m.nodeNum)}`, REMOTE_SETTING_SECTIONS.map(([id, label]) => ({ value: id, label })), m.section || '', (val) => {
          const cur = ui.remoteAdmin;
          if (!cur) return;
          loadRemoteSection(String(val), false);
        });
        return;
      }
      const pickerBtn = e.target.closest('.node-input.picker-btn');
      if (pickerBtn) { openNodeFieldPicker(pickerBtn); return; }
      const sw = e.target.closest('.node-switch');
      if (sw) { setSwitch(sw, sw.getAttribute('aria-checked') !== 'true'); applyNodeDependencies(sw.closest('.node-settings-card')); return; }
      const nb = e.target.closest('.num-btn');
      if (nb) {
        const c = nb.closest('.num-stepper');
        if (c) {
          const cur = parseInt(c.dataset.value, 10) || 0;
          const step = parseInt(c.dataset.step, 10) || 1;
          const delta = parseInt(nb.dataset.delta, 10) || 0;
          updateNumberStepper(c, cur + delta * step);
        }
        return;
      }
      const nv = e.target.closest('.num-value');
      if (nv) { openNumberStepper(nv.closest('.num-stepper')); return; }
      const ti = e.target.closest('.node-text');
      if (ti && !ti.readOnly) { openFieldKeyboard(ti, { maxLen: parseInt(ti.dataset.maxlen, 10) || 60 }); return; }
      const saveBtn = e.target.closest('.node-save-btn');
      if (saveBtn) { saveRemoteNodeSection(saveBtn); return; }
    });
  }

  els.forgetNodeBtn.addEventListener('click', () => maintenanceTap('forget_node'));
  els.clearHistoryBtn.addEventListener('click', () => maintenanceTap('clear_history'));
  if (els.restartBtBtn) els.restartBtBtn.addEventListener('click', () => maintenanceTap('restart_bluetooth'));
  if (els.reloadUiBtn) els.reloadUiBtn.addEventListener('click', () => maintenanceTap('reload_ui'));
  els.rebootBtn.addEventListener('click', () => maintenanceTap('reboot'));
  if (els.factoryResetBtn) els.factoryResetBtn.addEventListener('click', () => maintenanceTap('factory_reset'));

  PREF_BUTTONS.forEach(([id]) => {
    const btn = els[id];
    if (btn) btn.addEventListener('click', () => openPrefPicker(btn));
  });
  togglePrefButton(els.prefAutoConnect, 'auto_connect');
  togglePrefButton(els.prefShowMetadata, 'show_metadata');
  togglePrefButton(els.prefCompactChat, 'compact_chat');
  togglePrefButton(els.prefWakeKeepLocked, 'wake_keep_locked');
  togglePrefButton(els.prefQuietHours, 'quiet_hours_enabled');
  if (els.prefQuickRepliesBtn) els.prefQuickRepliesBtn.addEventListener('click', openQuickRepliesModal);

  if (els.nodeSettingsHost) {
    els.nodeSettingsHost.addEventListener('click', (e) => {
      const nodeAct = e.target.closest('[data-node-admin-action]');
      if (nodeAct) { nodeActionTap(nodeAct.dataset.nodeAdminAction); return; }
      if (e.target.closest('#channelShareBtn')) { openShareModal(); return; }
      const editCh = e.target.closest('[data-channel-edit]');
      if (editCh) {
        const idx = parseInt(editCh.dataset.channelEdit, 10);
        const list = (ui.nodeSettings && ui.nodeSettings.channels) || [];
        let ch = null;
        for (let i = 0; i < list.length; i++) if (Number(list[i].index) === idx) { ch = list[i]; break; }
        if (ch) openChannelModal('edit', ch);
        return;
      }
      if (e.target.closest('#channelAddBtn')) { openChannelModal('add', null); return; }
      const pickerBtn = e.target.closest('.node-input.picker-btn');
      if (pickerBtn) { openNodeFieldPicker(pickerBtn); return; }
      const sw = e.target.closest('.node-switch');
      if (sw) { setSwitch(sw, sw.getAttribute('aria-checked') !== 'true'); applyNodeDependencies(sw.closest('.node-settings-card')); return; }
      const nb = e.target.closest('.num-btn');
      if (nb) {
        const c = nb.closest('.num-stepper');
        if (c) {
          const cur = parseInt(c.dataset.value, 10) || 0;
          const step = parseInt(c.dataset.step, 10) || 1;
          const delta = parseInt(nb.dataset.delta, 10) || 0;
          updateNumberStepper(c, cur + delta * step);
        }
        return;
      }
      const nv = e.target.closest('.num-value');
      if (nv) { openNumberStepper(nv.closest('.num-stepper')); return; }
      const ti = e.target.closest('.node-text');
      if (ti && !ti.readOnly) { openFieldKeyboard(ti, { maxLen: parseInt(ti.dataset.maxlen, 10) || 60 }); return; }
      const saveBtn = e.target.closest('.node-save-btn');
      if (saveBtn) { saveNodeSection(saveBtn); return; }
    });
  }

  if (els.quickRepliesModal) {
    els.quickRepliesModal.addEventListener('click', (e) => {
      if (e.target === els.quickRepliesModal || e.target.closest('#quickRepliesCloseBtn')) { closeQuickRepliesModal(); return; }
      if (e.target.closest('#quickAddReplyBtn')) { addOrEditQuickReply(null, ''); return; }
      const ed = e.target.closest('[data-quick-edit]');
      if (ed) {
        const idx = parseInt(ed.dataset.quickEdit, 10);
        const list = (ui.prefs && ui.prefs.canned_messages) || [];
        if (list[idx] !== undefined) addOrEditQuickReply(idx, list[idx]);
        return;
      }
      const del = e.target.closest('[data-quick-del]');
      if (del) {
        const idx = parseInt(del.dataset.quickDel, 10);
        const list = ((ui.prefs && ui.prefs.canned_messages) || []).slice();
        if (list[idx] !== undefined) {
          list.splice(idx, 1);
          savePrefs({ canned_messages: list }).then(() => renderQuickRepliesModal());
        }
      }
    });
  }
  if (els.topologyModal) {
    els.topologyModal.addEventListener('click', (e) => {
      if (e.target === els.topologyModal || e.target.closest('#topologyCloseBtn')) closeTopology();
    });
  }
  if (els.waypointListModal) {
    els.waypointListModal.addEventListener('click', (e) => {
      if (e.target === els.waypointListModal || e.target.closest('#waypointListCloseBtn')) {
        closeWaypointList();
        return;
      }
      const hideBtn = e.target.closest('[data-waypoint-list-hide]');
      if (hideBtn) {
        e.stopPropagation();
        const wp = findWaypointById(hideBtn.dataset.waypointListHide);
        if (wp) setWaypointHidden(wp, !isWaypointHidden(wp));
        return;
      }
      const row = e.target.closest('[data-waypoint-list-id]');
      if (row) {
        const wp = findWaypointById(row.dataset.waypointListId);
        if (wp) centerMapOnWaypoint(wp);
      }
    });
  }
  if (els.waypointModal) {
    els.waypointModal.addEventListener('click', (e) => {
      if (e.target === els.waypointModal || e.target.closest('#waypointCloseBtn') || e.target.closest('#waypointCancelBtn')) {
        closeWaypointModal();
        return;
      }
      const m = ui.waypointModal;
      if (!m) return;
      if (m.mode === 'view') {
        if (m.busy) return;
        if (e.target.closest('#waypointDeleteBtn')) { deleteWaypointModal(); return; }
        if (e.target.closest('#waypointHideBtn')) { hideWaypoint(m.wp); return; }
        return;
      }
      if (m.mode !== 'new' || m.busy) return;
      if (e.target.closest('#waypointSendBtn')) { sendWaypointModal(); return; }
      if (e.target.closest('#waypointChannelBtn')) {
        openPicker('Waypoint channel', waypointChannels().map((ch) => ({ value: Number(ch.index), label: waypointChannelLabel(ch) })), Number(m.channel || 0), (val) => {
          const cur = ui.waypointModal;
          if (!cur || cur.mode !== 'new') return;
          cur.channel = Number(val) || 0;
          cur.error = '';
          renderWaypointModal();
        });
        return;
      }
      if (e.target.closest('#waypointExpireBtn')) {
        openPicker('Waypoint expires', WAYPOINT_EXPIRY_OPTIONS.map((o) => ({ value: o.key, label: o.label })), m.expireKey || '7d', (val) => {
          const cur = ui.waypointModal;
          if (!cur || cur.mode !== 'new') return;
          cur.expireKey = String(val) || '7d';
          try { localStorage.setItem('meshthing.waypointExpiryKey', cur.expireKey); } catch (err) { /* ignore */ }
          cur.error = '';
          renderWaypointModal();
        });
        return;
      }
      if (e.target.closest('#waypointNameInput')) {
        openFieldKeyboard(null, {
          value: m.name || '',
          maxLen: 30,
          layer: 'abc',
          onDone: (draft) => {
            const cur = ui.waypointModal;
            if (!cur || cur.mode !== 'new') return;
            cur.name = String(draft || '').trim() || 'Waypoint';
            renderWaypointModal();
          },
        });
        return;
      }
      if (e.target.closest('#waypointDescInput')) {
        openFieldKeyboard(null, {
          value: m.description || '',
          maxLen: 100,
          layer: 'abc',
          onDone: (draft) => {
            const cur = ui.waypointModal;
            if (!cur || cur.mode !== 'new') return;
            cur.description = String(draft || '').trim();
            renderWaypointModal();
          },
        });
      }
    });
  }
  if (els.channelDetailModal) {
    els.channelDetailModal.addEventListener('click', (e) => {
      if (e.target === els.channelDetailModal || e.target.closest('#channelDetailCloseBtn')) { closeChannelDetail(); return; }
      const d = ui.channelDetail;
      if (!d) return;
      const sender = e.target.closest('[data-sender-num]');
      if (sender) {
        const num = Number(sender.dataset.senderNum);
        closeChannelDetail();
        if (num) openNodeDetail(num);
        return;
      }
      const btn = e.target.closest('[data-ch-detail-action]');
      if (!btn) return;
      const act = btn.dataset.chDetailAction;
      if (act === 'share') { openShareModal(d.index); return; }
      if (act === 'mute') {
        const p = togglePrefList('muted_channels', d.index);
        if (p && p.then) p.then(() => { if (ui.channelDetail) renderChannelDetail(); });
        else renderChannelDetail();
        return;
      }
      if (act === 'unread') {
        const key = `ch:${d.index}`;
        const has = (Number(ui.unread[key]) || 0) > 0;
        if (has) delete ui.unread[key];
        else ui.unread[key] = 1;
        render();
        if (ui.channelDetail) renderChannelDetail();
        return;
      }
      if (act === 'clear') {
        if (!d.confirmClear) {
          d.confirmClear = true;
          renderChannelDetail();
          clearTimeout(ui.channelDetailTimer);
          ui.channelDetailTimer = setTimeout(() => {
            if (ui.channelDetail) { ui.channelDetail.confirmClear = false; renderChannelDetail(); }
          }, 3500);
          return;
        }
        clearTimeout(ui.channelDetailTimer);
        d.confirmClear = false;
        clearThread(`ch:${d.index}`).then(() => { if (ui.channelDetail) renderChannelDetail(); });
        return;
      }
      if (act === 'edit') {
        const ns = d.ns || ui.nodeSettings;
        let chInfo = null;
        if (ns && Array.isArray(ns.channels)) {
          for (let i = 0; i < ns.channels.length; i++) {
            if (Number(ns.channels[i].index) === Number(d.index)) { chInfo = ns.channels[i]; break; }
          }
        }
        if (!chInfo) {
          toast(ns ? 'Channel is disabled or not reported by the node' : 'Channel settings unavailable while disconnected');
          return;
        }
        openChannelModal('edit', chInfo);
      }
    });
  }
  if (els.channelShareModal) {
    els.channelShareModal.addEventListener('click', (e) => {
      if (e.target === els.channelShareModal || e.target.closest('#shareCloseBtn')) closeShareModal();
    });
  }
  if (els.channelModal) {
    els.channelModal.addEventListener('click', (e) => {
      const m = ui.channelModal;
      if (!m) return;
      if (e.target.closest('#channelCancelBtn')) { closeChannelModal(); return; }
      if (e.target.closest('#channelSaveBtn')) { saveChannelModal(); return; }
      if (e.target.closest('#channelDeleteBtn')) { deleteChannelModal(); return; }
      const nameInput = e.target.closest('#channelNameInput');
      if (nameInput) {
        if (m.busy) return;
        openFieldKeyboard(nameInput, {
          maxLen: 11,
          onDone: (draft) => {
            const cur = ui.channelModal;
            if (!cur) return;
            cur.name = String(draft || '');
            renderChannelModal();
          },
        });
        return;
      }
      const keyBtn = e.target.closest('[data-channel-key]');
      if (keyBtn) {
        if (m.busy) return;
        const inp = els.channelModal.querySelector('#channelNameInput');
        if (inp) m.name = inp.value;
        const which = keyBtn.dataset.channelKey;
        if (which === 'keep') m.pskMode = 'keep';
        else if (which === 'random') { m.pskMode = 'custom'; m.pskBase64 = randomChannelKey(); }
        else if (which === 'default') m.pskMode = 'default';
        else if (which === 'none') m.pskMode = 'none';
        else if (which === 'custom') {
          openFieldKeyboard(null, {
            value: m.pskBase64 || '',
            maxLen: 64,
            layer: 'abc',
            onDone: (draft) => {
              const cur = ui.channelModal;
              if (!cur) return;
              cur.pskMode = 'custom';
              cur.pskBase64 = String(draft || '').replace(/\s+/g, '');
              renderChannelModal();
            },
          });
          return;
        }
        m.error = '';
        renderChannelModal();
        return;
      }
    });
  }

  if (els.pickerList) {
    els.pickerList.addEventListener('click', (e) => {
      const btn = e.target.closest('[data-picker-idx]');
      if (btn) choosePicker(Number(btn.dataset.pickerIdx));
    });
  }
  if (els.pickerClose) els.pickerClose.addEventListener('click', closePicker);
  if (els.pickerOverlay) {
    els.pickerOverlay.addEventListener('click', (e) => {
      if (e.target === els.pickerOverlay) closePicker();
    });
  }

  ['pointerdown', 'mousedown', 'touchstart', 'keydown', 'wheel'].forEach((ev) => {
    window.addEventListener(ev, touchActivity, { passive: true });
  });

  window.addEventListener('keydown', (e) => {
    if (ui.kb) {
      if (e.key === 'Enter') { e.preventDefault(); kbDone(); return; }
      if (e.key === 'Escape') { e.preventDefault(); closeKeyboard(true); return; }
      if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') { e.preventDefault(); kbStep(-1); return; }
      if (e.key === 'ArrowDown' || e.key === 'ArrowRight') { e.preventDefault(); kbStep(1); return; }
      return; // printable keys go to the focused input
    }
    const map = {
      ArrowUp: 'up', ArrowDown: 'down', ArrowLeft: 'left', ArrowRight: 'right',
      Enter: 'select', Escape: 'back', Backspace: 'back',
    };
    if (map[e.key]) { e.preventDefault(); action(map[e.key]); return; }
    if (e.key === '1') action('preset1');
    else if (e.key === '2') action('preset2');
    else if (e.key === '3') action('preset3');
    else if (e.key === '4') action('preset4');
  });

  document.addEventListener('contextmenu', (e) => e.preventDefault());

  /* ---------------- boot ---------------- */

  loadDrafts();
  ui.telemetry = loadTelemetryHistory();
  updateKnobSafeArea();
  const knobObserver = new MutationObserver(scheduleKnobAvoidance);
  knobObserver.observe(document.getElementById('app') || document.body, {
    childList: true, subtree: true, attributes: true, attributeFilter: ['class']
  });
  document.addEventListener('scroll', scheduleKnobAvoidance, true);
  applyPrefs(ui.prefs, { force: true });
  fetch('/api/prefs')
    .then((r) => (r.ok ? r.json() : null))
    .then((p) => { if (p) applyPrefs(p, {}); })
    .catch(() => {});
  fetch('/api/settings')
    .then((r) => (r.ok ? r.json() : null))
    .then((info) => {
      if (!info) return;
      ui.settingsInfo = info;
      if (info.prefs) applyPrefs(info.prefs, {});
      if (info.asleep) {
        clearPowerTimers();
        ui.asleep = true;
        ui.idle = false;
        ui.buttonSleep = readButtonSleepFlag();
        syncButtonSleep();
      } else if (info.idle) {
        ui.idle = true;
        if (ui.sleepTimer === null) updateIdleTimer();
      }
    })
    .catch(() => {});
  tickClock();
  setTimeout(() => { buildWorldTexture(); loadMapLand(); }, 900);
  setInterval(tickClock, 1000);
  setInterval(() => {
    if (ui.tab === 'nodes' && !ui.nodeDetail && !ui.nodesFilterOpen && !ui.kb && Number(ui.prefs.nodes_heard_secs) > 0) {
      nodesCache = null;
      nodesCacheAt = 0;
      renderNodes(false);
    }
  }, 30000);
  connectEvents();

  // expose a tiny hook for debugging / smoke tests
  window.__meshthing = { ui, action, openKeyboard, pressKey, kbAction, applyState, getState: () => state };
})();
