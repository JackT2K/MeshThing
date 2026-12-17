/* MeshThing kiosk UI — vanilla JS, no build step.
 * Talks to the local daemon over SSE (/api/events) and JSON (/api/*).
 */
(() => {
  'use strict';

  const $ = (id) => document.getElementById(id);
  const els = {
    linkBadge: $('linkBadge'), linkText: $('linkText'), meInfo: $('meInfo'), clock: $('clock'),
    viewChats: $('view-chats'), viewNodes: $('view-nodes'), viewRadio: $('view-radio'), viewSettings: $('view-settings'),
    threads: $('threads'), threadHead: $('threadHead'), messages: $('messages'),
    composerBox: $('composerBox'), charCount: $('charCount'), sendBtn: $('sendBtn'), composerInput: $('composerInput'),
    nodesList: $('nodesList'),
    radioConnStatus: $('radioConnStatus'), radioBleControls: $('radioBleControls'), radioMockNote: $('radioMockNote'),
    radioNodeInfo: $('radioNodeInfo'), addrInput: $('addrInput'), pinInput: $('pinInput'),
    scanBtn: $('scanBtn'), connectBtn: $('connectBtn'), disconnectBtn: $('disconnectBtn'),
    scanMsg: $('scanMsg'), scanResults: $('scanResults'),
    tabStatus: $('tabStatus'), tabs: Array.from(document.querySelectorAll('.tab')),
    keyboard: $('keyboard'), kbDraft: $('kbDraft'), kbCount: $('kbCount'), kbAction: $('kbAction'),
    kbClose: $('kbClose'), kbRows: $('kbRows'), toast: $('toast'),
    displayUnsupported: $('displayUnsupported'), displayControls: $('displayControls'),
    autoBrightnessBtn: $('autoBrightnessBtn'), ambientInfo: $('ambientInfo'),
    brightnessSlider: $('brightnessSlider'), brightnessDown: $('brightnessDown'), brightnessUp: $('brightnessUp'),
    brightnessValue: $('brightnessValue'), brightnessMode: $('brightnessMode'),
    settingsSystemInfo: $('settingsSystemInfo'),
    forgetNodeBtn: $('forgetNodeBtn'), clearHistoryBtn: $('clearHistoryBtn'), rebootBtn: $('rebootBtn'),
    settingsHint: $('settingsHint'),
  };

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
    nodesScrollPending: false,
    radioSel: 0,
    extraDmPeers: new Set(),
    composerDraft: '',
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
  };

  /* ---------------- utilities ---------------- */

  const ESC_MAP = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
  const esc = (s) => String(s === undefined || s === null ? '' : s).replace(/[&<>"']/g, (c) => ESC_MAP[c]);
  const clamp = (v, lo, hi) => Math.max(lo, Math.min(hi, v));
  const encoder = new TextEncoder();
  const byteLen = (s) => encoder.encode(s || '').length;
  const hexNum = (n) => ((Number(n) >>> 0).toString(16)).padStart(8, '0');
  const hue = (num) => ((Number(num) >>> 0) * 2654435761 >>> 0) % 360;

  function normalizeMac(v) {
    const hex = String(v || '').toUpperCase().replace(/[^0-9A-F]/g, '').slice(0, 12);
    if (!hex) return '';
    const parts = hex.match(/.{1,2}/g) || [];
    return parts.join(':');
  }

  function two(n) { return n < 10 ? `0${n}` : String(n); }

  function fmtTime(ts) {
    if (!ts) return '';
    const d = new Date(ts * 1000);
    return `${two(d.getHours())}:${two(d.getMinutes())}`;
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

  /* ---------------- derived data ---------------- */

  function buildThreads() {
    const lastByKey = {};
    for (const m of state.messages || []) {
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
    if (!tab) return;
    if (ui.kb && tab !== ui.tab) closeKeyboard(true);
    if (tab !== 'settings') stopSettingsPolling();
    ui.tab = tab;
    render();
    if (tab === 'radio') maybeAutoScan();
    if (tab === 'settings') startSettingsPolling();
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
    let html = '<div class="list-head">THREADS</div>';
    html += threads.map((t, i) => `
      <div class="thread ${t.key === ui.thread ? 'sel' : ''}" data-thread-idx="${i}">
        <div class="thread-top">
          <span class="thread-title">${t.kind === 'channel' ? '#' : '@'} ${esc(t.title)}</span>
          <span class="thread-time">${t.last ? esc(fmtTime(t.last.time)) : ''}</span>
        </div>
        <div class="thread-prev">${esc(threadPreview(t))}</div>
      </div>`).join('');
    els.threads.innerHTML = html;
    const sel = els.threads.querySelector('.thread.sel');
    if (sel) sel.scrollIntoView({ block: 'nearest' });
  }

  function renderMessage(m) {
    const mine = !!m.mine;
    const who = mine ? '' : `<div class="who" style="color:hsl(${hue(m.from)}, 72%, 72%)">${esc(shortLabel(m.from))}</div>`;
    const parts = [esc(fmtTime(m.time))];
    if (!mine) {
      if (typeof m.hops === 'number') parts.push(m.hops === 0 ? 'direct' : `${m.hops} hop${m.hops === 1 ? '' : 's'}`);
      if (m.rx_snr) parts.push(esc(fmtSnr(m.rx_snr)));
    } else {
      parts.push(`<span class="status ${esc(m.status || 'sent')}">${esc(statusLabel(m))}</span>`);
    }
    return `<div class="msg ${mine ? 'out' : 'in'}">${who}<div class="txt">${esc(m.text)}</div><div class="meta">${parts.join(' · ')}</div></div>`;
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
    if (thread.kind === 'channel') {
      els.threadHead.innerHTML = `<span class="hash">#</span><span>${esc(thread.title)}</span>` +
        `<span class="sub">channel ${thread.index}${thread.index === 0 ? ' · primary' : ''}</span>` +
        `<span class="head-hint">${state.link === 'ready' ? 'select / tap to type' : ''}</span>`;
    } else {
      const n = nodeByNum(thread.peer);
      els.threadHead.innerHTML = `<span class="hash">@</span><span>${esc(thread.title)}</span>` +
        `<span class="sub">direct · ${esc((n && n.user_id) || `!${hexNum(thread.peer)}`)}</span>` +
        `<span class="head-hint">${state.link === 'ready' ? 'direct message' : ''}</span>`;
    }

    const list = messagesForThread(thread);
    const prevHeight = els.messages.scrollHeight;
    const prevTop = els.messages.scrollTop;
    if (!list.length) {
      els.messages.innerHTML = `<div class="empty-state"><div class="big">✦</div>` +
        `${thread.kind === 'channel' ? 'No messages on this channel yet.' : 'No direct messages yet.'}<br>` +
        `${state.link === 'ready' ? 'Select the composer to type a message.' : 'Waiting for the radio link…'}</div>`;
    } else {
      els.messages.innerHTML = list.map(renderMessage).join('');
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
    els.composerBox.textContent = draft || placeholder;
    els.composerBox.classList.toggle('placeholder', !draft);
    const bytes = byteLen(draft);
    const max = state.max_message_bytes || 233;
    els.charCount.textContent = draft ? `${bytes}/${max}` : '';
    els.charCount.classList.toggle('over', bytes > max);
    els.sendBtn.disabled = !draft.trim() || !ready || bytes > max || ui.sending;
    els.sendBtn.textContent = ui.sending ? '…' : 'SEND';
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
        <div><span class="node-name">${esc(n.long_name || `!${hexNum(n.num)}`)}</span><span class="node-id">${esc(n.user_id || `!${hexNum(n.num)}`)}${n.is_self ? ' · this node' : ''}</span></div>
        <div class="node-meta">${meta.join('<span class="dot-sep">·</span>')}</div>
      </div>
      <div class="node-side">${n.is_self ? '<span class="tag self">YOU</span>' : '<span class="dm-hint">Message ›</span>'}</div>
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
  function renderNodesWindow() {
    const nodes = state.nodes || [];
    if (!nodes.length) return;
    const el = els.nodesList;
    const padTop = 8;
    const scrollTop = el.scrollTop;
    const viewH = el.clientHeight || 384;
    const first = clamp(Math.floor((scrollTop - padTop) / NODE_ROW_H) - 2, 0, Math.max(0, nodes.length - 1));
    const count = Math.ceil(viewH / NODE_ROW_H) + 5;
    const last = Math.min(nodes.length, first + count);
    const rows = [];
    for (let i = first; i < last; i++) {
      rows.push(`<div class="v-row">${nodeRowHTML(nodes[i], i)}</div>`);
    }
    const before = first * NODE_ROW_H;
    const after = Math.max(0, (nodes.length - last) * NODE_ROW_H);
    el.innerHTML = `<div class="v-spacer" style="height:${before}px"></div>` + rows.join('') +
      `<div class="v-spacer" style="height:${after}px"></div>`;
  }

  function renderNodes(force) {
    const nodes = state.nodes || [];
    if (!nodes.length) {
      els.nodesList.innerHTML = `<div class="empty-state"><div class="big">✦</div>No nodes yet.<br>Connect a radio to discover the mesh.</div>`;
      ui.nodeSig = '';
      ui.nodeRenderedIdx = -1;
      return;
    }
    ui.nodeIdx = clamp(ui.nodeIdx, 0, nodes.length - 1);
    const sig = nodesSignature(nodes);
    if (!force && sig === ui.nodeSig && ui.nodeIdx === ui.nodeRenderedIdx) return;
    const changed = sig !== ui.nodeSig;
    ui.nodeSig = sig;
    ui.nodeRenderedIdx = ui.nodeIdx;
    if (changed) ensureNodeVisible(nodes);
    renderNodesWindow();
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

    // Only refresh the visible tab; hidden views are rebuilt when switched to.
    if (ui.tab === 'chats') {
      const threads = buildThreads();
      if (!ui.thread || !threads.some((t) => t.key === ui.thread)) {
        ui.thread = threads[0] ? threads[0].key : 'ch:0';
      }
      ui.threadIdx = Math.max(0, threads.findIndex((t) => t.key === ui.thread));
      renderThreads(threads);
      renderThreadPane(threads);
    } else if (ui.tab === 'nodes') {
      renderNodes(false);
    } else if (ui.tab === 'radio') {
      renderRadio();
    } else if (ui.tab === 'settings') {
      renderSettings();
    }
    if (ui.kb) renderKeyboard();
  }

  /* ---------------- actions ---------------- */

  function selectThread(idx) {
    const threads = buildThreads();
    const t = threads[idx];
    if (!t) return;
    ui.threadIdx = idx;
    ui.thread = t.key;
    ui.stickBottom = true;
    render();
  }

  function openDm(num) {
    if (!num) return;
    ui.extraDmPeers.add(num);
    ui.thread = `dm:${num}`;
    ui.stickBottom = true;
    ui.tab = 'chats';
    render();
  }

  function openComposer() {
    if (ui.tab !== 'chats') {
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

    ui.sending = true;
    updateComposerUI();
    try {
      await apiPost('/api/send', {
        text,
        channel: thread.kind === 'channel' ? thread.index : 0,
        dest: thread.kind === 'dm' ? thread.peer : 0,
      });
      ui.composerDraft = '';
      els.composerInput.value = '';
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
    const nodes = state.nodes || [];
    if (!nodes.length) return;
    if (act === 'up' || act === 'down') {
      ui.nodeIdx = (clamp(ui.nodeIdx, 0, nodes.length - 1) + (act === 'down' ? 1 : -1) + nodes.length) % nodes.length;
      ensureNodeVisible(nodes);
      renderNodes(true);
    } else if (act === 'select') {
      const n = nodes[clamp(ui.nodeIdx, 0, nodes.length - 1)];
      if (n && !n.is_self) openDm(n.num);
      else if (n && n.is_self) toast('That is this node');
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

  function action(act) {
    if (!act) return;
    if (ui.kb) { kbAction(act); return; }
    if (act === 'preset1') { switchTab('chats'); return; }
    if (act === 'preset2') { switchTab('nodes'); return; }
    if (act === 'preset3') { switchTab('radio'); return; }
    if (act === 'preset4') { switchTab('settings'); return; }
    if (act === 'back') {
      if (ui.tab !== 'chats') { switchTab('chats'); return; }
      if (toast._t) { els.toast.classList.add('hidden'); }
      return;
    }
    if (ui.tab === 'chats') chatsAction(act);
    else if (ui.tab === 'nodes') nodesAction(act);
    else if (ui.tab === 'radio') radioAction(act);
  }

  /* ---------------- on-screen keyboard ---------------- */

  const KB_LAYOUTS = {
    abc: [
      ['q', 'w', 'e', 'r', 't', 'y', 'u', 'i', 'o', 'p'],
      ['a', 's', 'd', 'f', 'g', 'h', 'j', 'k', 'l'],
      ['shift', 'z', 'x', 'c', 'v', 'b', 'n', 'm', 'back'],
      ['123', 'comma', 'space', 'dot', 'send'],
    ],
    num: [
      ['1', '2', '3', '4', '5', '6', '7', '8', '9', '0'],
      ['-', '_', '=', '+', '/', ':', ';', '(', ')'],
      ['@', '#', '$', '%', '&', '*', '?', '!', 'back'],
      ['abc', 'comma', 'space', 'dot', 'send'],
    ],
  };

  function currentKbRows() {
    const kb = ui.kb;
    if (!kb) return [];
    return KB_LAYOUTS[kb.layer] || KB_LAYOUTS.abc;
  }

  function keyLabel(k) {
    if (k === 'shift') return '⇧';
    if (k === 'back') return '⌫';
    if (k === 'space') return 'space';
    if (k === 'send') return 'Send';
    if (k === 'comma') return ',';
    if (k === 'dot') return '.';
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
      document.body.classList.remove('kb-open');
      return;
    }
    const kb = ui.kb;
    els.keyboard.classList.remove('hidden');
    document.body.classList.add('kb-open');

    const draft = kb.draft || '';
    const max = state.max_message_bytes || 233;
    const bytes = byteLen(draft);
    const over = kb.target === 'composer' && bytes > max;
    els.kbDraft.textContent = draft || (kb.target === 'composer' ? 'Type a message…' : '');
    els.kbDraft.classList.toggle('placeholder', !draft);
    els.kbAction.textContent = kb.target === 'composer' ? 'Send' : 'Done';
    els.kbAction.classList.toggle('disabled', kb.target === 'composer' && (!draft.trim() || over));
    els.kbCount.textContent = kb.target === 'composer' ? `${bytes}/${max}` : '';
    els.kbCount.classList.toggle('over', over);

    const rows = currentKbRows();
    if (!kb.focus) kb.focus = { row: 0, col: 0 };
    kb.focus.row = clamp(kb.focus.row, 0, rows.length - 1);
    kb.focus.col = clamp(kb.focus.col, 0, rows[kb.focus.row].length - 1);
    els.kbRows.innerHTML = rows.map((row, r) => `<div class="kb-row">${row.map((k, c) => {
      let cls = 'key';
      if (k === 'space') cls += ' wide-space';
      else if (k === 'shift' || k === 'back' || k === '123' || k === 'abc') cls += ' special';
      if (k === 'shift' && kb.shift) cls += ' active';
      if (k === 'send') cls += ' accent';
      if (r === kb.focus.row && c === kb.focus.col) cls += ' focus';
      return `<button type="button" class="${cls}" data-key="${esc(k)}">${esc(keyLabel(k))}</button>`;
    }).join('')}</div>`).join('');
  }

  function openKeyboard(target) {
    if (!target) return;
    if (target === 'composer' && !canSend()) { toast('Radio is not ready yet'); return; }
    const el = kbInputEl(target);
    if (!el) return;
    if (ui.kb) closeKeyboard(true);
    let draft = '';
    if (target === 'composer') draft = ui.composerDraft || '';
    else if (target === 'addr') draft = ui.addrInput || '';
    else if (target === 'pin') draft = ui.pinInput || '';
    ui.kb = { target, draft, layer: target === 'pin' ? 'num' : 'abc', shift: false, focus: { row: 0, col: 0 } };
    try { el.focus({ preventScroll: true }); } catch { /* ignore */ }
    try { el.setSelectionRange(el.value.length, el.value.length); } catch { /* ignore */ }
    renderKeyboard();
  }

  function closeKeyboard(commit = true) {
    const kb = ui.kb;
    if (!kb) return;
    if (commit) {
      if (kb.target === 'composer') {
        ui.composerDraft = kb.draft || '';
        els.composerInput.value = ui.composerDraft;
      } else if (kb.target === 'addr') {
        ui.addrInput = normalizeMac(kb.draft || '');
        els.addrInput.value = ui.addrInput;
      } else if (kb.target === 'pin') {
        ui.pinInput = (kb.draft || '').replace(/\D/g, '').slice(0, 6);
        els.pinInput.value = ui.pinInput;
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
    }
  }

  function pressKey(k) {
    const kb = ui.kb;
    if (!kb || !k) return;
    if (k === 'shift') { kb.shift = !kb.shift; renderKeyboard(); return; }
    if (k === '123') { kb.layer = 'num'; kb.shift = false; kb.focus = { row: 0, col: 0 }; renderKeyboard(); return; }
    if (k === 'abc') { kb.layer = 'abc'; kb.shift = false; kb.focus = { row: 0, col: 0 }; renderKeyboard(); return; }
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
    else if (draft.length > 400) draft = draft.slice(0, 400);
    kb.draft = draft;
    if (/^[a-z]$/i.test(k)) kb.shift = false;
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

  function refreshSettings() {
    return fetch('/api/settings')
      .then((r) => (r.ok ? r.json() : null))
      .then((info) => { if (info && !ui.brightnessEditing) { ui.settingsInfo = info; renderSettings(); } })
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
      if (info) { ui.settingsInfo = info; renderSettings(); }
    } catch (e) {
      toast(e.message || 'Display settings unavailable');
      refreshSettings();
    }
  }

  function renderSettingsButtons() {
    const defs = {
      forget_node: ['forgetNodeBtn', 'Forget node'],
      clear_history: ['clearHistoryBtn', 'Clear history'],
      reboot: ['rebootBtn', 'Reboot'],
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
      reboot: 'Tap again to reboot the Car Thing.',
    };
    if (ui.confirmAction) {
      els.settingsHint.textContent = hints[ui.confirmAction] || '';
      els.settingsHint.classList.add('warn');
    } else {
      els.settingsHint.textContent = 'Tap a maintenance button once to confirm.';
      els.settingsHint.classList.remove('warn');
    }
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
        els.ambientInfo.textContent = 'Manual brightness';
      }
      els.brightnessSlider.disabled = auto;
      els.brightnessDown.disabled = auto;
      els.brightnessUp.disabled = auto;
      const shown = clamp(auto ? (info.current !== undefined ? info.current : info.brightness) : info.brightness, 5, 100);
      if (!ui.brightnessEditing) els.brightnessSlider.value = String(shown);
      els.brightnessValue.textContent = `${shown}%`;
      els.brightnessMode.textContent = auto ? 'auto' : 'manual';
    }
    if (info) {
      const saved = info.saved_address
        ? info.saved_address
        : (info.mode === 'mock' ? 'mock mode' : 'none');
      const rows = [
        ['MeshThing', info.version || 'dev'],
        ['Mode', info.mode === 'mock' ? 'Mock simulator' : 'Bluetooth LE'],
        ['Uptime', fmtUptime(info.uptime_seconds)],
        ['Saved node', saved],
        ['Backlight', info.supported ? ((info.backlight || 'sysfs') + (info.max_brightness ? ` · max ${info.max_brightness}` : '')) : 'not available'],
      ];
      els.settingsSystemInfo.innerHTML = rows.map(([k, v]) =>
        `<div class="kv"><span class="k">${esc(k)}</span><span class="v">${esc(v)}</span></div>`).join('');
    }
    renderSettingsButtons();
  }

  async function runMaintenance(action) {
    if (action === 'reboot') {
      try {
        await apiPost('/api/maintenance', { action });
        stopSettingsPolling();
        els.settingsHint.textContent = 'Rebooting…';
        els.settingsHint.classList.add('warn');
        toast('Rebooting the Car Thing…', 5000);
      } catch (e) { toast(e.message || 'Reboot failed'); }
      return;
    }
    try {
      await apiPost('/api/maintenance', { action });
      toast(action === 'forget_node' ? 'Node forgotten' : 'Message history cleared');
      refreshSettings();
    } catch (e) {
      toast(e.message || 'Action failed');
    }
  }

  function maintenanceTap(action) {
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

  /* ---------------- state / events ---------------- */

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
    state = next;
    render();
    if (ui.tab === 'radio') maybeAutoScan();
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
    const now = new Date();
    els.clock.textContent = `${two(now.getHours())}:${two(now.getMinutes())}`;
    document.querySelectorAll('[data-reltime]').forEach((el) => {
      const ts = Number(el.getAttribute('data-reltime'));
      if (ts) el.textContent = relTime(ts);
    });
  }

  /* ---------------- event wiring ---------------- */

  for (const tab of els.tabs) tab.addEventListener('click', () => switchTab(tab.dataset.tab));
  els.linkBadge.addEventListener('click', () => switchTab('radio'));

  els.threads.addEventListener('click', (e) => {
    const el = e.target.closest('.thread');
    if (!el) return;
    selectThread(Number(el.dataset.threadIdx));
  });

  els.messages.addEventListener('scroll', () => {
    ui.stickBottom = els.messages.scrollHeight - els.messages.scrollTop - els.messages.clientHeight < 48;
  });

  els.nodesList.addEventListener('click', (e) => {
    const el = e.target.closest('.node');
    if (!el) return;
    const idx = Number(el.dataset.nodeIdx);
    const nodes = state.nodes || [];
    const n = nodes[clamp(idx, 0, nodes.length - 1)];
    ui.nodeIdx = idx;
    if (n && n.is_self) { renderNodes(true); toast('That is this node'); return; }
    if (n) openDm(n.num);
  });

  els.nodesList.addEventListener('scroll', () => {
    if (ui.tab !== 'nodes' || ui.nodesScrollPending) return;
    ui.nodesScrollPending = true;
    const raf = window.requestAnimationFrame || ((cb) => setTimeout(cb, 50));
    raf(() => {
      ui.nodesScrollPending = false;
      if (ui.tab === 'nodes') renderNodesWindow();
    });
  }, { passive: true });

  els.composerBox.addEventListener('click', openComposer);
  els.sendBtn.addEventListener('click', sendMessage);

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

  els.forgetNodeBtn.addEventListener('click', () => maintenanceTap('forget_node'));
  els.clearHistoryBtn.addEventListener('click', () => maintenanceTap('clear_history'));
  els.rebootBtn.addEventListener('click', () => maintenanceTap('reboot'));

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

  tickClock();
  setInterval(tickClock, 1000);
  connectEvents();

  // expose a tiny hook for debugging / smoke tests
  window.__meshthing = { ui, action, openKeyboard, pressKey, kbAction, applyState, getState: () => state };
})();
