'use strict';

const $ = (s, root=document) => root.querySelector(s);
const $$ = (s, root=document) => [...root.querySelectorAll(s)];
const params = new URLSearchParams(location.search);
const fragmentParams = new URLSearchParams(String(location.hash || '').replace(/^#/, ''));
const hadLegacyQueryToken = params.has('token');
const fragmentToken = fragmentParams.get('token') || '';
// v1.0.0 Security & Determinism Closure: bootstrap secrets are accepted from
// the URL fragment only. A legacy ?token= is deliberately discarded so the
// secret is never reused from an HTTP request URL.
params.delete('token');
['authToken','session','secret','password'].forEach(k=>params.delete(k));
fragmentParams.delete('token');
['authToken','session','secret','password'].forEach(k=>fragmentParams.delete(k));
const cleanQuery = params.toString();
const cleanHash = fragmentParams.toString();
const cleanUrl = `${location.pathname}${cleanQuery ? '?' + cleanQuery : ''}${cleanHash ? '#' + cleanHash : ''}`;
if (hadLegacyQueryToken || fragmentToken || cleanUrl !== `${location.pathname}${location.search}${location.hash}`) {
  history.replaceState(null, document.title, cleanUrl);
}
sessionStorage.removeItem('nocToken');
let token = fragmentToken;
const FRONTEND_VERSION = '1.0.0-stable';
let backendStatus = {state:'unknown', lastOk:null, lastError:'', httpStatus:0, pending:false, reconnectDelay:2000};
let refreshInFlight = false;
let consecutiveBackendErrors = 0;
let lastFrontendRecoveryAt = 0;

let settings = {};
let i18n = {};
let monitors = [];
let eventsCache = [];
let statusSummaryCache = null;
let lastDashboardStatus = null;
let operationsCache = null;
let targetInventoryCache = null;
let targetSuspensionCache = null;
let reliabilityCache = null;
let incidentsCache = [];
let worstDestinationsCache = [];
let recentIncidentsCache = [];
let mtrOverview = {targets: []};
let authState = {authenticated:false, role:'unknown'};
let dashboardAccessInfo = null;
let applicationHealthCache = null;
let lastApplicationHealthFetchAt = 0;
let selectedMonitor = '';
let selectedMtrTarget = '';
let selectedMtrHop = null;
let mtrQuickFilter = localStorage.getItem('nocMtrQuickFilter') || 'all';
let lastReport = '';
let refreshTimer = null;
let currentView = 'dashboard';
let activeHistoryPeriod = '24h';
let activeDetailTab = 'overview';
let activeDetailMetric = 'latency';
let lastCanvasError = null;
let layoutResizeTimer = null;
let chartRedrawTimer = null;
let androidMonitorLandscapeObserverTimerV1092 = null;
let androidMonitorLandscapeObserverV1092 = null;
let androidMonitorLandscapeObservedWidthV1092 = 0;
let heartbeatRetryTimer = null;
let lastMtrHopChartRenderKey = '';
let lastMtrSessionChartRenderKey = '';
let lastHistoryRows = [];
let lastHistoryAnalytics = null;
let lastHistorySnapshot = null;
let lastHistoryWindow = null;
let lastChartGeometry = null;
let lastChartPoints = [];
let lastChartTooltip = null;
let lastMetricTextValues = {};
let lastTimelineAnimationKey = '';
let latencyViewStateLoaded = false;
let latencyViewStateSaveTimer = null;
let latencyViewStateApplying = false;
let lastDetailRenderKey = '';
let lastHistoryFetchKey = '';
let lastHistoryFetchAt = 0;
let historyFetchInFlight = false;
let precisionHistoryRequest=0,precisionHistoryPending=0;
let lastSparklineDrawAt = 0;
let lastLatencyChangeCursor = '';
let lastFullLatencyFetchAt = 0;
let lastSlowCacheFetchAt = 0;
let lastMtrRenderKey = '';
let lastMtrTargetListKey = '';
let lastMonitorRenderAt = 0;
let selectedDestinationIds = new Set();
let rightDockSelectionMode = localStorage.getItem('nocRightDockSelectionMode') === '1';
const RIGHT_DOCK_WIDTH_KEY = 'nocRightDockWidthPx';
const RIGHT_DOCK_WIDTH_DEFAULT = 460;
const RIGHT_DOCK_WIDTH_MIN = 380;
const RIGHT_DOCK_WIDTH_MAX = 620;
let rightDockResizeState = {active:false,startX:0,startWidth:RIGHT_DOCK_WIDTH_DEFAULT};
const SIDEBAR_WIDTH_KEY = 'nocSidebarWidthPx';
const SIDEBAR_WIDTH_DEFAULT = 236;
const SIDEBAR_WIDTH_MIN = 208;
const SIDEBAR_WIDTH_MAX = 340;
let sidebarResizeState = {active:false,startX:0,startWidth:SIDEBAR_WIDTH_DEFAULT};
let uxMode = localStorage.getItem('nocUxMode') || 'base';
let monitorSearchDebounceTimer = null;
let sentinelVirtualState = {items: [], scrollTop: 0, rowHeight: 98, raf: 0};
let latencySideVirtualState = {items: [], scrollTop: 0, rowHeight: 98, raf: 0};

function effectiveRefreshMs(){
  const profile = String(settings.performanceProfile || settings.profile || '').toLowerCase();
  const base = Number(settings.uiRefreshMs || 1000);
  const total = Array.isArray(monitors) ? monitors.length : 0;
  if(profile.includes('realtime')) return Math.max(850, base);
  if(profile.includes('low cpu')) return Math.max(2500, base);
  if(profile.includes('2000+') || total >= 2000) return Math.max(6000, base);
  if(profile.includes('1000+') || total >= 1000) return Math.max(4500, base);
  if(profile.includes('500+') || total >= 500) return Math.max(3200, base);
  if(profile.includes('300+') || total >= 300) return Math.max(2600, base);
  if(profile.includes('200+') || total >= 200) return Math.max(2200, base);
  if(profile.includes('large') || total >= 200) return Math.max(1800, base);
  if(total >= 100) return Math.max(1400, base);
  return Math.max(1200, base);
}
function effectiveHistoryRefreshMs(){
  const profile = String(settings.performanceProfile || settings.profile || '').toLowerCase();
  const total = Array.isArray(monitors) ? monitors.length : 0;
  if(profile.includes('realtime')) return 2400;
  if(profile.includes('low cpu')) return 6500;
  if(profile.includes('2000+') || total >= 2000) return 22000;
  if(profile.includes('1000+') || total >= 1000) return 16000;
  if(profile.includes('500+') || total >= 500) return 11000;
  if(profile.includes('300+') || total >= 300) return 9000;
  if(profile.includes('200+') || total >= 200) return 7000;
  if(profile.includes('large')) return 5600;
  return 4200;
}
function isPerformanceClear(){ return true; }

function prefersReducedMotion(){
  try{ return window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches; }catch{return false;}
}
function graphMotionMode(){
  const saved = localStorage.getItem('nocGraphMotion') || 'off';
  if(saved === 'off' || prefersReducedMotion()) return 'off';
  const profile = String(settings.performanceProfile || settings.profile || '').toLowerCase();
  if(saved === 'reduced' || profile.includes('large scale') || profile.includes('100+') || profile.includes('low cpu')) return 'reduced';
  return 'auto';
}
function shouldAnimateGraph(pointCount=0, target='chart'){
  const mode = graphMotionMode();
  if(mode === 'off' || mode === 'reduced') return false;
  if(target === 'chart' && pointCount > 350) return false;
  if(target === 'status' && pointCount > 120) return false;
  return true;
}
function graphAnimDuration(pointCount=0, target='chart'){
  const mode = graphMotionMode();
  if(mode === 'off' || mode === 'reduced') return 0;
  return target === 'status' ? 180 : 280;
}
function easeOutCubic(x){ x=Math.max(0,Math.min(1,Number(x)||0)); return 1 - Math.pow(1-x, 3); }
function cancelCanvasAnim(canvas){ if(canvas && canvas.__nocAnimFrame){ cancelAnimationFrame(canvas.__nocAnimFrame); canvas.__nocAnimFrame = null; } }
function isCurrentView(...views){ return views.includes(currentView); }
function renderOnlyWhenView(name, views, fn){
  if(!views.includes(currentView)) return null;
  return safeUI(name, fn);
}
function lightweightVirtualLimit(){
  const mobile = document.body.classList.contains('mobile-app-shell') || isMobileViewport();
  const profile = String(settings.performanceProfile || '').toLowerCase();
  if(profile.includes('2000+') || (Array.isArray(monitors) && monitors.length>=2000)) return mobile ? 40 : 90;
  if(profile.includes('1000+') || (Array.isArray(monitors) && monitors.length>=1000)) return mobile ? 50 : 120;
  if(profile.includes('500+') || (Array.isArray(monitors) && monitors.length>=500)) return mobile ? 70 : 160;
  if(profile.includes('300+') || (Array.isArray(monitors) && monitors.length>=300)) return mobile ? 75 : 190;
  if(profile.includes('200+') || (Array.isArray(monitors) && monitors.length>=200)) return mobile ? 80 : 220;
  if(profile.includes('large') || profile.includes('100+')) return mobile ? 70 : 160;
  return mobile ? 90 : 240;
}
function limitForVisibleList(items){
  const limit = lightweightVirtualLimit();
  return Array.isArray(items) && items.length > limit ? items.slice(0, limit) : items;
}
function cleanCanvasState(canvas){
  if(!canvas) return;
  cancelCanvasAnim(canvas);
  const ctx = canvas.getContext && canvas.getContext('2d');
  if(ctx){ try{ ctx.setTransform(1,0,0,1,0,0); ctx.globalAlpha = 1; ctx.shadowBlur = 0; ctx.clearRect(0,0,canvas.width||0,canvas.height||0); }catch(_e){} }
}

function setTextAnimated(id, value){
  const el = typeof id === 'string' ? $('#'+id) : id;
  if(!el) return;
  const v = String(value ?? '-');
  if(el.textContent !== v){
    el.textContent = v;
    if(graphMotionMode() === 'auto'){
      el.classList.remove('metric-updated');
      void el.offsetWidth;
      el.classList.add('metric-updated');
      setTimeout(()=>el.classList.remove('metric-updated'), 420);
    }
  }
}
function syncGraphMotionSelect(){
  const sel = $('#graphMotionMode');
  if(!sel) return;
  sel.value = localStorage.getItem('nocGraphMotion') || 'off';
}

function normalizePeriod(v){
  v = String(v || '').toLowerCase();
  return ['15m','1h','3h','6h','12h','24h','7d','30d'].includes(v)||parsePrecisionRange(v) ? v : '6h';
}
function normalizeGraphMotion(v){
  v = String(v || '').toLowerCase();
  return ['auto','reduced','off'].includes(v) ? v : 'auto';
}
async function loadLatencyViewState(){
  try{
    const st = await api('/api/latency/view-state');
    latencyViewStateApplying = true;
    activeHistoryPeriod = normalizePeriod(st.selectedPeriod || activeHistoryPeriod || '6h');
    selectedMonitor = st.selectedMonitorId || selectedMonitor || '';
    if(st.animationMode){ localStorage.setItem('nocGraphMotion', normalizeGraphMotion(st.animationMode)); }
    const periodSel = $('#historyPeriod'); if(periodSel) setPrecisionPeriod(activeHistoryPeriod);
    syncGraphMotionSelect();
    const adv = $('.latency-advanced'); if(adv) adv.open = !!st.showAdvanced;
    latencyViewStateLoaded = true;
  }catch(e){
    console.warn('Latency view state unavailable', e);
    latencyViewStateLoaded = true;
  }finally{
    latencyViewStateApplying = false;
  }
}
function collectLatencyViewState(){
  return {
    selectedMonitorId: selectedMonitor || '',
    selectedPeriod: normalizePeriod($('#historyPeriod')?.value || activeHistoryPeriod || '6h'),
    animationMode: normalizeGraphMotion(localStorage.getItem('nocGraphMotion') || $('#graphMotionMode')?.value || 'off'),
    showAdvanced: !!$('.latency-advanced')?.open,
    lastOpenedAt: new Date().toISOString()
  };
}
function saveLatencyViewState(immediate=false){
  if (bulkScreenshotBusy) return;
  if(latencyViewStateApplying || !latencyViewStateLoaded) return;
  clearTimeout(latencyViewStateSaveTimer);
  const run = async()=>{
    try{ await post('/api/latency/view-state', collectLatencyViewState()); }catch(e){ console.warn('Latency view state save failed', e); }
  };
  if(immediate) run(); else latencyViewStateSaveTimer = setTimeout(run, 450);
}

function esc(v){return String(v ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));}
function fmtDecimalLocale(value, decimals=1, trim=false){
  const n = Number(value);
  if(!Number.isFinite(n)) return 'N/D';
  let fixed = n.toFixed(decimals);
  if(trim) fixed = fixed.replace(/\.?0+$/, '');
  if((settings.language || 'it') !== 'en') fixed = fixed.replace('.', ',');
  return fixed;
}
function fmtLatencyNumber(v, decimals=1, trim=false){
  const n = Number(v);
  if(v==null || v==='' || !Number.isFinite(n) || n < 0) return 'N/D';
  return fmtDecimalLocale(n, decimals, trim);
}
function formatLatency(v, decimals=1, trim=false){
  const n = fmtLatencyNumber(v, decimals, trim);
  return n === 'N/D' ? 'N/D' : `${n} ms`;
}
function ms(v){return formatLatency(v, 1, false);}
function msTooltip(v){return formatLatency(v, 2, true);}
function firstFinite(...vals){
  for(const v of vals){ const n = Number(v); if(Number.isFinite(n) && n > 0) return n; }
  return 0;
}
function mtrValue(h, field){
  if(!h || Number(h.received??0)<=0 || (field==='jitter' && h.jitterAvailable===false)) return null;
  const exactKey = field + 'MsExact';
  const intKey = field + 'Ms';
  return firstNonNegativeStat(h[exactKey], h[intKey]);
}
function mtrMs(h, field){ return formatLatency(mtrValue(h, field), 1, false); }
function mtrMsRaw(v, exact, available){ return formatLatency(available===false?null:(available===true?firstNonNegativeStat(exact,v):(firstFinite(exact,v)||null)), 1, false); }
function latencyRange(min,max){
  const a = fmtLatencyNumber(min, 1, false), b = fmtLatencyNumber(max, 1, false);
  if(a === 'N/D' && b === 'N/D') return 'N/D';
  return `${a} / ${b} ms`;
}
function fmtNum(v,d=1){ return Number.isFinite(Number(v)) ? fmtDecimalLocale(Number(v), d, false) : '-'; }
function statusLabel(v){ const s=String(v||'UNKNOWN').toUpperCase(); if(s==='UP'||s==='OK') return settings.language==='en'?'Operational':'Operativo'; if(s.includes('HIGH')||s==='WARNING') return settings.language==='en'?'Degraded':'Degradato'; if(s.includes('DNS')) return settings.language==='en'?'DNS error':'Errore DNS'; if(s.includes('TIMEOUT')) return 'Timeout'; if(s.includes('DOWN')) return settings.language==='en'?'Down':'Non raggiungibile'; return s; }
// One lost probe out of 10,000 is 0.01%: with one fixed decimal it was shown as
// 0.0%. Decimals grow only when needed to tell the value from 0 and from 100.
function pctDecimals(v){
  if(!(v > 0 && v < 100)) return 1;
  const margin = Math.min(v, 100 - v);
  return margin >= 0.1 - 1e-9 ? 1 : Math.min(9, Math.ceil(-Math.log10(margin)) + 1);
}
function pct(v){
  const n = Number(v || 0), d = pctDecimals(n);
  const text = fmtDecimalLocale(n, d, false);
  return `${d > 1 ? text.replace(/0+$/, '') : text}%`;
}
// Without sent probes there is no measured loss, not even 0%.
function monitorLoss(m){ return Number(m?.sent || 0) > 0 ? pct(m.lossPercent) : 'N/D'; }
function fmtTime(t){ if(!t || String(t).startsWith('0001-')) return '-'; return new Date(t).toLocaleString(settings.language === 'en' ? 'en-US' : 'it-IT'); }
function t(key){ return i18n[key] || key; }
function toast(msg){ const el=$('#toast'); el.textContent=msg; el.classList.add('show'); setTimeout(()=>el.classList.remove('show'), 2600); }
function authenticatedExportFilename(res, path){
  const disposition = String(res.headers.get('content-disposition') || '');
  let filename = '';
  const utf8 = disposition.match(/filename\*=UTF-8''([^;]+)/i);
  const plain = disposition.match(/filename="?([^";]+)"?/i);
  if(utf8){ try{ filename = decodeURIComponent(utf8[1]); }catch(_e){ filename = utf8[1]; } }
  else if(plain) filename = plain[1];
  filename = String(filename || '').replace(/[\\/:*?"<>|\x00-\x1f]+/g, '_').trim();
  if(filename) return filename;
  const ct = String(res.headers.get('content-type') || '').toLowerCase();
  let ext = '.bin';
  if(ct.includes('text/csv')) ext = '.csv';
  else if(ct.includes('application/json')) ext = '.json';
  else if(ct.includes('markdown')) ext = '.md';
  else if(ct.includes('text/plain')) ext = '.txt';
  const leaf = String(path || '').split('?')[0].split('/').filter(Boolean).pop() || 'export';
  const safeLeaf = leaf.replace(/[^a-z0-9_.-]+/gi, '_').replace(/^\.+/, '') || 'export';
  return `NOC_Atlas_${safeLeaf}_${new Date().toISOString().replace(/[:.]/g,'-')}${ext}`;
}
async function authenticatedDownload(path){
  const res = await fetchWithTimeout(path, {}, 30000);
  if(!res.ok){
    const ct = res.headers.get('content-type') || '';
    let msg = `${res.status} ${res.statusText}`;
    try{ msg = ct.includes('json') ? ((await res.json()).error || msg) : ((await res.text()) || msg); }catch(_e){}
    const err = new Error(msg);
    if(res.status===401){ err.code='TOKEN'; showLoginOverlay(msg); }
    throw err;
  }
  const blob = await res.blob();
  const objectURL = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = objectURL;
  a.download = authenticatedExportFilename(res, path);
  a.rel = 'noopener';
  document.body.appendChild(a);
  a.click();
  setTimeout(()=>{ URL.revokeObjectURL(objectURL); a.remove(); }, 5000);
}
function setAuthenticatedDownloadLink(el, path){
  if(!el) return;
  el.setAttribute('href', path);
  el.dataset.authDownload = path;
  el.rel = 'noopener';
}
function authenticatedDownloadAttrs(path){
  const safe = esc(path);
  return `href="${safe}" data-auth-download="${safe}" rel="noopener"`;
}

function syncDestinationExportLinks(){
  $$('.export-link[data-href], .destination-export-link').forEach(link=>{
    const base = link.dataset.href || link.getAttribute('href') || '';
    if(!base) return;
    setAuthenticatedDownloadLink(link, base);
  });
}
function refreshDestinationActionBindings(){
  const pageHistory=$('#destPageDeleteHistory'); const legacyHistory=$('#deleteHistoryOnRemove');
  if(pageHistory && legacyHistory) legacyHistory.checked = pageHistory.checked;
  if(selectedDestinationIds && selectedDestinationIds.size){
    const liveIds = new Set((monitors||[]).map(m=>m.id));
    Array.from(selectedDestinationIds).forEach(id=>{ if(!liveIds.has(id)) selectedDestinationIds.delete(id); });
  }
  syncDestinationExportLinks();
  syncDestinationSelectionUI();
  syncTargetSuspensionControls();
}

function computeLocalTargetSuspensionStatus(){
  const list = Array.isArray(monitors) ? monitors : [];
  const enabled = list.filter(m=>m.enabled !== false);
  const running = enabled.filter(m=>m.running).length;
  return {
    ok:true,
    active: !!targetSuspensionCache?.active,
    state: targetSuspensionCache?.state || (enabled.length === 0 ? 'empty' : running === 0 ? 'paused' : 'active'),
    totalTargets: list.length,
    enabledTargets: enabled.length,
    runningTargets: running,
    pausedTargets: enabled.length - running,
    rememberedTargets: Number(targetSuspensionCache?.rememberedTargets || 0),
    message: targetSuspensionCache?.message || (running > 0 ? 'Monitoraggio destinazioni attivo' : 'Destinazioni abilitate ma non programmate')
  };
}
function syncTargetSuspensionControls(){
  const stateEl=$('#destTargetSuspensionState');
  const schedulerEl=$('#destTargetSuspensionScheduler');
  const countEl=$('#destTargetSuspensionCount');
  const hintEl=$('#destTargetSuspensionHint');
  const stopBtn=$('#destSuspendTargetsBtn');
  const startBtn=$('#destResumeTargetsBtn');
  if(!stateEl && !schedulerEl && !stopBtn && !startBtn) return;
  const st = Object.assign({}, computeLocalTargetSuspensionStatus(), targetSuspensionCache || {});
  const state = String(st.state || '').toLowerCase();
  const running = Number(st.runningTargets || 0);
  const enabled = Number(st.enabledTargets || 0);
  const paused = Number(st.pausedTargets || Math.max(0, enabled - running));
  const remembered = Number(st.rememberedTargets || 0);
  const active = !!st.active || state === 'suspended';
  const label = active ? 'In pausa manuale' : (running > 0 ? 'Attivo' : (enabled > 0 ? 'In pausa' : 'Nessun target'));
  const scheduler = running > 0 ? 'Operativo' : (enabled > 0 ? 'Sospeso' : 'N/D');
  if(stateEl){ stateEl.textContent = label; stateEl.className = active ? 'state-paused' : (running > 0 ? 'state-active' : 'state-idle'); }
  if(schedulerEl){ schedulerEl.textContent = scheduler; schedulerEl.className = running > 0 ? 'state-active' : 'state-idle'; }
  if(countEl) countEl.textContent = `${running}/${enabled} running`;
  if(hintEl) hintEl.textContent = st.message || (active ? `${remembered || paused} destinazioni sospese manualmente` : 'Sospende solo le destinazioni attualmente running, senza cancellare storico o grafici.');
  if(stopBtn){ stopBtn.disabled = enabled <= 0 || running <= 0; stopBtn.classList.toggle('disabled', stopBtn.disabled); }
  if(startBtn){ startBtn.disabled = !active && remembered <= 0; startBtn.classList.toggle('disabled', startBtn.disabled); }
}
async function loadTargetSuspensionState(){
  try{
    targetSuspensionCache = await api('/api/targets/suspension/state', {timeoutMs:3500});
    syncTargetSuspensionControls();
    return targetSuspensionCache;
  }catch(e){
    console.warn('Target suspension state non disponibile', e);
    syncTargetSuspensionControls();
    return null;
  }
}
async function suspendAllDestinations(){
  const stopBtn=$('#destSuspendTargetsBtn');
  const startBtn=$('#destResumeTargetsBtn');
  try{
    if(stopBtn) stopBtn.disabled = true;
    targetSuspensionCache = await post('/api/targets/suspension/suspend-all');
    toast(targetSuspensionCache?.message || 'Monitoraggio destinazioni sospeso');
    await refreshAll();
  }catch(e){ toast(e.message || 'Errore sospensione monitoraggio'); }
  finally{ syncTargetSuspensionControls(); if(startBtn) startBtn.disabled = false; }
}
async function resumeSuspendedDestinations(){
  const stopBtn=$('#destSuspendTargetsBtn');
  const startBtn=$('#destResumeTargetsBtn');
  try{
    if(startBtn) startBtn.disabled = true;
    targetSuspensionCache = await post('/api/targets/suspension/resume');
    toast(targetSuspensionCache?.message || 'Monitoraggio destinazioni ripreso');
    await refreshAll();
  }catch(e){ toast(e.message || 'Errore ripresa monitoraggio'); }
  finally{ syncTargetSuspensionControls(); if(stopBtn) stopBtn.disabled = false; }
}
function sleep(ms){return new Promise(r=>setTimeout(r,ms));}
function normalizeBackendState(state){
  return String(state || 'unknown').toLowerCase().trim() || 'unknown';
}
function backendStateLabel(state){
  const s = normalizeBackendState(state);
  if(s === 'online' || s === 'running') return 'RUNNING';
  if(s === 'slow' || s === 'warning' || s === 'reconnecting') return 'SLOW';
  if(s === 'token' || s === 'auth' || s === 'forbidden' || s === 'login') return 'AUTH';
  if(s === 'offline' || s === 'backend-error' || s === 'unreachable') return 'OFFLINE';
  if(s === 'error') return 'ERROR';
  return 'CHECKING';
}
function backendStateMessage(state){
  const s = normalizeBackendState(state);
  if(s === 'online' || s === 'running') return t('backendOnline');
  if(s === 'slow' || s === 'warning' || s === 'reconnecting') return t('backendSlow');
  if(s === 'token' || s === 'auth' || s === 'forbidden' || s === 'login') return 'Login richiesto';
  if(s === 'unknown') return 'Verifica backend in corso';
  return t('backendUnreachable');
}
function backendStateChipClass(state){
  const s = normalizeBackendState(state);
  if(s === 'online' || s === 'running') return 'is-running';
  if(s === 'slow' || s === 'warning' || s === 'reconnecting') return 'is-slow';
  if(s === 'token' || s === 'auth' || s === 'forbidden' || s === 'login') return 'is-auth';
  if(s === 'offline' || s === 'backend-error' || s === 'unreachable') return 'is-offline';
  if(s === 'error') return 'is-error';
  return 'is-unknown';
}
function setBackendState(state,msg){
  const s = normalizeBackendState(state);
  const label = backendStateLabel(s);
  backendStatus.state=s;
  const el=$('#serverState');
  if(el){ el.textContent=msg||label; el.className='backend-'+s; }
  const pulse=$('.pulse');
  if(pulse){ pulse.className='pulse '+s; }
  const chip=$('.engine-chip');
  if(chip){
    const targetClass=backendStateChipClass(s);
    for(const cls of ['is-running','is-slow','is-offline','is-error','is-auth','is-unknown']){
      if(chip.classList.contains(cls)!==(cls===targetClass)) chip.classList.toggle(cls,cls===targetClass);
    }
    chip.dataset.engineState=s;
    chip.title=msg||label;
    chip.setAttribute('aria-label', `Engine Status: ${label}${msg ? ' - ' + msg : ''}`);
  }
  const top=$('#topServerState');
  if(top){ top.textContent = label; top.className='top-server-state top-server-'+s; }
  const tp=$('#topPulse');
  if(tp){ tp.className='top-pulse '+s; }
}
function classifyApiError(e){ if(e.name==='AbortError') return 'Timeout API: il backend sta rispondendo troppo lentamente'; if(e.code==='TOKEN') return 'Login richiesto: usare il token locale o accedere alla dashboard'; if(String(e.message||'').includes('Failed to fetch')) return `Server non raggiungibile su ${location.origin}: verificare bind, porta e firewall`; return e.message || 'Errore API: controllare i log debug'; }
async function fetchWithTimeout(url, opts={}, timeoutMs=3000){ const ctrl=new AbortController(); const timer=setTimeout(()=>ctrl.abort(), timeoutMs); try{ return await fetch(url, Object.assign({},opts,{signal:ctrl.signal})); } finally{ clearTimeout(timer); } }

// Writes persist to disk before answering: with hundreds of monitors or a slow
// disk they can exceed the read timeout although the backend completes them.
function apiWriteTimeoutMs(path){
  if(path.includes('/graphs/reset') || path.includes('/import') || path.includes('delete-batch')) return 120000;
  return 20000;
}
async function api(path, opts={}){
  const headers = Object.assign({}, opts.headers || {});
  if(opts.body && !headers['Content-Type']) headers['Content-Type']='application/json';
  let timeout = opts.timeoutMs || (path.includes('/screenshots') ? 60000 : path.includes('/export') ? 30000 : path.includes('/health') ? 2200 : opts.method==='POST' ? apiWriteTimeoutMs(path) : 3500);
  // Normal API/export requests authenticate only through the HttpOnly session
  // cookie. X-NOC-Token is reserved exclusively for the one-time bootstrap call.
  const res = await fetchWithTimeout(path, Object.assign({}, opts, {headers}), timeout);
  backendStatus.httpStatus = res.status;
  const ct = res.headers.get('content-type') || '';
  if(!res.ok){
    let msg = `${res.status} ${res.statusText}`;
    try { if(ct.includes('json')) msg = (await res.json()).error || msg; else msg = await res.text(); } catch {}
    const err = new Error(msg); if(res.status===401){ err.code='TOKEN'; showLoginOverlay(msg); } if(res.status===403) err.code='FORBIDDEN'; throw err;
  }
  if(ct.includes('application/json')) return res.json();
  return res.text();
}
function post(path, body={}){ return api(path, {method:'POST', body: JSON.stringify(body)}); }

async function bootstrapTokenSession(){
  if(!token) return false;
  try{
    const res = await fetchWithTimeout('/api/auth/bootstrap', {method:'POST', headers:{'X-NOC-Token': token}}, 4000);
    if(!res.ok){
      token = '';
      sessionStorage.removeItem('nocToken');
      return false;
    }
    const data = await res.json();
    authState = {authenticated:true, role:data.role || 'admin', expiresAt:data.expiresAt || ''};
    // After the one-time bootstrap exchange, keep the bearer token out of
    // JavaScript storage and use the HttpOnly noc_session cookie instead.
    token = '';
    sessionStorage.removeItem('nocToken');
    return true;
  }catch(e){
    token = '';
    sessionStorage.removeItem('nocToken');
    console.warn('Token bootstrap session unavailable; login richiesto', e);
    return false;
  }
}
async function apiSoft(path, fallback, opts={}){
  try{ return await api(path, opts); }
  catch(e){
    console.warn('API soft failure', path, e);
    backendStatus.lastError = classifyApiError(e);
    return fallback;
  }
}

function showLoginOverlay(msg){
  if(token) return;
  const el=$('#loginOverlay'); if(!el) return;
  el.classList.remove('hidden');
  if($('#loginMsg')) $('#loginMsg').textContent = msg || 'Login richiesto';
}
function hideLoginOverlay(){ $('#loginOverlay')?.classList.add('hidden'); }
async function loginDashboard(){
  const role=$('#loginRole')?.value || 'admin';
  const password=$('#loginPassword')?.value || '';
  try{
    const res = await fetch('/api/auth/login', {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify({role,password})});
    if(!res.ok){ let msg='Login non riuscito'; try{ msg=(await res.json()).error||msg; }catch{} throw new Error(msg); }
    authState = await res.json();
    hideLoginOverlay();
    toast('Login OK');
    await loadSettings();
    await refreshAll();
  }catch(e){ if($('#loginMsg')) $('#loginMsg').textContent=e.message||String(e); }
}
async function loadDashboardAccessInfo(){
  try{
    dashboardAccessInfo = await api('/api/dashboard/access');
    renderDashboardAccessInfo();
  }catch(e){ console.warn('dashboard access info failed', e); }
}
function renderDashboardAccessInfo(){
  const el=$('#dashboardAccessInfo'); if(!el || !dashboardAccessInfo) return;
  const info = dashboardAccessInfo || {};
  const mode = info.mode || settings.dashboardAccessMode || 'local';
  const bind = info.bindIp || settings.dashboardBindIp || '127.0.0.1';
  const httpsPort = info.httpsPort || info.port || settings.dashboardHttpsPort || 55281;
  const httpsLocalUrl = info.httpsLocalUrl || info.localUrl || `https://127.0.0.1:${httpsPort}/`;
  const httpsLanUrl = info.httpsLanUrl || info.lanUrl || '';
  const primaryLocalUrl = info.primaryLocalUrl || httpsLocalUrl;
  const primaryLanUrl = info.primaryLanUrl || httpsLanUrl;
  const lines = [];
  lines.push(`Modalità accesso: ${mode}`);
  lines.push('Protocollo: HTTPS obbligatorio');
  lines.push(`Bind rete: ${bind}`);
  lines.push(`Accesso principale locale: ${primaryLocalUrl || 'non disponibile'}`);
  lines.push(`Accesso principale LAN/VPN: ${primaryLanUrl || (mode==='local' ? 'solo locale' : 'non disponibile')}`);
  lines.push('');
  lines.push('HTTP: non supportato · nessun listener plaintext locale/LAN/VPN');
  lines.push(`HTTPS porta effettiva: ${httpsPort || 'non avviata'}`);
  lines.push(`HTTPS locale PC: ${httpsLocalUrl || 'non disponibile'}`);
  lines.push(`HTTPS LAN/VPN: ${httpsLanUrl || (mode==='local' ? 'solo locale' : 'non disponibile')}`);
  lines.push(`TLS: ${info.tlsCertificateMode || 'automatic-local'}`);
  lines.push('');
  lines.push('Tailscale: usare direttamente l’HTTPS nativo di NOC Atlas tramite IP Tailscale o MagicDNS sulla porta HTTPS configurata.');
  lines.push('Nessun backend HTTP viene avviato per Tailscale Serve o recovery.');
  lines.push('Non usare Funnel se vuoi mantenere la dashboard accessibile solo nel tailnet.');
  lines.push('');
  lines.push('Nota importante: 0.0.0.0 è solo il bind tecnico del server HTTPS sulle interfacce locali/VPN.');
  lines.push('Dopo cambio modalità accesso, bind, porta HTTPS o certificato serve riavviare il programma.');
  if(info.adminPasswordSet === false && mode !== 'local') lines.push('ATTENZIONE: password Admin non configurata. La LAN non viene abilitata.');
  el.textContent = lines.join('\n');
  const qr = $('#lanQrCanvas');
  if(qr){
    const value = primaryLanUrl || primaryLocalUrl || location.origin;
    try{
      if(window.NOCQRCode && value) window.NOCQRCode.draw(value, qr, {size:196});
      else qr.classList.add('hidden');
    }catch(err){ console.warn('QR locale non disponibile', err); qr.classList.add('hidden'); }
  }
}
function syncDashboardAccessFields(changed){
  const modeEl = $('#setDashboardAccessMode');
  const bindEl = $('#setDashboardBindIp');
  if(!modeEl || !bindEl) return;
  if(changed === 'mode'){
    if(modeEl.value === 'local') bindEl.value = '127.0.0.1';
    if(modeEl.value === 'lan' || modeEl.value === 'remote') bindEl.value = '0.0.0.0';
  }
  if(changed === 'bind'){
    if(bindEl.value === '127.0.0.1') modeEl.value = 'local';
    if(bindEl.value === '0.0.0.0' && modeEl.value === 'local') modeEl.value = 'lan';
  }
  if($('#setDashboardHttpsPort')) $('#setDashboardHttpsPort').disabled = false;
  if($('#setDashboardTlsCertFile')) $('#setDashboardTlsCertFile').disabled = false;
  if($('#setDashboardTlsKeyFile')) $('#setDashboardTlsKeyFile').disabled = false;
}

function copyText(v){ return navigator.clipboard.writeText(v).then(()=>toast('Copiato')).catch(()=>toast(v)); }

function applyI18n(){
  document.documentElement.lang = settings.language || 'it';
  $$('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
  $$('[data-i18n-placeholder]').forEach(el => { el.placeholder = t(el.dataset.i18nPlaceholder); });
  setBackendState(backendStatus.state || 'unknown', backendStateMessage(backendStatus.state));
}
async function loadI18n(lang){
  try{ i18n = await api(`/api/i18n/${lang || 'it'}`); } catch { i18n = {}; }
  applyI18n();
}

function badge(status){
  const s = String(status || 'UNKNOWN').toUpperCase();
  return `<span class="badge ${esc(s.replace(/\s+/g,'_'))}">${esc(s)}</span>`;
}
function statusScore(status){
  const s=String(status||'').toUpperCase();
  if(s==='UP'||s==='OK') return 0;
  if(s.includes('HIGH')||s==='WARNING') return 1;
  if(s.includes('TIMEOUT')||s.includes('LOSS')||s.includes('DNS')) return 2;
  if(s.includes('DOWN')||s.includes('UNREACHABLE')) return 3;
  return 9;
}


function preferredMonitorView(){
  const v = ($('#monitorView')?.value || settings.monitorView || 'standard').toLowerCase();
  return ['card','standard','advanced','compact'].includes(v) ? v : 'standard';
}
function lostPackets(m){ return Math.max(0, Number(m.sent||0) - Number(m.received||0)); }
function ipFamilyText(m){ return String(m.ipFamily || m.mode || 'auto').toUpperCase(); }
function monitorActions(m){
  return `<div class="actions"><button class="btn mini ghost" onclick="selectMonitor('${esc(m.id)}')">${t('details')}</button><button class="btn mini success" onclick="startMonitor('${esc(m.id)}')">${t('start')}</button><button class="btn mini danger" onclick="stopMonitor('${esc(m.id)}')">${t('stop')}</button><button class="btn mini ghost" onclick="resetMonitor('${esc(m.id)}')">${t('reset')}</button><button class="btn mini ghost" onclick="duplicateMonitor('${esc(m.id)}')">Dup</button><button class="btn mini danger" onclick="deleteMonitor('${esc(m.id)}')">Del</button></div>`;
}
function monitorTable(headers, rows, opts={}){
  const cls = opts.advanced ? ' advanced-table' : opts.compact ? ' compact-table' : ' standard-table';
  return `<div class="table-view-hint"><span class="badge cyan">${esc(opts.title||'')}</span><small class="muted">${esc(opts.hint||'')}</small></div><div class="table-wrap tall${cls}"><table><thead><tr>${headers.map(h=>`<th>${h}</th>`).join('')}</tr></thead><tbody>${rows || `<tr><td colspan="${headers.length}">${t('noMonitor')}</td></tr>`}</tbody></table></div>`;
}
function standardMonitorTable(list){
  const headers = ['Nome','Host/IP','Stato','Latenza','Min','Avg','Max','Jitter','Packet loss','Uptime RAM ≤24h','Intervallo','Ultimo controllo','Prossimo controllo','Azioni'];
  const rows = (list||[]).map(m=>`<tr data-id="${esc(m.id)}"><td><strong>${esc(m.name)}</strong><br><small class="muted">${esc(m.group||'-')} · ${esc(m.tags||'-')}</small></td><td>${esc(m.resolvedIp || m.host || '-')}<br><small class="muted">${esc(m.host||'')}</small></td><td>${badge(m.state)}</td><td><b>${monitorLatencyDisplay(m,'current')}</b></td><td>${monitorLatencyDisplay(m,'min')}</td><td>${monitorLatencyDisplay(m,'avg')}</td><td>${monitorLatencyDisplay(m,'max')}</td><td>${monitorJitterDisplay(m,'current')}</td><td>${monitorLoss(m)}</td><td>${m.uptime24hAvailable?pct(m.uptime24h):'N/D'}</td><td><span class="interval-chip">${formatInterval(m.effectiveIntervalSec||Math.round((m.intervalMs||0)/1000)||settings.defaultLatencyIntervalSec||5)}</span></td><td>${fmtTime(m.lastCheck)}</td><td>${fmtTime(m.nextCheck)}</td><td>${monitorActions(m)}</td></tr>`).join('');
  return monitorTable(headers, rows, {title:'Tabella Standard', hint:'Dati principali visibili senza aprire ogni dettaglio.'});
}
function advancedMonitorTable(list){
  const headers = ['Nome','Host','IP risolto','Famiglia IP','Stato','Attuale','Min','Avg','Max','Media RAM ≤5m','Media RAM ≤1h','Media RAM ≤6h','Jitter att.','Jitter medio','Jitter max','Loss att.','Loss RAM ≤24h','Sent','Recv','Lost','Timeout','DNS err','Uptime RAM ≤24h','Uptime RAM ≤7d','Uptime RAM ≤30d','Intervallo','Ultimo controllo','Prossimo controllo','Ultimo errore','Health','Gruppo','Tag','Azioni'];
  const rows = (list||[]).map(m=>`<tr data-id="${esc(m.id)}"><td><strong>${esc(m.name)}</strong></td><td>${esc(m.host||'-')}</td><td>${esc(m.resolvedIp||'-')}</td><td>${esc(ipFamilyText(m))}</td><td>${badge(m.state)}</td><td><b>${monitorLatencyDisplay(m,'current')}</b></td><td>${monitorLatencyDisplay(m,'min')}</td><td>${monitorLatencyDisplay(m,'avg')}</td><td>${monitorLatencyDisplay(m,'max')}</td><td>${ms(windowLatencyValue(m,"5Min"))}</td><td>${ms(windowLatencyValue(m,"1Hour"))}</td><td>${ms(windowLatencyValue(m,"6Hour"))}</td><td>${monitorJitterDisplay(m,'current')}</td><td>${monitorJitterDisplay(m,'avg')}</td><td>${monitorJitterDisplay(m,'max')}</td><td>${monitorLoss(m)}</td><td>${snapshotWindowLoss(m,'loss24Hour')}</td><td>${Number(m.sent||0)}</td><td>${Number(m.received||0)}</td><td>${lostPackets(m)}</td><td>${Number(m.timeoutCount||0)}</td><td>${Number(m.dnsErrorCount||0)}</td><td>${m.uptime24hAvailable?pct(m.uptime24h):'N/D'}</td><td>${m.uptime7dAvailable?pct(m.uptime7d):'N/D'}</td><td>${m.uptime30dAvailable?pct(m.uptime30d):'N/D'}</td><td><span class="interval-chip">${formatInterval(m.effectiveIntervalSec||Math.round((m.intervalMs||0)/1000)||settings.defaultLatencyIntervalSec||5)}</span></td><td>${fmtTime(m.lastCheck)}</td><td>${fmtTime(m.nextCheck)}</td><td>${esc(m.lastError||'-')}</td><td><span class="score-pill ${Number(m.healthScore||0)>=75?'ok':Number(m.healthScore||0)>=50?'warn':'bad'}">${m.healthScore ?? '-'} / 100</span></td><td>${esc(m.group||'-')}</td><td>${esc(m.tags||'-')}</td><td>${monitorActions(m)}</td></tr>`).join('');
  return monitorTable(headers, rows, {advanced:true, title:'Tabella Advanced', hint:'Tutti i dati tecnici disponibili. Scorri orizzontalmente se necessario.'});
}
function compactMonitorTable(list){
  const headers = ['Nome','Stato','Latenza','Loss','Uptime','Ultimo controllo'];
  const rows = (list||[]).map(m=>`<tr data-id="${esc(m.id)}" onclick="selectMonitor('${esc(m.id)}')"><td><strong>${esc(m.name)}</strong><br><small class="muted">${esc(m.host||'-')}</small></td><td>${badge(m.state)}</td><td>${monitorLatencyDisplay(m,'current')}</td><td>${monitorLoss(m)}</td><td>${m.uptime24hAvailable?pct(m.uptime24h):'N/D'}</td><td>${fmtTime(m.lastCheck)}</td></tr>`).join('');
  return monitorTable(headers, rows, {compact:true, title:'Compact', hint:'Vista densa per molti monitor.'});
}

const INTERVAL_PRESETS = [1,2,5,10,20,30,60,120,300];
function clampIntervalSec(v){ v=Number(v||5); if(!Number.isFinite(v)) v=5; return Math.max(1, Math.min(3600, Math.round(v))); }
function presetFor(sec){ sec=clampIntervalSec(sec); return INTERVAL_PRESETS.includes(sec) ? String(sec) : 'custom'; }
function setIntervalControls(prefix, sec){
  sec = clampIntervalSec(sec);
  const sel = $(`#${prefix}Preset`); const custom = $(`#${prefix}Custom`);
  if(!sel || !custom) return;
  sel.value = presetFor(sec);
  custom.value = sec;
  custom.classList.toggle('hidden', sel.value !== 'custom');
}
function getIntervalControls(prefix, fallback=5){
  const sel = $(`#${prefix}Preset`); const custom = $(`#${prefix}Custom`);
  if(!sel) return clampIntervalSec(fallback);
  if(sel.value === 'custom') return clampIntervalSec(custom?.value || fallback);
  return clampIntervalSec(sel.value || fallback);
}
function formatInterval(sec){ sec=clampIntervalSec(sec); const m=Math.floor(sec/60), s=sec%60; return m===0 ? `${s}s` : s===0 ? `${m}m` : `${m}m ${s}s`; }
function profileDefaults(profile){
  const p = String(profile || 'Balanced');
  if(p === 'Realtime') return {interval:1, refresh:300, graph:500, maxPing:64, maxMtr:4, hint:'Realtime · 1s · CPU maggiore'};
  if(p === 'Performance') return {interval:10, refresh:1000, graph:180, maxPing:24, maxMtr:3, hint:'Performance Clear · 10s · redraw ridotto'};
  if(p === 'Low CPU') return {interval:30, refresh:1800, graph:120, maxPing:12, maxMtr:2, hint:'Low CPU · 30s · sparkline ridotte'};
  if(p === 'Large Scale / 2000+ Targets' || p === 'Large Scale / 2000+ IP') return {interval:30, refresh:6000, graph:100, maxPing:128, maxMtr:1, hint:'Large Scale 2000+ · 30s · scheduler distribuito · 128 ping concorrenti · WinMTR protetto'};
  if(p === 'Large Scale / 1000+ Targets' || p === 'Large Scale / 1000+ IP') return {interval:30, refresh:4500, graph:100, maxPing:64, maxMtr:1, hint:'Large Scale 1000+ · 30s · scheduler distribuito · 64 ping concorrenti · WinMTR protetto'};
  if(p === 'Large Scale / 500+ Targets' || p === 'Large Scale / 500+ IP') return {interval:30, refresh:3200, graph:120, maxPing:32, maxMtr:1, hint:'Large Scale 500+ · Central Paced Scheduler · WinMTR protetto'};
  if(p === 'Large Scale / 300+ Targets' || p === 'Large Scale / 300+ IP') return {interval:30, refresh:3000, graph:150, maxPing:32, maxMtr:1, hint:'Large Scale 300+ · 30s · Central Paced Scheduler · WinMTR protetto'};
  if(p === 'Large Scale / 200+ Targets' || p === 'Large Scale / 200+ IP') return {interval:20, refresh:2200, graph:180, maxPing:32, maxMtr:2, hint:'Large Scale 200+ · scheduler distribuito · redraw adattivo'};
  if(p === 'Large Scale / 100+ IP' || p === 'Large Scale') return {interval:20, refresh:1000, graph:160, maxPing:20, maxMtr:2, hint:'Large Scale · 20/30s · ottimizzato per 100+ IP'};
  if(p === 'Custom') return {interval:getIntervalControls('setDefaultInterval', settings.defaultLatencyIntervalSec || 5), refresh:Number($('#setRefresh')?.value || settings.uiRefreshMs || 1000), graph:Number($('#setGraphPoints')?.value || settings.graphPoints || 220), maxPing:Number($('#setMaxPing')?.value || settings.maxConcurrentPings || 24), maxMtr:Number($('#setMaxMtr')?.value || settings.maxConcurrentMtr || 3), hint:'Custom · valori manuali salvati senza reset automatico'};
  return {interval:5, refresh:1000, graph:220, maxPing:24, maxMtr:3, hint:'Balanced Clear · 5s · UI più fluida'};
}
function syncIntervalVisibility(){
  ['setDefaultInterval','monInterval'].forEach(prefix=>{
    const sel=$(`#${prefix}Preset`), custom=$(`#${prefix}Custom`);
    if(sel && custom) custom.classList.toggle('hidden', sel.value !== 'custom');
  });
  const monGlobal = $('#monIntervalPreset')?.value === 'global';
  const hiddenCheck = $('#monUseGlobalInterval'); if(hiddenCheck) hiddenCheck.checked = monGlobal;
}
function tunePerformanceUI(profile){
  const d = profileDefaults(profile);
  $('#profileHint') && ($('#profileHint').textContent = d.hint);
}
function markPerformanceCustom(){
  const sel = $('#setProfile');
  if(!sel || sel.value === 'Custom') return;
  sel.value = 'Custom';
  tunePerformanceUI('Custom');
}

function normalizeUiTheme(v){
  v = String(v || '').toLowerCase();
  return ['light','dark','hybrid','deepblue','auto'].includes(v) ? v : 'hybrid';
}
function resolvedUiTheme(v){
  v = normalizeUiTheme(v);
  if(v === 'auto'){
    try { return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'; } catch { return 'hybrid'; }
  }
  return v;
}
function normalizeLayoutMode(mode){
  return mode === 'Compact' ? 'Compact' : 'Comfortable';
}
function layoutClass(mode){
  return normalizeLayoutMode(mode) === 'Compact' ? 'compact' : 'comfort';
}
function normalizeSidebarMode(v){
  v = String(v || '').toLowerCase();
  return ['expanded','compact','hidden'].includes(v) ? v : 'expanded';
}
function currentSidebarMode(){
  return normalizeSidebarMode(localStorage.getItem('nocSidebarMode') || settings.sidebarMode || 'expanded');
}
function nextSidebarMode(mode){
  mode = normalizeSidebarMode(mode);
  return mode === 'expanded' ? 'compact' : mode === 'compact' ? 'hidden' : 'expanded';
}
function clampSidebarWidth(width){
  const n = Number(width);
  if(!Number.isFinite(n)) return SIDEBAR_WIDTH_DEFAULT;
  return Math.max(SIDEBAR_WIDTH_MIN, Math.min(SIDEBAR_WIDTH_MAX, Math.round(n)));
}
function currentSidebarWidth(){
  return clampSidebarWidth(localStorage.getItem(SIDEBAR_WIDTH_KEY) || settings.sidebarWidthPx || SIDEBAR_WIDTH_DEFAULT);
}
function sidebarCurrentWidthForMode(mode=currentSidebarMode(), expandedWidth=currentSidebarWidth()){
  mode = normalizeSidebarMode(mode);
  if(mode === 'expanded') return clampSidebarWidth(expandedWidth);
  if(mode === 'compact') return SIDEBAR_WIDTH_COMPACT;
  return 0;
}
const SIDEBAR_WIDTH_COMPACT = 86;
function applySidebarWidth(width=currentSidebarWidth(), persist=false){
  const safe = clampSidebarWidth(width);
  document.documentElement.style.setProperty('--noc-sidebar-user-width', `${safe}px`);
  document.documentElement.style.setProperty('--noc-sidebar-current-width', `${sidebarCurrentWidthForMode(currentSidebarMode(), safe)}px`);
  settings.sidebarWidthPx = safe;
  const side = $('#sidebar');
  if(side) side.dataset.sidebarWidth = String(safe);
  const input = $('#setSidebarWidth');
  if(input && String(input.value) !== String(safe)) input.value = String(safe);
  const handle = $('#sidebarResizer');
  if(handle){
    handle.setAttribute('aria-valuemin', String(SIDEBAR_WIDTH_MIN));
    handle.setAttribute('aria-valuemax', String(SIDEBAR_WIDTH_MAX));
    handle.setAttribute('aria-valuenow', String(safe));
  }
  if(persist) localStorage.setItem(SIDEBAR_WIDTH_KEY, String(safe));
}
function resetSidebarWidth(){
  localStorage.removeItem(SIDEBAR_WIDTH_KEY);
  applySidebarWidth(SIDEBAR_WIDTH_DEFAULT, true);
  redrawLatencyChartAfterLayoutChange('sidebar-width-reset');
  toast('Larghezza sidebar ripristinata');
}
function updateSidebarUi(mode=currentSidebarMode()){
  mode = normalizeSidebarMode(mode);
  const side = $('#sidebar');
  const btns = ['collapseBtn','sideToggleBtn'].map(id=>$('#'+id)).filter(Boolean);
  if(side){
    side.dataset.sidebarMode = mode;
    side.classList.toggle('collapsed', mode === 'compact');
    side.classList.toggle('hidden-mode', mode === 'hidden');
    side.setAttribute('aria-hidden', mode === 'hidden' ? 'true' : 'false');
  }
  applySidebarWidth(currentSidebarWidth(), false);
  document.documentElement.style.setProperty('--noc-sidebar-current-width', `${sidebarCurrentWidthForMode(mode)}px`);
  const labels = {expanded:'Sidebar completa regolabile', compact:'Sidebar compatta solo icone', hidden:'Sidebar nascosta'};
  const icons = {expanded:'⇤', compact:'⇥', hidden:'☰'};
  if($('#setSidebarMode')) $('#setSidebarMode').value = mode;
  btns.forEach(btn=>{
    btn.dataset.sidebarMode = mode;
    btn.setAttribute('aria-label', labels[mode]);
    btn.title = labels[mode] + ' · Ctrl+B';
    if(btn.id === 'sideToggleBtn') btn.textContent = icons[mode];
  });
}
function setSidebarMode(mode, persist=true){
  mode = normalizeSidebarMode(mode);
  if(persist){
    localStorage.setItem('nocSidebarMode', mode);
    settings.sidebarMode = mode;
  }
  applyShellClasses();
  updateSidebarUi(mode);
  redrawLatencyChartAfterLayoutChange('sidebar');
}
function cycleSidebarMode(){ setSidebarMode(nextSidebarMode(currentSidebarMode())); }
function toggleSidebarHidden(){
  const mode = currentSidebarMode();
  setSidebarMode(mode === 'hidden' ? 'expanded' : 'hidden');
}
function initSidebarResize(){
  applySidebarWidth(currentSidebarWidth(), false);
  const handle = $('#sidebarResizer');
  const side = $('#sidebar');
  if(!handle || !side || handle.dataset.bound === '1') return;
  handle.dataset.bound = '1';
  handle.tabIndex = 0;
  const finish = ()=>{
    if(!sidebarResizeState.active) return;
    sidebarResizeState.active = false;
    document.body.classList.remove('sidebar-resizing');
    applySidebarWidth(currentSidebarWidth(), true);
    redrawLatencyChartAfterLayoutChange('sidebar-resize-end');
  };
  const move = (clientX)=>{
    if(!sidebarResizeState.active) return;
    const delta = clientX - sidebarResizeState.startX;
    const next = clampSidebarWidth(sidebarResizeState.startWidth + delta);
    document.documentElement.style.setProperty('--noc-sidebar-user-width', `${next}px`);
    document.documentElement.style.setProperty('--noc-sidebar-current-width', `${next}px`);
    localStorage.setItem(SIDEBAR_WIDTH_KEY, String(next));
    settings.sidebarWidthPx = next;
    const input = $('#setSidebarWidth');
    if(input) input.value = String(next);
    handle.setAttribute('aria-valuenow', String(next));
    redrawLatencyChartAfterLayoutChange('sidebar-resize-live', 90);
  };
  handle.addEventListener('pointerdown', (ev)=>{
    if(window.innerWidth <= 1020 || currentSidebarMode() !== 'expanded') return;
    ev.preventDefault();
    sidebarResizeState.active = true;
    sidebarResizeState.startX = ev.clientX;
    sidebarResizeState.startWidth = currentSidebarWidth();
    document.body.classList.add('sidebar-resizing');
    try{ handle.setPointerCapture(ev.pointerId); }catch{}
  });
  handle.addEventListener('pointermove', (ev)=>move(ev.clientX));
  handle.addEventListener('pointerup', finish);
  handle.addEventListener('pointercancel', finish);
  handle.addEventListener('dblclick', (ev)=>{ ev.preventDefault(); resetSidebarWidth(); });
  handle.addEventListener('keydown', (ev)=>{
    const key = ev.key;
    if(key === 'Enter' || key === ' '){ ev.preventDefault(); resetSidebarWidth(); return; }
    if(key !== 'ArrowLeft' && key !== 'ArrowRight') return;
    ev.preventDefault();
    const step = ev.shiftKey ? 32 : 16;
    const next = currentSidebarWidth() + (key === 'ArrowRight' ? step : -step);
    applySidebarWidth(next, true);
    redrawLatencyChartAfterLayoutChange('sidebar-keyboard-resize');
  });
}

function redrawLatencyChartAfterLayoutChange(reason='layout', delay=180){
  clearTimeout(chartRedrawTimer);
  chartRedrawTimer = setTimeout(()=>{
    chartRedrawTimer = null;
    try{
      if(currentView==='latency' && lastHistoryRows && lastHistoryRows.length) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow);
      else if(currentView==='latency' && selectedMonitor) renderHistoricalMonitor(selectedMonitor, false);
    }catch(e){ recordCanvasError(e, null, {phase:'layout-redraw', reason}); }
  }, Math.max(40, Number(delay)||180));
}

function normalizeRightDockMode(v){
  v = String(v || '').toLowerCase();
  return ['expanded','compact','hidden'].includes(v) ? v : 'expanded';
}
function currentRightDockMode(){
  return normalizeRightDockMode(localStorage.getItem('nocRightDockMode') || settings.rightDockMode || 'expanded');
}
function nextRightDockMode(mode){
  mode = normalizeRightDockMode(mode);
  return mode === 'expanded' ? 'compact' : mode === 'compact' ? 'hidden' : 'expanded';
}
function updateRightDockUi(mode=currentRightDockMode()){
  mode = normalizeRightDockMode(mode);
  const dock = $('#rightDock');
  if(dock){
    dock.dataset.rightDockMode = mode;
    dock.classList.toggle('is-compact', mode === 'compact');
    dock.classList.toggle('is-hidden-mode', mode === 'hidden');
  }
  const labels = {expanded:'Pannello destro visibile', compact:'Pannello destro compatto', hidden:'Pannello destro nascosto'};
  const icons = {expanded:'⇥', compact:'⇤', hidden:'▣'};
  const rightDockModeBtn = $('#rightDockModeBtn');
  if(rightDockModeBtn){
    rightDockModeBtn.dataset.rightDockMode = mode;
    rightDockModeBtn.title = labels[mode] + ' · Ctrl+E';
    rightDockModeBtn.setAttribute('aria-label', labels[mode]);
    rightDockModeBtn.textContent = icons[mode];
  }
  if($('#setRightDockMode')) $('#setRightDockMode').value = mode;
}
function setRightDockMode(mode, persist=true){
  mode = normalizeRightDockMode(mode);
  if(persist){
    localStorage.setItem('nocRightDockMode', mode);
    settings.rightDockMode = mode;
  }
  applyShellClasses();
  updateRightDockUi(mode);
  redrawLatencyChartAfterLayoutChange('right-dock');
}
function cycleRightDockMode(){ setRightDockMode(nextRightDockMode(currentRightDockMode())); }
function toggleRightDockHidden(){
  const mode = currentRightDockMode();
  setRightDockMode(mode === 'hidden' ? 'expanded' : 'hidden');
}

function clampRightDockWidth(width){
  const n = Number(width);
  if(!Number.isFinite(n)) return RIGHT_DOCK_WIDTH_DEFAULT;
  return Math.max(RIGHT_DOCK_WIDTH_MIN, Math.min(RIGHT_DOCK_WIDTH_MAX, Math.round(n)));
}
function currentRightDockWidth(){
  return clampRightDockWidth(localStorage.getItem(RIGHT_DOCK_WIDTH_KEY) || RIGHT_DOCK_WIDTH_DEFAULT);
}
function applyRightDockWidth(width=currentRightDockWidth(), persist=false){
  const safe = clampRightDockWidth(width);
  document.body.style.setProperty('--noc-right-dock-width', `${safe}px`);
  const dock = $('#rightDock');
  if(dock) dock.dataset.rightDockWidth = String(safe);
  const handle = $('#rightDockResizer');
  if(handle){
    handle.setAttribute('aria-valuemin', String(RIGHT_DOCK_WIDTH_MIN));
    handle.setAttribute('aria-valuemax', String(RIGHT_DOCK_WIDTH_MAX));
    handle.setAttribute('aria-valuenow', String(safe));
  }
  if(persist) localStorage.setItem(RIGHT_DOCK_WIDTH_KEY, String(safe));
  redrawLatencyChartAfterLayoutChange('right-dock-resize');
}
function resetRightDockWidth(){
  localStorage.removeItem(RIGHT_DOCK_WIDTH_KEY);
  applyRightDockWidth(RIGHT_DOCK_WIDTH_DEFAULT, true);
  toast('Larghezza pannello Monitor/Eventi ripristinata');
}
function initRightDockResize(){
  applyRightDockWidth(currentRightDockWidth(), false);
  const handle = $('#rightDockResizer');
  const dock = $('#rightDock');
  if(!handle || !dock || handle.dataset.bound === '1') return;
  handle.dataset.bound = '1';
  handle.tabIndex = 0;
  const finish = ()=>{
    if(!rightDockResizeState.active) return;
    rightDockResizeState.active = false;
    document.body.classList.remove('right-dock-resizing');
    applyRightDockWidth(currentRightDockWidth(), true);
  };
  const move = (clientX)=>{
    if(!rightDockResizeState.active) return;
    const delta = rightDockResizeState.startX - clientX;
    const next = clampRightDockWidth(rightDockResizeState.startWidth + delta);
    document.body.style.setProperty('--noc-right-dock-width', `${next}px`);
    localStorage.setItem(RIGHT_DOCK_WIDTH_KEY, String(next));
    const h = $('#rightDockResizer');
    if(h) h.setAttribute('aria-valuenow', String(next));
    redrawLatencyChartAfterLayoutChange('right-dock-resize-live', 90);
  };
  handle.addEventListener('pointerdown', (ev)=>{
    if(window.innerWidth <= 1280 || currentRightDockMode() !== 'expanded') return;
    ev.preventDefault();
    rightDockResizeState.active = true;
    rightDockResizeState.startX = ev.clientX;
    rightDockResizeState.startWidth = currentRightDockWidth();
    document.body.classList.add('right-dock-resizing');
    try{ handle.setPointerCapture(ev.pointerId); }catch{}
  });
  handle.addEventListener('pointermove', (ev)=>move(ev.clientX));
  handle.addEventListener('pointerup', finish);
  handle.addEventListener('pointercancel', finish);
  handle.addEventListener('dblclick', (ev)=>{ ev.preventDefault(); resetRightDockWidth(); });
  handle.addEventListener('keydown', (ev)=>{
    const key = ev.key;
    if(key === 'Enter' || key === ' '){ ev.preventDefault(); resetRightDockWidth(); return; }
    if(key !== 'ArrowLeft' && key !== 'ArrowRight') return;
    ev.preventDefault();
    const step = ev.shiftKey ? 40 : 20;
    const next = currentRightDockWidth() + (key === 'ArrowLeft' ? step : -step);
    applyRightDockWidth(next, true);
  });
}

function normalizeControlPanelMode(v){
  v = String(v || '').toLowerCase();
  return ['expanded','compact','hidden'].includes(v) ? v : 'expanded';
}
function currentControlPanelMode(){
  return normalizeControlPanelMode(localStorage.getItem('nocControlPanelMode') || settings.controlPanelMode || 'expanded');
}
function nextControlPanelMode(mode){
  mode = normalizeControlPanelMode(mode);
  return mode === 'expanded' ? 'compact' : mode === 'compact' ? 'hidden' : 'expanded';
}
function updateControlPanelUi(mode=currentControlPanelMode()){
  mode = normalizeControlPanelMode(mode);
  const panel = document.querySelector('.latency-side');
  if(panel){
    panel.dataset.controlPanelMode = mode;
    panel.classList.toggle('drawer-open', mode !== 'hidden');
    panel.classList.toggle('control-compact', mode === 'compact');
  }
  const labels = {expanded:'Pannello controlli aperto', compact:'Pannello controlli compatto', hidden:'Pannello controlli chiuso'};
  const compactText = mode === 'compact' ? '⇥' : '⇤';
  ['controlPanelCloseBtn','controlPanelReopenBtn','sentinelOpsBtn'].map(id=>$('#'+id)).filter(Boolean).forEach(btn=>{
    btn.dataset.controlPanelMode = mode;
    btn.title = labels[mode] + ' · Ctrl+M';
    btn.setAttribute('aria-label', labels[mode]);
  });
  if($('#controlPanelCompactBtn')){
    $('#controlPanelCompactBtn').textContent = compactText;
    $('#controlPanelCompactBtn').title = mode === 'compact' ? 'Espandi pannello controlli · Ctrl+M' : 'Compatta pannello controlli';
  }
  if($('#setControlPanelMode')) $('#setControlPanelMode').value = mode;
}
function setControlPanelMode(mode, persist=true){
  mode = normalizeControlPanelMode(mode);
  if(persist){
    localStorage.setItem('nocControlPanelMode', mode);
    settings.controlPanelMode = mode;
  }
  applyShellClasses();
  updateControlPanelUi(mode);
  redrawLatencyChartAfterLayoutChange('control-panel');
}
function cycleControlPanelMode(){ setControlPanelMode(nextControlPanelMode(currentControlPanelMode())); }
function toggleControlPanelHidden(){
  const mode = currentControlPanelMode();
  setControlPanelMode(mode === 'hidden' ? 'expanded' : 'hidden');
}
function openControlPanel(mode='expanded'){
  setControlPanelMode(mode === 'compact' ? 'compact' : 'expanded');
}
function setRightDockTab(tab){
  tab = tab === 'events' ? 'events' : 'monitor';
  localStorage.setItem('nocRightDockTab', tab);
  $$('.right-dock-tab').forEach(btn=>btn.classList.toggle('active', btn.dataset.rightTab === tab));
  $$('.right-dock-panel').forEach(panel=>panel.classList.toggle('active', panel.dataset.rightPanel === tab));
  if(typeof updateNocResponsiveLiveButtons === 'function') updateNocResponsiveLiveButtons();
}
/* v1.0.0 Stable Premium Responsive: an on-demand presentation of the
   existing dock, not a second monitor/event subsystem. Never overwrite the
   user's saved desktop right-dock setting. */
function isNocResponsiveLiveCandidate(){
  try{
    const metrics = mobileViewportMetrics();
    const androidWideTablet = isAndroidLikeClient() && isCoarsePointer() &&
      !isLikelyPhoneViewport() && !isPhoneLandscapeViewport() &&
      metrics.w >= 600 && metrics.w <= 1800;
    return isMobileViewport() || isTabletViewport() || androidWideTablet;
  }catch(_e){ return false; }
}
function syncNocResponsiveLiveShell(){
  const enabled = isNocResponsiveLiveCandidate();
  document.body.classList.toggle('noc-responsive-live-shell', enabled);
  document.body.classList.toggle('noc-premium-responsive-v100', enabled);
  /* Portal the existing dock, never a duplicate: the page's main scrolling
     workspace and topbar create independent stacking contexts on Android.
     A body-level overlay keeps the scrim behind the close button and always
     remains reachable in short landscape. Restore DOM order on desktop. */
  const dock = document.getElementById('rightDock');
  const scrim = document.getElementById('nocLiveDockScrim');
  const layout = document.getElementById('nocLiveLayout');
  if(enabled){
    if(scrim && scrim.parentElement!==document.body) document.body.appendChild(scrim);
    if(dock && dock.parentElement!==document.body) document.body.appendChild(dock);
  }else if(layout){
    if(scrim && scrim.parentElement!==layout) layout.insertBefore(scrim,layout.firstChild);
    if(dock && dock.parentElement!==layout) layout.appendChild(dock);
  }
  if(!enabled) document.body.classList.remove('noc-live-dock-open');
  updateNocResponsiveLiveButtons();
}
function updateNocResponsiveLiveButtons(){
  const open = document.body.classList.contains('noc-responsive-live-shell') &&
    document.body.classList.contains('noc-live-dock-open');
  const tab = document.querySelector('.right-dock-tab.active')?.dataset?.rightTab || 'monitor';
  [['nocOpenLiveMonitors','monitor'],['nocOpenLiveEvents','events']].forEach(([id,value])=>{
    const btn = document.getElementById(id);
    if(btn){ btn.setAttribute('aria-expanded',String(open && tab===value)); btn.classList.toggle('active',open && tab===value); }
  });
  const title = document.getElementById('nocResponsiveDockTitle');
  if(title) title.textContent = tab === 'events' ? 'Eventi del monitor' : 'Destinazioni';
  const scrim = document.getElementById('nocLiveDockScrim');
  if(scrim) scrim.setAttribute('aria-hidden',String(!open));
}
function setNocResponsiveLiveDock(open, tab){
  if(!document.body.classList.contains('noc-responsive-live-shell')) return;
  if(tab) setRightDockTab(tab);
  document.body.classList.toggle('noc-live-dock-open', !!open);
  if(open) renderSentinelMonitorList(filteredMonitors());
  if(!open) closeRightDockMenu();
  updateNocResponsiveLiveButtons();
  redrawLatencyChartAfterLayoutChange('responsive-live-dock');
}
function initNocResponsiveLiveDock(){
  syncNocResponsiveLiveShell();
  [['nocOpenLiveMonitors','monitor'],['nocOpenLiveEvents','events']].forEach(([id,tab])=>{
    const btn=document.getElementById(id);
    if(btn) btn.addEventListener('click',()=>setNocResponsiveLiveDock(true,tab));
  });
  const close=document.getElementById('nocCloseLiveDock');
  if(close) close.addEventListener('click',()=>setNocResponsiveLiveDock(false));
  const scrim=document.getElementById('nocLiveDockScrim');
  if(scrim) scrim.addEventListener('click',()=>setNocResponsiveLiveDock(false));
  document.addEventListener('keydown',e=>{
    if(e.key==='Escape' && document.body.classList.contains('noc-live-dock-open')){
      setNocResponsiveLiveDock(false);
    }
  });
}
function closeRightDockMenu(){
  const menu = $('#rightDockMenu');
  const btn = $('#sentinelMoreBtn');
  if(menu){ menu.classList.remove('is-open'); menu.setAttribute('aria-hidden','true'); }
  if(btn) btn.setAttribute('aria-expanded','false');
}
function toggleRightDockMenu(e){
  if(e) e.stopPropagation();
  const menu = $('#rightDockMenu');
  const btn = $('#sentinelMoreBtn');
  if(!menu) return;
  const open = !menu.classList.contains('is-open');
  $$('.right-dock-menu.is-open').forEach(m=>m.classList.remove('is-open'));
  menu.classList.toggle('is-open', open);
  menu.setAttribute('aria-hidden', open ? 'false' : 'true');
  if(btn) btn.setAttribute('aria-expanded', open ? 'true' : 'false');
}
function openDestinationAddPanel(){
  switchView('destinations');
  const panel = $('#destinationQuickAddPanel');
  if(panel) panel.open = true;
  setTimeout(()=>$('#destQuickName')?.focus(), 80);
}
function openMonitorToolsDrawer(){
  openDestinationAddPanel();
}
function resetRightDockMonitorFilters(){
  const rightSearch = $('#sentinelRightSearch');
  const sideSearch = $('#latencySideSearch');
  if(rightSearch) rightSearch.value='';
  if(sideSearch) sideSearch.value='';
  if($('#stateFilter')) $('#stateFilter').value='all';
  $$('.sentinel-filter-pills button').forEach(b=>b.classList.toggle('active', (b.dataset.filter||'all')==='all'));
  renderMonitors();
}
function setMonitorSort(value){
  if($('#sortBy')) $('#sortBy').value=value;
  renderMonitors();
}
function handleRightDockAction(action){
  closeRightDockMenu();
  switch(action){
    case 'new': openMonitorToolsDrawer(); break;
    case 'show-all': resetRightDockMonitorFilters(); break;
    case 'sort-name': setMonitorSort('name'); break;
    case 'sort-state': setMonitorSort('state'); break;
    case 'sort-latency': setMonitorSort('latency'); break;
    case 'selection-mode': toggleRightDockSelectionMode(); break;
        case 'open-destinations': switchView('destinations'); break;
    case 'select-visible': selectVisibleDestinations(); break;
    case 'delete-selected': deleteSelectedDestinations(); break;
    case 'compact': setRightDockMode('compact'); break;
    case 'hide': setRightDockMode('hidden'); break;
  }
}
function bindRightDockMenu(){
  const btn = $('#sentinelMoreBtn');
  const menu = $('#rightDockMenu');
  if(btn && btn.dataset.menuBound !== '1'){
    btn.dataset.menuBound='1';
    btn.addEventListener('click', toggleRightDockMenu);
  }
  if(menu && menu.dataset.menuBound !== '1'){
    menu.dataset.menuBound='1';
    menu.addEventListener('click', (e)=>{
      e.stopPropagation();
      const action = e.target?.closest?.('[data-dock-action]')?.dataset?.dockAction;
      if(action) handleRightDockAction(action);
    });
  }
}

function initRightDock(){
  setRightDockMode(currentRightDockMode(), false);
  setControlPanelMode(currentControlPanelMode(), false);
  initRightDockResize();
  setRightDockTab(localStorage.getItem('nocRightDockTab') || 'monitor');
  setRightDockSelectionMode(rightDockSelectionMode, false);
  bindRightDockMenu();
  const dockEventFilter = $('#sentinelEventFilter');
  if(dockEventFilter) dockEventFilter.onchange = renderRightDockEvents;
  const dockEventsLink = $('#nocOpenEventsBtn');
  if(dockEventsLink) dockEventsLink.onclick = () => switchView('events');
  renderRightDockEvents();
  $$('.right-dock-tab').forEach(btn=>{
    if(btn.dataset.bound === '1') return;
    btn.dataset.bound = '1';
    btn.addEventListener('click',()=>{
      setRightDockTab(btn.dataset.rightTab || 'monitor');
      if(currentRightDockMode()==='compact') setRightDockMode('expanded');
    });
  });
}
function initSidebarSections(){
  $$('.nav-group').forEach(group=>{
    const key = group.dataset.section || 'section';
    const btn = group.querySelector('.nav-section-toggle');
    const saved = localStorage.getItem('nocSidebarSection_'+key);
    const collapsed = saved === 'collapsed';
    group.classList.toggle('section-collapsed', collapsed);
    if(btn) btn.setAttribute('aria-expanded', collapsed ? 'false' : 'true');
    if(btn && btn.dataset.bound !== '1'){
      btn.dataset.bound='1';
      btn.addEventListener('click',()=>{
        const now = !group.classList.contains('section-collapsed');
        group.classList.toggle('section-collapsed', now);
        btn.setAttribute('aria-expanded', now ? 'false' : 'true');
        localStorage.setItem('nocSidebarSection_'+key, now ? 'collapsed' : 'expanded');
      });
    }
  });
}
function currentUiTheme(){
  if(typeof bulkScreenshotVariant!=='undefined' && bulkScreenshotVariant) return bulkScreenshotVariant.theme;
  return normalizeUiTheme($('#themeMode')?.value || $('#setThemeMode')?.value || settings.uiTheme || localStorage.getItem('nocUiTheme') || 'hybrid');
}
const SHELL_BASE_CLASSES = [
  'sentinel-command',
  'noc-command-center-v10',
  'helix-ops',
  'kuma-graph',
  'functional-clean',
  'adaptive-sidebar',
  'right-dock',
  'collapsible-control-panel',
  'live-layout-clean',
  'destination-actions-consolidated',
  'destination-actions-qa',
  'mobile-responsive-layout-polish-v1024',
  'mobile-destination-list-chart-axis-polish-v1025'
];
const RESPONSIVE_RUNTIME_CLASS_PREFIXES = [
  'mobile-',
  'tablet-',
  'android-',
  'chrome-android',
  'firefox-android',
  'edge-android',
  'samsung-browser',
  'desktop-browser',
  'cross-browser-android',
  'mobile-cross-browser',
  'winmtr-table-chrome-scroll-fix',
  'chrome-browser',
  'firefox-browser',
  'edge-browser'
];
function isResponsiveRuntimeClass(cls){
  cls = String(cls || '').trim();
  if(!cls) return false;
  return RESPONSIVE_RUNTIME_CLASS_PREFIXES.some(prefix => cls === prefix || cls.startsWith(prefix));
}
function collectResponsiveRuntimeClasses(){
  try{ return Array.from(document.body.classList || []).filter(isResponsiveRuntimeClass); }catch(_e){ return []; }
}

const SHELL_MANAGED_CLASS_PREFIXES = ['layout-','sidebar-','rightdock-','controlpanel-','theme-','ux-'];
const ANDROID_LEGACY_RESPONSIVE_CLASSES = [
  'android-mobile-ux-consolidation-v1027','android-landscape-space-optimization-v1028',
  'cross-browser-android-orientation-optimization-v1029','android-browser-compat-v1029','android-cross-browser-ux-v1029','mobile-cross-browser-v1029',
  'chrome-android-scroll-unlock-v1030','android-final-density-v1031','android-landscape-chart-clipping-fix-v1032','android-header-fit-fix-v1035',
  'android-section-nav-v1060','android-section-nav-v1061','android-section-nav-v1062','android-section-nav-v1063',
  'android-responsive-state-v1063','android-phone-nav-v1060','android-phone-nav-v1061','android-phone-nav-v1062','android-phone-nav-v1063',
  'android-phone-portrait-v1061','android-phone-portrait-v1062','android-phone-portrait-v1063','android-phone-portrait-v1064',
  'android-phone-landscape-v1061','android-phone-landscape-v1062','android-phone-landscape-v1063','android-phone-landscape-v1064',
  'android-tablet-nav-v1060','android-tablet-nav-v1061','android-tablet-nav-v1062','android-tablet-nav-v1063','android-tablet-nav-v1064',
  'android-responsive-final-v1064','winmtr-mobile-card-v1064',
  'mobile-menu-open-v1060','mobile-menu-open-v1061','mobile-menu-open-v1062','mobile-menu-open-v1063','mobile-menu-open-v1064',
  'mobile-drawer-scroll-lock-v1061','mobile-drawer-scroll-lock-v1062','mobile-drawer-scroll-lock-v1063','mobile-drawer-scroll-lock-v1064'
];
const ANDROID_FINAL_RESPONSIVE_CLASSES_V1065 = [
  'android-responsive-final-v1065','android-phone','android-phone-portrait','android-phone-landscape',
  'android-tablet','android-tablet-portrait','android-tablet-landscape','winmtr-mobile-card-v1065',
  'mobile-menu-open-v1065','mobile-drawer-scroll-lock-v1065','android-bottom-settings-v1066','android-secondary-nav-v1067','android-secondary-nav-v1068'
];
function setRootClass(cls, enabled){
  try{
    document.body.classList.toggle(cls, !!enabled);
    document.documentElement.classList.toggle(cls, !!enabled);
  }catch(_e){}
}
function clearAndroidLegacyResponsiveClasses(){
  try{
    ANDROID_LEGACY_RESPONSIVE_CLASSES.forEach(cls=>{
      document.body.classList.remove(cls);
      document.documentElement.classList.remove(cls);
    });
  }catch(_e){}
}
function clearAndroidFinalResponsiveClassesV1065(){
  try{
    ANDROID_FINAL_RESPONSIVE_CLASSES_V1065.forEach(cls=>{
      document.body.classList.remove(cls);
      document.documentElement.classList.remove(cls);
    });
  }catch(_e){}
}
function clearAllResponsiveRuntimeClasses(){
  try{
    Array.from(document.body.classList || []).forEach(cls=>{ if(isResponsiveRuntimeClass(cls)) document.body.classList.remove(cls); });
    Array.from(document.documentElement.classList || []).forEach(cls=>{ if(isResponsiveRuntimeClass(cls)) document.documentElement.classList.remove(cls); });
  }catch(_e){}
}
function reapplyResponsiveStateAfterShell(reason='shell'){
  try{
    if(typeof ensureViewportMeta === 'function') ensureViewportMeta();
    if(typeof updateMobileViewportVars === 'function') updateMobileViewportVars();
    if(typeof applyMobileAppShellState === 'function') applyMobileAppShellState();
    if(typeof updateMobileNavActive === 'function') updateMobileNavActive(currentView);
    if(typeof applyMobileNavMode === 'function') applyMobileNavMode();
  }catch(e){ console.warn('responsive shell state restore failed', reason, e); }
}
function scheduleResponsiveStateAfterShell(reason='shell'){
  try{
    if(typeof window === 'undefined') return;
    window.clearTimeout(window.__nocResponsiveShellClassTimer);
    window.__nocResponsiveShellClassTimer = window.setTimeout(()=>{
      reapplyResponsiveStateAfterShell(reason);
      try{ if(typeof requestMobileRedraw === 'function') requestMobileRedraw(reason); }catch(_e){}
    }, 0);
  }catch(_e){}
}
function applyShellClasses(){
  const preservedResponsiveClasses = collectResponsiveRuntimeClasses();
  const mode = normalizeLayoutMode($('#layoutMode')?.value || settings.layoutMode || 'Comfortable');
  const theme = currentUiTheme();
  const resolved = resolvedUiTheme(theme);
  const sidebarMode = currentSidebarMode();
  const nextClasses = [
    ...SHELL_BASE_CLASSES,
    layoutClass(mode),
    `sidebar-${sidebarMode}`,
    `rightdock-${currentRightDockMode()}`,
    `controlpanel-${currentControlPanelMode()}`,
    `theme-${resolved === 'deepblue' ? 'hybrid' : resolved}`,
    resolved === 'deepblue' ? 'theme-deepblue' : null,
    `ux-${currentUxMode()}`
  ].filter(Boolean);
  try{
    Array.from(document.body.classList || []).forEach(cls=>{
      if(SHELL_BASE_CLASSES.includes(cls) || SHELL_MANAGED_CLASS_PREFIXES.some(prefix=>cls.startsWith(prefix))) document.body.classList.remove(cls);
    });
    nextClasses.forEach(cls=>document.body.classList.add(cls));
    preservedResponsiveClasses.forEach(cls => { if(isResponsiveRuntimeClass(cls) && !ANDROID_LEGACY_RESPONSIVE_CLASSES.includes(cls)) document.body.classList.add(cls); });
  }catch(_e){ document.body.className = nextClasses.join(' '); }
  document.body.dataset.uiTheme = theme;
  document.body.dataset.sidebarMode = sidebarMode;
  updateSidebarUi(sidebarMode);
  updateRightDockUi(currentRightDockMode());
  updateControlPanelUi(currentControlPanelMode());
  scheduleResponsiveStateAfterShell('applyShellClasses-v1065');
}
function setTheme(mode){
  mode = normalizeUiTheme(mode);
  settings.uiTheme = mode;
  localStorage.setItem('nocUiTheme', mode);
  localStorage.setItem('nocUiThemeExplicit', '1');
  if($('#themeMode')) $('#themeMode').value = mode;
  if($('#setThemeMode')) $('#setThemeMode').value = mode;
  applyShellClasses();
  try{ drawHistoryCharts(lastHistoryRows || [], lastHistorySnapshot, lastHistoryWindow); renderMonitors(); renderEvents(eventsCache || []); }catch(e){ console.warn('theme redraw failed', e); }
}
function cssVar(name, fallback){
  const v = getComputedStyle(document.body).getPropertyValue(name).trim();
  return v || fallback;
}
function chartPalette(){
  return {
    grid: cssVar('--chart-grid','rgba(148,163,184,.18)'),
    text: cssVar('--chart-text','rgba(71,85,105,.88)'),
    axis: cssVar('--chart-axis','rgba(100,116,139,.38)'),
    line: cssVar('--chart-line','#2563eb'),
    fillTop: cssVar('--chart-fill-top','rgba(37,99,235,.18)'),
    fillBottom: cssVar('--chart-fill-bottom','rgba(37,99,235,.04)'),
    last: cssVar('--chart-last','#16a34a')
  };
}

async function loadSettings(){
  settings = await api('/api/settings');
  settings.language = settings.language || 'it';
  $('#setLanguage').value = settings.language;
  $('#langSelect').value = settings.language;
  settings.layoutMode = normalizeLayoutMode(settings.layoutMode || 'Comfortable');
  $('#layoutMode').value = settings.layoutMode;
  settings.uiTheme = normalizeUiTheme((localStorage.getItem('nocUiThemeExplicit') === '1' ? localStorage.getItem('nocUiTheme') : null) || settings.uiTheme || localStorage.getItem('nocUiTheme') || 'hybrid');
  settings.sidebarMode = normalizeSidebarMode(settings.sidebarMode || localStorage.getItem('nocSidebarMode') || 'expanded');
  settings.sidebarWidthPx = currentSidebarWidth();
  applySidebarWidth(settings.sidebarWidthPx, false);
  settings.rightDockMode = normalizeRightDockMode(settings.rightDockMode || localStorage.getItem('nocRightDockMode') || 'expanded');
  settings.controlPanelMode = normalizeControlPanelMode(settings.controlPanelMode || localStorage.getItem('nocControlPanelMode') || 'expanded');
  if($('#themeMode')) $('#themeMode').value = settings.uiTheme;
  if($('#setThemeMode')) $('#setThemeMode').value = settings.uiTheme;
  if($('#setSidebarMode')) $('#setSidebarMode').value = settings.sidebarMode || currentSidebarMode();
  if($('#setSidebarWidth')) $('#setSidebarWidth').value = String(currentSidebarWidth());
  if($('#setRightDockMode')) $('#setRightDockMode').value = settings.rightDockMode || currentRightDockMode();
  if($('#setControlPanelMode')) $('#setControlPanelMode').value = settings.controlPanelMode || currentControlPanelMode();
  settings.mobileNavMode = normalizeMobileNavMode(settings.mobileNavMode || localStorage.getItem('nocMobileNavMode') || 'autohide');
  if($('#setMobileNavMode')) $('#setMobileNavMode').value = settings.mobileNavMode;
  applyMobileNavMode();
  const profileValue = settings.performanceProfile || 'Balanced';
  if([...$('#setProfile').options].some(o=>o.value === profileValue || o.textContent === profileValue)) $('#setProfile').value = profileValue; else $('#setProfile').value = 'Custom';
  tunePerformanceUI($('#setProfile').value || 'Balanced');
  setIntervalControls('setDefaultInterval', settings.defaultLatencyIntervalSec || 5);
  setIntervalControls('monInterval', settings.defaultLatencyIntervalSec || 5);
  $('#monIntervalPreset').value = 'global';
  syncIntervalVisibility();
  $('#setMaxPing').value = settings.maxConcurrentPings || 32;
  if($('#setReliabilityMode')) $('#setReliabilityMode').checked = !!settings.reliabilityMode;
  $('#setMaxMtr').value = settings.maxConcurrentMtr || 4;
  $('#setRefresh').value = effectiveRefreshMs();
  $('#setHistory').value = settings.historyLimit || 5000;
  if($('#setSaveLatencyHistory')) $('#setSaveLatencyHistory').checked = settings.saveLatencyHistory !== false;
  if($('#setCompactOldHistory')) $('#setCompactOldHistory').checked = settings.compactOldHistory !== false;
  if($('#setHistoryRetention')) $('#setHistoryRetention').value = String(settings.saveLatencyHistory === false ? 0 : (settings.historyRetentionDays || 30));
  if($('#setInMemoryHistoryPoints')) $('#setInMemoryHistoryPoints').value = Number(settings.inMemoryHistoryPoints || 2400);
  if($('#setEventMemoryLimit')) $('#setEventMemoryLimit').value = Number(settings.eventMemoryLimit || 500);
  if($('#setMtrHistoryMemoryLimit')) $('#setMtrHistoryMemoryLimit').value = Number(settings.mtrHistoryMemoryLimit || 600);
  if($('#setMtrCompletedRetentionMin')) $('#setMtrCompletedRetentionMin').value = Number(settings.mtrCompletedRetentionMin || 60);
  if($('#setLogRetentionDays')) $('#setLogRetentionDays').value = Number(settings.logRetentionDays || 14);
  if($('#setMaxLanClients')) $('#setMaxLanClients').value = Number(settings.maxLanClients || 12);
  if($('#monitorView')) $('#monitorView').value = settings.monitorView || localStorage.getItem('nocMonitorView') || 'standard';
  if($('#mtrTableLayout')) $('#mtrTableLayout').value = mtrTableLayoutOption(settings.mtrTableLayout || localStorage.getItem('nocMtrTableLayout'));
  if($('#mtrCompactRows')) $('#mtrCompactRows').checked = !!(settings.mtrCompactRows || localStorage.getItem('nocMtrCompactRows') === '1');
  if($('#mtrTogglePanelsBtn') && settings.mtrPanelsCollapsed) $('#view-mtr')?.classList.add('mtr-panels-hidden');
  applyMTRTableLayout();
  $('#setGraphPoints').value = Math.min(Number(settings.graphPoints || 220), 260);
  settings.chartXAxisMode = settings.chartXAxisMode || localStorage.getItem('nocChartXAxisMode') || 'clean';
  settings.chartYAxisMode = settings.chartYAxisMode || localStorage.getItem('nocChartYAxisMode') || 'auto';
  if($('#chartXAxisMode')) $('#chartXAxisMode').value = settings.chartXAxisMode;
  if($('#chartYAxisMode')) $('#chartYAxisMode').value = settings.chartYAxisMode;
  if($('#setChartXAxisMode')) $('#setChartXAxisMode').value = settings.chartXAxisMode;
  if($('#setChartYAxisMode')) $('#setChartYAxisMode').value = settings.chartYAxisMode;
  $('#setHighLatency').value = settings.highLatencyMs || 150;
  $('#setLoss').value = settings.lossThreshold || 20;
  $('#setAfterFailures').value = settings.alertAfterFailures || 2;
  $('#setCooldown').value = settings.alertCooldownSec || 60;
  $('#setSound').checked = !!settings.enableSound;
  if($('#setDashboardAccessMode')) $('#setDashboardAccessMode').value = settings.dashboardAccessMode || 'local';
  if($('#setDashboardBindIp')) $('#setDashboardBindIp').value = settings.dashboardBindIp || (settings.dashboardAccessMode==='local'?'127.0.0.1':'0.0.0.0');
  if($('#setDashboardHttpsPort')) $('#setDashboardHttpsPort').value = Number(settings.dashboardHttpsPort || 55281);
  if($('#setDashboardTlsCertFile')) $('#setDashboardTlsCertFile').value = settings.dashboardTlsCertFile || '';
  if($('#setDashboardTlsKeyFile')) $('#setDashboardTlsKeyFile').value = settings.dashboardTlsKeyFile || '';
  if($('#setDashboardSessionTimeout')) $('#setDashboardSessionTimeout').value = Number(settings.dashboardSessionTimeoutMin || 60);
  syncDashboardAccessFields();
  if($('#setEnableAutoTrace')) $('#setEnableAutoTrace').checked = !!settings.enableAutoTrace;
  await loadDashboardAccessInfo();
  setLayout(normalizeLayoutMode(settings.layoutMode || 'Comfortable'));
  setRefreshTimer();
  await loadI18n(settings.language);
}
function setLayout(mode){
  mode = normalizeLayoutMode(mode);
  if($('#layoutMode')) $('#layoutMode').value = mode;
  applyShellClasses();
}
function setRefreshTimer(){
  if(refreshTimer) clearInterval(refreshTimer);
  const ms = effectiveRefreshMs();
  refreshTimer = setInterval(()=>{ if(document.hidden) return; refreshAll(); }, ms);
}
// "Disattivato" stops the saving and keeps the chosen duration: it used to store
// one day. A duration that is not in the list is kept, not replaced by 30.
function retentionDaysToSave(selected, current){ return Math.max(1, Number(selected) || Number(current) || 30); }
async function saveSettings(){
  const st = Object.assign({}, settings, {
    language: $('#setLanguage').value,
    layoutMode: $('#layoutMode').value,
    uiTheme: currentUiTheme(),
    sidebarMode: currentSidebarMode(),
    sidebarWidthPx: currentSidebarWidth(),
    controlPanelMode: currentControlPanelMode(),
    mobileNavMode: currentMobileNavMode(),
    performanceProfile: $('#setProfile').value,
    reliabilityMode: $('#setReliabilityMode') ? $('#setReliabilityMode').checked : !!settings.reliabilityMode,
    defaultLatencyIntervalSec: getIntervalControls('setDefaultInterval', settings.defaultLatencyIntervalSec || 5),
    maxConcurrentPings: +$('#setMaxPing').value,
    maxConcurrentMtr: +$('#setMaxMtr').value,
    uiRefreshMs: +$('#setRefresh').value,
    historyLimit: +$('#setHistory').value,
    inMemoryHistoryPoints: $('#setInMemoryHistoryPoints') ? Number($('#setInMemoryHistoryPoints').value || 2400) : Number(settings.inMemoryHistoryPoints || 2400),
    eventMemoryLimit: $('#setEventMemoryLimit') ? Number($('#setEventMemoryLimit').value || 500) : Number(settings.eventMemoryLimit || 500),
    mtrHistoryMemoryLimit: $('#setMtrHistoryMemoryLimit') ? Number($('#setMtrHistoryMemoryLimit').value || 600) : Number(settings.mtrHistoryMemoryLimit || 600),
    mtrCompletedRetentionMin: $('#setMtrCompletedRetentionMin') ? Number($('#setMtrCompletedRetentionMin').value || 60) : Number(settings.mtrCompletedRetentionMin || 60),
    logRetentionDays: $('#setLogRetentionDays') ? Number($('#setLogRetentionDays').value || 14) : Number(settings.logRetentionDays || 14),
    maxLanClients: $('#setMaxLanClients') ? Number($('#setMaxLanClients').value || 12) : Number(settings.maxLanClients || 12),
    saveLatencyHistory: $('#setSaveLatencyHistory') ? $('#setSaveLatencyHistory').checked && $('#setHistoryRetention').value !== '0' : true,
    historyRetentionDays: retentionDaysToSave($('#setHistoryRetention')?.value, settings.historyRetentionDays),
    compactOldHistory: $('#setCompactOldHistory') ? $('#setCompactOldHistory').checked : true,
    graphPoints: +$('#setGraphPoints').value,
    chartXAxisMode: $('#setChartXAxisMode') ? $('#setChartXAxisMode').value : chartXAxisMode(),
    chartYAxisMode: $('#setChartYAxisMode') ? $('#setChartYAxisMode').value : chartYAxisMode(),
    highLatencyMs: +$('#setHighLatency').value,
    lossThreshold: +$('#setLoss').value,
    alertAfterFailures: +$('#setAfterFailures').value,
    alertCooldownSec: +$('#setCooldown').value,
    enableSound: $('#setSound').checked,
    dashboardAccessMode: $('#setDashboardAccessMode') ? $('#setDashboardAccessMode').value : (settings.dashboardAccessMode || 'local'),
    dashboardBindIp: $('#setDashboardBindIp') ? $('#setDashboardBindIp').value : (settings.dashboardBindIp || '127.0.0.1'),
    dashboardPort: 0,
    dashboardTransportMode: 'https',
    dashboardHttpsEnabled: true,
    dashboardHttpsPort: $('#setDashboardHttpsPort') ? Number($('#setDashboardHttpsPort').value || 55281) : Number(settings.dashboardHttpsPort || 55281),
    dashboardTlsCertFile: $('#setDashboardTlsCertFile') ? $('#setDashboardTlsCertFile').value.trim() : (settings.dashboardTlsCertFile || ''),
    dashboardTlsKeyFile: $('#setDashboardTlsKeyFile') ? $('#setDashboardTlsKeyFile').value.trim() : (settings.dashboardTlsKeyFile || ''),
    dashboardSessionTimeoutMin: $('#setDashboardSessionTimeout') ? Number($('#setDashboardSessionTimeout').value || 60) : Number(settings.dashboardSessionTimeoutMin || 60),
    dashboardAdminPassword: $('#setDashboardAdminPassword') ? $('#setDashboardAdminPassword').value : '',
    dashboardReadOnlyPassword: $('#setDashboardReadOnlyPassword') ? $('#setDashboardReadOnlyPassword').value : '',
    enableAutoTrace: $('#setEnableAutoTrace') ? $('#setEnableAutoTrace').checked : false,
    monitorView: preferredMonitorView(),
    mtrTableLayout: $('#mtrTableLayout') ? $('#mtrTableLayout').value : (settings.mtrTableLayout || 'comfort'),
    mtrCompactRows: $('#mtrCompactRows') ? $('#mtrCompactRows').checked : !!settings.mtrCompactRows,
    mtrPanelsCollapsed: $('#view-mtr') ? $('#view-mtr').classList.contains('mtr-panels-hidden') : !!settings.mtrPanelsCollapsed
  });
  settings = await post('/api/settings', st);
  toast(t('toastSaved'));
  if($('#setDashboardAdminPassword')) $('#setDashboardAdminPassword').value='';
  if($('#setDashboardReadOnlyPassword')) $('#setDashboardReadOnlyPassword').value='';
  await loadSettings();
  await refreshAll();
}

function formatBytes(value){
  const n=Number(value||0); if(!Number.isFinite(n)||n<=0) return '0 B';
  const units=['B','KB','MB','GB','TB']; let v=n, i=0;
  while(v>=1024 && i<units.length-1){v/=1024;i++;}
  return `${v.toFixed(i>=3?2:i>=2?1:0)} ${units[i]}`;
}
function formatUptime(seconds){
  seconds=Math.max(0,Number(seconds||0));
  const d=Math.floor(seconds/86400), h=Math.floor((seconds%86400)/3600), m=Math.floor((seconds%3600)/60);
  return `${d?d+'g ':''}${h}h ${m}m`;
}
function renderApplicationHealth(h){
  const el=$('#applicationHealthInfo'); if(!el) return;
  if(!h){ el.textContent='Diagnostica Admin non disponibile per questa sessione.'; return; }
  const lan=h.lan||{};
  const lines=[
    `Versione: ${h.version||FRONTEND_VERSION}`,
    `Uptime: ${formatUptime(h.uptimeSec)}`,
    `Stato memoria: ${h.memoryState||'-'}`,
    `RAM privata processo: ${formatBytes(h.processPrivateBytes)}`,
    `Working set: ${formatBytes(h.processWorkingSetBytes)}`,
    `Heap allocato / in uso / riservato: ${formatBytes(h.heapAllocBytes)} / ${formatBytes(h.heapInuseBytes)} / ${formatBytes(h.heapSysBytes)}`,
    `Heap idle / stack: ${formatBytes(h.heapIdleBytes)} / ${formatBytes(h.stackInuseBytes)}`,
    `Crescita stimata: ${formatBytes(Math.abs(Number(h.memoryGrowthBytesPerHour||0)))}/h ${Number(h.memoryGrowthBytesPerHour||0)<0?'(in calo)':''}`,
    `Goroutine / GC: ${h.goroutines??'-'} / ${h.gcCycles??'-'}`,
    `Monitor attivi / in pausa: ${h.activeMonitors??0} / ${h.pausedMonitors??0}`,
    `Campioni RAM / in coda / persistiti: ${h.residentHistoryPoints??0} / ${h.pendingHistoryPoints??0} / ${h.persistedHistoryThisRun??0}`,
    `Storico compattato / migrazioni legacy / scarti storage: ${h.compactedHistoryThisRun??0} / ${h.legacyHistoryMigratedFiles??0} / ${h.droppedHistoryThisRun??0}`,
    `Writer storico: ${h.historyFlushRunning?'attivo':'in attesa'} · ultimo salvataggio ${h.lastHistorySave?fmtTime(h.lastHistorySave):'-'}`,
    `Ultima compattazione: ${h.lastHistoryCompaction?fmtTime(h.lastHistoryCompaction):'-'}`,
    `WinMTR attivi / punti residenti / eventi: ${h.mtrActiveTargets??0} / ${h.mtrResidentHistoryPoints??0} / ${h.mtrResidentEvents??0}`,
    `Ping worker attivi / coda / completati: ${h.activePingWorkers??0} / ${h.queuedPingWorkers??0} / ${h.completedPings??0}`,
    `Client LAN / richieste attive / sessioni: ${lan.connectedClients??0} / ${lan.activeRequests??0} / ${lan.activeSessions??0}`,
    `Storico / log / report su disco: ${formatBytes(h.historyStorageBytes)} / ${formatBytes(h.logStorageBytes)} / ${formatBytes(h.reportStorageBytes)}`,
    `Spazio disco libero: ${formatBytes(h.diskFreeBytes)} · storage ${h.storageState||'-'}`,
    `Bind / modalità: ${h.bind||'-'} / ${h.accessMode||'-'}`
  ];
  const warnings=Array.isArray(h.warnings)?h.warnings:[];
  if(warnings.length){ lines.push('', 'Avvisi:'); warnings.forEach(w=>lines.push(`- ${w}`)); }
  el.textContent=lines.join('\n');
  el.dataset.state=String(h.memoryState||'').toLowerCase();
}
async function loadApplicationHealth(force=false){
  const now=Date.now();
  if(!force && applicationHealthCache && now-lastApplicationHealthFetchAt<10000){ renderApplicationHealth(applicationHealthCache); return applicationHealthCache; }
  try{
    applicationHealthCache=await api('/api/app/health-detailed',{timeoutMs:3500});
    lastApplicationHealthFetchAt=now;
    renderApplicationHealth(applicationHealthCache);
    return applicationHealthCache;
  }catch(e){
    if(e.code==='FORBIDDEN'){ renderApplicationHealth(null); return null; }
    const el=$('#applicationHealthInfo'); if(el) el.textContent='Salute applicazione non disponibile: '+classifyApiError(e);
    return null;
  }
}

function safeUI(name, fn){
  try { return fn(); }
  catch(e){
    console.warn('UI render error in '+name, e);
    backendStatus.lastError = 'Errore interfaccia: '+name+' - '+(e.message||e);
    lastCanvasError = {message: backendStatus.lastError, view: currentView, width: innerWidth, height: innerHeight, dpr: window.devicePixelRatio || 1, time: new Date().toISOString()};
    return null;
  }
}

async function refreshAll(){
  if(refreshInFlight) return;
  refreshInFlight = true;
  const now = Date.now();
  try{
    setBackendState(backendStatus.state || 'unknown', backendStateMessage(backendStatus.state));
    const largeMode = (Array.isArray(monitors) && monitors.length >= 100) || String(settings.performanceProfile||'').toLowerCase().includes('large');
    const fullLatencyNeeded = !monitors.length || !lastLatencyChangeCursor || (now - lastFullLatencyFetchAt) > (largeMode ? 15000 : 7000);
    const latencyPath = fullLatencyNeeded ? '/api/latency/monitors/light' : `/api/latency/changes?since=${encodeURIComponent(lastLatencyChangeCursor)}`;
    const mtrPath = currentView==='mtr' ? '/api/mtr/targets?history=1' : '/api/mtr/targets?history=0';
    const slowNeeded = currentView==='dashboard' || currentView==='status' || currentView==='events' || (now - lastSlowCacheFetchAt) > 10000;
    const inventoryNeeded = slowNeeded || currentView==='destinations';
    const targetSuspensionNeeded = currentView==='destinations';
    const [status, latPayload, evs, mtr, statusSummary, incidents, worstDestinations, recentIncidents, operations, inventory, reliability, targetSuspension] = await Promise.all([
      api('/api/app/status'),
      api(latencyPath),
      slowNeeded ? apiSoft('/api/latency/events', eventsCache) : Promise.resolve(eventsCache),
      apiSoft(mtrPath, mtrOverview || {targets: []}),
      slowNeeded ? apiSoft('/api/status/summary', statusSummaryCache) : Promise.resolve(statusSummaryCache),
      slowNeeded ? apiSoft('/api/incidents', incidentsCache) : Promise.resolve(incidentsCache),
      slowNeeded ? apiSoft('/api/status/worst-destinations?period=6h&limit=5', worstDestinationsCache) : Promise.resolve(worstDestinationsCache),
      slowNeeded ? apiSoft('/api/status/recent-incidents?limit=5', recentIncidentsCache) : Promise.resolve(recentIncidentsCache),
      slowNeeded ? apiSoft('/api/operations/summary', operationsCache, {timeoutMs:4500}) : Promise.resolve(operationsCache),
      inventoryNeeded ? apiSoft('/api/targets/inventory', targetInventoryCache, {timeoutMs:4500}) : Promise.resolve(targetInventoryCache),
      slowNeeded ? apiSoft('/api/reliability/summary', reliabilityCache, {timeoutMs:4500}) : Promise.resolve(reliabilityCache),
      targetSuspensionNeeded ? apiSoft('/api/targets/suspension/state', targetSuspensionCache, {timeoutMs:4500}) : Promise.resolve(targetSuspensionCache)
    ]);
    if(fullLatencyNeeded || Array.isArray(latPayload)){
      monitors = Array.isArray(latPayload) ? latPayload : (latPayload?.monitors || []);
      lastFullLatencyFetchAt = now;
    }else if(latPayload && Array.isArray(latPayload.monitors)){
      mergeMonitorChanges(latPayload.monitors);
    }
    if(latPayload && latPayload.updated) lastLatencyChangeCursor = latPayload.updated;
    else lastLatencyChangeCursor = new Date().toISOString();
    eventsCache = evs || [];
    statusSummaryCache = statusSummary || null;
    incidentsCache = incidents || [];
    if(currentView === 'latency') renderRightDockEvents();
    worstDestinationsCache = worstDestinations || [];
    recentIncidentsCache = recentIncidents || [];
    operationsCache = operations || operationsCache;
    targetInventoryCache = inventory || targetInventoryCache || operationsCache?.inventory || null;
    if(currentView==='destinations' && (!monitors.length) && targetInventoryCache && Number(targetInventoryCache.totalTargets||targetInventoryCache.total||0)>0 && (now-lastFrontendRecoveryAt)>5000){
      lastFrontendRecoveryAt = now;
      lastFullLatencyFetchAt = 0;
      lastLatencyChangeCursor = '';
    }
    reliabilityCache = reliability || reliabilityCache || null;
    targetSuspensionCache = targetSuspension || targetSuspensionCache || computeLocalTargetSuspensionStatus();
    mtrOverview = mtr || {targets: []};
    if(slowNeeded) lastSlowCacheFetchAt = now;
    renderOnlyWhenView('renderDashboard', ['dashboard'], () => renderDashboard(status));
    renderOnlyWhenView('renderDashboardUsefulMetrics', ['dashboard'], () => renderDashboardUsefulMetrics());
    renderOnlyWhenView('renderOperationsIntelligence', ['dashboard'], () => renderOperationsIntelligence());
    renderOnlyWhenView('renderReliabilityDashboard', ['dashboard'], () => renderReliabilityDashboard());
    renderOnlyWhenView('renderIncidents', ['dashboard','events'], () => renderIncidents(incidentsCache));
    renderOnlyWhenView('renderMonitors', ['latency','destinations'], () => renderMonitors());
    renderOnlyWhenView('renderEvents', ['dashboard','events'], () => renderEvents(eventsCache));
    renderOnlyWhenView('renderAlerts', ['dashboard','events'], () => renderAlerts(eventsCache));
    renderOnlyWhenView('renderUnifiedEvents', ['events'], () => renderUnifiedEvents());
    if(currentView==='mtr') safeUI('renderMTRTargets', () => renderMTRTargets());
    safeUI('renderPaths', () => renderPaths(status.paths));
    if((currentView==='settings' || currentView==='about') && (slowNeeded || !applicationHealthCache)) loadApplicationHealth(false);
    safeUI('aboutInfo', () => { const el=$('#aboutInfo'); if(el) el.textContent = JSON.stringify({version: status.version, url: status.url, paths: status.paths}, null, 2); });
    backendStatus.lastOk = new Date();
    consecutiveBackendErrors = 0;
    backendStatus.lastError = '';
    if(['unknown','offline','token','auth','forbidden','error'].includes(normalizeBackendState(backendStatus.state))) setBackendState('online', t('backendOnline'));
    safeUI('refreshDestinationActionBindings', () => refreshDestinationActionBindings());
  }catch(e){
    consecutiveBackendErrors++;
    backendStatus.lastError = classifyApiError(e);
    const state = e.code==='TOKEN' ? 'token' : (consecutiveBackendErrors >= 2 ? 'offline' : 'slow');
    setBackendState(state, backendStatus.lastError);
    console.warn(e);
  } finally { refreshInFlight = false; }
}

function mergeMonitorChanges(changes=[]){
  if(!Array.isArray(changes) || !changes.length) return;
  const byId = new Map(monitors.map(m=>[m.id,m]));
  // Each change is a full snapshot. Merging it into the old one kept the fields
  // that Go omits when they are zero: after a 0 ms RTT the GUI showed the old one.
  changes.forEach(m=>{ if(m && m.id) byId.set(m.id, m); });
  monitors = Array.from(byId.values());
}


// v10.0.20 - Dashboard KPI Text Spacing And Readability Fix
// Scope: Home / Dashboard only. Removes the large NOC Health Trend panel from Home while keeping KPI, priority and compact operational charts.
const DASHBOARD_COMPACT_MAX_POINTS = 2400;
let dashboardCompactHealthBuffer = [];
let dashboardCompactRange = 'session';

function dashNum(v, fallback=0){
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
}
function dashClamp(v, min=0, max=100){
  const n = Number(v);
  if(!Number.isFinite(n)) return min;
  return Math.max(min, Math.min(max, n));
}
function dashboardOpenIncidentsCount(){
  return (incidentsCache || []).filter(i => String(i.status||'').toLowerCase() === 'open').length;
}
function dashboardCurrentMetrics(status){
  const ov = (status && status.latency) || {};
  const ops = operationsCache || {};
  const cov = ops.coverage || {};
  const sched = ops.scheduler || {};
  const opsHealth = ops.health || statusSummaryCache || {};
  const online = dashNum(ov.online ?? statusSummaryCache?.online, 0);
  const offline = dashNum(ov.offline ?? statusSummaryCache?.down ?? statusSummaryCache?.offline, 0);
  const warning = dashNum(ov.warning ?? statusSummaryCache?.warning, 0);
  const openIncidents = dashboardOpenIncidentsCount();
  const enabled = dashNum(cov.enabled ?? cov.total ?? (online + offline + warning), online + offline + warning);
  const imported = dashNum(cov.imported ?? cov.total ?? enabled, enabled);
  const neverTested = dashNum(cov.neverTested ?? reliabilityCache?.unverified, 0);
  const late = dashNum(cov.late ?? 0, 0);
  const unverified = Math.max(0, dashNum(cov.neverTested ?? reliabilityCache?.unverified ?? late, 0));
  const health = dashClamp(opsHealth.score ?? opsHealth.healthScore ?? ov.healthScore ?? 100);
  const schedulerOk = dashNum(cov.skipped ?? sched.queueLength ?? 0, 0) === 0 && late === 0;
  return {
    ts: Date.now(),
    health, online, offline, warning, openIncidents,
    enabled, imported, neverTested, late, unverified,
    avgLatencyMs: dashNum(ov.avgLatencyExactMs ?? ov.avgLatencyMs, 0),
    schedulerOk,
    schedulerLabel: schedulerOk ? 'Scheduler OK' : 'Scheduler attenzione',
    status: opsHealth.status || opsHealth.healthStatus || ov.healthStatus || '-',
    issue: opsHealth.issue || opsHealth.healthIssue || ov.healthIssue || ''
  };
}
function recordDashboardCompactPoint(status){
  if(currentView !== 'dashboard') return;
  const p = dashboardCurrentMetrics(status || {});
  const last = dashboardCompactHealthBuffer[dashboardCompactHealthBuffer.length - 1];
  if(last && p.ts - last.ts < 2500){ Object.assign(last, p); return; }
  dashboardCompactHealthBuffer.push(p);
  if(dashboardCompactHealthBuffer.length > DASHBOARD_COMPACT_MAX_POINTS){
    dashboardCompactHealthBuffer = dashboardCompactHealthBuffer.slice(-DASHBOARD_COMPACT_MAX_POINTS);
  }
}
function dashboardCompactVisiblePoints(){
  if(dashboardCompactRange === '15m'){
    const cut = Date.now() - 15 * 60 * 1000;
    return dashboardCompactHealthBuffer.filter(p => p.ts >= cut);
  }
  return dashboardCompactHealthBuffer.slice();
}
function dashboardDownsample(points, max=120){
  if(!Array.isArray(points) || points.length <= max) return points || [];
  const step = Math.ceil(points.length / max);
  const out = [];
  for(let i=0;i<points.length;i+=step) out.push(points[i]);
  const last = points[points.length - 1];
  if(out[out.length - 1] !== last) out.push(last);
  return out;
}
function setDashboardCompactRange(range){
  dashboardCompactRange = range === '15m' ? '15m' : 'session';
  renderDashboardCompactHome(null, false);
}
function dashboardLinePath(points, key, dims){
  if(!Array.isArray(points) || points.length < 2) return '';
  const firstTs = points[0].ts, lastTs = points[points.length-1].ts;
  const span = Math.max(1, lastTs - firstTs);
  return points.map((p,i)=>{
    const x = dims.left + ((p.ts - firstTs) / span) * dims.width;
    const y = dims.top + (100 - dashClamp(p[key])) / 100 * dims.height;
    return `${i===0?'M':'L'}${x.toFixed(1)} ${y.toFixed(1)}`;
  }).join(' ');
}
function renderDashboardHealthTrend(){
  const panel = $('#dashboardHealthTrendPanel');
  const svg = $('#dashboardHealthTrendChart');
  if(!panel || !svg) return;
  const points = dashboardCompactVisiblePoints();
  const empty = $('#dashboardHealthTrendEmpty');
  const legend = $('#dashboardHealthTrendLegend');
  const rangeLabel = $('#dashboardHealthRangeLabel');
  if(rangeLabel) rangeLabel.textContent = dashboardCompactRange === '15m' ? '15 min' : 'Sessione';
  const select = $('#dashboardHealthRangeSelect');
  if(select && select.value !== dashboardCompactRange) select.value = dashboardCompactRange;
  if(!points.length){
    svg.innerHTML = '';
    if(empty) empty.classList.remove('hidden');
    if(legend) legend.innerHTML = '<span>Raccolta dati sessione in corso…</span>';
    return;
  }
  if(points.length < 2){
    svg.innerHTML = '';
    if(empty) empty.classList.remove('hidden');
    if(legend) legend.innerHTML = `<span>Health ${esc(Math.round(points[0].health))}/100</span><span>Servono almeno due refresh per il trend</span>`;
    return;
  }
  if(empty) empty.classList.add('hidden');
  const chartPoints = dashboardDownsample(points, 120);
  const dims = {left:42, top:16, width:760, height:150};
  const ticks = [0,25,50,75,100].map(t=>{
    const y = dims.top + (100-t)/100*dims.height;
    return `<line class="dashboard-compact-chart-gridline" x1="${dims.left}" y1="${y.toFixed(1)}" x2="${dims.left+dims.width}" y2="${y.toFixed(1)}"></line><text class="dashboard-compact-chart-axis" x="10" y="${(y+4).toFixed(1)}">${t}</text>`;
  }).join('');
  const start = chartPoints[0], end = chartPoints[chartPoints.length-1], last = points[points.length-1];
  svg.setAttribute('viewBox', '0 0 830 204');
  svg.innerHTML = `${ticks}<line class="dashboard-compact-axis-line" x1="${dims.left}" y1="${dims.top+dims.height}" x2="${dims.left+dims.width}" y2="${dims.top+dims.height}"></line><path class="dashboard-health-score-line" d="${dashboardLinePath(chartPoints, 'health', dims)}"></path><circle class="dashboard-health-score-dot" cx="${(dims.left+dims.width).toFixed(1)}" cy="${(dims.top + (100 - dashClamp(last.health))/100*dims.height).toFixed(1)}" r="4"></circle><text class="dashboard-compact-chart-axis" x="${dims.left}" y="196">${esc(fmtTime(start.ts))}</text><text class="dashboard-compact-chart-axis end" x="${dims.left+dims.width}" y="196">${esc(fmtTime(end.ts))}</text>`;
  if(legend){
    const prev = points[Math.max(0, points.length-5)];
    const delta = Math.round(Number(last.health||0) - Number(prev.health||0));
    const trend = Math.abs(delta) <= 2 ? 'stabile' : (delta > 0 ? `+${delta} in miglioramento` : `${delta} in calo`);
    legend.innerHTML = `<span><i class="health"></i>Health ${esc(Math.round(last.health))}/100</span><span>${esc(trend)}</span><span>${esc(dashboardCompactRange === '15m' ? 'ultimi 15 min' : 'sessione corrente')}</span>`;
  }
}
function renderDashboardDonutSegment(cls, value, total, offset){
  const circumference = 251.327;
  const len = total > 0 ? Math.max(0, (Number(value || 0) / total) * circumference) : 0;
  const dash = `${len.toFixed(2)} ${(circumference - len).toFixed(2)}`;
  return `<circle class="dashboard-donut-segment ${esc(cls)}" cx="58" cy="58" r="40" stroke-dasharray="${dash}" stroke-dashoffset="${(-offset).toFixed(2)}"></circle>`;
}
function renderDashboardTargetState(metrics){
  const svg = $('#dashboardTargetStateChart');
  const legend = $('#dashboardTargetStateLegend');
  if(!svg || !metrics) return;
  const online = dashNum(metrics.online), warning = dashNum(metrics.warning), offline = dashNum(metrics.offline), unverified = dashNum(metrics.unverified);
  const total = Math.max(1, online + warning + offline + unverified);
  let offset = 0;
  const parts = [
    ['online', online], ['warning', warning], ['offline', offline], ['unverified', unverified]
  ];
  const segments = parts.map(([cls,val])=>{ const html = renderDashboardDonutSegment(cls, val, total, offset); offset += (val/total) * 251.327; return html; }).join('');
  svg.setAttribute('viewBox', '0 0 116 116');
  svg.innerHTML = `<circle class="dashboard-donut-track" cx="58" cy="58" r="40"></circle>${segments}<text class="dashboard-donut-total" x="58" y="54">${esc(total)}</text><text class="dashboard-donut-label" x="58" y="70">target</text>`;
  if(legend){
    const pctOf = (v)=> total > 0 ? `${((v/total)*100).toFixed(1)}%` : '0%';
    legend.innerHTML = `<div><span><i class="online"></i>Online</span><b>${esc(online)} <small>${esc(pctOf(online))}</small></b></div><div><span><i class="warning"></i>Warning</span><b>${esc(warning)} <small>${esc(pctOf(warning))}</small></b></div><div><span><i class="offline"></i>Offline</span><b>${esc(offline)} <small>${esc(pctOf(offline))}</small></b></div><div><span><i class="unverified"></i>Non verificati</span><b>${esc(unverified)} <small>${esc(pctOf(unverified))}</small></b></div>`;
  }
}
function renderDashboardMainProblems(metrics){
  const el = $('#dashboardMainProblemsBars');
  if(!el || !metrics) return;
  const rows = [
    ['Offline reali', dashNum(metrics.offline), 'offline'],
    ['Warning', dashNum(metrics.warning), 'warning'],
    ['Non verificati', dashNum(metrics.unverified), 'unverified'],
    ['Incidenti aperti', dashNum(metrics.openIncidents), 'incidents']
  ];
  const max = Math.max(1, ...rows.map(r=>r[1]));
  el.innerHTML = rows.map(([label,value,cls])=>`<div class="dashboard-problem-row"><span>${esc(label)}</span><div class="dashboard-problem-track"><i class="${esc(cls)}" style="width:${Math.max(3, (value/max)*100).toFixed(1)}%"></i></div><b>${esc(value)}</b></div>`).join('');
}
function dashboardHealthScoreClass(score){
  const s = Number(score || 0);
  if(s >= 85) return 'ok';
  if(s >= 65) return 'warn';
  return 'bad';
}
function dashboardHealthGroupRows(){
  const opsGroups = Array.isArray(operationsCache?.groups) ? operationsCache.groups : [];
  const statusGroups = Array.isArray(statusSummaryCache?.groups) ? statusSummaryCache.groups : [];
  const source = opsGroups.length ? opsGroups : statusGroups;
  return source.map(g=>{
    const score = dashClamp(g.healthScore ?? g.score ?? 100);
    return {
      name: String(g.group || g.name || '-'),
      score,
      total: dashNum(g.total ?? g.count ?? g.targets, 0),
      avgLatencyMs: g.latencyAvailable === false ? -1 : dashNum(g.avgLatencyMs ?? g.avgLatency, -1),
      lossAvailable: g.lossAvailable !== false,
      avgLoss: dashNum(g.avgLoss ?? g.loss ?? g.packetLoss ?? 0, 0),
      geo: dashNum(g.warningGeographic ?? g.geoWarnings ?? 0, 0)
    };
  }).sort((a,b)=>{
    const byScore = a.score - b.score;
    if(Math.abs(byScore) > 0.01) return byScore;
    return (b.avgLoss - a.avgLoss) || (b.geo - a.geo) || String(a.name).localeCompare(String(b.name));
  });
}
// Oldest health score of the last 15 minutes. The previous code compared with six
// points before (about 15 seconds) and still wrote "ultimi 15 min".
function dashboardTrend15m(score, buffer, now){
  const first = (buffer || []).find(p => p.ts >= now - 15*60000);
  return first && Number.isFinite(Number(first.health)) ? Math.round(score - Number(first.health)) : 0;
}
function dashboardTrendSpan(buffer, now){
  const first = (buffer || []).find(p => p.ts >= now - 15*60000);
  const minutes = first ? Math.round((now - first.ts)/60000) : 0;
  return minutes <= 1 ? 'ultimo minuto' : `ultimi ${minutes} min`;
}
function renderDashboardHealthGroupChart(){
  const el = $('#dashboardHealthGroupBars');
  if(!el) return;
  const rows = dashboardHealthGroupRows();
  if(!rows.length){
    el.innerHTML = '<div class="dashboard-chart-empty-inline">Nessun gruppo disponibile.</div>';
    return;
  }
  el.innerHTML = rows.slice(0,5).map(g=>{
    const cls = dashboardHealthScoreClass(g.score);
    const score = Math.round(g.score);
    const lat = g.avgLatencyMs >= 0 ? ms(g.avgLatencyMs) : 'N/D';
    return `<div class="dashboard-health-group-row">
      <div class="dashboard-health-group-name"><strong title="${esc(g.name)}">${esc(g.name)}</strong><small>${esc(g.total)} target · ${esc(lat)} · loss ${g.lossAvailable ? pct(g.avgLoss) : 'N/D'}</small></div>
      <div class="dashboard-health-group-track"><i class="${esc(cls)}" style="width:${Math.max(4, Math.min(100, score)).toFixed(1)}%"></i></div>
      <span class="score-pill ${esc(cls)}">${esc(score)} / 100</span>
    </div>`;
  }).join('');
}
function renderDashboardPriorityStrip(metrics){
  const el = $('#dashboardPriorityStrip');
  if(!el || !metrics) return;
  const stateClass = metrics.offline > 0 ? 'bad' : (metrics.warning > 0 || metrics.unverified > 0 ? 'warn' : 'ok');
  const stateText = metrics.offline > 0 ? 'Priorità adesso' : (metrics.warning > 0 ? 'Da monitorare' : 'Tutto sotto controllo');
  el.innerHTML = `<div class="dashboard-priority-main ${esc(stateClass)}"><strong>${esc(stateText)}:</strong><span><i class="offline"></i>${esc(metrics.offline)} offline reali</span><span><i class="warning"></i>${esc(metrics.warning)} warning</span><span><i class="unverified"></i>${esc(metrics.unverified)} non verificati</span><span><i class="scheduler"></i>${esc(metrics.schedulerLabel)}</span></div><small>Ultimo aggiornamento: ${esc(fmtTime(metrics.ts))}</small>`;
}
function renderDashboardCompactHome(status, record=false){
  const container = $('#view-dashboard.dashboard-compact-home');
  if(!container) return;
  if(record && status) recordDashboardCompactPoint(status);
  const metrics = dashboardCompactHealthBuffer[dashboardCompactHealthBuffer.length-1] || dashboardCurrentMetrics(status || {});
  renderDashboardPriorityStrip(metrics);
  // v10.0.20: NOC Health Trend panel removed from Home; keep remaining compact charts only.
  renderDashboardTargetState(metrics);
  renderDashboardMainProblems(metrics);
  renderDashboardHealthGroupChart();
}


// v10.0.20 - Dashboard KPI Text Spacing And Readability Fix
// Scope: Home/Dashboard KPI row only. No backend/API/core changes.
function dashboardCountOpenIncidentTypes(){
  const rows = (incidentsCache || []).filter(i => String(i.status||'').toLowerCase() === 'open');
  let critical = 0;
  let warning = 0;
  let lastTs = 0;
  rows.forEach(i=>{
    const sev = String(i.severity || i.type || i.reason || '').toUpperCase();
    const isCritical = sev.includes('CRITICAL') || sev.includes('DOWN') || sev.includes('TIMEOUT') || sev.includes('DNS ERROR');
    if(isCritical) critical++; else warning++;
    const t = Date.parse(i.startedAt || i.updatedAt || i.resolvedAt || '');
    if(Number.isFinite(t) && t > lastTs) lastTs = t;
  });
  return {critical, warning, total: rows.length, lastTs};
}
function dashboardRelativeAge(ts){
  const n = Number(ts || 0);
  if(!Number.isFinite(n) || n <= 0) return 'N/D';
  const sec = Math.max(0, Math.round((Date.now() - n) / 1000));
  if(sec < 60) return `${sec}s fa`;
  const min = Math.round(sec / 60);
  if(min < 60) return `${min}m fa`;
  const h = Math.round(min / 60);
  return `${h}h fa`;
}
function dashboardPct(value, total){
  const n = Number(value || 0), d = Number(total || 0);
  if(!Number.isFinite(n) || !Number.isFinite(d) || d <= 0) return '0,0%';
  return `${((n/d)*100).toFixed(1).replace('.',',')}%`;
}
function dashboardSetWidth(id, value){
  const el = $(id);
  if(el) el.style.width = `${Math.max(0, Math.min(100, Number(value || 0))).toFixed(1)}%`;
}
function dashboardKpiClass(el, level){
  if(!el) return;
  el.classList.remove('is-ok','is-warn','is-bad','is-info','is-violet');
  el.classList.add(level || 'is-info');
}
function dashboardEstimateLatestIncidentAge(){
  const rows = (incidentsCache || []).filter(i => String(i.status||'').toLowerCase() === 'open');
  let lastTs = 0;
  rows.forEach(i=>{
    const t = Date.parse(i.startedAt || i.updatedAt || '');
    if(Number.isFinite(t) && t > lastTs) lastTs = t;
  });
  return dashboardRelativeAge(lastTs);
}
function renderDashboardIntelligentKpis(status, metrics){
  metrics = metrics || dashboardCurrentMetrics(status || {});
  const ov = (status && status.latency) || {};
  const ops = operationsCache || {};
  const health = ops.health || statusSummaryCache || {};
  const total = Math.max(0, dashNum(ov.total ?? metrics.enabled ?? metrics.imported ?? (metrics.online + metrics.warning + metrics.offline + metrics.unverified), 0));
  const online = dashNum(metrics.online, 0);
  const offline = dashNum(metrics.offline, 0);
  const warning = dashNum(metrics.warning, 0);
  const openInc = dashNum(metrics.openIncidents, 0);
  const unverified = dashNum(metrics.unverified, 0);
  const score = Math.round(dashClamp(metrics.health, 0, 100));
  const warningReal = dashNum(health.warningReal ?? metrics.warningReal, 0);
  const warningGeo = dashNum(health.warningGeographic ?? metrics.warningGeographic ?? Math.max(0, warning - warningReal), 0);
  const offlineConfirmed = dashNum(health.offline ?? offline, offline);
  const timeoutCount = dashNum(health.timeout ?? health.timeouts ?? 0, 0);
  const incidentBreakdown = dashboardCountOpenIncidentTypes();
  const avgJitter = dashNum(ops.health?.avgJitterMs ?? ov.avgJitterMs ?? ov.jitterMs, NaN);
  const avgLoss = ops.health?.lossAvailable === false ? NaN : dashNum(ops.health?.avgLoss ?? ov.avgLoss, NaN);
  const trendNow = Date.now();
  const delta = dashboardTrend15m(score, dashboardCompactHealthBuffer, trendNow);
  const trendSpan = dashboardTrendSpan(dashboardCompactHealthBuffer, trendNow);
  const trendText = Math.abs(delta) <= 2 ? 'Trend: stabile' : `Trend: ${delta > 0 ? '+' : ''}${delta} ${trendSpan}`;
  const priorityText = offline > 0 ? 'alta' : (warningReal > 0 ? 'media' : (warning > 0 ? 'bassa' : 'normale'));

  const statHealth = $('#statHealth');
  if(statHealth) statHealth.textContent = `${score} / 100`;
  $('#statHealthText') && ($('#statHealthText').textContent = String(metrics.status || health.status || '-'));
  $('#statHealthDetail') && ($('#statHealthDetail').textContent = `Cause: ${offline} offline • ${warning} warning`);
  dashboardSetWidth('#statHealthMeter', score);

  const onlinePct = total > 0 ? (online / total) * 100 : 0;
  $('#statOnline') && ($('#statOnline').textContent = total > 0 ? `${online} / ${total}` : `${online}`);
  $('#statOnlineText') && ($('#statOnlineText').textContent = `${dashboardPct(online, total)} attivi`);
  $('#statOnlineDetail') && ($('#statOnlineDetail').textContent = unverified > 0 ? `${unverified} non verificati` : 'Copertura attiva');
  dashboardSetWidth('#statOnlineMeter', onlinePct);

  $('#statOffline') && ($('#statOffline').textContent = `${offline}`);
  $('#statOfflineText') && ($('#statOfflineText').textContent = `${offlineConfirmed} confermati • ${timeoutCount} timeout`);
  $('#statOfflineDetail') && ($('#statOfflineDetail').textContent = `Ultimo evento: ${dashboardEstimateLatestIncidentAge()}`);
  dashboardSetWidth('#statOfflineMeter', total > 0 ? (offline / total) * 100 : offline > 0 ? 100 : 0);

  $('#statWarning') && ($('#statWarning').textContent = `${warning}`);
  $('#statWarningText') && ($('#statWarningText').textContent = `${warningReal} reali • ${warningGeo} geografici`);
  $('#statWarningDetail') && ($('#statWarningDetail').textContent = `Priorità: ${priorityText}`);
  dashboardSetWidth('#statWarningMeter', total > 0 ? (warning / total) * 100 : warning > 0 ? 100 : 0);

  $('#statAvg') && ($('#statAvg').textContent = `${ms(Object.prototype.hasOwnProperty.call(ov,"avgLatencyExactMs")?ov.avgLatencyExactMs:(ov.avgLatencyMs||null))}`);
  $('#statAvgText') && ($('#statAvgText').textContent = 'avg live');
  const latencyDetail = Number.isFinite(avgJitter) ? `jitter ${ms(avgJitter)} • loss ${Number.isFinite(avgLoss) ? pct(avgLoss) : 'N/D'}` : `loss ${Number.isFinite(avgLoss) ? pct(avgLoss) : 'N/D'} • live`;
  $('#statLatencyDetail') && ($('#statLatencyDetail').textContent = latencyDetail);
  dashboardSetWidth('#statLatencyMeter', Math.min(100, dashNum(ov.avgLatencyExactMs ?? ov.avgLatencyMs, 0) / 2.5));

  $('#statOpenIncidents') && ($('#statOpenIncidents').textContent = `${openInc}`);
  $('#statIncidentsText') && ($('#statIncidentsText').textContent = `${incidentBreakdown.critical} critical • ${incidentBreakdown.warning} warning`);
  $('#statIncidentsDetail') && ($('#statIncidentsDetail').textContent = `Ultimo: ${dashboardRelativeAge(incidentBreakdown.lastTs)}`);
  dashboardSetWidth('#statIncidentsMeter', Math.min(100, openInc));

  dashboardKpiClass(document.querySelector('.dashboard-kpi-health'), score >= 80 ? 'is-ok' : score >= 55 ? 'is-warn' : 'is-bad');
  dashboardKpiClass(document.querySelector('.dashboard-kpi-online'), onlinePct >= 90 ? 'is-ok' : onlinePct >= 70 ? 'is-warn' : 'is-bad');
  dashboardKpiClass(document.querySelector('.dashboard-kpi-offline'), offline > 0 ? 'is-bad' : 'is-ok');
  dashboardKpiClass(document.querySelector('.dashboard-kpi-warning'), warning > 0 ? 'is-warn' : 'is-ok');
  dashboardKpiClass(document.querySelector('.dashboard-kpi-latency'), 'is-info');
  dashboardKpiClass(document.querySelector('.dashboard-kpi-incidents'), openInc > 0 ? 'is-violet' : 'is-ok');
}

function renderDashboard(status){
  lastDashboardStatus = status;
  const ov = status.latency || {};
  const opsHealth = operationsCache?.health || statusSummaryCache || {};
  $('#engineBadge') && ($('#engineBadge').textContent = ov.icmpEngine || '-');
  $('#healthIssue') && ($('#healthIssue').textContent = opsHealth.issue || opsHealth.healthIssue || ov.healthIssue || '-');
  $('#latencyRunBadge') && ($('#latencyRunBadge').textContent = ov.running ? 'RUNNING' : 'PAUSED');
  $('#latencyRunBadge') && ($('#latencyRunBadge').className = `badge ${ov.running?'UP':'PAUSED'}`);
  renderDashboardCompactHome(status, true);
  const metrics = dashboardCompactHealthBuffer[dashboardCompactHealthBuffer.length-1] || dashboardCurrentMetrics(status || {});
  renderDashboardIntelligentKpis(status, metrics);
}


function statusClass(st){ return String(st||'UNKNOWN').toUpperCase().replace(/\s+/g,'_'); }
function renderIncidents(incidents){
  const f=$('#incidentFilter')?.value || 'all';
  const rows=(incidents||[]).filter(i=> f==='all' || String(i.status||'').toLowerCase()===f);
  $('#incidentList') && ($('#incidentList').innerHTML = rows.slice(0,240).map(incidentHTML).join('') || `<div class="event">${t('noOpenIncidents')}</div>`);
}
function incidentHTML(i){
  const cls = String(i.status||'').toLowerCase()==='resolved'?'resolved':'open';
  return `<article class="incident-card ${cls}"><header><strong>${esc(i.monitor||i.host||'-')}</strong>${badge(i.severity||i.status)}</header><p>${esc(i.message||'-')}</p><small class="muted">${esc(i.type)} · ${esc(i.group||'-')} · ${fmtTime(i.startedAt)} · ${esc(i.duration||'')}</small><br><small class="muted">${esc(i.metrics||'')}</small></article>`;
}

async function heartbeat(force=false){
  // Never run parallel health probes: forced retries/UI clicks must coalesce too.
  if(backendStatus.pending) return;
  backendStatus.pending = true;
  try{
    const start = performance.now();
    const h = await api('/api/health', {timeoutMs: 2200});
    const elapsed = performance.now() - start;
    backendStatus.lastOk = new Date(); backendStatus.lastError=''; backendStatus.reconnectDelay=2000;
    if(heartbeatRetryTimer){ clearTimeout(heartbeatRetryTimer); heartbeatRetryTimer=null; }
    setBackendState(elapsed>1800?'slow':'online', elapsed>1800?t('backendSlow'):t('backendOnline'));
    if(force) await refreshAll();
    return h;
  }catch(e){
    backendStatus.lastError = classifyApiError(e);
    setBackendState(e.code==='TOKEN'?'token':'offline', backendStatus.lastError);
    const delay = backendStatus.reconnectDelay; backendStatus.reconnectDelay = Math.min(10000, delay===2000?5000:10000);
    if(force){
      if(heartbeatRetryTimer) clearTimeout(heartbeatRetryTimer);
      heartbeatRetryTimer=setTimeout(()=>{ heartbeatRetryTimer=null; heartbeat(true); }, delay);
    }
  }finally{ backendStatus.pending=false; }
}

async function showDiagnostics(){
  try{
    const d=await api('/api/app/diagnostics', {timeoutMs: 3000});
    d.frontendVersion = FRONTEND_VERSION;
    d.currentUrl = location.href;
    d.tokenPresent = !!token;
    d.lastFrontendError = backendStatus.lastError;
    d.lastCanvasError = lastCanvasError;
    d.devicePixelRatio = window.devicePixelRatio || 1;
    d.viewport = `${innerWidth}x${innerHeight}`;
    d.activeView = currentView;
    d.lastHttpStatus = backendStatus.httpStatus;
    d.lastHeartbeatOk = backendStatus.lastOk;
    $('#aboutInfo').textContent = JSON.stringify(d,null,2);
    switchView('about');
  }catch(e){ toast(classifyApiError(e)); }
}



function setRightDockSelectionMode(enabled, render=true){
  rightDockSelectionMode = !!enabled;
  localStorage.setItem('nocRightDockSelectionMode', rightDockSelectionMode ? '1' : '0');
  document.body.classList.toggle('rightdock-selection-mode', rightDockSelectionMode);
  const btn = document.querySelector('[data-dock-action="selection-mode"]');
  if(btn) btn.textContent = rightDockSelectionMode ? 'Chiudi selezione' : 'Modalità selezione';
  if(!rightDockSelectionMode && selectedDestinationIds.size === 0){ clearDestinationSelection(); }
  syncDestinationSelectionUI();
  if(render) renderSentinelMonitorList(filteredMonitors());
}
function toggleRightDockSelectionMode(){ setRightDockSelectionMode(!rightDockSelectionMode); }

function currentUxMode(){ return (localStorage.getItem('nocUxMode') || uxMode || 'base').toLowerCase()==='advanced' ? 'advanced' : 'base'; }
function setUxMode(mode){
  uxMode = String(mode||'base').toLowerCase()==='advanced' ? 'advanced' : 'base';
  localStorage.setItem('nocUxMode', uxMode);
  document.body.classList.toggle('ux-advanced', uxMode === 'advanced');
  document.body.classList.toggle('ux-base', uxMode !== 'advanced');
  const btn=$('#uxModeBtn'); if(btn) btn.textContent = uxMode === 'advanced' ? 'Modalità avanzata' : 'Modalità base';
  const hint=$('#uxModeHint'); if(hint) hint.textContent = uxMode === 'advanced' ? 'Opzioni tecniche visibili' : 'Solo azioni essenziali';
}
function destinationById(id){ return monitors.find(m=>m.id===id); }
function selectedDestinationList(){ if(!selectedDestinationIds.size) return []; const ids=new Set(monitors.map(m=>m.id)); return [...selectedDestinationIds].filter(id=>ids.has(id)); }
function syncDestinationSelectionUI(){
  selectedDestinationIds = new Set(selectedDestinationList());
  $$('.destination-select').forEach(cb=>{ cb.checked = selectedDestinationIds.has(cb.value); });
  const count = selectedDestinationIds.size;
  ['selectedDestCount','rightSelectedDestCount'].forEach(id=>{ const el=$('#'+id); if(el) el.textContent = String(count); });
  const destinationBadge=$('#destinationsSelectedBadge'); if(destinationBadge) destinationBadge.textContent = `${count} selezionate`;
  const legacyHistory=$('#deleteHistoryOnRemove'); const pageHistory=$('#destPageDeleteHistory'); if(legacyHistory&&pageHistory) legacyHistory.checked = pageHistory.checked;
  const bar = $('#rightDockSelectionActions');
  if(bar) bar.classList.toggle('is-visible', rightDockSelectionMode || count > 0);
  document.body.classList.toggle('rightdock-selection-mode', rightDockSelectionMode || count > 0);
  const modeBtn = document.querySelector('[data-dock-action="selection-mode"]');
  if(modeBtn) modeBtn.textContent = rightDockSelectionMode ? 'Chiudi selezione' : 'Modalità selezione';
  $$('.needs-selection').forEach(btn=>{ btn.disabled = count===0; });
  const footer=$('#destinationsManagerFooter');
  if(footer && currentView==='destinations') footer.innerHTML = destinationManagerFooterHTML(destinationManagerPageItems());
}
function toggleDestinationSelection(id, checked){
  if(checked) selectedDestinationIds.add(id); else selectedDestinationIds.delete(id);
  syncDestinationSelectionUI();
}
function clearDestinationSelection(){ selectedDestinationIds.clear(); syncDestinationSelectionUI(); if(currentView==='destinations') renderDestinationsPage(); }
function currentVisibleDestinationItems(){
  return currentView === 'destinations' ? destinationManagerPageItems() : filteredMonitors();
}
function selectVisibleDestinations(){
  rightDockSelectionMode=true;
  localStorage.setItem('nocRightDockSelectionMode','1');
  const items = currentVisibleDestinationItems();
  items.forEach(m=>selectedDestinationIds.add(m.id));
  syncDestinationSelectionUI();
  if(currentView==='destinations') renderDestinationsPage(); else renderSentinelMonitorList(filteredMonitors());
  toast(items.length ? `${items.length} destinazioni visibili selezionate` : 'Nessuna destinazione visibile da selezionare');
}
function selectProblemDestinations(){
  const items = currentView === 'destinations' ? destinationManagerPageItems().filter(isProblemDestination) : filteredMonitors().filter(isProblemDestination);
  items.forEach(m=>selectedDestinationIds.add(m.id));
  syncDestinationSelectionUI();
  if(currentView==='destinations') renderDestinationsPage();
  toast(items.length ? `${items.length} destinazioni problematiche selezionate` : 'Nessuna destinazione problematica trovata');
}
function isProblemDestination(m){ const st=String(m?.state||'').toUpperCase(); return ['DOWN','TIMEOUT','DNS ERROR','HIGH LATENCY','WARNING'].includes(st) || Number(m?.lossPercent||0)>0; }
function duplicateDestinationIds(){
  const seen = new Map(); const dup=[];
  for(const m of monitors){ const key=String(m.host||'').trim().toLowerCase(); if(!key) continue; if(seen.has(key)) dup.push(m.id); else seen.set(key,m.id); }
  return dup;
}
function selectDuplicateDestinations(){ const ids=duplicateDestinationIds(); ids.forEach(id=>selectedDestinationIds.add(id)); syncDestinationSelectionUI(); if(currentView==='destinations') renderDestinationsPage(); toast(ids.length ? `${ids.length} duplicati selezionati` : 'Nessun duplicato trovato'); }
function deleteHistoryChoice(){ return !!($('#destPageDeleteHistory')?.checked || $('#deleteHistoryOnRemove')?.checked); }
function confirmDeleteText(items, deleteHistory){
  const sample = items.slice(0,5).map(m=>`- ${m.name || m.host} (${m.host})`).join('\n');
  const more = items.length>5 ? `\n...e altre ${items.length-5} destinazioni` : '';
  return `Rimuovere ${items.length} destinazione/i?\n\n${sample}${more}\n\nStorico: ${deleteHistory ? 'verrà eliminato' : 'verrà conservato/archiviato'}\n\nOperazione non annullabile.`;
}
async function deleteDestinationIds(ids, deleteHistory=false){
  ids = [...new Set((ids||[]).filter(Boolean))];
  if(!ids.length){ toast('Nessuna destinazione selezionata'); return; }
  const items = ids.map(destinationById).filter(Boolean);
  if(!items.length){ toast('Destinazioni non trovate'); return; }
  if(!confirm(confirmDeleteText(items, deleteHistory))) return;
  try{
    const res = await post('/api/latency/monitors/delete-batch', {ids, deleteHistory});
    const removed = Array.isArray(res.deletedIds) ? res.deletedIds : [];
    removed.forEach(id=>selectedDestinationIds.delete(id));
    if(selectedMonitor && removed.includes(selectedMonitor)) selectedMonitor='';
    await refreshAll();
    const failures = Array.isArray(res.failed) ? res.failed : [];
    toast(failures.length
      ? `Rimosse ${removed.length} destinazioni; ${failures.length} errori (consulta il report)`
      : `Destinazioni rimosse: ${removed.length}`);
    if(failures.length) console.warn('NOC Atlas - errori rimozione multipla:', failures);
  }catch(e){
    // A persistence error can happen after removal in memory. Refresh to avoid
    // showing a stale selection or an incorrect successful count.
    await refreshAll().catch(()=>{});
    toast(e.message);
  }
}
async function deleteSelectedDestinations(){ await deleteDestinationIds(selectedDestinationList(), deleteHistoryChoice()); }
async function deleteProblemDestinations(){ const ids = monitors.filter(isProblemDestination).map(m=>m.id); await deleteDestinationIds(ids, deleteHistoryChoice()); }
async function deleteDuplicateDestinations(){ await deleteDestinationIds(duplicateDestinationIds(), deleteHistoryChoice()); }
function resetAllDestinationFilters(){
  ['latencySideSearch','groupFilter','tagFilter','sentinelRightSearch'].forEach(id=>{ const el=$('#'+id); if(el) el.value=''; });
  if($('#stateFilter')) $('#stateFilter').value='all'; if($('#sortBy')) $('#sortBy').value='name';
  $$('.sentinel-filter-pills button').forEach(x=>x.classList.toggle('active', x.dataset.filter==='all'));
  renderMonitors();
}

function filteredMonitors(){
  const qSide = ($('#latencySideSearch')?.value || '').toLowerCase();
  const q = qSide.trim();
  const state = $('#stateFilter')?.value || 'all';
  const group = ($('#groupFilter')?.value || '').toLowerCase();
  const tag = ($('#tagFilter')?.value || '').toLowerCase();
  let shown = monitors.filter(m => {
    const hay = `${m.name} ${m.host} ${m.group} ${m.tags} ${m.state}`.toLowerCase();
    if(q && !hay.includes(q)) return false;
    if(state !== 'all' && m.state !== state) return false;
    if(group && !String(m.group||'').toLowerCase().includes(group)) return false;
    if(tag && !String(m.tags||'').toLowerCase().includes(tag)) return false;
    return true;
  });
  const sort = $('#sortBy')?.value || 'name';
  shown.sort((a,b)=>{
    if(sort==='latency') return (b.lastLatencyMs||0)-(a.lastLatencyMs||0);
    if(sort==='loss') return (b.lossPercent||0)-(a.lossPercent||0);
    if(sort==='jitter') return (b.jitterMs||0)-(a.jitterMs||0);
    if(sort==='state') return statusScore(a.state)-statusScore(b.state);
    if(sort==='lastCheck') return new Date(b.lastCheck||0)-new Date(a.lastCheck||0);
    if(sort==='uptime') return (b.uptimePercent||0)-(a.uptimePercent||0);
    return String(a.name||'').localeCompare(String(b.name||''));
  });
  return shown;
}
function renderMonitors(force=false){
  const now = Date.now();
  const total = Array.isArray(monitors) ? monitors.length : 0;
  if(force!==true && total >= 200 && currentView === 'latency' && now - lastMonitorRenderAt < 900){
    if(selectedMonitor) renderLatencySelectedHero(selectedMonitor);
    return;
  }
  lastMonitorRenderAt = now;
  const shown = filteredMonitors();
  if(!selectedMonitor && shown.length){ selectedMonitor = shown[0].id; }
  const rowsEl = $('#monitorRows');
  if(rowsEl){
    rowsEl.innerHTML = shown.map(m=>`<tr data-id="${esc(m.id)}">
      <td><input type="checkbox" class="mon-select" value="${esc(m.id)}"></td>
      <td><strong>${esc(m.name)}</strong><br><small class="muted">${esc(m.tags||'')}</small></td>
      <td>${esc(m.host)}</td><td>${badge(m.state)}</td><td><span class="interval-chip">${formatInterval(m.effectiveIntervalSec||Math.round((m.intervalMs||0)/1000)||settings.defaultLatencyIntervalSec||5)}</span></td><td>${fmtTime(m.nextCheck)}</td><td>${monitorLatencyDisplay(m,'current')}</td><td>${monitorLatencyDisplay(m,'avg')}</td><td>${monitorLoss(m)}</td><td>${monitorJitterDisplay(m,'current')}</td>
      <td><canvas class="spark" width="100" height="26" data-id="${esc(m.id)}"></canvas></td><td>${esc(m.group||'-')}</td>
      <td><div class="actions"><button class="btn mini ghost" onclick="selectMonitor('${esc(m.id)}')">${t('details')}</button><button class="btn mini success" onclick="startMonitor('${esc(m.id)}')">${t('start')}</button><button class="btn mini danger" onclick="stopMonitor('${esc(m.id)}')">${t('stop')}</button><button class="btn mini ghost" onclick="resetMonitor('${esc(m.id)}')">${t('reset')}</button><button class="btn mini ghost" onclick="duplicateMonitor('${esc(m.id)}')">Dup</button><button class="btn mini danger" onclick="deleteMonitor('${esc(m.id)}')">Del</button></div></td></tr>`).join('') || `<tr><td colspan="13">${t('noMonitor')}</td></tr>`;
  }
  const dash = $('#dashMonitors');
  if(dash) dash.innerHTML = shown.slice(0,8).map(m=>cleanMonitorCard(m)).join('') || `<div class="event">${t('noData')}</div>`;
  renderLatencyGroupCards(shown);
  renderLatencySidebar(shown);
  renderLatencySelectedHero(selectedMonitor);
  // The destinations view renders itself on entry; do not rebuild it behind Live.
  if(currentView==='destinations') renderDestinationsPage();
  drawSparklines();
  scheduleChromeAndroidV1045NativeWinMTRV1088('render-monitors');
  syncDestinationSelectionUI();
  if(selectedMonitor) renderDetail(selectedMonitor, false);
}

function shortStatusText(st){
  const s=String(st||'UNKNOWN').toUpperCase();
  if(s==='UP'||s==='OK') return 'Online';
  if(s.includes('HIGH')||s.includes('WARNING')||s.includes('DEGRADED')) return 'Degraded';
  if(s.includes('TIMEOUT')) return 'Timeout';
  if(s.includes('DNS')) return 'DNS';
  if(s.includes('DOWN')) return 'Down';
  if(s.includes('PAUSED')) return 'Pausa';
  return 'N/D';
}
function cleanDestinationName(m){ return monitorVisualParts(m).title; }
function escapeRegExp(v){ return String(v||'').replace(/[.*+?^${}()|[\]\\]/g, '\\$&'); }
function isIPv6LiteralText(v){
  const text = String(v||'').trim().replace(/^\[|\]$/g,'');
  if(!text || !text.includes(':')) return false;
  if(/[^0-9a-fA-F:.%]/.test(text)) return false;
  return /^[0-9a-fA-F:.]+(?:%[0-9A-Za-z_.-]+)?$/.test(text);
}
function isWeakMonitorNameForHost(name, host){
  const n = String(name||'').trim();
  const h = String(host||'').trim();
  if(!n) return true;
  if(h && n.toLowerCase() === h.toLowerCase()) return true;
  const compact = n.replace(/[\s._-]+/g,'').toLowerCase();
  if(compact.length <= 2) return true;
  return ['test','ipv6','ip6','ping','host','monitor','target','prova'].includes(compact);
}
function ipv6FriendlyLabelParts(m, fallbackFull){
  const host = String(m?.host || m?.resolvedIp || '').trim();
  const resolved = String(m?.resolvedIp || '').trim();
  const target = isIPv6LiteralText(host) ? host : (isIPv6LiteralText(resolved) ? resolved : '');
  if(!target) return null;
  const name = String(m?.name || '').trim();
  if(!isWeakMonitorNameForHost(name, target)) return null;
  const bits = ['IPv6 ICMPv6'];
  if(m?.group && String(m.group).toLowerCase() !== 'import') bits.push(normalizeLabelToken(m.group));
  if(name && name !== target) bits.push('nome: ' + name);
  return {title: target, subtitle: bits.filter(Boolean).join(' · '), full: fallbackFull || target, host: target, ip: target};
}

function cleanDestinationSubtitle(m){ return monitorVisualParts(m).subtitle; }
function normalizeLabelToken(v){
  return String(v||'')
    .replace(/_/g,' ')
    .replace(/\s*,\s*/g, ' ')
    .replace(/\s+/g,' ')
    .trim();
}
function compactMonitorTitleText(v, maxTokens=7){
  const text = normalizeLabelToken(v).replace(/[-–—]+/g, ' ').replace(/\s+/g, ' ').trim();
  if(!text) return '';
  const words = text.split(' ').filter(Boolean);
  const out = [];
  const seen = new Set();
  for(const word of words){
    const clean = word.replace(/[^a-zA-Z0-9À-ÿ.]/g,'').toLowerCase();
    if(!clean || clean === 'import') continue;
    if(seen.has(clean) && out.length >= 2) continue;
    seen.add(clean);
    out.push(word);
    if(out.length >= maxTokens) break;
  }
  return out.join(' ') || text;
}
function monitorVisualParts(m){
  const host = String(m?.host || '').trim();
  const resolvedIp = String(m?.resolvedIp || '').trim();
  const ipLike = resolvedIp || (/^(?:\d{1,3}\.){3}\d{1,3}$/.test(host) || isIPv6LiteralText(host) ? host : '');
  const rawName = String(m?.name || host || resolvedIp || '-').trim();
  const ipv6Friendly = ipv6FriendlyLabelParts(m, rawName);
  if(ipv6Friendly) return ipv6Friendly;
  let raw = rawName;
  [host, resolvedIp].filter(Boolean).forEach(v=>{ raw = raw.replace(new RegExp(escapeRegExp(v), 'ig'), ' '); });
  raw = raw.replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, ' ');
  raw = raw.replace(/\s+/g,' ').replace(/\s+[-–—|]+\s+/g,' - ').trim();
  const split = raw.split(/\s+-\s+|\s+[|/]\s+/).map(normalizeLabelToken).filter(Boolean);
  const seen = new Set();
  let parts = split.filter(part=>{
    const key = part.toLowerCase();
    if(!key || key === 'import') return false;
    if(seen.has(key)) return false;
    seen.add(key);
    return true;
  });
  if(!parts.length){
    parts = normalizeLabelToken(raw).split(/\s{2,}/).filter(Boolean);
  }
  const providerRegex = /(amazon|microsoft|azure|aws|google|cloudflare|akamai|oracle|digitalocean|linode|hetzner|ovh|inc\.?|ltd\.?|llc|technologies|technology|telecom|vodafone|tim|fastweb|windtre|provider)/i;
  let provider = '';
  if(parts.length > 1 && providerRegex.test(parts[parts.length-1])){
    provider = parts.pop();
  }
  if(!provider && m?.group && String(m.group).toLowerCase() !== 'import') provider = normalizeLabelToken(m.group);
  let titleParts = parts.slice(0, 3);
  if(!titleParts.length) titleParts = [normalizeLabelToken(rawName.replace(host,'').replace(resolvedIp,'')).trim()].filter(Boolean);
  let title = titleParts.join(' - ').replace(/\s+/g,' ').trim();
  if((title.length > 58 && titleParts.length <= 1) || /\b(\w+)\b(?:\s+\1\b)/i.test(title)){
    title = compactMonitorTitleText(title, 7);
  }
  if(!title) title = rawName || host || resolvedIp || '-';
  const subtitleBits = [];
  if(provider && !title.toLowerCase().includes(provider.toLowerCase())) subtitleBits.push(provider);
  if(host && host !== resolvedIp) subtitleBits.push(host);
  if(ipLike && !subtitleBits.includes(ipLike)) subtitleBits.push(ipLike);
  if(!subtitleBits.length && resolvedIp) subtitleBits.push(resolvedIp);
  if(!subtitleBits.length && m?.tags) subtitleBits.push(normalizeLabelToken(m.tags));
  const subtitle = subtitleBits.filter(Boolean).slice(0,3).join(' · ') || host || resolvedIp || '-';
  return {title, subtitle, full: rawName, host, ip: resolvedIp || host};
}
function monitorTitleAttr(m){ return monitorVisualParts(m).full || m?.name || m?.host || '-'; }
function monitorHeroDisplayParts(m){
  const label = monitorVisualParts(m);
  const name = String(m?.name || '').trim();
  const host = String(m?.host || label.host || '').trim();
  const resolved = String(m?.resolvedIp || '').trim();
  const target = host || resolved || label.ip || '';
  const ipv6Hero = ipv6FriendlyLabelParts(m, label.full || target);
  if(ipv6Hero){
    return {full: ipv6Hero.full, title: ipv6Hero.title, subtitle: ipv6Hero.subtitle, host: ipv6Hero.host};
  }
  const baseFull = String(label.full || name || target || '-').trim();
  let title = baseFull;
  if(target && !title.includes(target)) title = `${title} - ${target}`;
  title = title.replace(/\s+/g,' ').trim();
  let subtitle = String(label.subtitle || '').trim();
  if(!subtitle || subtitle === baseFull || subtitle === title){
    const bits = [];
    if(m?.group && String(m.group).toLowerCase() !== 'import') bits.push(String(m.group));
    if(host && !title.includes(host)) bits.push(host);
    if(resolved && resolved !== host && !title.includes(resolved)) bits.push(resolved);
    subtitle = bits.join(' · ') || host || resolved || '-';
  }
  return {full: baseFull, title, subtitle, host: target};
}

function scheduleMonitorRender(delay=190){
  clearTimeout(monitorSearchDebounceTimer);
  monitorSearchDebounceTimer = setTimeout(()=>renderMonitors(true), delay);
}
function monitorListFooterHTML(visibleCount, totalCount){
  const total = Number(totalCount ?? (Array.isArray(monitors) ? monitors.length : visibleCount)) || visibleCount || 0;
  return `<div class="sentinel-panel-foot"><span>${visibleCount} di ${total} monitor</span><button class="linkish" onclick="switchView('destinations')">Apri Destinazioni</button></div>`;
}
function bindVirtualMonitorScroll(el, state, renderFn){
  if(!el || el.__nocVirtualMonitorScroll) return;
  el.__nocVirtualMonitorScroll = true;
  el.addEventListener('scroll', ()=>{
    state.scrollTop = el.scrollTop || 0;
    if(state.raf) return;
    state.raf = requestAnimationFrame(()=>{
      state.raf = 0;
      if(el.classList.contains('virtualized-monitor-list')) renderFn(state.items || [], true);
    });
  }, {passive:true});
}
// GUI Fluid: keep unchanged list nodes alive; parse changed rows together.
// Keys and HTML come exclusively from the existing escaped row builders.
const fluidListState = new WeakMap();
const virtualMonitorDOM = new WeakMap();
const fluidMarkupState = new WeakMap();
function setFluidMarkup(el, html){
  const old=fluidMarkupState.get(el);
  if(old && old.html===html && el.firstChild===old.first && el.lastChild===old.last) return;
  el.innerHTML=html;
  fluidMarkupState.set(el,{html,first:el.firstChild,last:el.lastChild});
}
function reconcileFluidRows(el, entries){
  const previous = fluidListState.get(el) || new Map();
  const next = new Map(), changed = [];
  for(const [key, html] of entries){
    const old = previous.get(key);
    if(old && old.html===html && old.node.parentNode===el) next.set(key,old);
    else { const row={html,node:null}; next.set(key,row); changed.push(row); }
  }
  if(changed.length){
    const template=document.createElement('template');
    template.innerHTML=changed.map(row=>row.html).join('');
    const nodes=Array.from(template.content.children);
    // Defensive fallback for unexpected markup or duplicate IDs.
    if(nodes.length!==changed.length || next.size!==entries.length){
      fluidListState.delete(el); el.innerHTML=entries.map(e=>e[1]).join(''); return;
    }
    changed.forEach((row,i)=>{ row.node=nodes[i]; });
  }
  const wanted=new Set(Array.from(next.values(), row=>row.node));
  for(const node of Array.from(el.childNodes)) if(!wanted.has(node)) node.remove();
  let cursor=el.firstChild;
  for(const {node} of next.values()){
    if(node!==cursor) el.insertBefore(node,cursor);
    cursor=node.nextSibling;
  }
  fluidListState.set(el,next);
}
function renderVirtualMonitorCards(el, items, state, cardFn, emptyHTML, footerHTML, renderFn){
  if(!el) return;
  const list = Array.isArray(items) ? items : [];
  state.items = list;
  if(!list.length){
    el.classList.remove('virtualized-monitor-list');
    fluidListState.delete(el);
    el.innerHTML = emptyHTML;
    return;
  }
  const total = list.length;
  const shouldVirtualize = total >= 120 && !document.body.classList.contains('mobile-app-shell');
  if(!shouldVirtualize){
    el.classList.remove('virtualized-monitor-list');
    const entries=list.map(m=>['row:'+m.id,cardFn(m)]);
    if(footerHTML) entries.push(['footer',footerHTML]);
    reconcileFluidRows(el,entries);
    return;
  }
  fluidListState.delete(el);
  bindVirtualMonitorScroll(el, state, renderFn);
  el.classList.add('virtualized-monitor-list');
  const rowHeight = Number(state.rowHeight || 86);
  const viewport = Math.max(320, el.clientHeight || 520);
  const maxScroll = Math.max(0, total * rowHeight - viewport);
  const scrollTop = Math.max(0, Math.min(state.scrollTop || el.scrollTop || 0, maxScroll));
  const overscan = 8;
  const start = Math.max(0, Math.floor(scrollTop / rowHeight) - overscan);
  const end = Math.min(total, start + Math.ceil(viewport / rowHeight) + overscan * 2);
  const windowItems = list.slice(start, end);
  const translateY = start * rowHeight;
  let cached = virtualMonitorDOM.get(el);
  if(!cached || cached.spacer.parentNode!==el || cached.window.parentNode!==cached.spacer || cached.footer!==footerHTML){
    el.innerHTML = `<div class="sentinel-virtual-spacer" style="height:${total * rowHeight}px"><div class="sentinel-virtual-window" style="transform:translateY(${translateY}px)"></div></div>${footerHTML}`;
    const spacer=el.firstElementChild, window=spacer.firstElementChild;
    cached={spacer,window,footer:footerHTML,height:total*rowHeight,translateY};
    virtualMonitorDOM.set(el,cached);
  }
  if(cached.height!==total*rowHeight){ cached.spacer.style.height=`${total*rowHeight}px`; cached.height=total*rowHeight; }
  if(cached.translateY!==translateY){ cached.window.style.transform=`translateY(${translateY}px)`; cached.translateY=translateY; }
  reconcileFluidRows(cached.window,windowItems.map(m=>['row:'+m.id,cardFn(m)]));
  if(Math.abs((el.scrollTop || 0) - scrollTop) > 2) el.scrollTop = scrollTop;
}
function miniStatusSegments(m, count=18){
  const hist=(m?.history||[]).slice(-count);
  const vals=hist.length ? hist.map(p=>String(p.status||m.state||'UNKNOWN').toUpperCase()) : Array(count).fill(String(m?.state||'UNKNOWN').toUpperCase());
  return vals.map(st=>`<i class="mini-seg ${statusClass(st)}" title="${esc(shortStatusText(st))}"></i>`).join('');
}
function sentinelMonitorCard(m){
  const active = m.id===selectedMonitor ? 'active' : '';
  const latency = isProblemStatus(m.state) ? '—' : monitorLatencyDisplay(m,'current');
  const loss = monitorLoss(m);
  const checked = selectedDestinationIds.has(m.id) ? 'checked' : '';
  const status = shortStatusText(m.state);
  const label = monitorVisualParts(m);
  return `<article class="sentinel-monitor-card ${active}" data-id="${esc(m.id)}" onclick="selectMonitor('${esc(m.id)}')" title="${esc(label.full)}">
    <label class="dest-check" title="Seleziona destinazione"><input type="checkbox" class="destination-select" value="${esc(m.id)}" ${checked} onclick="event.stopPropagation();toggleDestinationSelection('${esc(m.id)}', this.checked)"></label>
    <span class="status-dot ${statusClass(m.state)}" title="${esc(status)}"></span>
    <div class="sentinel-monitor-info"><strong title="${esc(label.full)}">${esc(label.title)}</strong><small title="${esc(label.subtitle)}">${esc(label.subtitle)}</small></div>
    <aside class="sentinel-monitor-metrics"><b>${latency}</b><small>${loss}</small></aside>
    <button class="row-delete" title="Rimuovi destinazione" onclick="event.stopPropagation();deleteMonitor('${esc(m.id)}')">×</button>
  </article>`;
}
function renderSentinelMonitorList(items, fromScroll=false){
  const el=$('#sentinelMonitorList'); if(!el) return;
  const list = Array.isArray(items) ? items : [];
  const empty = `<div class="empty-state"><strong>Nessun monitor trovato.</strong><small>Controlla ricerca o filtri attivi.</small><button class="btn mini ghost" onclick="resetRightDockMonitorFilters()">Mostra tutti</button></div>`;
  // The footer is a sibling of the scroll viewport: never overlap rows or
  // enter the virtual spacer (especially with 500–2000+ destinations).
  const isTabletDock = document.body.classList.contains('tablet-app-shell') || document.body.classList.contains('noc-responsive-live-shell');
  sentinelVirtualState.rowHeight = isTabletDock ? 90 : 98;
  const count = $('#sentinelMonitorCount');
  if(count && isTabletDock) count.textContent = `${list.length} di ${Array.isArray(monitors) ? monitors.length : list.length} monitor`;
  // The responsive dock is display:none while closed. Avoid forcing its geometry
  // on every Live update; opening it synchronously renders the latest data.
  if(document.body.classList.contains('noc-responsive-live-shell') && !document.body.classList.contains('noc-live-dock-open')){
    sentinelVirtualState.items=list;
    return;
  }
  const footer = isTabletDock ? '' : monitorListFooterHTML(list.length, Array.isArray(monitors) ? monitors.length : list.length);
  renderVirtualMonitorCards(el, list, sentinelVirtualState, sentinelMonitorCard, empty, footer, renderSentinelMonitorList);
}
function latencySidebarCard(m){
  const active = m.id===selectedMonitor ? 'active' : '';
  const st = shortStatusText(m.state);
  const uptime = m.sent>0?pct(m.uptimePercent):'N/D';
  const latency = isProblemStatus(m.state) ? 'N/D' : monitorLatencyDisplay(m,'current');
  const label = monitorVisualParts(m);
  return `<article class="latency-side-row ${active}" data-id="${esc(m.id)}" onclick="selectMonitor('${esc(m.id)}')" title="${esc(label.full)}">
    <div class="latency-row-main">
      <label class="dest-check" title="Seleziona destinazione"><input type="checkbox" class="destination-select" value="${esc(m.id)}" ${selectedDestinationIds.has(m.id)?'checked':''} onclick="event.stopPropagation();toggleDestinationSelection('${esc(m.id)}', this.checked)"></label>
      <span class="status-dot ${statusClass(m.state)}" title="${esc(st)}"></span>
      <div class="latency-row-text"><strong title="${esc(label.full)}">${esc(label.title)}</strong><small title="${esc(label.subtitle)}">${esc(label.subtitle)}</small></div>
      <aside class="latency-row-right"><b>${latency}</b><small>${monitorLoss(m)}</small></aside>
      <button class="row-delete" title="Rimuovi destinazione" onclick="event.stopPropagation();deleteMonitor('${esc(m.id)}')">×</button>
    </div>
    <div class="latency-row-meta"><span>${esc(st)}</span><span>${uptime} uptime</span></div>
  </article>`;
}
function renderLatencySidebar(list){
  latencySideVirtualState.rowHeight = document.body.classList.contains('tablet-app-shell') ? 104 : 98;
  const el=$('#latencyMonitorSidebarList');
  const items=(list||[]);
  renderSentinelMonitorList(items);
  if(!el) return;
  // The r10 Android document-scroll CSS clips this legacy host to 1px;
  // the actual user-facing list is the on-demand sentinel dock above.
  const bodyClasses=document.body.classList;
  if(document.documentElement.classList.contains('android-document-scroll-r9') && bodyClasses.contains('noc-responsive-live-shell') && bodyClasses.contains('destination-actions-consolidated') && !bodyClasses.contains('screenshot-mode')){
    latencySideVirtualState.items=items;
    return;
  }
  if(!items.length){ fluidListState.delete(el); el.classList.remove('virtualized-monitor-list'); el.innerHTML = `<div class="empty-state"><strong>Nessun monitor trovato.</strong><small>Controlla ricerca o filtri attivi.</small></div>`; return; }
  const footer = `<div class="sentinel-panel-foot"><span>${items.length} di ${monitors.length} monitor</span></div>`;
  renderVirtualMonitorCards(el, items, latencySideVirtualState, latencySidebarCard, `<div class="empty-state"><strong>Nessun monitor trovato.</strong><small>Controlla ricerca o filtri attivi.</small></div>`, footer, renderLatencySidebar);
}
function renderLatencySelectedHero(id){
  const el=$('#latencySelectedHero'); if(!el) return;
  const m=monitors.find(x=>x.id===id);
  if(!m){
    setFluidMarkup(el, `<div class="empty-state">Seleziona un monitor dalla lista laterale per visualizzare latenze, uptime ed eventi.</div>`);
    return;
  }
  const interval = formatInterval(m.effectiveIntervalSec||Math.round((m.intervalMs||0)/1000)||settings.defaultLatencyIntervalSec||5);
  const status = shortStatusText(m.state);
  const latency = isProblemStatus(m.state) ? 'N/D' : monitorLatencyDisplay(m,'current');
  const label = monitorHeroDisplayParts(m);
  const metaBits = [];
  if(label.subtitle && label.subtitle !== label.title) metaBits.push(label.subtitle);
  if(label.host && !String(label.title).includes(label.host)) metaBits.push(label.host);
  const meta = [...new Set(metaBits.filter(Boolean))].slice(0,3).join(' · ') || label.host || '-';
  setFluidMarkup(el, `<div class="latency-hero-main v813-long-name-hero">
    <div class="latency-hero-title" title="${esc(label.full)}">
      <h2>${esc(label.title)}</h2>
      <p>${esc(meta)}</p>
    </div>
    <div class="latency-hero-status ${statusClass(m.state)}"><span>${esc(status)}</span><strong>${latency}</strong></div>
  </div>
  <div class="latency-hero-actions">
    <button class="btn mini ${String(m.state).toUpperCase()==='PAUSED'?'success':'ghost'}" onclick="event.stopPropagation();${String(m.state).toUpperCase()==='PAUSED'?`startMonitor('${esc(m.id)}')`:`stopMonitor('${esc(m.id)}')`}">${String(m.state).toUpperCase()==='PAUSED'?'Riprendi':'Metti in pausa'}</button>
    <button class="btn mini ghost" onclick="event.stopPropagation();switchView('destinations')">Destinazioni</button>
    <a class="btn mini ghost"  ${authenticatedDownloadAttrs(`/api/latency/report/md?monitorId=${encodeURIComponent(m.id)}&period=${encodeURIComponent(activeHistoryPeriod||'6h')}`)}>Export</a>
  </div>
  <div class="latency-hero-facts">
    <span>Ultimo check <b>${fmtTime(m.lastCheck)}</b></span>
    <span>Controlla ogni <b>${interval}</b></span>
    <span>Uptime sessione <b>${m.sent>0?pct(m.uptimePercent):'N/D'}</b></span>
    <span>Loss <b>${monitorLoss(m)}</b></span>
  </div>`);
}


function destinationManagerPageItems(){
  const q = ($('#destManagerSearch')?.value || '').toLowerCase().trim();
  const state = $('#destManagerState')?.value || 'all';
  const group = $('#destManagerGroup')?.value || 'all';
  const sort = $('#destManagerSort')?.value || 'name';
  let items = monitors.filter(m=>{
    const hay = `${m.name} ${m.host} ${m.group} ${m.tags} ${m.state}`.toLowerCase();
    if(q && !hay.includes(q)) return false;
    if(state !== 'all' && m.state !== state) return false;
    if(group !== 'all' && destinationGroupLabel(m) !== group) return false;
    return true;
  });
  items.sort((a,b)=>{
    if(sort==='latency') return (b.lastLatencyMs||0)-(a.lastLatencyMs||0);
    if(sort==='loss') return (b.lossPercent||0)-(a.lossPercent||0);
    if(sort==='state') return statusScore(a.state)-statusScore(b.state);
    if(sort==='group') return String(a.group||'').localeCompare(String(b.group||'')) || String(a.name||'').localeCompare(String(b.name||''));
    return String(a.name||'').localeCompare(String(b.name||''));
  });
  return items;
}

function destinationActiveFilters(){
  const q = ($('#destManagerSearch')?.value || '').trim();
  const state = $('#destManagerState')?.value || 'all';
  const group = $('#destManagerGroup')?.value || 'all';
  const out=[];
  if(q) out.push(['Ricerca', q]);
  if(state && state!=='all') out.push(['Stato', state]);
  if(group && group!=='all') out.push(['Gruppo', group]);
  return out;
}
function destinationGroupLabel(m){ return String(m?.group||'').trim() || 'Senza gruppo'; }
function renderDestinationGroupOptions(){
  const sel=$('#destManagerGroup'); if(!sel) return;
  const current=sel.value||'all';
  const groups=[...new Set((monitors||[]).map(m=>destinationGroupLabel(m)).filter(Boolean))].sort((a,b)=>a.localeCompare(b));
  const html='<option value="all">Tutti i gruppi</option>'+groups.map(g=>`<option value="${esc(g)}">${esc(g)}</option>`).join('');
  if(sel.innerHTML!==html){ sel.innerHTML=html; sel.value=groups.includes(current)?current:'all'; }
}
function destinationInventorySummaryHTML(items){
  const total=Number(targetInventoryCache?.totalTargets ?? monitors.length ?? 0);
  const enabled=Number(targetInventoryCache?.enabledTargets ?? (monitors||[]).filter(m=>m.enabled!==false).length);
  const disabled=Number(targetInventoryCache?.disabledTargets ?? Math.max(0,total-enabled));
  const scheduled=Number(targetInventoryCache?.scheduledTargets ?? (monitors||[]).filter(m=>m.enabled!==false && m.running).length);
  const visible=items.length;
  const hidden=Math.max(0,total-visible);
  const rendered=visible; // renderDestinationsPage creates one row per filtered item
  const filters=destinationActiveFilters();
  const last=targetInventoryCache||{};
  const csvName=last.lastCsvFilename||last.lastImportAudit?.filename||'';
  const csvRows=last.lastCsvRows??last.lastImportAudit?.rowsRead??0;
  const csvImported=last.lastCsvImported??last.lastImportAudit?.imported??0;
  const csvUpdated=last.lastCsvUpdated??last.lastImportAudit?.updated??0;
  const csvDup=last.lastCsvDuplicates??last.lastImportAudit?.duplicates??0;
  const csvSkip=last.lastCsvSkipped??last.lastImportAudit?.skipped??0;
  const filterHTML=filters.length ? `<div class="destination-active-filters"><b>Filtri attivi:</b>${filters.map(([k,v])=>`<span>${esc(k)}: ${esc(v)}</span>`).join('')}<button class="btn mini ghost" onclick="resetDestinationPageFilters()">Mostra tutto</button></div>` : `<div class="destination-active-filters"><span>Nessun filtro attivo</span></div>`;
  const csvHTML=csvName ? `<div class="destination-csv-audit"><span>Ultimo CSV: <b title="${esc(csvName)}">${esc(csvName)}</b></span><span>Righe: ${csvRows}</span><span>Importati/aggiornati: ${csvImported}</span><span>Aggiornati: ${csvUpdated||0}</span><span>Duplicati: ${csvDup||0}</span><span>Scartati: ${csvSkip||0}</span></div>` : `<div class="destination-csv-audit"><span>Ultimo CSV: non disponibile in questa sessione</span></div>`;
  return `<div class="destination-inventory-summary">
    <div class="inventory-kpis">
      <span><b>${visible}</b> visibili su <b>${total}</b> totali</span>
      <span><b>${enabled}</b> abilitate</span>
      <span><b>${disabled}</b> disabilitate</span>
      <span><b>${scheduled}</b> schedulate</span>
      <span><b>${hidden}</b> nascoste da filtri</span>
      <span><b>${rendered}</b> renderizzate ora</span>
    </div>
    ${filterHTML}
    ${csvHTML}
    <div class="destination-inventory-actions"><button class="btn mini ghost" onclick="resetDestinationPageFilters()">Reset filtri / Mostra tutto</button><a class="btn mini ghost" ${authenticatedDownloadAttrs('/api/targets/inventory/export/csv')}>Export inventory CSV</a><a class="btn mini ghost" ${authenticatedDownloadAttrs('/api/targets/inventory/export/md')}>Report inventory MD</a></div>
  </div>`;
}

function destinationManagerFooterHTML(items){
  const all = monitors || [];
  const stateOf = m => String(m?.state || '').toUpperCase();
  const online = all.filter(m=>['UP','OK','ONLINE'].includes(stateOf(m))).length;
  const warning = all.filter(m=>['WARNING','HIGH LATENCY','WAIT'].includes(stateOf(m))).length;
  const offline = all.filter(m=>['DOWN','TIMEOUT','DNS ERROR'].includes(stateOf(m))).length;
  const paused = all.filter(m=>stateOf(m)==='PAUSED').length;
  const duplicates = duplicateDestinationIds().length;
  const visible = Array.isArray(items) ? items.length : 0;
  const updated = new Date().toLocaleTimeString(settings.language === 'en' ? 'en-US' : 'it-IT', {hour:'2-digit', minute:'2-digit', second:'2-digit'});
  return `<div class="destination-footer-kpis">
    <span><small>Totale</small><b>${all.length}</b></span>
    <span><small>Visibili</small><b>${visible}</b></span>
    <span class="ok"><small>Online</small><b>${online}</b></span>
    <span class="warn"><small>Warning</small><b>${warning}</b></span>
    <span class="bad"><small>Offline</small><b>${offline}</b></span>
    <span><small>Pausa</small><b>${paused}</b></span>
    <span><small>Duplicati</small><b>${duplicates}</b></span>
    <span class="selected"><small>Selezionate</small><b>${selectedDestinationIds.size}</b></span>
    <span class="updated"><small>Ultimo aggiornamento</small><b>${esc(updated)}</b></span>
  </div>`;
}

function destinationManagerPageRow(m){
  const checked = selectedDestinationIds.has(m.id) ? 'checked' : '';
  const latency = isProblemStatus(m.state) ? 'N/D' : monitorLatencyDisplay(m,'current');
  const label = monitorVisualParts(m);
  return `<article class="destination-page-row ${m.id===selectedMonitor?'active':''}" onclick="selectMonitor('${esc(m.id)}')" title="${esc(label.full)}">
    <label class="dest-check" title="Seleziona destinazione" onclick="event.stopPropagation()"><input type="checkbox" aria-label="Seleziona ${esc(label.full)}" class="destination-select" value="${esc(m.id)}" ${checked} onclick="event.stopPropagation();toggleDestinationSelection('${esc(m.id)}', this.checked)"></label>
    <span class="status-dot ${statusClass(m.state)}"></span>
    <div class="destination-page-main"><strong title="${esc(label.full)}">${esc(label.title)}</strong><small title="${esc(label.subtitle)}">${esc(label.subtitle)}</small></div>
    <div class="destination-page-metrics"><b>${latency}</b><small>loss ${monitorLoss(m)} · jitter ${monitorJitterDisplay(m,'current')}</small></div>
    <div class="destination-page-actions">
      <button class="btn mini ghost" onclick="event.stopPropagation();switchView('latency');selectMonitor('${esc(m.id)}')">Live</button>
      <button class="btn mini ghost" onclick="event.stopPropagation();duplicateMonitor('${esc(m.id)}')">Duplica</button>
      <button class="btn mini danger" onclick="event.stopPropagation();deleteMonitor('${esc(m.id)}')">Rimuovi</button>
    </div>
  </article>`;
}

function fitDestinationsFullHeightList(){
  if(currentView !== 'destinations') return;
  const view = $('#view-destinations');
  const listPanel = $('#view-destinations .destination-list-panel');
  if(!view || !listPanel) return;
  // v10.0.25: the desktop full-height destination list caused a large blank panel on
  // Samsung Browser/mobile. Keep the desktop fit logic untouched, but let the mobile
  // page use natural document scroll and auto height.
  if(isMobileViewport()){
    view.style.removeProperty('--destinations-list-panel-height');
    listPanel.style.removeProperty('height');
    listPanel.style.removeProperty('min-height');
    return;
  }
  const actionPanel = $('#view-destinations .destination-command-panel');
  const top = Math.max(0, Math.round(listPanel.getBoundingClientRect().top || 0));
  const viewportRoom = Math.max(620, Math.round((window.innerHeight || 900) - top - 24));
  const actionHeight = actionPanel ? Math.ceil(Math.max(actionPanel.scrollHeight || 0, actionPanel.getBoundingClientRect().height || 0)) : 0;
  const target = Math.max(620, Math.min(1200, Math.max(viewportRoom, actionHeight)));
  view.style.setProperty('--destinations-list-panel-height', target + 'px');
}
function scheduleDestinationsFullHeightListFit(){
  if(currentView !== 'destinations') return;
  if(window.requestAnimationFrame) window.requestAnimationFrame(fitDestinationsFullHeightList);
  else setTimeout(fitDestinationsFullHeightList, 0);
}

function renderDestinationsPage(){
  const el=$('#destinationsManagerList'); if(!el) return;
  renderDestinationGroupOptions();
  const items=destinationManagerPageItems();
  const badge=$('#destinationsSelectedBadge'); if(badge) badge.textContent = `${selectedDestinationIds.size} selezionate`;
  const footer=$('#destinationsManagerFooter'); if(footer) footer.innerHTML = destinationManagerFooterHTML(items);
  const summary = destinationInventorySummaryHTML(items);
  if(!items.length){
    const totalKnown = Number(targetInventoryCache?.totalTargets ?? targetInventoryCache?.total ?? 0);
    const stale = totalKnown>0 && !(monitors||[]).length;
    const message = stale ? `<strong>Lista non ancora riallineata.</strong><small>Inventario: ${totalKnown} target. Eseguo un refresh completo dei monitor prima di mostrare vuoto.</small><button class="btn mini ghost" onclick="lastFullLatencyFetchAt=0;lastLatencyChangeCursor='';refreshAll()">Riprova refresh</button>` : `<strong>Nessuna destinazione trovata.</strong><small>Controlla ricerca o filtri attivi.</small><button class="btn mini ghost" onclick="resetDestinationPageFilters()">Mostra tutte</button>`;
    fluidListState.delete(el);
    el.innerHTML = summary + `<div class="empty-state destination-empty-state">${message}</div>`;
    syncDestinationSelectionUI();
    scheduleDestinationsFullHeightListFit();
    return;
  }
  reconcileFluidRows(el,[['summary',summary],...items.map(m=>['row:'+m.id,destinationManagerPageRow(m)])]);
  syncDestinationSelectionUI();
  if(footer) footer.innerHTML = destinationManagerFooterHTML(items);
  scheduleDestinationsFullHeightListFit();
  scheduleChromeAndroidV1045NativeWinMTRV1088('render-destinations');
}
function resetDestinationPageFilters(){
  const s=$('#destManagerSearch'); if(s) s.value='';
  const st=$('#destManagerState'); if(st) st.value='all';
  const gr=$('#destManagerGroup'); if(gr) gr.value='all';
  const so=$('#destManagerSort'); if(so) so.value='name';
  renderDestinationsPage();
}

function renderLatencyGroupCards(list){
  const el = $('#latencyGroupCards');
  if(!el) return;
  const view = preferredMonitorView();
  if(view === 'standard') { el.className='monitor-data-view table-mode'; el.innerHTML = standardMonitorTable(list); return; }
  if(view === 'advanced') { el.className='monitor-data-view table-mode advanced-mode'; el.innerHTML = advancedMonitorTable(list); return; }
  if(view === 'compact') { el.className='monitor-data-view table-mode compact-mode'; el.innerHTML = compactMonitorTable(list); return; }
  el.className='status-groups clean-groups card-mode';
  const groups = {};
  (list||[]).forEach(m=>{ const g=(m.group||t('ungrouped')||'Senza gruppo'); (groups[g] ||= []).push(m); });
  const html = Object.keys(groups).sort().map(g=>{
    const mons = groups[g];
    const up = mons.filter(m=>String(m.state).toUpperCase()==='UP').length;
    const down = mons.filter(m=>['DOWN','TIMEOUT','DNS ERROR'].includes(String(m.state).toUpperCase())).length;
    const warn = mons.length - up - down;
    return `<section class="status-group clean-group"><h3><span><i class="group-dot"></i>${esc(g)}</span><small class="muted">${up} UP · ${down} DOWN · ${warn} WARN</small></h3><div class="clean-monitor-grid">${mons.map(cleanMonitorCard).join('')}</div></section>`;
  }).join('');
  el.innerHTML = html || `<div class="event">${t('noData')}</div>`;
}

function drawSparklines(force=false){
  const now = Date.now();
  const profile = String(settings.performanceProfile||'').toLowerCase();
  const cadence = profile.includes('low cpu') ? 8000 : 3500;
  if(!force && now - lastSparklineDrawAt < cadence) return;
  lastSparklineDrawAt = now;
  if(profile.includes('low cpu')){ $$('.spark').forEach(c=>{ const ctx=c.getContext('2d'); ctx && ctx.clearRect(0,0,c.width,c.height); }); return; }
  $$('.spark').forEach(canvas=>{
    const m = monitors.find(x=>x.id === canvas.dataset.id);
    let vals = (m?.history||[]).slice(-48).map(p=>p.latency).filter(v=>v>=0);
    if(!vals.length && m?.id === selectedMonitor && lastHistoryRows.length){ vals = lastHistoryRows.slice(-48).map(p=>p.avgLatencyMs||p.latency||0).filter(v=>v>=0); }
    drawMiniLine(canvas, vals, '#22d3ee');
  });
}

function cleanMonitorCard(m){
  return `<article class="clean-monitor-card" onclick="selectMonitor('${esc(m.id)}')">
    <div class="clean-monitor-head"><span class="status-dot ${statusClass(m.state)}"></span><div><strong>${esc(m.name)}</strong><small>${esc(m.host || m.resolvedIp || '-')}</small></div></div>
    <div class="clean-monitor-status">${badge(m.state)} <span class="interval-chip">${formatInterval(m.effectiveIntervalSec||Math.round((m.intervalMs||0)/1000)||settings.defaultLatencyIntervalSec||5)}</span></div>
    <div class="clean-monitor-metrics"><b>${monitorLatencyDisplay(m,'current')}</b><span>Uptime sessione ${m.sent>0?pct(m.uptimePercent):'N/D'}</span><span>Loss RAM ≤24h ${snapshotWindowLoss(m,'loss24Hour')}</span></div>
    <small class="muted">${t('lastCheck')}: ${fmtTime(m.lastCheck)}</small>
    <button class="btn mini ghost detail-button" onclick="event.stopPropagation();selectMonitor('${esc(m.id)}')">${t('details')}</button>
  </article>`;
}
function renderDashboardUsefulMetrics(){
  const worst = worstDestinationsCache || [];
  const recent = recentIncidentsCache || [];
  const worstEl = $('#worstDestinations');
  if(worstEl){
    worstEl.innerHTML = worst.slice(0,5).map((w,idx)=>`<div class="clean-list-row dashboard-top5-compact-row" onclick="selectMonitor('${esc(w.id)}')"><div><strong>${esc(idx+1)}. ${esc(w.name||'-')}</strong><small>${esc(w.host||'')} · ${esc(w.reason||'-')}</small></div><div class="score-pill ${Number(w.healthScore||0)>=75?'ok':Number(w.healthScore||0)>=50?'warn':'bad'}">${esc(w.healthScore ?? '-')} / 100</div><small>${ms(w.latencyAvailable ? w.avgLatencyMs : null)} · Loss ${w.lossAvailable === false ? 'N/D' : pct(w.packetLoss)}</small></div>`).join('') + (worst.length>5 ? `<button type="button" class="dashboard-see-all" onclick="switchView('latency')">Vedi tutte le destinazioni peggiori →</button>` : '') || `<div class="event">${t('noData')}</div>`;
  }
  const recentEl = $('#recentDashboardIncidents');
  if(recentEl){
    recentEl.innerHTML = recent.slice(0,5).map(i=>`<div class="clean-list-row dashboard-top5-compact-row"><div><strong>${esc(i.monitor||i.host||'-')}</strong><small>${esc(i.type||'-')} · ${esc(i.status||'-')} · ${fmtTime(i.startedAt)}</small></div>${badge(i.severity||i.status)}<small>${esc(i.duration||'')}</small></div>`).join('') + (recent.length>5 ? `<button type="button" class="dashboard-see-all" onclick="switchView('events')">Vedi tutti gli incidenti →</button>` : '') || `<div class="event">${t('noOpenIncidents')}</div>`;
  }
}



function renderReliabilityDashboard(){
  const r = reliabilityCache || {};
  const box = $('#reliabilityDashboardCards');
  if(box){
    box.innerHTML = [
      ['Affidabilità alta', r.highConfidence ?? 0],
      ['Affidabilità media', r.mediumConfidence ?? 0],
      ['Affidabilità bassa', r.lowConfidence ?? 0],
      ['Non verificati', r.unverified ?? 0],
      ['Possibili falsi positivi', r.possibleSelfInducedLoss ?? 0],
      ['Loss confermata', r.confirmedLossTargets ?? 0],
      ['Scheduler confidence', r.schedulerConfidence || '-']
    ].map(([k,v])=>`<div class="op-mini-card"><span>${esc(k)}</span><b>${esc(v)}</b></div>`).join('');
  }
  const list = $('#reliabilityTargets');
  if(list){
    const rows = Array.isArray(r.targets) ? r.targets : [];
    list.innerHTML = rows.slice(0,10).map(t=>`<div class="clean-list-row" onclick="selectMonitor('${esc(t.id||'')}')"><div><strong>${esc(t.name||'-')}</strong><small>${esc(t.host||'')} · ${esc(t.conclusion||'')}</small></div><div class="score-pill ${String(t.confidence||'').toLowerCase()==='alta'?'ok':String(t.confidence||'').toLowerCase()==='bassa'?'bad':'warn'}">${esc(t.confidence||'-')}</div><small>Loss ${pct(t.loss)} · Skip ${esc(t.backpressureSkip||0)} · Delay ${esc(t.schedulerDelayMs||0)} ms</small></div>`).join('') || `<div class="event">Nessun falso positivo o packet loss sospetto rilevato.</div>`;
  }
}

function renderOperationsIntelligence(){
  const ops = operationsCache || {};
  const cov = ops.coverage || {};
  const sched = ops.scheduler || {};
  const health = ops.health || {};
  const targets = Array.isArray(ops.targets) ? ops.targets : [];
  const coverageEl = $('#operationsCoverageCards');
  if(coverageEl){
    coverageEl.innerHTML = [
      ['Copertura', `${cov.imported ?? cov.total ?? '-'} / ${cov.enabled ?? cov.total ?? '-'}`],
      ['Testati 30s', `${cov.tested30s ?? 0} / ${cov.enabled ?? cov.total ?? 0}`],
      ['Testati 60s', `${cov.tested60s ?? 0} / ${cov.enabled ?? cov.total ?? 0}`],
      ['Non verificati', cov.neverTested ?? 0],
      ['In ritardo', cov.late ?? 0],
      ['Backpressure', cov.skipped ?? 0]
    ].map(([k,v])=>`<div class="op-mini-card"><span>${esc(k)}</span><b>${esc(v)}</b></div>`).join('');
  }
  const healthEl = $('#operationsHealthExplain');
  if(healthEl){
    const reasons = Array.isArray(health.reasons) ? health.reasons : [];
    healthEl.innerHTML = `<div class="op-health-head dashboard-system-health-head"><b>${esc(health.score ?? '-')} / 100</b><span>${esc(health.status || '-')}</span></div><p>${esc(health.issue || reasons.join(' · ') || 'Nessun dato operativo')}</p><small>Warning reali: ${esc(health.warningReal ?? 0)} · Warning geografici: ${esc(health.warningGeographic ?? 0)} · DNS error: ${esc(health.dnsError ?? 0)}</small>`;
  }
  const schedEl = $('#operationsSchedulerAudit');
  if(schedEl){
    schedEl.innerHTML = `<div class="dashboard-scheduler-metric-row">
        <div class="op-kv op-kv-primary"><span>Worker</span><b>${esc(sched.activeWorkers ?? 0)} / ${esc(sched.maxConcurrentPings ?? '-')}</b><small>Attivi</small></div>
        <div class="op-kv op-kv-primary"><span>Coda</span><b>${esc(sched.queueLength ?? 0)}</b><small>OK</small></div>
        <div class="op-kv op-kv-primary"><span>Burst max/target</span><b>${esc(sched.burstMax ?? 0)} / ${esc(sched.burstTarget ?? '-')}</b><small>${pct(sched.burstTarget ? ((sched.burstMax||0)/(sched.burstTarget||1))*100 : 0)}</small></div>
        <div class="op-kv op-kv-primary"><span>Fairness 120s</span><b>${pct(sched.fairnessScore || 0)}</b><small>Ottimo</small></div>
      </div>
      <div class="dashboard-scheduler-meta-row">
        <div class="op-kv op-kv-detail"><span>Profilo</span><b title="${esc(sched.profile || settings.performanceProfile || '-')}">${esc(sched.profile || settings.performanceProfile || '-')}</b></div>
        <div class="op-kv op-kv-detail"><span>Modalità</span><b title="${esc(sched.schedulerMode || 'distributed')}">${esc(sched.schedulerMode || 'distributed')}</b></div>
      </div>`;
  }
  const lateEl = $('#operationsDelayedTargets');
  if(lateEl){
    lateEl.innerHTML = targets.slice(0,5).map(t=>`<div class="clean-list-row dashboard-top5-compact-row" onclick="selectMonitor('${esc(t.id||'')}')"><div><strong>${esc(t.name||'-')}</strong><small>${esc(t.host||'')} · ${esc(t.reason||'-')}</small></div>${badge(t.severity || t.state || 'INFO')}<small>check ${esc(t.lastCheckAgeSec>=0 ? (t.lastCheckAgeSec+'s fa') : 'N/D')} · ritardo ${esc(t.delaySec||0)}s</small></div>`).join('') + (targets.length>5 ? `<button type="button" class="dashboard-see-all" onclick="switchView('destinations')">Apri Destinazioni →</button>` : '') || `<div class="event">Nessun target in ritardo o non testato</div>`;
  }
  renderDashboardCompactHome(null, false);
}

async function exportOperationsReport(){
  try{
    await authenticatedDownload('/api/operations/report');
  }catch(e){ toast(e.message || 'Report operativo non disponibile'); }
}

function renderEvents(events){
  const el = $('#eventList');
  if(!el) return;
  el.innerHTML=(events||[]).slice(0,14).map(eventHTML).join('') || `<div class="event">${t('noData')}</div>`;
}
function renderAlerts(events){ const el=$('#alertList'); if(!el) return; const f=$('#alertFilter')?.value||'all'; const list=(events||[]).filter(e=>f==='all'||e.level===f); el.innerHTML=list.slice(0,240).map(eventHTML).join('') || `<div class="event">${t('noData')}</div>`; }
function unifiedEventRows(){
  const evRows=(eventsCache||[]).map(e=>({kind:'event', level:String(e.level||'INFO').toUpperCase(), time:e.time, monitorId:e.monitorId||'', monitor:e.monitor||'', host:e.host||'', message:e.message||'', module:e.module||'Latency'}));
  const incRows=(incidentsCache||[]).map(i=>({kind:'incident', level:String(i.severity||i.status||'WARNING').toUpperCase(), time:i.startedAt||i.resolvedAt, monitorId:i.monitorId||'', monitor:i.monitor||'', host:i.host||'', message:i.message||i.type||'', module:'Incidenti', status:i.status||'', duration:i.duration||'', metrics:i.metrics||''}));
  return evRows.concat(incRows).sort((a,b)=>new Date(b.time||0)-new Date(a.time||0));
}
function renderUnifiedEvents(){
  const el=$('#unifiedEventList'); if(!el) return;
  const filter=String($('#eventUnifiedFilter')?.value||'all').toUpperCase();
  const q=String($('#eventUnifiedSearch')?.value||'').toLowerCase().trim();
  let rows=unifiedEventRows();
  rows=rows.filter(r=>{
    if(filter==='INCIDENTS' && r.kind!=='incident') return false;
    if(filter!=='ALL' && filter!=='INCIDENTS'){
      const hay=`${r.level} ${r.message} ${r.status}`.toUpperCase();
      if(!hay.includes(filter)) return false;
    }
    if(q){ const hay=`${r.monitor} ${r.host} ${r.message} ${r.module} ${r.level}`.toLowerCase(); if(!hay.includes(q)) return false; }
    return true;
  });
  el.innerHTML = rows.slice(0,500).map(unifiedEventHTML).join('') || `<div class="event">${t('noData')}</div>`;
}
// Compact Live Monitor Events view; uses the very same caches as Eventi.
// No new endpoint, scheduler changes, or synthetic event data.
function renderRightDockEvents(){
  const el = $('#sentinelEventTimeline');
  if(!el) return;
  const mode = String($('#sentinelEventFilter')?.value || 'selected');
  const selected = (monitors || []).find(m => String(m.id) === String(selectedMonitor));
  let rows = unifiedEventRows();
  if(mode === 'selected'){
    if(!selected){
      setFluidMarkup(el, '<div class="chart-event ok"><span></span><div><strong>Seleziona un monitor</strong><small>Gli eventi relativi alla destinazione compariranno qui.</small></div></div>');
      return;
    }
    const identities = [selected.id, selected.name, selected.host, selected.resolvedIp]
      .filter(Boolean).map(v => String(v).trim().toLowerCase());
    rows = rows.filter(r => r.monitorId ? String(r.monitorId) === String(selected.id) : [r.monitor, r.host].some(v => identities.includes(String(v || '').trim().toLowerCase())));
  }else if(mode === 'critical'){
    rows = rows.filter(r => /CRITICAL|DOWN|TIMEOUT|DNS/.test(String(r.level || '').toUpperCase()));
  }else if(mode === 'recovery'){
    rows = rows.filter(r => /RECOVERY|RESOLVED|UP/.test(String(r.level || r.status || '').toUpperCase()));
  }
  const visible = rows.slice(0, 12);
  setFluidMarkup(el, visible.map(r => {
    const level = String(r.level || 'INFO').toUpperCase();
    const cls = /RECOVERY|RESOLVED|UP/.test(level) ? 'ok' : /CRITICAL|DOWN|TIMEOUT|DNS/.test(level) ? 'bad' : 'warn';
    const who = cleanEventMonitorLabel(r.monitor || r.host || 'Monitor non specificato');
    const message = String(r.message || r.status || '-').slice(0, 280);
    return `<div class="chart-event ${cls}"><span></span><div><strong>${esc(level)} · ${esc(who)}</strong><small>${fmtTime(r.time)} · ${esc(message)}</small></div></div>`;
  }).join('') || '<div class="chart-event ok"><span></span><div><strong>Nessun evento registrato per questo filtro</strong><small>La cronologia completa resta disponibile nella sezione Eventi.</small></div></div>');
}

// The name identifies the monitor only in old entries saved without its ID: two
// monitors may share a name.
function monitorOwnsEvent(m, e){ const id=e?.monitorId||e?.monitorID; return id ? String(id)===String(m.id) : e?.monitor===m.name; }
function unifiedEventHTML(e){ const cls=String(e.level||'INFO').toLowerCase(); return `<article class="event unified ${esc(cls)}"><small>${fmtTime(e.time)} · ${esc(e.level)} · ${esc(e.module||'')}</small><strong>${esc(cleanEventMonitorLabel(e.monitor||e.host||'-'))}</strong><br>${esc(e.message||'-')}${e.metrics?`<br><small class="muted">${esc(e.metrics)}</small>`:''}</article>`; }
function cleanEventMonitorLabel(v){ return String(v||'').replace(/[,|]+/g,' ').replace(/\s+/g,' ').trim().slice(0,120); }
function eventHTML(e){ return `<div class="event ${esc(e.level)}"><small>${fmtTime(e.time)} · ${esc(e.level)} · ${esc(e.module||'')}</small><strong>${esc(cleanEventMonitorLabel(e.monitor||e.status||''))}</strong><br>${esc(e.message)}</div>`; }
function selectMonitor(id){ if(id!==selectedMonitor) signalInvalidateChart(); if(document.body.classList.contains('noc-live-dock-open')) setNocResponsiveLiveDock(false); selectedMonitor=id; renderRightDockEvents(); lastDetailRenderKey=''; lastHistoryFetchKey=''; renderLatencySidebar(filteredMonitors()); renderLatencySelectedHero(id); renderDetail(id, true); switchView('latency'); saveLatencyViewState(); }
async function renderDetail(id, force=false){
  const m=monitors.find(x=>x.id===id); if(!m)return;
  const renderKey = `${id}:${activeDetailTab}:${Math.round(Number(m.lastLatencyMs||0)*10)/10}:${m.state}:${m.sent}:${m.received}`;
  if(!force && renderKey === lastDetailRenderKey){
    await renderHistoricalMonitor(id, false);
    return;
  }
  lastDetailRenderKey = renderKey;
  $('#monitorHealthBadge').textContent = `${m.healthScore ?? '-'} / 100`;
  $('#monitorHealthBadge').className = 'badge ' + ((m.healthScore||0)>=90?'UP':(m.healthScore||0)>=75?'OK':(m.healthScore||0)>=50?'WARNING':'DOWN');
  const tabs = [
    ['overview', t('overview')||'Panoramica'], ['latency', t('latency')||'Latenza'], ['jitter','Jitter'], ['loss','Packet Loss'], ['uptime','Uptime'], ['incidents',t('incidents')||'Incidenti'], ['events',t('events')||'Eventi'], ['settings',t('settings')||'Impostazioni']
  ];
  $('#monitorDetail').innerHTML = `<div class="detail-title"><div><h3>${esc(m.name)}</h3><p>${esc(m.host)} · ${esc(m.group||'-')} · ${badge(m.state)}</p></div><div class="score-pill ${Number(m.healthScore||0)>=75?'ok':Number(m.healthScore||0)>=50?'warn':'bad'}">${m.healthScore ?? '-'} / 100</div></div>
  <div class="detail-tabs">${tabs.map(([id,label])=>`<button data-tab="${id}" class="${activeDetailTab===id?'active':''}">${esc(label)}</button>`).join('')}</div>
  <div id="detailTabContent">${detailTabHTML(m, activeDetailTab)}</div>`;
  $$('#monitorDetail .detail-tabs button').forEach(btn=>btn.onclick=()=>{ activeDetailTab=btn.dataset.tab; renderDetail(selectedMonitor); });
  await renderHistoricalMonitor(id, force);
}
function detailTabHTML(m, tab){
  if(tab==='latency') return `<div class="detail-grid"><div class="detail-card"><span>${t('latency')||'Latenza'}</span><b>${monitorLatencyDisplay(m,'current')}</b><small>Min ${monitorLatencyDisplay(m,'min')} · Avg ${monitorLatencyDisplay(m,'avg')} · Max ${monitorLatencyDisplay(m,'max')}</small></div><div class="detail-card"><span>Media RAM ≤5m</span><b>${ms(windowLatencyValue(m,"5Min"))}</b></div><div class="detail-card"><span>Media RAM ≤1h</span><b>${ms(windowLatencyValue(m,"1Hour"))}</b></div><div class="detail-card"><span>Media RAM ≤6h</span><b>${ms(windowLatencyValue(m,"6Hour"))}</b></div><div class="detail-card"><span>Media RAM ≤24h</span><b>${ms(windowLatencyValue(m,"24Hour"))}</b></div></div><div class="detail-explain">${t('selectGraphMetric')||'Usa il pannello Grafici sotto per cambiare metrica e periodo.'}</div>`;
  if(tab==='jitter') return `<div class="detail-grid"><div class="detail-card"><span>Jitter attuale</span><b>${monitorJitterDisplay(m,'current')}</b></div><div class="detail-card"><span>Jitter medio</span><b>${monitorJitterDisplay(m,'avg')}</b></div><div class="detail-card"><span>Jitter massimo</span><b>${monitorJitterDisplay(m,'max')}</b></div><div class="detail-card"><span>Valutazione</span><b>${(m.avgJitterMs||0)>50?'Critico':(m.avgJitterMs||0)>20?'Alto':'Normale'}</b></div></div><div class="detail-explain">Il jitter indica la variazione della latenza. Valori alti possono causare problemi in gaming, VoIP e streaming.</div>`;
  if(tab==='loss') return `<div class="detail-grid"><div class="detail-card"><span>Packet loss RAW live</span><b>${Number(m.sent||0)>0?pct(m.lossPercent):'N/D'}</b><small>Formula RAW: (SentICMP-RecvICMP)/SentICMP</small></div><div class="detail-card"><span>Classificazione loss</span><b>${esc(m.packetLossClassification||'Non verificata')}</b><small>${esc(m.packetLossConclusion||'')}</small></div><div class="detail-card"><span>Affidabilità misura</span><b>${esc(m.measurementConfidence||'Non verificata')}</b><small>${esc(m.measurementConfidenceReason||'')}</small></div><div class="detail-card"><span>Possibile falso positivo</span><b>${m.possibleSelfInducedLoss?'Sì':'No'}</b><small>Backpressure ${Number(m.backpressureSkipCount||0)} · Delay ${Number(m.schedulerDelayMs||0)} ms</small></div><div class="detail-card"><span>Packet loss 5m</span><b>${snapshotWindowLoss(m,'loss5Min')}</b><small>solo ICMP inviati</small></div><div class="detail-card"><span>Packet loss 1h</span><b>${snapshotWindowLoss(m,'loss1Hour')}</b><small>solo ICMP inviati</small></div><div class="detail-card"><span>Packet loss 6h</span><b>${snapshotWindowLoss(m,'loss6Hour')}</b><small>solo ICMP inviati</small></div><div class="detail-card"><span>Packet loss RAM ≤24h</span><b>${snapshotWindowLoss(m,'loss24Hour')}</b><small>solo ICMP inviati</small></div><div class="detail-card"><span>Pacchetti RAW</span><b>${Number(m.received||0)} / ${Number(m.sent||0)}</b><small>ricevuti / inviati · persi ${Number(m.rawLostPackets||0)}</small></div><div class="detail-card"><span>Timeout / DNS</span><b>${Number(m.timeoutCount||0)} / ${Number(m.dnsErrorCount||0)}</b><small>DNS non è packet loss ICMP</small></div><div class="detail-card"><span>Non inviati</span><b>${Number(m.schedulerSkipCount||0)} / ${Number(m.backpressureSkipCount||0)}</b><small>scheduler skip / backpressure</small></div><div class="detail-card"><span>No sample</span><b>${Number(m.noSampleCount||0)}</b><small>non verificato, non packet loss ICMP</small></div></div><div class="detail-explain"><a class="btn mini ghost" ${authenticatedDownloadAttrs('/api/reliability/report?id='+encodeURIComponent(m.id))}>Export Target Reliability Report</a><button class="btn mini ghost" onclick="runExternalDiagnostic('ping','${esc(m.host||'')}')">Verifica con ping esterno</button><button class="btn mini ghost" onclick="runExternalDiagnostic('trace','${esc(m.host||'')}')">Verifica con tracert</button><pre id="targetExternalDiagnostic" class="report compact-report hidden"></pre></div>`;
  if(tab==='uptime') return `<div class="detail-grid"><div class="detail-card"><span>Uptime sessione</span><b>${m.sent>0?pct(m.uptimePercent):'N/D'}</b></div><div class="detail-card"><span>Uptime RAM ≤24h</span><b>${m.loss24HourAvailable?pct(100-m.loss24Hour):'N/D'}</b></div><div class="detail-card"><span>Uptime RAM ≤7d</span><b>${m.uptime7dAvailable?pct(m.uptime7d):'N/D'}</b><small>Storico completo: grafico 7d</small></div><div class="detail-card"><span>Uptime RAM ≤30d</span><b>${m.uptime30dAvailable?pct(m.uptime30d):'N/D'}</b><small>Storico completo: grafico 30d</small></div><div class="detail-card"><span>Storico RAM dal</span><b>${m.residentHistoryFrom?esc(fmtTime(m.residentHistoryFrom)):'N/D'}</b></div><div class="detail-card"><span>Downtime totale</span><b>${esc(m.downtime||'-')}</b></div><div class="detail-card"><span>Incidenti</span><b>${Number(m.downEvents||0)}</b></div></div><div class="uptime-bar detail-timeline">${uptimeSegments(m).map(st=>`<i class="uptime-seg ${st}"></i>`).join('')}</div>`;
  if(tab==='incidents') return `<div class="clean-list">${(incidentsCache||[]).filter(i=>monitorOwnsEvent(m,i)).slice(0,40).map(incidentHTML).join('') || `<div class="event">${t('noOpenIncidents')}</div>`}</div>`;
  if(tab==='events') return `<div class="event-list big">${(eventsCache||[]).filter(e=>monitorOwnsEvent(m,e)).slice(0,80).map(eventHTML).join('') || `<div class="event">${t('noData')}</div>`}</div>`;
  if(tab==='settings') return `<div class="detail-grid"><div class="detail-card"><span>Nome</span><b>${esc(m.name)}</b></div><div class="detail-card"><span>Host</span><b>${esc(m.host)}</b></div><div class="detail-card"><span>Gruppo</span><b>${esc(m.group||'-')}</b></div><div class="detail-card"><span>Tag</span><b>${esc(m.tags||'-')}</b></div><div class="detail-card"><span>Intervallo</span><b>${formatInterval(m.effectiveIntervalSec||m.intervalMs/1000||settings.defaultLatencyIntervalSec||5)}</b></div><div class="detail-card"><span>Timeout</span><b>${m.timeoutMs||'-'} ms</b></div><div class="detail-card"><span>Modalità IP</span><b>${esc(m.mode||'auto')}</b></div></div><div class="actions detail-actions"><button class="btn success" onclick="startMonitor('${esc(m.id)}')">${t('start')}</button><button class="btn danger" onclick="stopMonitor('${esc(m.id)}')">${t('stop')}</button><button class="btn ghost" onclick="resetMonitor('${esc(m.id)}')">${t('reset')}</button></div>`;
  return `<div class="detail-grid"><div class="detail-card"><span>${t('status')||'Stato'}</span><b>${esc(m.state)}</b><small>${esc(m.healthStatus||'-')}</small></div><div class="detail-card"><span>${t('hostStability')||'Stabilità host'}</span><b>${m.healthScore ?? '-'} / 100</b><small>${esc(m.healthIssue||'-')}</small></div><div class="detail-card"><span>${t('latency')||'Latenza'}</span><b>${monitorLatencyDisplay(m,'current')}</b><small>Avg ${monitorLatencyDisplay(m,'avg')}</small></div><div class="detail-card"><span>Uptime sessione</span><b>${m.sent>0?pct(m.uptimePercent):'N/D'}</b></div><div class="detail-card"><span>Packet loss RAM ≤24h</span><b>${snapshotWindowLoss(m,'loss24Hour')}</b></div><div class="detail-card"><span>Jitter medio</span><b>${monitorJitterDisplay(m,'avg')}</b></div><div class="detail-card"><span>${t('lastError')||'Ultimo errore'}</span><b>${esc(m.lastError||'Nessuno')}</b><small>${t('lastCheck')}: ${fmtTime(m.lastCheck)}</small></div><div class="detail-card"><span>${t('nextCheck')}</span><b>${fmtTime(m.nextCheck)}</b><small>${t('interval')}: ${formatInterval(m.effectiveIntervalSec||m.intervalMs/1000||settings.defaultLatencyIntervalSec||5)}</small></div><div class="detail-card"><span>Gruppo / tag</span><b>${esc(m.group||'-')}</b><small>${esc(m.tags||'-')}</small></div></div>`;
}
function uptimeSegments(m){ const hist=(m.history||[]).slice(-30); if(!hist.length) return Array(30).fill(String(m.state||'UNKNOWN').toUpperCase()); return hist.map(p=>String(p.status||m.state||'UNKNOWN').toUpperCase()); }

async function renderHistoricalMonitor(id, force=false, bulkRequest=false){
  if(!id || (bulkScreenshotBusy && !bulkRequest)) return;
  const periodForKey = $('#historyPeriod')?.value || activeHistoryPeriod || '6h';
  if(periodForKey==='custom')return;
  const key = `${id}:${periodForKey}`;
  const now = Date.now();
  if(!force && key === lastHistoryFetchKey && (now - lastHistoryFetchAt) < effectiveHistoryRefreshMs()) return;
  if(historyFetchInFlight && !force) return;
  const request=++precisionHistoryRequest;precisionHistoryPending++;historyFetchInFlight=true;
  try{
    const sub=$('#latencyChartSubtitle');
    if(sub && !lastHistoryRows.length) sub.textContent = 'Caricamento storico...';
    activeHistoryPeriod = periodForKey;
    const [analytics, hstatus] = await Promise.all([
      api(`/api/latency/monitor/analytics?id=${encodeURIComponent(id)}&period=${encodeURIComponent(activeHistoryPeriod)}`),
      api(`/api/latency/history/status?monitorId=${encodeURIComponent(id)}`)
    ]);
    if(request!==precisionHistoryRequest||selectedMonitor!==id||($('#historyPeriod')?.value||activeHistoryPeriod)!==periodForKey)return;
    const win = analytics.windows?.[activeHistoryPeriod] || analytics.windows?.['6h'] || {};
    const snap = analytics.snapshot || monitors.find(x=>x.id===id) || {};
    const signature=signalHistorySignature(id,periodForKey,analytics.history||[],snap,win);
    lastHistoryRows = analytics.history || [];
    lastHistoryAnalytics = analytics || null;
    lastHistorySnapshot = snap || null;
    lastHistoryWindow = win || null;
    lastHistoryFetchKey = key;
    lastHistoryFetchAt = Date.now();
    updatePrimaryLatencyHeader(snap, win, lastHistoryRows);
    updatePrimaryLatencyCards(snap, win, lastHistoryRows);
    renderLatencyHistoryStatus(hstatus);
    setAuthenticatedDownloadLink($('#exportHistoryCsv'), `/api/latency/history/export/csv?monitorId=${encodeURIComponent(id)}&period=${encodeURIComponent(activeHistoryPeriod)}`);
    setAuthenticatedDownloadLink($('#exportHistoryJson'), `/api/latency/history/export/json?monitorId=${encodeURIComponent(id)}&period=${encodeURIComponent(activeHistoryPeriod)}`);
    setAuthenticatedDownloadLink($('#exportHistoryMd'), `/api/latency/report/md?monitorId=${encodeURIComponent(id)}&period=${encodeURIComponent(activeHistoryPeriod)}`);
    if(bulkRequest||signature!==signalPollSignature||!lastChartGeometry||lastChartGeometry.monitorId!==id||lastChartGeometry.period!==periodForKey){
      drawHistoryCharts(lastHistoryRows, snap, win);
      if(lastChartGeometry?.monitorId===id&&lastChartGeometry?.period===periodForKey)signalPollSignature=signature;
    }else refreshChartHover();
    renderLatencyEventTimeline(parsePrecisionRange(periodForKey)?lastHistoryRows:mergeCurrentSnapshotIntoHistory(lastHistoryRows, snap, win), snap);
    $('#chartLastUpdate') && ($('#chartLastUpdate').textContent = `${settings.language==='en'?'Updated':'Aggiornato'}: ${new Date().toLocaleTimeString(settings.language==='en'?'en-US':'it-IT')}`);
    saveLatencyViewState();
  }catch(e){ if(request===precisionHistoryRequest&&selectedMonitor===id){console.warn(e); const sub=$('#latencyChartSubtitle'); if(sub) sub.textContent = 'Impossibile caricare lo storico. Verifica diagnostica o backup.';} }
  finally{ precisionHistoryPending--;historyFetchInFlight=precisionHistoryPending>0; }
}

function formatAvailablePeriod(s){
  if(!s) return '-';
  return String(s).replace('h0m0s','h').replace('m0s','m');
}
function renderLatencyHistoryStatus(st){
  const el = $('#historyStatusText'); if(!el) return;
  if(!st){ el.textContent = t('historyNotAvailable') || 'Storico non ancora disponibile.'; return; }
  if(!st.enabled){ el.textContent = t('historyDisabled') || 'Storico disattivato'; return; }
  const last = st.lastSave ? new Date(st.lastSave).toLocaleTimeString(settings.language==='en'?'en-US':'it-IT') : '-';
  const period = st.availablePeriod || '-';
  const points = st.pointCount || 0;
  el.textContent = `${t('historyActive')||'Storico attivo'} · ${t('lastSave')||'Ultimo salvataggio'}: ${last} · ${t('availablePeriod')||'Periodo disponibile'}: ${period} · ${points} punti · retention ${st.retentionDays||30}d`;
}


function firstFiniteNumber(...values){
  for(const value of values){
    const n = Number(value);
    if(Number.isFinite(n) && n > 0) return n;
  }
  return 0;
}
function latencyRowValue(r){ return firstNonNegativeStat(r?.avgLatencyExactMs, r?.avgExactMs, r?.avgLatencyMs) ?? NaN; }
function latencyRowMin(r){ return firstNonNegativeStat(r?.minLatencyExactMs, r?.minExactMs, r?.minLatencyMs, r?.avgLatencyExactMs, r?.avgLatencyMs) ?? NaN; }
function latencyRowMax(r){ return firstNonNegativeStat(r?.maxLatencyExactMs, r?.maxExactMs, r?.maxLatencyMs, r?.avgLatencyExactMs, r?.avgLatencyMs) ?? NaN; }
function jitterRowValue(r){ return r?.jitterSamples===0?NaN:(firstNonNegativeStat(r?.avgJitterExactMs, r?.jitterExactMs, r?.avgJitterMs) ?? NaN); }
function snapshotLatencyValue(snap, key){
  if(key === 'current') return firstNonNegativeStat(snap?.lastLatencyExactMs, snap?.lastLatencyMs, snap?.latencyMs);
  if(key === 'avg') return firstNonNegativeStat(snap?.avgLatencyExactMs, snap?.avgLatencyMs);
  if(key === 'min') return firstNonNegativeStat(snap?.minLatencyExactMs, snap?.minLatencyMs);
  if(key === 'max') return firstNonNegativeStat(snap?.maxLatencyExactMs, snap?.maxLatencyMs);
  return null;
}
function windowLatencyValue(snap,w){const key=`avgLatency${w}ExactMs`; return Object.prototype.hasOwnProperty.call(snap,key)?snap[key]:(snap[`avgLatency${w}Ms`]||null);}
function monitorLatencyDisplay(snap,key='current'){
  if(key==='current')return ms(currentCardLatency(snap));
  return ms(Number(snap?.received??0)>0?snapshotLatencyValue(snap,key):null);
}
function monitorJitterDisplay(snap,key='current'){
  if(key==='current')return ms(snap?.currentJitterAvailable===false?null:(snap?.currentJitterAvailable===true?firstNonNegativeStat(snap.jitterExactMs,snap.jitterMs):firstFiniteNumber(snap?.jitterExactMs,snap?.jitterMs)||null));
  const prefix=key==='avg'?'avgJitter':'maxJitter';
  return ms(Number(snap?.jitterSamples??0)>0?firstNonNegativeStat(snap[prefix+'ExactMs'],snap[prefix+'Ms']):null);
}

function isProblemStatus(status){ const s=String(status||'').toUpperCase(); return s.includes('DOWN')||s.includes('TIMEOUT')||s.includes('DNS')||s.includes('UNREACHABLE'); }
function isDegradedStatus(status){ const s=String(status||'').toUpperCase(); return s.includes('HIGH')||s.includes('WARNING')||s.includes('DEGRADED'); }
function rowHasValidLatency(r){ const v=latencyRowValue(r);return Number.isFinite(v) && (Number(r?.received||0)>0 || (r?.received==null&&v>0&&!isProblemStatus(r?.status))); }
function firstNonNegativeStat(...values){
  for(const v of values){ if(v!==null && v!==undefined && v!=='' && Number.isFinite(Number(v)) && Number(v)>=0) return Number(v); }
  return null;
}
function windowJitterStat(win,valid){
  if(win.jitterSamples===0)return null;
  const exact=firstNonNegativeStat(win.avgJitterExactMs,win.avgJitterMs);if(exact!==null)return exact;
  let sum=0,n=0;for(const r of valid){const j=firstNonNegativeStat(r.avgJitterExactMs,r.avgJitterMs);if(j===null)continue;const w=Number(r.jitterSamples??Math.max(1,Number(r.received||0)));if(w<=0)continue;sum+=j*w;n+=w;}
  return n?sum/n:null;
}
function displayJitterStat(v){ return v===null || v===undefined ? 'N/D' : `${fmtDecimalLocale(v,1,false)} ms`; }
function currentCardLatency(snap){
  const state=String(snap?.state||snap?.status||'').toUpperCase();
  if(snap?.currentRttAvailable===false || isProblemStatus(state)||['PAUSED','WAIT','UNKNOWN','ERROR'].includes(state)) return null;
  const v=snapshotLatencyValue(snap,'current');
  return v===0 && snap?.currentRttAvailable!==true && !(Number(snap?.received)>0)?null:v;
}
function summarizeLatencyRows(rows, snap={}, win={}){
  const valid=(rows||[]).filter(rowHasValidLatency);
  const weight=valid.reduce((a,r)=>a+Math.max(1,Number(r.received||0)),0); const avgFromRows = weight ? valid.reduce((a,r)=>a+latencyRowValue(r)*Math.max(1,Number(r.received||0)),0)/weight : 0;
  const minFromRows = valid.length ? Math.min(...valid.map(latencyRowMin).filter(v=>Number.isFinite(v)&&v>=0)) : 0;
  const maxFromRows = valid.length ? Math.max(...valid.map(latencyRowMax)) : 0;
  const timeouts=(rows||[]).reduce((a,r)=>a+Number(r.timeoutCount||0),0);
  const sent=(rows||[]).reduce((a,r)=>a+Number(r.sent||0),0);
  const received=(rows||[]).reduce((a,r)=>a+Number(r.received||0),0);
  const lossAvailable = Number(win.packetLossAvailable ?? (sent>0));
  const loss = lossAvailable ? (Number.isFinite(Number(win.lossPercent)) ? Number(win.lossPercent) : (sent>0 ? Math.max(0,(sent-received)/sent*100) : Number(snap.lossPercent||snap.loss24Hour||0))) : null;
  const uptime = !lossAvailable ? null : (firstNonNegativeStat(win.uptimePercent) ?? (loss===null?null:100-loss));
  return {
    current: currentCardLatency(snap),
    avg: Number(win.latencySamples??valid.length)>0 ? firstNonNegativeStat(win.avgLatencyExactMs, win.avgLatencyMs, avgFromRows) : null,
    min: Number(win.latencySamples??valid.length)>0 ? firstNonNegativeStat(win.minLatencyExactMs, win.minLatencyMs, minFromRows) : null,
    max: Number(win.latencySamples??valid.length)>0 ? firstNonNegativeStat(win.maxLatencyExactMs, win.maxLatencyMs, maxFromRows) : null,
    loss, uptime,
    timeout: Number(win.timeoutCount||timeouts||snap.timeoutConsecutive||0),
    jitter: Number(win.latencySamples ?? valid.length)>0 ? windowJitterStat(win,valid) : null
  };
}
function updatePrimaryLatencyHeader(snap={}, win={}, rows=[]){
  const title=$('#latencyChartTitle'); const sub=$('#latencyChartSubtitle');
  const hero = monitorHeroDisplayParts(snap || {});
  if(title){
    title.textContent = hero.title || 'Monitor selezionato';
    title.setAttribute('title', hero.title || hero.full || 'Monitor selezionato');
  }
  if(sub){
    const status=statusLabel(snap.state || snap.status || (rows.at(-1)||{}).status);
    const last=fmtTime(snap.lastCheck || (rows.at(-1)||{}).end || (rows.at(-1)||{}).start);
    const loss=(win.packetLossAvailable===false || Number(win.sent||0)===0) ? 'N/D' : (Number.isFinite(Number(win.lossPercent)) ? pct(win.lossPercent) : pct(snap.lossPercent||snap.loss24Hour||0));
    const summary = summarizeLatencyRows(rows, snap, win);
    const jitter = displayJitterStat(summary.jitter);
    const context = hero.subtitle && hero.subtitle !== hero.title ? `${hero.subtitle} · ` : '';
    sub.title = `Soglia operativa configurata: ${snap.highLatencyMs ?? settings.highLatencyMs ?? 'N/D'} ms. Le soglie del grafico possono essere adattive.`;
    sub.textContent = `${context}${status} · ${ms(currentCardLatency(snap))} · Uptime ${summary.uptime===null?'N/D':pct(summary.uptime)} · Loss ${loss} · Jitter ${jitter} · ultimo check ${last}`;
  }
}
function updatePrimaryLatencyCards(snap={}, win={}, rows=[]){
  const s=summarizeLatencyRows(rows, snap, win);
  setTextAnimated('anaPeriod', activeHistoryPeriod || '6h');
  setTextAnimated('anaCurrent', ms(s.current));
  setTextAnimated('anaAvg', ms(s.avg));
  setTextAnimated('anaMin', ms(s.min));
  setTextAnimated('anaMax', ms(s.max));
  setTextAnimated('anaLoss', s.loss==null?'N/D':pct(s.loss));
  setTextAnimated('anaJitter', displayJitterStat(s.jitter));
}
function renderLatencyEventTimeline(rows=[], snap={}){
  const el=$('#latencyEventTimeline'); if(!el) return;
  const warn=Number(settings.highLatencyMs||150);
  const crit=Math.max(warn*1.8, 250);
  const counts={DOWN:0,TIMEOUT:0,DNS:0,WARNING:0,CRITICAL:0,RECOVERY:0,LOSS:0};
  let lastImportant=null;
  (rows||[]).forEach(r=>{
    const st=String(r.status||'').toUpperCase();
    const lat=latencyRowValue(r);
    const loss=Number(r.lossPercent||0);
    let key='';
    if(st.includes('DNS')) key='DNS';
    else if(st.includes('DOWN')) key='DOWN';
    else if(st.includes('TIMEOUT') || Number(r.timeoutCount||0)>0) key='TIMEOUT';
    else if(st.includes('RECOVERY')) key='RECOVERY';
    else if(loss>=Number(settings.lossThreshold||20)) key='LOSS';
    else if(lat>=crit) key='CRITICAL';
    else if(lat>=warn || st.includes('HIGH') || st.includes('WARNING')) key='WARNING';
    if(key){ counts[key]++; lastImportant={key,time:r.start||r.end,lat,loss,status:r.status}; }
  });
  const labels={DOWN:'Down',TIMEOUT:'Timeout',DNS:'DNS',WARNING:'Warning',CRITICAL:'Critical',RECOVERY:'Recovery',LOSS:'Packet loss'};
  const chips=Object.entries(counts).filter(([,n])=>n>0).map(([k,n])=>`<span class="event-strip-chip ${k.toLowerCase()}">${labels[k]} × ${n}</span>`).join('');
  const html = chips || `<span class="event-strip-chip ok">Nessun evento critico</span>`;
  const detail = lastImportant ? `<small>Ultimo: ${esc(labels[lastImportant.key])} · ${fmtTime(lastImportant.time)}${lastImportant.lat>0?' · '+formatLatency(lastImportant.lat,1,false):''}</small>` : `<small>Il periodo selezionato non contiene problemi rilevanti.</small>`;
  el.innerHTML = `<div class="event-strip-row">${html}</div>${detail}`;
  // Dock Events displays actual saved events/incidents, not pseudo-events
  // calculated from the graph samples. The event-strip above remains intact.
  renderRightDockEvents();
}

function metricValue(row, metric){
  if(metric === 'jitter') return jitterRowValue(row);
  if(metric === 'loss') return Number(row.lossPercent || 0);
  if(metric === 'uptime') return String(row.status||'').toUpperCase()==='UP' ? 100 : (String(row.status||'').includes('HIGH')||String(row.status||'').includes('WARNING') ? 65 : 0);
  if(metric === 'health') return Math.max(0, Math.min(100, 100 - Number(row.lossPercent||0)*3 - Number(row.avgJitterMs||0)/2 - Number(row.timeoutCount||0)*8 - Number(row.dnsErrorCount||0)*10));
  return latencyRowValue(row);
}
function periodPointLimit(period){
  const low = (settings.performanceProfile||'') === 'Low CPU';
  if(low) return 140;
  if(period === 'live' || period === '15m') return 500;
  if(period === '1h') return 400;
  if(period === '6h') return 500;
  // v10.0.45: these are only safe upper bounds. Long-range charts are then
  // reduced again by chartVisualPointLimit(), which uses the real rendered width.
  if(period === '24h') return 520;
  if(period === '7d') return 560;
  if(period === '30d') return 600;
  return profileGraphPoints();
}

function chartXAxisMode(){
  // v8.3.0 reference lock: the live latency chart must default to real-time labels.
  // The legacy samples axis (#1/#2/#3) is kept only for an explicit hidden debug mode,
  // never for the main monitoring view or screenshots.
  const raw = String($('#chartXAxisMode')?.value || $('#setChartXAxisMode')?.value || settings.chartXAxisMode || localStorage.getItem('nocChartXAxisMode') || 'realtime').toLowerCase();
  if(raw === 'samples' && !document.body.classList.contains('chart-debug-samples')) return 'realtime';
  if(raw === 'clean') return 'realtime';
  return raw || 'realtime';
}
function chartYAxisMode(){ return ($('#chartYAxisMode')?.value || $('#setChartYAxisMode')?.value || settings.chartYAxisMode || localStorage.getItem('nocChartYAxisMode') || 'auto').toLowerCase(); }
function rowTimestampRaw(row){ return row?.start || row?.sampleTimestamp || row?.completedAt || row?.sentAt || row?.end || row?.time || row?.timestamp || ''; }
function rowTimeMs(row){ const raw=rowTimestampRaw(row); const t=raw?new Date(raw).getTime():NaN; return Number.isFinite(t) ? t : NaN; }
function pointTimeMs(point){ const raw=point?.x || rowTimestampRaw(point?.row||{}); const t=raw?new Date(raw).getTime():NaN; return Number.isFinite(t) ? t : NaN; }
function periodDurationMs(period){ const p=String(period||'').toLowerCase(); const custom=parsePrecisionRange(p);if(custom)return custom[1]-custom[0];if(p==='3h')return 10800000;if(p==='12h')return 43200000; if(p==='live'||p==='15m') return 15*60*1000; if(p==='5m') return 5*60*1000; if(p==='10m') return 10*60*1000; if(p==='30m') return 30*60*1000; if(p==='1h') return 60*60*1000; if(p==='6h') return 6*60*60*1000; if(p==='24h') return 24*60*60*1000; if(p==='7d') return 7*24*60*60*1000; if(p==='30d') return 30*24*60*60*1000; return 6*60*60*1000; }
function isLongHistoryPeriod(period){ const p=String(period||'').toLowerCase(); return p==='12h'||p==='24h'||p==='7d'||p==='30d'||!!parsePrecisionRange(p); }
function historySpanMs(firstMs,lastMs){ return (Number.isFinite(Number(firstMs))&&Number.isFinite(Number(lastMs))&&lastMs>=firstMs) ? Math.max(0,lastMs-firstMs) : 0; }
function isPartialHistoryRange(period, firstMs, lastMs){ const requested=periodDurationMs(period); const span=historySpanMs(firstMs,lastMs); return isLongHistoryPeriod(period) && span>0 && requested>=24*60*60*1000 && span < requested*.985; }
function chartRendererMode(period){
  return isLongHistoryPeriod(period) ? 'summary' : 'detail';
}
function chartRendererModeLabel(period){
  const summary = chartRendererMode(period) === 'summary';
  if(settings.language === 'en') return summary ? 'temporal summary' : 'detailed';
  return summary ? 'riepilogo temporale' : 'dettagliata';
}
function chartVisualWidth(canvas){
  try{
    const rect = canvas?.getBoundingClientRect?.();
    const parentRect = canvas?.parentElement?.getBoundingClientRect?.();
    const w = Math.floor(rect?.width || parentRect?.width || 760);
    return Number.isFinite(w) && w>0 ? w : 760;
  }catch{return 760;}
}
function chartVisualPointLimit(period, canvas, rows=[]){
  const base = periodPointLimit(period);
  if(!isLongHistoryPeriod(period)) return base;
  const w = chartVisualWidth(canvas);
  const mobile = isMobileViewport() || document.body.classList.contains('mobile-app-shell') || w < 560;
  const landscape = document.body.classList.contains('mobile-landscape') || document.body.classList.contains('mobile-landscape-space-optimized');
  let pxBudget;
  if(mobile && !landscape) pxBudget = Math.floor(w / 3.2);
  else if(mobile && landscape) pxBudget = Math.floor(w / 2.7);
  else pxBudget = Math.floor(w / 3.0);
  let cap;
  if(mobile && !landscape) cap = 210;
  else if(mobile && landscape) cap = 340;
  else if(w >= 1180) cap = 430;
  else if(w >= 860) cap = 340;
  else cap = 285;
  const min = mobile ? 90 : 140;
  let limit = Math.max(min, Math.min(cap, pxBudget));
  if((settings.performanceProfile||'') === 'Low CPU') limit = Math.min(limit, mobile ? 120 : 180);
  return Math.max(24, Math.min(base, limit));
}
function makeBucketSummaryRow(bucket, startMs, endMs){
  const valid = bucket.filter(rowHasValidLatency);
  const all = bucket || [];
  const lastAny = all[all.length-1] || {};
  const lastValid = valid[valid.length-1] || null;
  // v10.0.45: place the bucket at its temporal midpoint so the final raw
  // sample can remain a distinct green current marker even when it belongs to
  // the last bucket.
  const timeMs = startMs + (endMs-startMs)/2;
  // Long-range rows can already be server-side buckets. Preserve the real
  // sample population when the browser groups them again for canvas readability:
  // one sparse bucket must not weigh as much as a bucket with 30 replies.
  const latencyWeight = valid.reduce((sum,r)=>sum+Math.max(1, Number(r.received||0)),0);
  const avg = valid.length && latencyWeight>0
    ? valid.reduce((sum,r)=>sum+latencyRowValue(r)*Math.max(1, Number(r.received||0)),0)/latencyWeight
    : NaN;
  const mins = valid.map(latencyRowMin).filter(v=>Number.isFinite(v)&&v>=0);
  const maxs = valid.map(latencyRowMax).filter(v=>Number.isFinite(v)&&v>=0);
  const jitterRows=valid.filter(r=>Number(r.jitterSamples??r.received??1)>0&&firstNonNegativeStat(r.avgJitterExactMs,r.avgJitterMs)!==null);
  const jitterWeight=jitterRows.reduce((n,r)=>n+Number(r.jitterSamples??r.received??1),0);
  const jitterAvg=jitterWeight?jitterRows.reduce((n,r)=>n+firstNonNegativeStat(r.avgJitterExactMs,r.avgJitterMs)*Number(r.jitterSamples??r.received??1),0)/jitterWeight:-1;
  const peak=valid.reduce((a,b)=>!a||latencyRowMax(b)>latencyRowMax(a)?b:a,null);
  const eventTime=(key)=>all.map(r=>masterEventTime(r,key)).filter(Number.isFinite).sort((a,b)=>a-b)[0];
  const lastVal = lastValid ? (Number.isFinite(masterTime(lastValid.lastValidAt))?Number(lastValid.lastValidLatencyExactMs??lastValid.bucketLastLatencyExactMs):masterTime(lastValid.start)===masterTime(lastValid.end)&&!lastValid.bucketSummary?latencyRowValue(lastValid):Number(lastValid.bucketLastLatencyExactMs)) : NaN;
  const lastValidTime=lastValid?(masterTime(lastValid.lastValidAt)||(!lastValid.bucketSummary&&masterTime(lastValid.start)===masterTime(lastValid.end)?masterTime(lastValid.start):NaN)):NaN;
  const sent = all.reduce((sum,r)=>sum+Number(r.sent||0),0);
  const received = all.reduce((sum,r)=>sum+Number(r.received||0),0);
  const loss = sent>0 ? Math.max(0, ((sent-received)/sent)*100) : (all.reduce((sum,r)=>sum+Number(r.lossPercent||0),0)/Math.max(1,all.length));
  const timeoutCount = all.reduce((sum,r)=>sum+Number(r.bucketTimeoutCount??r.timeoutCount??r.timeoutAfterSend??0),0);
  const dnsCount = all.reduce((sum,r)=>sum+Number(r.bucketDnsErrorCount??r.dnsErrorCount??0),0);
  const gapCount = all.reduce((sum,r)=>sum+Number(r.bucketGapCount??r.missingCount??(Number(r.backpressureSkipCount??r.backpressureSkip??0)+Number(r.schedulerSkipCount||0)+Number(r.noSampleCount||0))),0);
  const statusText = String(lastAny.status || 'UP').toUpperCase();
  const downCount = all.filter(r=>String(r.status||'').toUpperCase().includes('DOWN')).length;
  const critCount = all.filter(r=>String(r.status||'').toUpperCase().includes('HIGH') || String(r.status||'').toUpperCase().includes('WARN')).length;
  return {
    ...lastAny,
    start: new Date(timeMs).toISOString(),
    end: new Date(timeMs).toISOString(),
    sampleTimestamp: new Date(timeMs).toISOString(),
    completedAt: new Date(timeMs).toISOString(),
    bucketSummary: true,
    bucketStart: new Date(startMs).toISOString(),
    bucketEnd: new Date(endMs).toISOString(),
    sampleCount: all.reduce((n,r)=>n+Number(r.bucketSamples??r.sampleCount??Math.max(1,Number(r.sent)||0)),0),
    bucketSamples: all.reduce((n,r)=>n+Number(r.bucketSamples??r.sampleCount??Math.max(1,Number(r.sent)||0)),0),
    bucketValidSamples: received,
    bucketTimeoutCount: timeoutCount,
    bucketDnsErrorCount: dnsCount,
    bucketGapCount: gapCount,
    missingCount: all.reduce((n,r)=>n+Number(r.missingCount??r.bucketGapCount??((r.noSampleCount||r.schedulerSkipCount||r.backpressureSkipCount||r.expiredBeforeSend)?1:0)),0),
    bucketDownCount: downCount,
    avgJitterExactMs: jitterAvg,
    avgJitterMs: jitterAvg<0?-1:Math.round(jitterAvg),
    jitterSamples: jitterWeight,
    timeoutCount,
    dnsErrorCount: dnsCount,
    bucketWarningCount: critCount,
    bucketLastLatencyExactMs: Number.isFinite(lastVal)?lastVal:undefined,
    lastValidLatencyExactMs: Number.isFinite(lastVal)?lastVal:undefined,
    lastValidAt: Number.isFinite(lastValidTime)?new Date(lastValidTime).toISOString():undefined,
    firstSampleAt: all[0]?.firstSampleAt||all[0]?.start,
    lastSampleAt: lastAny.lastSampleAt||lastAny.end||lastAny.start,
    avgLatencyExactMs: Number.isFinite(avg) ? avg : undefined,
    avgLatencyMs: Number.isFinite(avg) ? Math.round(avg) : undefined,
    minLatencyExactMs: mins.length ? Math.min(...mins) : undefined,
    minLatencyMs: mins.length ? Math.round(Math.min(...mins)) : undefined,
    maxLatencyExactMs: maxs.length ? Math.max(...maxs) : undefined,
    maxLatencyAt: peak ? masterPeakTime(peak) : undefined,
    firstTimeoutAt: eventTime("firstTimeoutAt"),
    firstDnsAt: eventTime("firstDnsAt"),
    maxLatencyMs: maxs.length ? Math.round(Math.max(...maxs)) : undefined,
    sent,
    received,
    lossPercent: Number.isFinite(loss) ? loss : 0,
    packetLossAvailable: sent>0,
    status: valid.length ? (lastValid.status || 'UP') : (statusText.includes('DNS')?'DNS ERROR':(timeoutCount?'TIMEOUT':(downCount?'DOWN':'N/D')))
  };
}
function summarizeLongRangeLatency(rows=[], maxPoints=260, period=activeHistoryPeriod){
  const sorted = normalizeLatencyHistoryRows(rows||[]).filter(r=>Number.isFinite(rowTimeMs(r))).sort((a,b)=>rowTimeMs(a)-rowTimeMs(b));
  if(!isLongHistoryPeriod(period) || sorted.length <= Math.max(12, maxPoints)) return smartDownsampleLatency(sorted, maxPoints, period);
  const first = sorted[0], last = sorted[sorted.length-1];
  const start = rowTimeMs(first), end = rowTimeMs(last), span = Math.max(1, end-start);
  const bucketCount = Math.max(12, Math.min(Math.max(12, maxPoints-2), Math.floor(maxPoints*.86)));
  const bucketMs = Math.max(60000, span / bucketCount);
  const buckets = Array.from({length:bucketCount}, ()=>[]);
  sorted.forEach(r=>{
    const t=rowTimeMs(r);
    const idx=Math.max(0, Math.min(bucketCount-1, Math.floor((t-start)/bucketMs)));
    buckets[idx].push(r);
  });
  const out=[];
  const pushUnique=(r)=>{
    if(!r) return;
    const t=rowTimeMs(r); if(!Number.isFinite(t)) return;
    if(out.some(x=>Math.abs(rowTimeMs(x)-t)<250 && !!x.bucketSummary===!!r.bucketSummary)) return;
    out.push(r);
  };
  pushUnique(first);
  buckets.forEach((bucket, idx)=>{
    if(!bucket.length) return;
    const bStart = start + idx*bucketMs;
    const bEnd = Math.min(end, start + (idx+1)*bucketMs);
    pushUnique(makeBucketSummaryRow(bucket, bStart, bEnd));
  });
  pushUnique(last);
  return out.sort((a,b)=>rowTimeMs(a)-rowTimeMs(b));
}
function renderRowsForChart(rows=[], period=activeHistoryPeriod, canvas=null){
  const limit = chartVisualPointLimit(period, canvas, rows);
  if(isLongHistoryPeriod(period)) return summarizeLongRangeLatency(rows, limit, period);
  return smartDownsampleLatency(rows, limit, period);
}

function effectiveChartAxisSpanMs(period, dataSpanMs, firstMs, lastMs){ const dataSpan=Math.max(0, Number(dataSpanMs)||0); if(isPartialHistoryRange(period, firstMs, lastMs)) return Math.max(dataSpan, 15*60*1000); return Math.max(dataSpan, periodDurationMs(period)); }
function cleanTickMs(period, spanMs){ const span=Number(spanMs)||periodDurationMs(period); if(span<=10*60*1000) return 60*1000; if(span<=20*60*1000) return 5*60*1000; if(span<=30*60*1000) return 5*60*1000; if(span<=60*60*1000) return 10*60*1000; if(span<=6*60*60*1000) return 60*60*1000; if(span<=24*60*60*1000) return 3*60*60*1000; if(span<=7*24*60*60*1000) return 24*60*60*1000; return 3*24*60*60*1000; }
function buildChartDomain(vals, period){
  const times=(vals||[]).map(v=>rowTimeMs(v.row)).filter(Number.isFinite).sort((a,b)=>a-b);
  const spanWanted=periodDurationMs(period);
  if(!times.length){ const now=Date.now(); return {min:now-spanWanted,max:now,tick:cleanTickMs(period, spanWanted)}; }
  let min=times[0], max=times[times.length-1];
  const dataSpan = Math.max(0, max-min);
  const mode=chartXAxisMode();
  // v10.0.44: on 24h/7d/30d with partial history, base the X axis on the
  // real displayed span instead of the requested long range, so 17h of data
  // does not look like an incomplete 7/30 day timeline.
  const tick=cleanTickMs(period, effectiveChartAxisSpanMs(period, dataSpan, min, max));
  if(mode==='clean'){
    min=Math.floor(min/tick)*tick;
    max=Math.ceil(max/tick)*tick;
    if(max<=min) max=min+tick;
    const desired=Math.max(tick*3, Math.min(spanWanted, 9*tick));
    if(max-min < desired){ min=Math.floor((times[0]-tick)/tick)*tick; max=Math.ceil((times[times.length-1]+tick)/tick)*tick; }
  }else{
    const pad=Math.max(30000, (max-min)*.04); min-=pad; max+=pad; if(max<=min) max=min+60000;
  }
  return {min,max,tick};
}
function buildTimeTicks(domain, period){ const out=[]; const tick=domain.tick || cleanTickMs(period, domain.max-domain.min); let start=Math.ceil(domain.min/tick)*tick; for(let t=start;t<=domain.max+1;t+=tick){ out.push(t); if(out.length>12) break; } if(!out.length) out.push(domain.min, domain.max); return out; }
function selectedMonitorIntervalSec(){ const m=(monitors||[]).find(x=>x.id===selectedMonitor) || {}; return Number(m.effectiveIntervalSec || Math.round((m.intervalMs||0)/1000) || settings.defaultLatencyIntervalSec || 30); }
function rowGapThresholdMs(row){ return Math.max(90000, selectedMonitorIntervalSec()*2000); }
function lossDisplayFromRow(r){ if(r?.packetLossAvailable === false || Number(r?.sent||0) === 0) return 'N/D'; return pct(r?.lossPercent || 0); }
function snapshotWindowLoss(m, key){ const available = m?.[key+'Available']; if(available === false) return 'N/D'; return pct(m?.[key] || 0); }
function isProblemRow(row){ const st=String(row?.status||'').toUpperCase(); return st.includes('DNS') || st.includes('TIMEOUT') || st.includes('DOWN') || Number(row?.timeoutCount||0)>0 || Number(row?.dnsErrorCount||0)>0 || Number(row?.backpressureSkipCount||0)>0 || Number(row?.schedulerSkipCount||0)>0 || Number(row?.noSampleCount||0)>0; }


function periodLabel(period){
  const p=String(period||'').toLowerCase();
  if(parsePrecisionRange(p))return new Date(parsePrecisionRange(p)[0]).toLocaleString('it-IT')+' → '+new Date(parsePrecisionRange(p)[1]).toLocaleString('it-IT');
  const it={'3h':'3 ore','12h':'12 ore',live:'15 min','15m':'15 min','5m':'5 min','10m':'10 min','30m':'30 min','1h':'1 ora','6h':'6 ore','24h':'24 ore','7d':'7 giorni','30d':'30 giorni'};
  const en={'3h':'3 hours','12h':'12 hours',live:'15 min','15m':'15 min','5m':'5 min','10m':'10 min','30m':'30 min','1h':'1 hour','6h':'6 hours','24h':'24 hours','7d':'7 days','30d':'30 days'};
  return (settings.language==='en'?en:it)[p] || period || '-';
}
function formatDurationShort(ms){
  ms=Math.max(0, Number(ms)||0);
  const min=Math.round(ms/60000);
  if(min < 1) return '<1m';
  if(min < 60) return `${min}m`;
  const h=Math.floor(min/60), m=min%60;
  if(h < 48) return m?`${h}h ${m}m`:`${h}h`;
  const d=Math.floor(h/24), rh=h%24;
  return rh?`${d}d ${rh}h`:`${d}d`;
}
function rangeCrossesDay(a,b){
  const da=new Date(a), db=new Date(b);
  if(!Number.isFinite(da.getTime())||!Number.isFinite(db.getTime())) return false;
  return da.getFullYear()!==db.getFullYear() || da.getMonth()!==db.getMonth() || da.getDate()!==db.getDate();
}
function shouldShowDateInRange(period, firstMs, lastMs){
  const span=Math.max(0, Number(lastMs)-Number(firstMs));
  // v10.0.44: decide from the real data span. A 7d/30d selection with only
  // ~17h available should not force long-range date labels everywhere.
  return rangeCrossesDay(firstMs,lastMs) || span>18*60*60*1000;
}
function chartFooterRangeText(firstRaw, lastRaw, period){
  const firstMs = firstRaw ? new Date(firstRaw).getTime() : NaN;
  const lastMs = lastRaw ? new Date(lastRaw).getTime() : NaN;
  const withDate = Number.isFinite(firstMs) && Number.isFinite(lastMs) && shouldShowDateInRange(period, firstMs, lastMs);
  return `${chartFooterTime(firstRaw, withDate)} → ${chartFooterTime(lastRaw, withDate)}`;
}
function axisTickLines(tickTime, domain, period){
  const d=new Date(tickTime);
  if(!Number.isFinite(d.getTime())) return [''];
  const loc=settings.language==='en'?'en-US':'it-IT';
  const span=Math.max(0, (domain?.max||0)-(domain?.min||0));
  const time=d.toLocaleTimeString(loc,{hour:'2-digit',minute:'2-digit'});
  const day=d.toLocaleDateString(loc,{day:'2-digit',month:'2-digit'});
  // v10.0.44: labels follow the displayed range, not only the requested period.
  if(span>10*24*60*60*1000) return [day];
  if(span>30*60*60*1000 || rangeCrossesDay(domain?.min, domain?.max)) return [time, day];
  return [time];
}
function currentSnapshotHistoryRow(snap={}, win={}){
  const current = currentCardLatency(snap);
  const rawTime = snap.lastCheck || snap.completedAt || snap.sampleTimestamp || snap.receivedAt || snap.sentAt || '';
  const t = rawTime ? new Date(rawTime).getTime() : NaN;
  if(!Number.isFinite(t) || current==null || !Number.isFinite(Number(current)) || Number(current)<0) return null;
  const status = snap.state || snap.status || 'UP';
  if(isProblemStatus(status)||String(status).toUpperCase().includes('PAUSED')) return null;
  const jitter = snap.currentJitterAvailable===false?null:firstNonNegativeStat(snap.jitterExactMs, snap.jitterMs);
  const loss = Number.isFinite(Number(snap.lossPercent)) ? Number(snap.lossPercent) : (Number.isFinite(Number(win.lossPercent)) ? Number(win.lossPercent) : 0);
  return {
    start: rawTime,
    end: rawTime,
    sampleTimestamp: rawTime,
    completedAt: rawTime,
    avgLatencyExactMs: current,
    avgLatencyMs: Math.round(current),
    minLatencyExactMs: current,
    minLatencyMs: Math.round(current),
    maxLatencyExactMs: current,
    maxLatencyMs: Math.round(current),
    avgJitterExactMs: jitter??-1,
    avgJitterMs: jitter===null?-1:Math.round(jitter),
    jitterSamples: jitter===null?0:1,
    sent: 1,
    received: 1,
    lossPercent: 0,
    packetLossAvailable: snap.packetLossAvailable !== false,
    status,
    liveCurrentOverlay: true
  };
}
function mergeCurrentSnapshotIntoHistory(rows=[], snap=lastHistorySnapshot, win=lastHistoryWindow){
  const normalized = normalizeLatencyHistoryRows(rows||[]);
  const cur = currentSnapshotHistoryRow(snap||{}, win||{});
  if(!cur) return normalized;
  const curMs = rowTimeMs(cur);
  if(!Number.isFinite(curMs)) return normalized;
  // Persisted records are authoritative: never replace their RAW timing, confidence or loss with a snapshot.
  if(normalized.some(r=>{const a=masterTime(r.start),b=masterTime(r.end);return a===b?Math.abs(a-curMs)<=500:curMs>=a&&curMs<b;}))return normalized;
  const last = normalized.at(-1);
  const lastMs = last ? (masterTime(last.lastSampleAt)||rowTimeMs(last)) : NaN;
  if(Number.isFinite(lastMs) && curMs <= lastMs) return normalized;
  const out = [...normalized, cur];
  return normalizeLatencyHistoryRows(out);
}

function chartFooterTime(raw, withDate=false){
  if(!raw) return '-';
  try{
    const d = new Date(raw);
    if(!Number.isFinite(d.getTime())) return '-';
    const loc = settings.language==='en'?'en-US':'it-IT';
    const opts = withDate ? {day:'2-digit',month:'2-digit',year:'numeric',hour:'2-digit',minute:'2-digit',second:'2-digit'} : {hour:'2-digit',minute:'2-digit',second:'2-digit'};
    return d.toLocaleString(loc, opts);
  }catch{return '-';}
}
function updateLatencyChartFooter(rows=[], visibleRows=[], period=activeHistoryPeriod, rendererMode=chartRendererMode(period)){
  const el = $('#chartLastSampleFooter');
  if(!el) return;
  const sorted = normalizeLatencyHistoryRows(rows||[]).filter(r=>Number.isFinite(rowTimeMs(r)));
  const visible = normalizeLatencyHistoryRows(visibleRows||[]).filter(r=>Number.isFinite(rowTimeMs(r)));
  if(!sorted.length){ el.textContent = settings.language==='en' ? 'Last sample: -' : 'Ultimo campione: -'; return; }
  const first = sorted[0];
  const last = sorted[sorted.length-1];
  const vFirst = visible[0] || first;
  const vLast = visible[visible.length-1] || last;
  const firstTime = first.firstSampleAt || rowTimestampRaw(first);
  const lastTime = last.lastSampleAt || rowTimestampRaw(last);
  const vFirstTime = rowTimestampRaw(vFirst);
  const vLastTime = rowTimestampRaw(vLast);
  const firstMs=masterTime(firstTime), lastMs=masterTime(lastTime);
  const eventCount=(keys)=>sorted.reduce((n,r)=>n+Number(keys.map(k=>r[k]).find(v=>v!==undefined&&v!==null)??0),0);
  const eventText=`${eventCount(['bucketTimeoutCount','timeoutCount','timeoutAfterSend'])} timeout · ${eventCount(['bucketDnsErrorCount','dnsErrorCount'])} DNS · ${eventCount(['missingCount','bucketGapCount','noSampleCount'])} ${settings.language==='en'?'missing/skip':'mancanti/skip'}`;
  const requested = periodLabel(period);
  const available = Number.isFinite(firstMs)&&Number.isFinite(lastMs) ? formatDurationShort(lastMs-firstMs) : '-';
  const lastFull = chartFooterTime(lastTime, true);
  const rangeText = chartFooterRangeText(firstTime, lastTime, period);
  const visibleText = chartFooterRangeText(vFirstTime, vLastTime, period);
  const downsampleActive = visible.length && visible.length !== sorted.length;
  const pointsText = downsampleActive ? `${sorted.length} → ${visible.length}` : String(sorted.length);
  const partial = isPartialHistoryRange(period, firstMs, lastMs);
  const modeLabel = chartRendererModeLabel(period);
  const parts = settings.language==='en'
    ? [
        {text:`Requested: ${requested} · Available: ${available}`},
        ...(partial ? [{text:`Partial history: only ${available} available of ${requested} requested`, cls:'partial'}] : []),
        {text:`Mode: ${modeLabel}`, cls: rendererMode==='summary'?'mode summary':'mode'},
        {text:`Displayed: ${visibleText}`,cls:'signal-visible'},
        {text:`Data range: ${rangeText}`,cls:'signal-range'},
        {text:`Points: ${pointsText}${downsampleActive?' · temporal downsampling active':''}`},
        {text:`Last sample: ${lastFull}${last?.liveCurrentOverlay?' · current sample':''} · ${eventText}`,cls:'signal-last'}
      ]
    : [
        {text:`Richiesto: ${requested} · Disponibili: ${available}`},
        ...(partial ? [{text:`Storico parziale: disponibili solo ${available} su ${requested} richiesti`, cls:'partial'}] : []),
        {text:`Modalità: ${modeLabel}`, cls: rendererMode==='summary'?'mode summary':'mode'},
        {text:`Visualizzati: ${visibleText}`,cls:'signal-visible'},
        {text:`Range dati: ${rangeText}`,cls:'signal-range'},
        {text:`Punti: ${pointsText}${downsampleActive?' · downsampling temporale attivo':''}`},
        {text:`Ultimo campione: ${lastFull}${last?.liveCurrentOverlay?' · current':''} · ${eventText}`,cls:'signal-last'}
      ];
  el.innerHTML = parts.map(p=>`<span class="chart-footer-line ${p.cls||''}">${esc(p.text)}</span>`).join('');
}

function drawHistoryCharts(rows, snap=lastHistorySnapshot, win=lastHistoryWindow){
  if(currentView !== 'latency') return;
  const metric = 'latency';
  activeDetailMetric = metric;
  const period = $('#historyPeriod')?.value==='custom' ? activeHistoryPeriod : ($('#historyPeriod')?.value || activeHistoryPeriod || '6h');
  const canvas = $('#detailMetricChart');
  const cleanedRows = parsePrecisionRange(period) ? normalizeLatencyHistoryRows(rows||[]) : mergeCurrentSnapshotIntoHistory(rows||[], snap, win);
  const rendererMode = chartRendererMode(period);
  const visible = precisionRows(cleanedRows,Math.max(60,Math.floor((chartVisualWidth(canvas)-65)/1.65)));
  if(!visible.length){
    const statusEl=$('#historyStatusText');
    if(statusEl) statusEl.textContent = `${t('historyNotAvailable')||'Storico non ancora disponibile.'} ${t('availableData')||'Dati disponibili'}: 0`;
  }
  const points = visible.map(r=>{
    const valid = rowHasValidLatency(r);
    const y = valid ? latencyRowValue(r) : null;
    return {x:r.start||r.completedAt||r.sentAt||r.end, y, row:r, min:valid?latencyRowMin(r):null, avg:y, max:valid?latencyRowMax(r):null, status:r.status};
  });
  lastChartPoints = points;
  updateLatencyChartFooter(cleanedRows, visible, period, rendererMode);
  const animKey = `${selectedMonitor || 'none'}:${period}:latency:${rendererMode}:${points.length}:${points.at(-1)?.x||''}`;
  drawPrecisionChart(canvas, cleanedRows, period, win||{}, snap||{});
  attachChartTooltip();
  refreshChartHover();
  drawTimelineChart($('#statusTimelineChart'), smartDownsampleLatency(cleanedRows||[], Math.min(120, periodPointLimit(period)), period), `${selectedMonitor || 'none'}:${period}:status:${rows?.length||0}:${(rows||[]).at(-1)?.start||''}`);
  updateChartLegend(metric, 'single');
}
function updateChartLegend(metric, mode){
  const el = $('#chartLegend'); if(!el) return;
  const labels = [
    ['cyan', lastChartGeometry?.aggregated?(settings.language==='en'?'Mean RTT':'RTT medio'):'RTT RAW'],
    ['yellow','Warning'],
    ['red','Critical RTT'], ['timeout','Timeout'],
    ['violet','DNS'], ['range','Min–Max'], ['gap',settings.language==='en'?'No data':'Assenza dati']
  ];
  el.innerHTML = labels.map(([cls,txt])=>`<span class="legend-item kuma-legend"><i class="legend-dot ${cls}"></i>${esc(txt)}</span>`).join('');
}
function drawTimelineChart(canvas, rows, animKey=''){ safeDrawCanvas(canvas, ()=>{
  cleanCanvasState(canvas);
  const p=resizeCanvasSafe(canvas,{defaultHeight:24,maxCssHeight:28,maxPixels:420000,maxDpr:1.25}); if(!p)return;
  const {ctx,w,h}=p;
  const cp = chartPalette();
  const vals=downsample(rows||[], Math.min(140, periodPointLimit(activeHistoryPeriod)));
  const x0=6, y0=4, bh=Math.max(14, Math.min(20, h-8));
  const barW=vals.length ? Math.max(2,(w-(x0*2))/vals.length) : 0;
  function colorFor(r){ const st=String(r.status||'').toUpperCase(); return st.includes('DNS')?'#8b5cf6':st.includes('DOWN')?'#ef4444':st.includes('TIMEOUT')?'#ef4444':st.includes('HIGH')||st.includes('WARNING')?'#f59e0b':'#22c55e'; }
  function render(progress=1){
    ctx.clearRect(0,0,w,h);
    if(!vals.length){ ctx.fillStyle='rgba(148,163,184,.75)'; ctx.font='12px system-ui'; ctx.fillText('Nessun dato', 8, 16); return; }
    const count = graphMotionMode()==='reduced' ? vals.length : Math.ceil(vals.length * Math.max(.05, progress));
    vals.forEach((r,i)=>{
      if(i>=count) return;
      ctx.globalAlpha = graphMotionMode()==='reduced' ? Math.max(.55, progress) : Math.min(1, .25 + progress*.75);
      ctx.fillStyle=colorFor(r);
      ctx.fillRect(x0+i*barW, y0, Math.max(1,barW-1), bh);
      ctx.globalAlpha=1;
    });
    ctx.strokeStyle=cp.grid; ctx.strokeRect(x0, y0, Math.max(1,w-(x0*2)), bh);
  }
  canvas.__lastAnimKey=animKey;
  render(1);
}); }


function setLatencyAddFormOpen(open){
  const box = $('#latencyAddBox');
  const form = $('#latencyAddForm');
  const btn = $('#latencyAddToggle');
  if(!box || !form || !btn) return;
  const expanded = !!open;
  box.classList.toggle('is-open', expanded);
  form.setAttribute('aria-hidden', expanded ? 'false' : 'true');
  btn.setAttribute('aria-expanded', expanded ? 'true' : 'false');
  btn.textContent = expanded ? '− Nuovo monitor' : '+ Nuovo monitor';
  if(expanded) setTimeout(()=>$('#monName')?.focus(), 80);
}
function toggleLatencyAddForm(){
  const box = $('#latencyAddBox');
  setLatencyAddFormOpen(!box?.classList.contains('is-open'));
}
function resetLatencyAddForm(){
  ['monName','monHost','monGroup','monTags'].forEach(id=>{ const el=$('#'+id); if(el) el.value=''; });
  const timeout=$('#monTimeout'); if(timeout) timeout.value='1000';
  const mode=$('#monMode'); if(mode) mode.value='auto';
  const preset=$('#monIntervalPreset'); if(preset) preset.value='global';
  syncIntervalVisibility();
}

async function addMonitor(){
  try{
    const useGlobal = $('#monIntervalPreset').value === 'global';
    const intervalSec = useGlobal ? (settings.defaultLatencyIntervalSec||5) : getIntervalControls('monInterval', settings.defaultLatencyIntervalSec||5);
    const cfg={name:$('#monName').value,host:$('#monHost').value,group:$('#monGroup').value,tags:$('#monTags').value,intervalMs:intervalSec*1000,useGlobalInterval:useGlobal,timeoutMs:+$('#monTimeout').value,packetSize:32,highLatencyMs:Number($('#setHighLatency')?.value || settings.highLatencyMs || 150),lossThreshold:Number($('#setLoss')?.value || settings.lossThreshold || 20),mode:$('#monMode').value,enabled:true};
    await post('/api/latency/monitors/add',cfg); resetLatencyAddForm(); setLatencyAddFormOpen(false); toast(t('toastAdded')); await refreshAll();
  }catch(e){toast(e.message)}
}
function resetDestinationQuickAddForm(){
  ['destQuickName','destQuickHost','destQuickGroup','destQuickTags'].forEach(id=>{ const el=$('#'+id); if(el) el.value=''; });
  const timeout=$('#destQuickTimeout'); if(timeout) timeout.value='1000';
  const interval=$('#destQuickInterval'); if(interval) interval.value=String(settings.defaultLatencyIntervalSec||30);
  const mode=$('#destQuickMode'); if(mode) mode.value='auto';
}
async function addDestinationFromManager(){
  try{
    const name=$('#destQuickName')?.value||'';
    const host=$('#destQuickHost')?.value||'';
    const group=$('#destQuickGroup')?.value||'';
    const tags=$('#destQuickTags')?.value||'';
    const intervalSec=Math.max(1, Number($('#destQuickInterval')?.value || settings.defaultLatencyIntervalSec || 30));
    const timeoutMs=Math.max(100, Number($('#destQuickTimeout')?.value || 1000));
    const mode=$('#destQuickMode')?.value||'auto';
    const cfg={name,host,group,tags,intervalMs:intervalSec*1000,useGlobalInterval:false,timeoutMs,packetSize:32,highLatencyMs:Number($('#setHighLatency')?.value || settings.highLatencyMs || 150),lossThreshold:Number($('#setLoss')?.value || settings.lossThreshold || 20),mode,enabled:true};
    await post('/api/latency/monitors/add',cfg);
    resetDestinationQuickAddForm();
    toast(t('toastAdded'));
    await refreshAll();
    renderDestinationsPage();
  }catch(e){toast(e.message)}
}
async function deleteMonitor(id){ await deleteDestinationIds([id], deleteHistoryChoice()); }
async function duplicateMonitor(id){ try{await post('/api/latency/monitors/duplicate',{id}); await refreshAll();}catch(e){toast(e.message)} }
async function resetMonitor(id){ try{await post('/api/latency/monitor/reset',{id}); await refreshAll();}catch(e){toast(e.message)} }

async function resetGraphs(ids=[], all=false){
  try{
    const count = all ? (monitors?.length||0) : ids.length;
    if(!all && !count){ toast('Nessuna destinazione selezionata'); return; }
    const label = all ? `tutte le destinazioni (${count})` : `${count} destinazioni selezionate`;
    const msg = `Vuoi resettare i grafici di ${label}?\n\nVerrà cancellato solo lo storico grafico/latency cache. Destinazioni, gruppi, soglie e configurazioni resteranno invariati.\n\nPrima del reset viene creato un backup automatico.`;
    if(!confirm(msg)) return;
    const res = await post('/api/latency/graphs/reset',{ids, all, deleteEvents:false});
    toast(`${res.reset||0} grafici resettati${res.backupFile ? ' · backup creato' : ''}`);
    await refreshAll();
    if(selectedMonitor) await renderHistoricalMonitor(selectedMonitor, true);
  }catch(e){ toast(e.message); }
}
function resetSelectedMonitorGraph(){
  if(!selectedMonitor){ toast('Seleziona prima un monitor'); return; }
  resetGraphs([selectedMonitor], false);
}
function resetSelectedDestinationGraphs(){
  const ids = Array.from(selectedDestinationIds||[]);
  resetGraphs(ids, false);
}
function resetAllGraphs(){ resetGraphs([], true); }

async function startMonitor(id){ try{await post('/api/latency/monitor/start',{id}); await refreshAll();}catch(e){toast(e.message)} }
async function stopMonitor(id){ try{await post('/api/latency/monitor/stop',{id}); await refreshAll();}catch(e){toast(e.message)} }
function arrayBufferToBase64(buffer){
  const bytes=new Uint8Array(buffer); let binary=''; const chunk=0x8000;
  for(let i=0;i<bytes.length;i+=chunk){ binary += String.fromCharCode.apply(null, bytes.subarray(i, i+chunk)); }
  return btoa(binary);
}
function preferredImportInput(explicitInput){
  if(explicitInput) return explicitInput;
  return $('#destImportFile') || $('#importFile');
}
function openDestinationImportPicker(){
  const input = preferredImportInput();
  if(!input){ toast('Input import non disponibile'); return; }
  input.value = '';
  input.click();
}
async function importLatencyFile(explicitInput){
  try{
    const input = preferredImportInput(explicitInput);
    const f = input?.files?.[0];
    if(!f){toast('Seleziona TXT/CSV/DOCX');return;}
    const name=(f.name||'').toLowerCase();
    if(!(/\.(txt|csv|docx)$/i).test(name)){ toast('Formato non supportato: usa TXT, CSV o DOCX'); return; }
    const statusEl=$('#destImportStatus'); if(statusEl) statusEl.textContent = `Import in corso: ${f.name}`;
    let payload={filename:f.name||'', mimeType:f.type||''};
    if(name.endsWith('.docx')){
      payload.contentBase64=arrayBufferToBase64(await f.arrayBuffer());
    }else{
      payload.content=await f.text();
    }
    const res=await post('/api/latency/monitors/import',payload);
    const details=(res.errors&&res.errors.length)?` · errori: ${res.errors.length}`:'';
    const audit=res.audit||{};
    const profileHint=res.profileHint||audit.profileHint||'';
    const msg=`${t('toastImported')}: ${res.imported} / ${res.skipped}${details}${profileHint?` · ${profileHint}`:''}`;
    toast(msg);
    if(statusEl) statusEl.textContent = msg;
    if(input) input.value='';
    await refreshAll();
    try{ targetInventoryCache = await api('/api/targets/inventory', {timeoutMs:3500}); }catch(_){}
    resetDestinationPageFilters();
    switchView('destinations');
    renderDestinationsPage();
  }catch(e){ const statusEl=$('#destImportStatus'); if(statusEl) statusEl.textContent = `Errore import: ${e.message}`; toast(e.message); }
}



function isChromeAndroidStableMtrScrollV1088(){
  try{ return !!(isAndroidLikeClient() && isChromeBrowserClient() && isMobileViewport() && document.querySelector('#view-mtr.view.active')); }catch(_e){ return false; }
}
function scheduleWinMTRTableRelayoutV1038(reason='winmtr-layout'){
  try{
    // v10.0.88: never toggle layout classes while Chrome Android owns a live
    // horizontal table scroll. The repeated 220 ms class churn could invalidate
    // the compositor scroll surface every UI refresh (~1.2 s).
    if(isChromeAndroidStableMtrScrollV1088()) return;
    const view = $('#view-mtr');
    if(!view) return;
    view.classList.add('winmtr-relayout-v1038');
    window.setTimeout(()=>{ try{ view.classList.remove('winmtr-relayout-v1038'); }catch(_e){} }, 220);
  }catch(e){ console.warn('WinMTR table relayout failed', reason, e); }
}
function applyMTRTableLayout(){
  const view = $('#view-mtr');
  const panel = $('#mtrTablePanel');
  const wrap = $('#mtrHopWrap');
  // v10.0.89: do not mutate any layout class/geometry while Chrome Android
  // is actively panning or finishing native momentum on the live WinMTR table.
  if(isChromeAndroidStableMtrScrollV1088() && mtrStableRenderLockedV1088()) return;
  let layout = ($('#mtrTableLayout')?.value || settings.mtrTableLayout || 'comfort').toLowerCase();
  if(layout === 'auto') layout = 'comfort';
  const compact = !!($('#mtrCompactRows')?.checked || settings.mtrCompactRows || layout === 'compact');
  if(view){
    view.classList.toggle('mtr-layout-compact', compact);
    view.classList.toggle('mtr-layout-comfort', !compact && layout !== 'expanded');
    view.classList.toggle('mtr-layout-expanded', layout === 'expanded');
  }
  if(panel){
    panel.classList.toggle('mtr-expanded-table', layout === 'expanded');
  }
  const panelsHidden = view?.classList.contains('mtr-panels-hidden') || layout === 'expanded';
  if($('#mtrSecondaryPanels')) $('#mtrSecondaryPanels').classList.toggle('hidden', !!panelsHidden);
  if($('#mtrHopDetailPanel')) $('#mtrHopDetailPanel').classList.toggle('hidden', !!panelsHidden);
  if($('#mtrExpandTableBtn')) $('#mtrExpandTableBtn').textContent = (layout === 'expanded') ? (t('shrinkTable') || 'Riduci tabella') : (t('expandTable') || 'Espandi tabella');
  if($('#mtrTogglePanelsBtn')) $('#mtrTogglePanelsBtn').textContent = panelsHidden ? (t('showPanels') || 'Mostra pannelli') : (t('hidePanels') || 'Nascondi pannelli');
  if(wrap){
    if(isChromeAndroidStableMtrScrollV1088()){
      // Keep the native scroll box geometrically stable on Chrome Android.
      // CSS owns its mobile height/overflow; do not mutate inline max-height on
      // every live refresh while the user may be panning the table.
      wrap.style.removeProperty('max-height');
    }else{
      const rect = wrap.getBoundingClientRect();
      const bottomReserve = panelsHidden ? 36 : Math.max(210, Math.min(330, Math.round(window.innerHeight * 0.26)));
      const minHeight = compact ? 320 : 430;
      const maxHeight = Math.max(minHeight, Math.floor(window.innerHeight - rect.top - bottomReserve));
      wrap.style.maxHeight = `${maxHeight}px`;
    }
  }
  scheduleWinMTRTableRelayoutV1038('apply-mtr-table-layout');
}
// 'auto' is the stored default and means Comfort: it is not an option, so the
// selector stayed blank and an empty value was saved.
function mtrTableLayoutOption(v){ v=String(v||'').toLowerCase(); return ['comfort','compact','expanded'].includes(v) ? v : 'comfort'; }
async function persistMTRLayout(){
  if($('#mtrTableLayout')) settings.mtrTableLayout = $('#mtrTableLayout').value;
  if($('#mtrCompactRows')) settings.mtrCompactRows = $('#mtrCompactRows').checked;
  settings.mtrPanelsCollapsed = $('#view-mtr')?.classList.contains('mtr-panels-hidden') || false;
  localStorage.setItem('nocMtrTableLayout', settings.mtrTableLayout || 'comfort');
  localStorage.setItem('nocMtrCompactRows', settings.mtrCompactRows ? '1' : '0');
  try{ await post('/api/settings', Object.assign({}, settings)); }catch(e){ console.warn('mtr layout save failed', e); }
}
function renderMTRTargets(){
  const targets = mtrOverview.targets || [];
  if(!selectedMtrTarget && targets[0]) selectedMtrTarget = mtrOverview.activeId || targets[0].id;
  $('#mtrTargetsBadge').textContent = `${targets.length}`;
  const targetKey = targets.map(tg=>{ const st=tg.status||{}; return `${tg.id}:${tg.id===selectedMtrTarget?'1':'0'}:${st.running?'1':'0'}:${tg.name}:${tg.target}:${tg.group}:${st.finalHopSent||0}:${st.finalHopReceived||0}:${st.avgLatencyMsExact??st.avgLatencyMs}:${st.packetLoss}`; }).join('|');
  if(targetKey !== lastMtrTargetListKey){
    lastMtrTargetListKey = targetKey;
    $('#mtrTargetList').innerHTML = targets.map(tg=>{
      const st=tg.status||{}; const active = tg.id === selectedMtrTarget ? 'active' : '';
      return `<div class="target-item ${active}" onclick="selectMTRTarget('${esc(tg.id)}')"><div><strong>${esc(tg.name || tg.target)}</strong><small>${esc(tg.target)} · ${esc(tg.group||'-')}</small></div><div class="target-meta">${badge(st.running?'RUNNING':(!st.finalHopSent?'N/D':(st.packetLoss>0?'LOSS':'OK')))}<span>${mtrMsRaw(st.avgLatencyMs, st.avgLatencyMsExact, Number(st.finalHopReceived)>0)}</span></div><div class="target-actions"><button class="btn mini success" onclick="event.stopPropagation();startMTRTarget('${esc(tg.id)}')">${t('start')}</button><button class="btn mini danger" onclick="event.stopPropagation();stopMTRTarget('${esc(tg.id)}')">${t('stop')}</button><button class="btn mini ghost" onclick="event.stopPropagation();deleteMTRTarget('${esc(tg.id)}')">Del</button></div></div>`;
    }).join('') || `<div class="event">${t('noTarget')}</div>`;
  }
  renderSelectedMTR();
}
function selectMTRTarget(id){ selectedMtrTarget=id; selectedMtrHop=null; renderMTRTargets(); updateMTRReport(); }
function currentTarget(){ return (mtrOverview.targets||[]).find(x=>x.id===selectedMtrTarget) || (mtrOverview.targets||[])[0]; }
function mtrTxt(it,en){ return (settings.language || 'it') === 'en' ? en : it; }
function formatMtrDuration(raw){ return raw || '0s'; }
function hopHasReply(h){ return Number(h?.received||0) > 0 || Number(h?.lastMs||0) > 0 || Number(h?.avgMs||0) > 0 || Number(h?.bestMs||0) > 0; }
function mtrTargetHop(hops, st){return (hops||[]).find(h=>h.isFinalHop && Number(h.hop)===Number(st?.finalHop))||null;}
function mtrTargetLoss(hops, st){return (st?.endToEndMeasured || mtrTargetHop(hops,st))&&Number(st?.finalHopSent)>0?Number(st.finalHopLoss):null;}
function classifyMtrHop(h, hops, st){
  const clean = hops || [];
  if(st?.finalHop>0 && Number(h.hop)>Number(st.finalHop)) return {status:'N/D',type:mtrTxt('hop storico','historical hop'),problem:false,target:false,note:mtrTxt('Hop storico oltre il target corrente','Historical hop beyond current target')};
  if(Number(h.sent||0)===0) return {status:'N/D',type:mtrTxt('nessun probe','no probe'),problem:false,target:false,note:mtrTxt('Nessuna misura ICMP disponibile','No ICMP measurement available')};
  const i = clean.findIndex(x=>Number(x.hop) === Number(h.hop));
  const hasLaterReplies = clean.slice(Math.max(0,i+1)).some(x=>(!st?.finalHop||Number(x.hop)<=Number(st.finalHop))&&hopHasReply(x));
  const isTarget = !!h.isFinalHop || mtrTargetHop(clean, st) === h;
  const loss = Number(h.lossPercent || 0);
  const status = String(h.status || '').toUpperCase();
  if(isTarget && h.sessionCumulative && (status==='UNKNOWN'||status==='ERROR')) return {status:'N/D',type:mtrTxt('target finale','final target'),problem:false,target:true,note:mtrTxt('Ultimo ciclo non attribuibile; i contatori restano cumulativi.','Latest cycle is unknown; counters remain cumulative.')};
  if(isTarget && loss > 0) return {status:'LOSS', type:mtrTxt('target finale instabile','unstable final target'), problem:true, target:true, note:mtrTxt('La perdita è presente sul target finale: possibile problema reale verso la destinazione.','Loss is present on the final target: possible real destination issue.')};
  if((loss >= 100 || status.includes('TIMEOUT')) && hasLaterReplies) return {status:'NO REPLY', type:mtrTxt('hop intermedio senza risposta','non-responding intermediate hop'), problem:false, rateLimited:true, note:mtrTxt('Hop intermedio non determinante: gli hop successivi rispondono, la causa della mancata risposta non è determinabile (possibile filtro o rate limit).','Non-determinant intermediate hop: later hops respond, the cause of no reply is unknown (possible filtering or rate limiting).')};
  if(loss >= 100 || status.includes('TIMEOUT')) return {status:'TIMEOUT', type:isTarget?mtrTxt('target finale','final target'):mtrTxt('hop intermedio','intermediate hop'), problem:true, timeout:true, target:isTarget, note:mtrTxt('Timeout rilevato su questo hop. Verificare se il target finale risponde.','Timeout detected on this hop. Check whether the final target replies.')};
  if(loss > 0) return {status:'LOSS', type:isTarget?mtrTxt('target finale','final target'):mtrTxt('hop con loss','loss hop'), problem:true, loss:true, target:isTarget, note:mtrTxt('Perdita pacchetti rilevata su questo hop.','Packet loss detected on this hop.')};
  return {status:'OK', type:isTarget?mtrTxt('target finale','final target'):(Number(h.hop)===1?mtrTxt('gateway locale','local gateway'):mtrTxt('hop intermedio','intermediate hop')), problem:false, target:isTarget, note:mtrTxt('Nessuna perdita significativa su questo hop.','No significant loss on this hop.')};
}
function mtrRouteAnalysis(hops, st){
  const targetLoss = mtrTargetLoss(hops, st);
  const target = mtrTargetHop(hops, st);
  const routeChanges = Number(st?.routeChanges || 0);
  const avgJitter = st?.endToEndMeasured ? (Number(st.endToEndJitterSamples)>0 ? Number(st.endToEndAvgJitterMs) : null) : (target ? mtrValue(target,'jitter') : null);
  if(targetLoss===null)return {score:null,state:'N/D',level:'unstable',subtitle:'Target finale non confermato',targetLoss,target,avgJitter,routeChanges};
  const filtered = (hops||[]).map(h=>classifyMtrHop(h,hops,st)).filter(c=>c.rateLimited).length;
  let score = 100 - Math.min(50, targetLoss * 2) - Math.min(18, routeChanges / 31) - Math.min(10, (avgJitter || 0) / 4);
  score = Math.max(0, Math.min(100, Math.round(score)));
  let state = mtrTxt('Percorso stabile','Stable route'), level='stable', subtitle=mtrTxt('Nessun problema rilevante verso il target finale.','No relevant issue toward the final target.');
  if(targetLoss > 0){ state = mtrTxt('Percorso degradato','Degraded route'); level='degraded'; subtitle=mtrTxt('La perdita è presente verso il target finale.','Loss is present toward the final target.'); }
  else if(routeChanges > 100){ state = mtrTxt('Percorso instabile','Unstable route'); level='unstable'; subtitle = filtered>0 ? mtrTxt(`Mancata risposta ICMP su ${filtered} hop. Cambi di percorso elevati.`,`No ICMP reply from ${filtered} hop(s). Route changes are elevated.`) : mtrTxt('Cambi di percorso elevati nella sessione.','Route changes are elevated in this session.'); }
  return {score, state, level, subtitle, targetLoss, target, avgJitter, routeChanges};
}
function average(vals){ vals=(vals||[]).filter(v=>Number.isFinite(v)); return vals.length ? vals.reduce((a,b)=>a+b,0)/vals.length : 0; }
function lossClass(v){ v=Number(v||0); if(v>=100) return 'loss-critical'; if(v>5) return 'loss-high'; if(v>0) return 'loss-warn'; return 'loss-zero'; }
function renderLossCell(v,sent){ if(sent!==undefined && Number(sent)===0)return '<span class="muted">N/D</span>'; const pctv=Math.max(0,Math.min(100,Number(v||0))); return `<div class="mtr-loss-cell ${lossClass(pctv)}"><span>${pct(pctv)}</span><i style="width:${pctv}%"></i></div>`; }
function mtrFilterHops(hops, st){
  const filter = ($('#mtrFilterQuick')?.value || mtrQuickFilter || 'all');
  mtrQuickFilter = filter; localStorage.setItem('nocMtrQuickFilter', filter);
  const target = mtrTargetHop(hops, st);
  const visible = (hops||[]).filter(h=>{
    const c = classifyMtrHop(h,hops,st);
    if(filter==='all') return true;
    if(filter==='problems') return c.problem || c.rateLimited;
    if(filter==='loss') return Number(h.lossPercent||0) > 0;
    if(filter==='timeout') return c.status === 'TIMEOUT';
    if(filter==='rateLimited') return !!c.rateLimited;
    if(filter==='target') return h === target;
    if(filter==='routeChanges') return Number(st?.routeChanges||0) > 0;
    return true;
  });
  if($('#mtrActiveFilterText')){
    const labels={all:mtrTxt('Nessun filtro applicato','No filter applied'),problems:mtrTxt('Solo problemi','Problems only'),loss:mtrTxt('Solo loss','Loss only'),timeout:mtrTxt('Solo timeout','Timeout only'),rateLimited:mtrTxt('Solo no reply','No reply only'),target:mtrTxt('Solo target finale','Final target only'),routeChanges:mtrTxt('Solo cambi percorso','Route changes only')};
    $('#mtrActiveFilterText').textContent = labels[filter] || labels.all;
  }
  return visible;
}
function renderMtrDetail(h, hops, st){
  const panel = $('#mtrHopDetailPanel');
  if(!panel) return;
  if(!h){
    $('#mtrDetailTitle').textContent = mtrTxt('Dettaglio Hop','Hop Detail');
    $('#mtrDetailBody').innerHTML = `<p class="muted">${mtrTxt('Seleziona una riga per visualizzare i dettagli tecnici dell\'hop.','Select a row to show technical hop details.')}</p>`;
    $('#mtrDetailNote').textContent = mtrTxt('Nessuna perdita verso il target.','No loss to target.');
    return;
  }
  const c = classifyMtrHop(h,hops,st);
  $('#mtrDetailTitle').textContent = `${mtrTxt('Dettaglio Hop','Hop Detail')} ${h.hop}${c.target?' (Target)':''}`;
  const provider = h.asn || h.provider || '-';
  const country = h.country || h.area || '-';
  const rows = [
    ['IP', esc(h.ip||'-')],
    [mtrTxt('Hostname','Hostname'), esc(h.hostname||'-')],
    ['ASN', esc(provider)],
    [mtrTxt('Paese / Area','Country / Area'), esc(country)],
    [mtrTxt('Tipo Hop','Hop type'), esc(h.sessionCumulative?mtrTxt('target finale — cumulativo sessione','final target — session cumulative'):c.type)],
    ['Loss RAW %', `${renderLossCell(h.lossPercent,h.sent)} <span class="mtr-inline-count">(${h.received||0} / ${h.sent||0})</span>`],
    [mtrTxt('Migliore / Avg / Peggiore','Best / Avg / Worst'), `${mtrMs(h,'best')} / ${mtrMs(h,'avg')} / ${mtrMs(h,'worst')}`],
    [mtrTxt('Ultimo','Last'), mtrMs(h,'last')],
    ['Jitter', mtrMs(h,'jitter')],
    [mtrTxt('Stato','Status'), badge(c.status)],
    ...(h.responders?.length>1 ? [[mtrTxt('IP che hanno risposto','Responding IPs'), h.responders.map(r=>`${esc(r.ip)} · ${r.received} · ${ms(r.avgMs)}`).join('<br>')]] : []),
    [mtrTxt('Ultimo Timeout','Last timeout'), h.lastTimeout || '-'],
    [mtrTxt('Cambi percorso fino a qui','Route changes up to here'), String(st?.routeChanges || 0)]
  ];
  $('#mtrDetailBody').innerHTML = rows.map(([k,v])=>`<div class="mtr-detail-row"><span>${k}</span><strong>${v}</strong></div>`).join('');
  const a = mtrRouteAnalysis(hops, st);
  $('#mtrDetailNote').textContent = a.targetLoss === null ? 'Target finale non confermato' : a.targetLoss <= 0 ? mtrTxt('Nessuna perdita verso il target. La mancata risposta di hop intermedi non dimostra perdita verso il target.','No loss to target. Missing intermediate replies do not prove target loss.') : c.note;
}
function selectMTRHop(hop){ selectedMtrHop = Number(hop); renderSelectedMTR(); }

/* v10.0.88 - Chrome Android stable live-table renderer.
   The browser still owns the gesture completely. These listeners are passive
   and only prevent DOM/layout churn while a native touch/momentum scroll is in
   progress. No preventDefault(), no manual scrollLeft drag, no axis lock. */
const mtrStableScrollStateV1088 = {bound:false,touchActive:false,lastScrollAt:0,dirty:false,flushTimer:null};
function mtrStableRenderLockedV1088(){
  try{ return isChromeAndroidStableMtrScrollV1088() && (mtrStableScrollStateV1088.touchActive || (Date.now()-mtrStableScrollStateV1088.lastScrollAt)<220); }catch(_e){ return false; }
}
function scheduleMtrStableFlushV1088(delay=260){
  try{
    clearTimeout(mtrStableScrollStateV1088.flushTimer);
    mtrStableScrollStateV1088.flushTimer=setTimeout(()=>{
      if(mtrStableRenderLockedV1088()){ scheduleMtrStableFlushV1088(180); return; }
      if(!mtrStableScrollStateV1088.dirty) return;
      const tg=currentTarget(); const st=tg?.status||{}; const hops=st.hops||[];
      renderMTRRowsStableV1088(mtrFilterHops(hops,st),hops,st,true);
    },delay);
  }catch(_e){}
}
function bindMtrStableScrollSurfaceV1088(){
  const wrap=$('#mtrHopWrap');
  if(!wrap || wrap.dataset.nocStableTouchV1088==='1') return;
  wrap.dataset.nocStableTouchV1088='1';
  wrap.addEventListener('touchstart',(ev)=>{
    mtrStableScrollStateV1088.touchActive=!!(ev.touches && ev.touches.length===1);
    if(!mtrStableScrollStateV1088.touchActive) mtrStableScrollStateV1088.lastScrollAt=Date.now();
  },{passive:true});
  const finish=()=>{
    mtrStableScrollStateV1088.touchActive=false;
    mtrStableScrollStateV1088.lastScrollAt=Date.now();
    scheduleMtrStableFlushV1088(260);
  };
  wrap.addEventListener('touchend',finish,{passive:true});
  wrap.addEventListener('touchcancel',finish,{passive:true});
  wrap.addEventListener('scroll',()=>{
    mtrStableScrollStateV1088.lastScrollAt=Date.now();
    if(mtrStableScrollStateV1088.dirty) scheduleMtrStableFlushV1088(260);
  },{passive:true});
}
function setMtrCellHtmlV1088(cell,html){
  if(cell && cell.innerHTML!==html) cell.innerHTML=html;
}
function ensureMtrStableRowV1088(tbody,hop){
  const key=String(Number(hop)||0);
  let tr=tbody.querySelector(`tr[data-hop-v1088="${key}"]`);
  if(tr) return tr;
  tr=document.createElement('tr');
  tr.dataset.hopV1088=key;
  for(let i=0;i<13;i++){
    const td=document.createElement('td');
    if(i>=6 && i<=10) td.className='mtr-ms';
    if(i===12) td.className='mtr-row-action';
    tr.appendChild(td);
  }
  tr.onclick=()=>selectMTRHop(Number(key));
  return tr;
}
function renderMTRRowsStableV1088(visible,hops,st,force=false){
  const tbody=$('#mtrRows'); const wrap=$('#mtrHopWrap');
  if(!tbody) return false;
  bindMtrStableScrollSurfaceV1088();
  if(!force && mtrStableRenderLockedV1088()){
    mtrStableScrollStateV1088.dirty=true;
    return false;
  }
  const savedScrollLeft=wrap?wrap.scrollLeft:0;
  const wanted=new Set();
  let cursor=tbody.firstElementChild;
  if(!visible.length){
    let row=tbody.querySelector('tr[data-empty-v1088="1"]');
    if(!row){ row=document.createElement('tr'); row.dataset.emptyV1088='1'; const td=document.createElement('td'); td.colSpan=13; row.appendChild(td); }
    setMtrCellHtmlV1088(row.cells[0],t('noData'));
    if(row!==cursor) tbody.insertBefore(row,cursor);
    wanted.add(row);
    cursor=row.nextElementSibling;
  }else{
    for(const h of visible){
      const hopNum=Number(h.hop)||0;
      const row=ensureMtrStableRowV1088(tbody,hopNum);
      wanted.add(row);
      const c=classifyMtrHop(h,hops,st);
      const selectedCls=hopNum===Number(selectedMtrHop)?'selected':'';
      const targetCls=c.target?'target-hop':'';
      row.title = h.sessionCumulative ? mtrTxt('Target: statistiche cumulative di sessione, non del singolo TTL','Target: cumulative session statistics, not individual TTL') : '';
      row.className=`${selectedCls} ${targetCls} ${c.status.toLowerCase().replace(/\s+/g,'-')}`.trim();
      const html=[
        `<span class="mtr-hop-index">${h.hop}</span>`, esc(h.hostname||'-'), esc(h.ip||'-'), renderLossCell(h.lossPercent,h.sent),
        String(h.sent ?? '-'), String(h.received ?? '-'), mtrMs(h,'best'), mtrMs(h,'avg'), mtrMs(h,'worst'), mtrMs(h,'last'), mtrMs(h,'jitter'), badge(c.status), '›'
      ];
      for(let i=0;i<13;i++) setMtrCellHtmlV1088(row.cells[i],html[i]);
      if(row!==cursor) tbody.insertBefore(row,cursor);
      cursor=row.nextElementSibling;
    }
  }
  Array.from(tbody.children).forEach(node=>{ if(!wanted.has(node)) node.remove(); });
  if(wrap && Math.abs(wrap.scrollLeft-savedScrollLeft)>1) wrap.scrollLeft=savedScrollLeft;
  mtrStableScrollStateV1088.dirty=false;
  lastMtrRenderKey=(visible||[]).map(h=>`${h.hop}:${h.ip}:${h.sent}:${h.received}:${h.lossPercent}:${mtrValue(h,'best')}:${mtrValue(h,'avg')}:${mtrValue(h,'worst')}:${mtrValue(h,'last')}:${mtrValue(h,'jitter')}:${h.status}:${classifyMtrHop(h,hops,st).status}:${h.isFinalHop?1:0}:${Number(h.hop)===Number(selectedMtrHop)?'1':'0'}`).join('|');
  return true;
}
function renderSelectedMTR(){
  const tg = currentTarget(); const st = tg?.status || {}; const hops = st.hops || [];
  const analysis = mtrRouteAnalysis(hops, st);
  if($('#mtrRunBadge')){ $('#mtrRunBadge').textContent = st.running ? 'RUNNING' : 'STOPPED'; $('#mtrRunBadge').className = `badge ${st.running?'RUNNING':'STOPPED'}`; }
  if($('#mtrHost')) $('#mtrHost').textContent = tg?.target || st.target || '-';
  if($('#mtrIp')) $('#mtrIp').textContent = st.targetIp || '-';
  if($('#mtrDuration')) $('#mtrDuration').textContent = formatMtrDuration(st.duration || '0s');
  if($('#mtrCycles')) $('#mtrCycles').textContent = `${st.cycle||0} ${mtrTxt('cicli','cycles')}`;
  if($('#mtrLoss')) $('#mtrLoss').textContent = (analysis.targetLoss===null?'N/D':pct(analysis.targetLoss));
  if($('#mtrLossSub')) $('#mtrLossSub').textContent = st.endToEndStatus ? `End-to-End ${st.endToEndStatus}` : mtrTxt('RAW verso target','RAW to target');
  if($('#mtrAvg')) $('#mtrAvg').textContent = st.endToEndMeasured ? mtrMsRaw(st.avgLatencyMs, st.avgLatencyMsExact, Number(st.finalHopReceived)>0) : mtrMs(analysis.target,'avg');
  if($('#mtrWorstHop')) $('#mtrWorstHop').textContent = st.worstHop || '-';
  if($('#mtrCycles')) $('#mtrCycles').title = mtrTxt(`Cicli non attribuibili al target: ${st.endToEndUnknownCycles||0}`,`Cycles not attributable to target: ${st.endToEndUnknownCycles||0}`);
  if($('#mtrTargetLoss')) $('#mtrTargetLoss').title = mtrTxt('Contatori cumulativi della sessione anche sulla riga target; hop intermedi per TTL','Cumulative session counters also on target row; intermediate hops per TTL');
  if($('#mtrRouteChanges')) $('#mtrRouteChanges').textContent = st.routeChanges || 0;
  if($('#mtrRouteStatus')) $('#mtrRouteStatus').textContent = st.endToEndStatus || analysis.state.replace(/\sroute$/i,'');
  if($('#mtrRouteStatusSub')) $('#mtrRouteStatusSub').textContent = analysis.level === 'stable' ? 'OK' : mtrTxt('attenzione','attention');
  if($('#mtrRouteHealthTitle')) $('#mtrRouteHealthTitle').textContent = st.endToEndStatus ? `End-to-End: ${st.endToEndStatus}` : analysis.state;
  if($('#mtrRouteHealthSubtitle')) $('#mtrRouteHealthSubtitle').textContent = st.explanation || analysis.subtitle;
  if($('#mtrRouteHealthScore')) $('#mtrRouteHealthScore').textContent = analysis.score===null?'N/D':`${analysis.score} /100`;
  if($('#mtrTargetLoss')) $('#mtrTargetLoss').textContent = `${(analysis.targetLoss===null?'N/D':pct(analysis.targetLoss))} (${st.finalHopReceived ?? analysis.target?.received ?? 0} / ${st.finalHopSent ?? analysis.target?.sent ?? 0})`;
  if($('#mtrTargetLast')) { $('#mtrTargetLast').textContent = st.endToEndMeasured ? (Number(st.finalHopReceived)>0?ms(st.endToEndLastRttMs):'N/D') : mtrMs(analysis.target,'last'); $('#mtrTargetLast').title=mtrTxt('Ultimo RTT valido del target','Last valid target RTT'); }
  if($('#mtrJitterAvg')) $('#mtrJitterAvg').textContent = displayJitterStat(analysis.avgJitter);
  if($('#mtrLastRouteChange')) $('#mtrLastRouteChange').textContent = st.lastRouteChange && !String(st.lastRouteChange).startsWith('0001-') ? fmtTime(st.lastRouteChange) : '—';
  const healthPanel = $('#mtrRouteHealthPanel');
  if(healthPanel){ healthPanel.classList.remove('stable','degraded','unstable'); healthPanel.classList.add(analysis.level); }
  if($('#mtrFilterQuick')) $('#mtrFilterQuick').value = mtrQuickFilter || 'all';
  const visible = mtrFilterHops(hops, st);
  const selected = (selectedMtrHop ? hops.find(h=>Number(h.hop)===Number(selectedMtrHop)) : null) || analysis.target || visible[0];
  selectedMtrHop = selected ? Number(selected.hop) : null;
  const mobileCards=$('#mtrMobileCards');
  const stableChromeMtrV1088=isChromeAndroidStableMtrScrollV1088();
  if(mobileCards){
    if(stableChromeMtrV1088){
      // Hidden card DOM is not rebuilt every refresh on the Chrome table path.
      if(mobileCards.childElementCount) mobileCards.replaceChildren();
    }else{
      mobileCards.innerHTML=visible.map(h=>{
        const c=classifyMtrHop(h,hops,st);
        const open=Number(h.hop)===Number(selectedMtrHop);
        return `<article class="mtr-mobile-card ${open?'selected':''} ${c.status.toLowerCase().replace(/\s+/g,'-')}" onclick="selectMTRHop(${Number(h.hop)||0})"><header><span class="mtr-hop-index">Hop ${h.hop}</span><div><strong>${esc(h.hostname||h.ip||'-')}</strong><small>${esc(h.ip||'-')}</small></div>${badge(c.status)}</header><div class="mtr-mobile-primary"><div><small>Last</small><b>${mtrMs(h,'last')}</b></div><div><small>Avg</small><b>${mtrMs(h,'avg')}</b></div></div><div class="mtr-mobile-counts"><span>Loss RAW <b>${Number(h.sent)>0?pct(h.lossPercent):'N/D'}</b></span><span>Sent/Recv <b>${h.sent??0} / ${h.received??0}</b></span></div>${open?`<div class="mtr-mobile-details"><span>Best <b>${mtrMs(h,'best')}</b></span><span>Worst <b>${mtrMs(h,'worst')}</b></span><span>Jitter <b>${mtrMs(h,'jitter')}</b></span><span>Stato <b>${esc(c.status)}</b></span><span>Nota <b>${esc(c.rateLimited?'ICMP no reply':c.target?(h.sessionCumulative?'Target (sessione)':'Target finale'):'Hop')}</b></span><span>Ultimo <b>${mtrMs(h,'last')}</b></span></div>`:''}</article>`;
      }).join('') || `<div class="event">${t('noData')}</div>`;
    }
  }
  const mtrRowsKey = visible.map(h=>`${h.hop}:${h.ip}:${h.sent}:${h.received}:${h.lossPercent}:${mtrValue(h,'best')}:${mtrValue(h,'avg')}:${mtrValue(h,'worst')}:${mtrValue(h,'last')}:${mtrValue(h,'jitter')}:${h.status}:${classifyMtrHop(h,hops,st).status}:${h.isFinalHop?1:0}:${Number(h.hop)===Number(selectedMtrHop)?'1':'0'}`).join('|');
  if(stableChromeMtrV1088){
    if(mtrRowsKey !== lastMtrRenderKey || mtrStableScrollStateV1088.dirty) renderMTRRowsStableV1088(visible,hops,st,false);
  }else if(mtrRowsKey !== lastMtrRenderKey){
    lastMtrRenderKey = mtrRowsKey;
    $('#mtrRows').innerHTML = visible.map(h=>{
      const c = classifyMtrHop(h,hops,st);
      const selectedCls = Number(h.hop) === Number(selectedMtrHop) ? 'selected' : '';
      const targetCls = c.target ? 'target-hop' : '';
      return `<tr title="${h.sessionCumulative?esc(mtrTxt('Target: statistiche cumulative di sessione','Target: cumulative session statistics')):''}" class="${selectedCls} ${targetCls} ${c.status.toLowerCase().replace(/\s+/g,'-')}" onclick="selectMTRHop(${Number(h.hop)||0})"><td><span class="mtr-hop-index">${h.hop}</span></td><td>${esc(h.hostname||'-')}</td><td>${esc(h.ip||'-')}</td><td>${renderLossCell(h.lossPercent,h.sent)}</td><td>${h.sent ?? '-'}</td><td>${h.received ?? '-'}</td><td class="mtr-ms">${mtrMs(h,'best')}</td><td class="mtr-ms">${mtrMs(h,'avg')}</td><td class="mtr-ms">${mtrMs(h,'worst')}</td><td class="mtr-ms">${mtrMs(h,'last')}</td><td class="mtr-ms">${mtrMs(h,'jitter')}</td><td>${badge(c.status)}</td><td class="mtr-row-action">›</td></tr>`;
    }).join('') || `<tr><td colspan="13">${t('noData')}</td></tr>`;
  }
  const stableScrollLocked = stableChromeMtrV1088 && mtrStableRenderLockedV1088();
  if(!stableScrollLocked){
    renderMtrDetail(selected, hops, st);
    applyMTRTableLayout();
    const hopCanvas=$('#mtrHopChart');
    const hopChartKey=`${tg?.id||tg?.target||''}|${hopCanvas?.clientWidth||0}x${hopCanvas?.clientHeight||0}|${mtrRowsKey}`;
    if(hopChartKey!==lastMtrHopChartRenderKey){
      lastMtrHopChartRenderKey=hopChartKey;
      drawMTRHopChart(st.hops||[]);
    }
    const hist=tg?.history||[];
    const lastHist=hist.length?hist[hist.length-1]:null;
    const sessionCanvas=$('#mtrSessionChart');
    const sessionChartKey=`${tg?.id||tg?.target||''}|${sessionCanvas?.clientWidth||0}x${sessionCanvas?.clientHeight||0}|${hist.length}|${lastHist?.time||''}|${lastHist?.avgLatencyMsExact??lastHist?.avgLatencyMs??''}|${lastHist?.packetLoss??''}|${lastHist?.worstMsExact??lastHist?.worstMs??''}|${lastHist?.jitterMsExact??lastHist?.jitterMs??''}`;
    if(sessionChartKey!==lastMtrSessionChartRenderKey){
      lastMtrSessionChartRenderKey=sessionChartKey;
      drawMTRSessionChart(hist);
    }
  }
  updateExportLinks();
  if(stableChromeMtrV1088) bindMtrStableScrollSurfaceV1088();
  else scheduleChromeAndroidV1045NativeWinMTRV1088('render-mtr');
}

async function runExternalDiagnostic(kind, host){
  const box = $('#targetExternalDiagnostic') || $('#externalDiagnosticResult');
  if(!host){ toast('Host non disponibile'); return; }
  try{
    if(box){ box.classList.remove('hidden'); box.textContent='Diagnostica in corso...'; }
    const path = kind === 'trace' ? '/api/reliability/external-trace' : '/api/reliability/external-ping';
    const res = await api(`${path}?host=${encodeURIComponent(host)}${kind==='ping'?'&count=20':''}`, {timeoutMs:70000});
    const p = res.parsed || {};
    const summary = kind === 'trace'
      ? `TRACERT ${host}\nEsito: ${res.ok?'OK':'ERRORE'}\nHop rilevati: ${p.hops||'-'}\nConclusione: ${p.conclusion||'-'}\n\n${res.output||''}`
      : `PING ${host}\nEsito: ${res.ok?'OK':'ERRORE'}\nSent/Recv: ${p.sent??'-'} / ${p.sent?(p.received??0):'-'}\nLoss esterno: ${p.sent?pct(p.lossPercent||0):'N/D'}\nMin/Avg/Max: ${p.received?`${p.minMs??0} / ${p.avgMs??0} / ${p.maxMs??0} ms`:'N/D'}\nConclusione: ${p.conclusion||'-'}\n\n${res.output||''}`;
    if(box) box.textContent = summary;
  }catch(e){ if(box){ box.classList.remove('hidden'); box.textContent='Errore diagnostica: '+e.message; } toast(e.message); }
}

function updateExportLinks(){ const id=selectedMtrTarget?`&id=${encodeURIComponent(selectedMtrTarget)}`:''; setAuthenticatedDownloadLink($('#mtrCsvLink'), `/api/mtr/export/csv?targets=1`); setAuthenticatedDownloadLink($('#mtrTxtLink'), `/api/mtr/export/txt?x=1${id}`); setAuthenticatedDownloadLink($('#mtrMdLink'), `/api/mtr/export/md?x=1${id}`); }
function exportMTRHtml(){
  const tg=currentTarget(); const st=tg?.status||{}; const title=`WinMTR_${(tg?.target||'target').replace(/[^a-z0-9_.-]+/gi,'_')}`;
  const table=$('.mtr-hop-table')?.outerHTML || '';
  const html=`<!doctype html><meta charset="utf-8"><title>${esc(title)}</title><style>body{font-family:Segoe UI,Arial,sans-serif;background:#0b1020;color:#e5e7eb;padding:24px}table{border-collapse:collapse;width:100%;background:#111827}th,td{border:1px solid #26324a;padding:8px 10px;text-align:left}th{background:#172033}.badge{font-weight:700}</style><h1>${esc(title)}</h1><p>Target: ${esc(tg?.target||'-')} · ${esc(st.targetIp||'-')}</p>${table}`;
  const a=document.createElement('a'); a.href=URL.createObjectURL(new Blob([html],{type:'text/html'})); a.download=title+'.html'; a.click(); setTimeout(()=>URL.revokeObjectURL(a.href),2000);
}
function exportMTRPng(){
  const tg=currentTarget(); const st=tg?.status||{}; const hops=st.hops||[]; const width=1400; const rowH=34; const height=Math.min(2200, 150 + Math.max(1,hops.length)*rowH);
  const c=document.createElement('canvas'); c.width=width; c.height=height; const ctx=c.getContext('2d');
  ctx.fillStyle='#0b1020'; ctx.fillRect(0,0,width,height); ctx.fillStyle='#e5e7eb'; ctx.font='700 26px Segoe UI, Arial'; ctx.fillText('WinMTR Lite Multi Target',28,42);
  ctx.font='16px Segoe UI, Arial'; ctx.fillStyle='#cbd5e1'; ctx.fillText(`Target: ${tg?.target||'-'}  IP: ${st.targetIp||'-'}  Avg: ${mtrMsRaw(st.avgLatencyMs, st.avgLatencyMsExact, Number(st.finalHopReceived)>0)}  Loss: ${mtrTargetLoss(hops,st)===null?'N/D':pct(mtrTargetLoss(hops,st))}`,28,76);
  const cols=[28,90,270,470,590,700,810,920,1030,1140,1250]; const heads=['Hop','Hostname','IP','Loss','Sent','Recv','Best','Avg','Worst','Last','Status'];
  ctx.fillStyle='#172033'; ctx.fillRect(24,105,width-48,32); ctx.font='700 14px Segoe UI, Arial'; ctx.fillStyle='#bfdbfe'; heads.forEach((h,i)=>ctx.fillText(h,cols[i],126));
  ctx.font='14px Segoe UI, Arial'; hops.slice(0,58).forEach((h,i)=>{ const y=155+i*rowH; ctx.fillStyle=i%2?'#0f172a':'#111827'; ctx.fillRect(24,y-22,width-48,rowH); const cl=classifyMtrHop(h,hops,st); const vals=[h.hop,h.hostname||'-',h.ip||'-',Number(h.sent||0)>0?pct(h.lossPercent):'N/D',h.sent||0,h.received||0,mtrMs(h,'best'),mtrMs(h,'avg'),mtrMs(h,'worst'),mtrMs(h,'last'),cl.status]; ctx.fillStyle='#e5e7eb'; vals.forEach((v,ci)=>ctx.fillText(String(v),cols[ci],y)); });
  const a=document.createElement('a'); a.href=c.toDataURL('image/png'); a.download=`WinMTR_${(tg?.target||'target').replace(/[^a-z0-9_.-]+/gi,'_')}.png`; a.click();
}
async function addMTRTarget(){
  try{ const cfg={name:$('#mtrName').value,target:$('#mtrTarget').value,group:$('#mtrGroup').value,intervalMs:+$('#mtrInterval').value,timeoutMs:+$('#mtrTimeout').value,maxHops:+$('#mtrMaxHops').value,resolveDNS:$('#mtrResolve').checked,mode:$('#mtrMode').value,packetSize:32,enabled:true}; const snap=await post('/api/mtr/targets/add',cfg); selectedMtrTarget=snap.id; $('#mtrTarget').value=''; toast(t('toastAdded')); await refreshAll(); }catch(e){toast(e.message)}
}
async function startMTRTarget(id){ try{await post('/api/mtr/target/start',{id}); selectedMtrTarget=id; await refreshAll();}catch(e){toast(e.message)} }
async function stopMTRTarget(id){ try{await post('/api/mtr/target/stop',{id}); await refreshAll();}catch(e){toast(e.message)} }
async function deleteMTRTarget(id){ if(!confirm(t('confirmDelete')))return; try{await post('/api/mtr/targets/delete',{id}); if(selectedMtrTarget===id) selectedMtrTarget=''; await refreshAll();}catch(e){toast(e.message)} }
async function importMTRFile(){
  try{ const f=$('#mtrImportFile').files[0]; if(!f){toast('Seleziona TXT/CSV');return;} const res=await post('/api/mtr/targets/import',{content:await f.text()}); toast(`${t('toastImported')}: ${res.imported} / ${res.skipped}`); await refreshAll(); }catch(e){toast(e.message)}
}
const mtrReportInFlight = new Map();
async function updateMTRReport(){
  const id=String(selectedMtrTarget||'');
  if(mtrReportInFlight.has(id)) return mtrReportInFlight.get(id);
  const request=Promise.resolve().then(()=>api(`/api/mtr/report?id=${encodeURIComponent(id)}`)).then(report=>{
    if(String(selectedMtrTarget||'')!==id) return;
    lastReport=report;
    const el=$('#mtrReport'); if(el && el.textContent!==report) el.textContent=report;
  }).catch(()=>{}).finally(()=>{if(mtrReportInFlight.get(id)===request)mtrReportInFlight.delete(id);});
  mtrReportInFlight.set(id,request);
  return request;
}
async function saveSession(){ try{ const r=await post('/api/mtr/session/save',{id:selectedMtrTarget}); toast(`${t('saveSession')}: ${r.name}`); updateSessions(); }catch(e){toast(e.message)} }
async function updateSessions(){ try{ const list=await api('/api/mtr/sessions'); $('#sessionList').innerHTML=(list||[]).slice(0,40).map(s=>`<div class="event"><small>${fmtTime(s.time)} · ${(s.size/1024).toFixed(1)} KB</small>${esc(s.name)}</div>`).join('') || `<div class="event">${t('noData')}</div>`; }catch{} }

function renderPaths(paths){ if(paths) $('#pathsInfo').textContent = JSON.stringify(paths, null, 2); }

const CANVAS_LIMITS = {
  maxCssWidth: 4096,
  maxCssHeight: 2048,
  maxDpr: 2,
  maxPixels: 16000000,
  sparkMaxPixels: 300000
};
function isCanvasVisible(canvas){
  if(!canvas) return false;
  const st = getComputedStyle(canvas);
  if(st.display === 'none' || st.visibility === 'hidden') return false;
  const rect = canvas.getBoundingClientRect();
  return !!rect && rect.width > 0 && rect.height > 0;
}
function recordCanvasError(err, canvas, extra={}){
  const rect = canvas?.getBoundingClientRect?.();
  lastCanvasError = {
    message: err?.message || String(err || 'Canvas error'),
    width: rect ? Math.round(rect.width) : 0,
    height: rect ? Math.round(rect.height) : 0,
    backingWidth: canvas?.width || 0,
    backingHeight: canvas?.height || 0,
    dpr: window.devicePixelRatio || 1,
    profile: settings.performanceProfile || 'Balanced',
    view: currentView,
    viewport: `${innerWidth}x${innerHeight}`,
    time: new Date().toISOString(),
    ...extra
  };
  console.warn('Canvas draw error', lastCanvasError);
}
function resizeCanvasSafe(canvas, opts={}){
  try{
    if(!canvas || !isCanvasVisible(canvas)) return null;
    const rect = canvas.getBoundingClientRect();
    const maxCssWidth = opts.maxCssWidth || CANVAS_LIMITS.maxCssWidth;
    const maxCssHeight = opts.maxCssHeight || CANVAS_LIMITS.maxCssHeight;
    const fallbackHeight = opts.defaultHeight || Number(canvas.getAttribute('height')) || 220;
    const maxPixels = opts.maxPixels || CANVAS_LIMITS.maxPixels;
    const rawDpr = window.devicePixelRatio || 1;
    let dpr = Math.max(1, Math.min(rawDpr, opts.maxDpr || CANVAS_LIMITS.maxDpr));
    // v10.0.91 Android Monitor chart: after orientation changes a canvas may
    // temporarily retain the old portrait inline width.  When requested by the
    // caller, size the backing store from the real chart container instead of
    // feeding the stale canvas width back into the next render.
    let cssWidthSource = rect.width;
    if(opts.widthFromParent && canvas.parentElement){
      const parentRect = canvas.parentElement.getBoundingClientRect();
      const parentStyle = getComputedStyle(canvas.parentElement);
      const horizontalPadding = (parseFloat(parentStyle.paddingLeft)||0) + (parseFloat(parentStyle.paddingRight)||0);
      const parentContentWidth = Math.max(1, parentRect.width - horizontalPadding);
      if(Number.isFinite(parentContentWidth) && parentContentWidth > 1) cssWidthSource = parentContentWidth;
    }
    // v10.0.92: allow Android Monitor landscape to use the final measured
    // shell content width after Samsung/Chrome finishes its delayed rotation.
    if(Number.isFinite(Number(opts.cssWidthOverride)) && Number(opts.cssWidthOverride) > 1){
      cssWidthSource = Number(opts.cssWidthOverride);
    }
    let cssWidth = Math.max(1, Math.min(Math.floor(cssWidthSource), maxCssWidth));
    let cssHeight = Math.max(1, Math.min(Math.floor(rect.height || fallbackHeight), maxCssHeight));
    let width = Math.max(1, Math.floor(cssWidth * dpr));
    let height = Math.max(1, Math.floor(cssHeight * dpr));
    if(width * height > maxPixels){
      const scale = Math.sqrt(maxPixels / (width * height));
      width = Math.max(1, Math.floor(width * scale));
      height = Math.max(1, Math.floor(height * scale));
      dpr = Math.min(width / cssWidth, height / cssHeight);
    }
    if(width <= 0 || height <= 0 || !Number.isFinite(width) || !Number.isFinite(height)) return null;
    if(canvas.width !== width || canvas.height !== height){ canvas.width = width; canvas.height = height; }
    if(opts.keepCssWidth100){
      // v10.0.94: never pin the Android Monitor canvas to a measured pixel
      // width. A pixel !important captured during portrait/rotation can keep
      // the canvas permanently narrow in landscape on every Android browser.
      // CSS owns the visual width (100%); JS updates only the backing store.
      canvas.style.removeProperty('width');
      canvas.style.removeProperty('inline-size');
      canvas.style.removeProperty('max-width');
      canvas.style.removeProperty('min-width');
      canvas.style.setProperty('display','block','important');
      canvas.style.setProperty('width','100%','important');
      canvas.style.setProperty('inline-size','100%','important');
      canvas.style.setProperty('max-width','100%','important');
      canvas.style.setProperty('min-width','0','important');
    }else if(opts.forceCssWidthPx){
      canvas.style.setProperty('width', cssWidth + 'px', 'important');
      canvas.style.setProperty('inline-size', cssWidth + 'px', 'important');
      canvas.style.setProperty('max-width', 'none', 'important');
    }else{
      canvas.style.width = opts.widthFromParent ? '100%' : (cssWidth + 'px');
    }
    canvas.style.height = cssHeight + 'px';
    const ctx = canvas.getContext('2d');
    if(!ctx) return null;
    ctx.setTransform(dpr,0,0,dpr,0,0);
    return {ctx,w:cssWidth,h:cssHeight,width,height,cssWidth,cssHeight,dpr};
  }catch(err){
    recordCanvasError(err, canvas, {phase:'resize'});
    return null;
  }
}
function safeDrawCanvas(canvas, drawer){
  try{ return drawer(); }
  catch(err){ recordCanvasError(err, canvas, {phase:'draw'}); return null; }
}
function graphLimit(){
  const p=settings.performanceProfile||'Balanced';
  if(p==='Low CPU') return 100;
  if(String(p).includes('200+')) return 180;
  if(p==='Performance') return 200;
  if(p==='Realtime') return 500;
  return 300;
}
function downsample(values, maxPoints=graphLimit()){
  values = values || [];
  if(values.length <= maxPoints) return values;
  const step = values.length / maxPoints;
  const out = [];
  for(let i=0;i<maxPoints;i++) out.push(values[Math.floor(i*step)]);
  return out;
}
function drawMiniLine(canvas, values, color){
  if((settings.performanceProfile||'') === 'Low CPU') return;
  safeDrawCanvas(canvas, ()=>{
    const p = resizeCanvasSafe(canvas, {maxCssWidth:180, maxCssHeight:36, defaultHeight:26, maxPixels:CANVAS_LIMITS.sparkMaxPixels, maxDpr:1.5});
    if(!p) return;
    const {ctx,w,h}=p;
    ctx.clearRect(0,0,w,h); ctx.strokeStyle='rgba(148,163,184,.25)'; ctx.beginPath(); ctx.moveTo(0,h-1); ctx.lineTo(w,h-1); ctx.stroke();
    const vals=downsample((values||[]).filter(v=>v>=0), 60); if(!vals.length) return;
    const max=Math.max(10,...vals); ctx.strokeStyle=color; ctx.lineWidth=2; ctx.beginPath();
    vals.forEach((v,i)=>{ const x=i/(vals.length-1||1)*w; const y=h-3-(v/max)*(h-6); i?ctx.lineTo(x,y):ctx.moveTo(x,y); }); ctx.stroke();
  });
}
function prepCanvas(canvas){ return resizeCanvasSafe(canvas, {defaultHeight:220}); }
function profileGraphPoints(){ const p=settings.performanceProfile||'Balanced'; const base=Number(settings.graphPoints||300); if(p==='Low CPU') return Math.min(base,100); if(p==='Performance') return Math.min(base,200); if(p==='Realtime') return Math.min(Math.max(base,300),500); if(String(p).includes('2000+')) return Math.min(base,100); if(String(p).includes('1000+')) return Math.min(base,100); if(String(p).includes('500+')) return Math.min(base,120); if(String(p).includes('300+')) return Math.min(base,150); if(String(p).includes('200+')) return Math.min(base,180); return Math.min(base,300); }

function formatTooltipPoint(p, metric){
  const r = p.row || {};
  const lines = [];
  const aggregate=!!r.bucketSummary||masterTime(r.end)>masterTime(r.start)||masterTime(r.bucketEnd)>masterTime(r.bucketStart);
  const from=r.bucketStart||r.start||p.x,to=r.bucketEnd||r.end||from;
  const showDate=shouldShowDateInRange(activeHistoryPeriod,lastChartGeometry?.domain?.min??masterTime(from),lastChartGeometry?.domain?.max??masterTime(to));
  const valid=rowHasValidLatency(r),validCount=Number(r.bucketValidSamples??r.received??0);
  const sampleCount=Number(r.bucketSamples??r.sampleCount??(validCount||Number(r.sent)|| (aggregate?0:1)));
  const lastAt=masterTime(r.lastValidAt),lastValue=Number(r.bucketLastLatencyExactMs??r.lastValidLatencyExactMs);
  const lastKnown=valid&&Number.isFinite(lastValue)&&lastValue>=0&&Number.isFinite(lastAt);
  const lastText=lastKnown?msTooltip(lastValue):valid&&!aggregate?msTooltip(latencyRowValue(r)):'N/D';
  lines.push(`Bucket: ${chartFooterTime(from,showDate)} → ${chartFooterTime(to,showDate)}`);
  lines.push(`Campioni: ${sampleCount} (${validCount} validi)`);
  lines.push(`Media bucket: ${valid?msTooltip(latencyRowValue(r)):'N/D'}`);
  lines.push(`Min/Max bucket: ${valid?msTooltip(latencyRowMin(r)):'N/D'} / ${valid?msTooltip(latencyRowMax(r)):'N/D'}`);
  lines.push(`Ultimo valido bucket: ${lastText}`);
  lines.push(`Packet Loss RAW: ${lossDisplayFromRow(r)}`);
  if(aggregate){
    const peak=masterPeakTime(r);if(valid)lines.push('Timestamp max: '+(Number.isFinite(peak)?chartFooterTime(peak,true):'non disponibile (aggregato)'));
    if(lastKnown&&Number.isFinite(lastAt))lines.push(`Ora ultimo valido: ${chartFooterTime(lastAt,true)}`);
    const events=[];
    for(const [label,n] of [['timeout',r.bucketTimeoutCount??r.timeoutCount],['DNS',r.bucketDnsErrorCount??r.dnsErrorCount],['gap',r.missingCount??r.bucketGapCount??r.noSampleCount],['down',r.bucketDownCount]])if(Number(n)>0)events.push(`${label} ${n}`);
    if(events.length)lines.push(`Eventi bucket: ${events.join(', ')}`);
    lines.push(`SentICMP/RecvICMP: ${Number(r.sent||0)} / ${Number(r.received||0)}`);
    if(valid&&r.jitterSamples!==0&&firstNonNegativeStat(r.avgJitterExactMs,r.avgJitterMs)!==null)lines.push(`Jitter medio: ${msTooltip(Number(r.avgJitterExactMs??r.avgJitterMs))}`);
    return lines.join('\n');
  }
  const time = r.start || r.sampleTimestamp || r.completedAt || r.sentAt || p.x;
  lines.push(`${settings.language==='en'?'Sample time':'Ora campione'}: ${fmtTime(time)}`);
  if(r.liveCurrentOverlay) lines.push('Snapshot Live · dettagli RAW in attesa dello storico');
  if(masterTime(r.scheduledAt)>0) lines.push(`${settings.language==='en'?'Scheduled':'Schedulato'}: ${fmtTime(r.scheduledAt)}`);
  if(masterTime(r.sentAt)>0) lines.push(`${settings.language==='en'?'Sent':'Invio'}: ${fmtTime(r.sentAt)}`);
  if(masterTime(r.receivedAt)>0) lines.push(`${settings.language==='en'?'Received':'Risposta'}: ${fmtTime(r.receivedAt)}`);
  if(masterTime(r.completedAt)>0) lines.push(`${settings.language==='en'?'Completed':'Completato'}: ${fmtTime(r.completedAt)}`);
  if(rowHasValidLatency(r)) lines.push(`Latenza: ${msTooltip(latencyRowValue(r))}`); else lines.push('Latenza: N/D');
  lines.push(`${settings.language==='en'?'Status':'Stato'}: ${statusLabel(r.status)}`);
  lines.push(`SentICMP/RecvICMP: ${Number(r.sent||0)} / ${Number(r.received||0)}`);
  if(r.measurementConfidence) lines.push(`Confidence: ${r.measurementConfidence}`);
  if(r.schedulerDelayMs) lines.push(`Scheduler delay: ${r.schedulerDelayMs} ms`);
  if(r.timeoutAfterSend || r.timeoutCount) lines.push(`Timeout dopo invio: ${r.timeoutAfterSend || r.timeoutCount}`);
  if(r.dnsErrorCount) lines.push(`DNS error: ${r.dnsErrorCount}`);
  if(r.backpressureSkipCount) lines.push(`Backpressure skip: ${r.backpressureSkipCount}`);
  if(r.schedulerSkipCount) lines.push(`Scheduler skip: ${r.schedulerSkipCount}`);
  if(r.noSampleCount) lines.push(`No sample: ${r.noSampleCount}`);
  return lines.join('\n');
}
let signalHover = null;
function signalNoDataTooltip(time,reason){
  const t=chartFooterTime(time,true);
  return `Bucket: ${t} → ${t}\nCampioni: 0 (0 validi)\nMedia bucket: N/D\nMin/Max bucket: N/D / N/D\nUltimo valido bucket: N/D\nPacket Loss RAW: N/D\n${reason}`;
}
function showChartTooltip(evt){
  const tip = $('#chartTooltip');
  if(!tip || currentView!=='latency' || !lastChartGeometry || lastChartGeometry.monitorId!==selectedMonitor || lastChartGeometry.period!==activeHistoryPeriod) {hideChartTooltip();return;}
  const canvas = $('#detailMetricChart');
  const rect = canvas.getBoundingClientRect();
  if(!rect.width) {hideChartTooltip();return;}
  const x = evt.clientX - rect.left;
  if(evt.clientX<rect.left||evt.clientX>rect.right||evt.clientY<rect.top||evt.clientY>rect.bottom){hideChartTooltip();return;}
  signalHover={clientX:evt.clientX,clientY:evt.clientY,id:selectedMonitor,period:activeHistoryPeriod,kind:evt.kind||'mouse',time:evt.time};
  if(lastChartGeometry && (x<lastChartGeometry.padL||x>lastChartGeometry.padL+lastChartGeometry.plotW)){hideChartTooltip();return;}
  if(!lastChartPoints.length){const g=lastChartGeometry,t=g.domain.min+(x-g.padL)/g.plotW*(g.domain.max-g.domain.min);signalHideCursor();tip.textContent=signalNoDataTooltip(t,'Nessun campione disponibile');positionChartTooltip(tip,canvas,evt);return;}
  let p = null;
  let peak=null,dist=Infinity;for(const m of lastChartGeometry?.peakMarkers||[]){const d=Math.hypot(x-m.x,evt.clientY-rect.top-m.y);if(d<=8&&(d<dist||d===dist&&m.value>(peak?.value??-1))){peak=m;dist=d;}}
  if(peak){p={x:peak.row.start,y:peak.value,row:peak.row};}
  if(!p && lastChartGeometry && lastChartGeometry.domain && lastChartGeometry.plotW>0){
    const rel = Math.max(0, Math.min(1, (x-lastChartGeometry.padL)/lastChartGeometry.plotW));
    const targetTime = lastChartGeometry.domain.min + rel*(lastChartGeometry.domain.max-lastChartGeometry.domain.min);
    const newest=lastChartPoints.at(-1),lastEnd=Math.max(pointTimeMs(newest),masterTime(newest?.row?.lastSampleAt||newest?.row?.end)||0);
    if(targetTime>lastEnd+selectedMonitorIntervalSec()*500){signalHideCursor();tip.textContent=signalNoDataTooltip(targetTime,'Nessun campione disponibile / in attesa del prossimo campione');positionChartTooltip(tip,canvas,evt);return;}
    const contained=lastChartPoints.find(q=>{const [a,b]=masterInterval(q.row||{});return Number.isFinite(a)&&Number.isFinite(b)&&b>a&&targetTime>=a&&targetTime<b;});
    let lo=0,hi=lastChartPoints.length-1;
    while(lo<hi){const m=(lo+hi)>>1;if(pointTimeMs(lastChartPoints[m])<targetTime)lo=m+1;else hi=m;}
    const right=lastChartPoints[lo],left=lastChartPoints[Math.max(0,lo-1)],leftEnd=masterTime(left?.row?.bucketEnd||left?.row?.end),rightStart=masterTime(right?.row?.bucketStart||right?.row?.start);
    p=contained||(Math.abs(pointTimeMs(left)-targetTime)<=Math.abs(pointTimeMs(right)-targetTime)?left:right);
    if(!contained&&Number.isFinite(leftEnd)&&Number.isFinite(rightStart)&&right!==left&&rightStart-leftEnd>selectedMonitorIntervalSec()*2000&&targetTime>leftEnd+selectedMonitorIntervalSec()*1000&&targetTime<rightStart-selectedMonitorIntervalSec()*1000){signalHideCursor();tip.textContent=signalNoDataTooltip(targetTime,'Nessun campione disponibile in questo intervallo');positionChartTooltip(tip,canvas,evt);return;}
    const oldest=lastChartPoints[0],oldStart=masterTime(oldest?.row?.bucketStart||oldest?.row?.start);
    if(!contained&&Number.isFinite(oldStart)&&targetTime<oldStart-selectedMonitorIntervalSec()*500){signalHideCursor();tip.textContent=signalNoDataTooltip(targetTime,'Nessun campione disponibile in questo intervallo');positionChartTooltip(tip,canvas,evt);return;}


  }
  if(!p){
    const idx = Math.max(0, Math.min(lastChartPoints.length-1, Math.round((x / rect.width) * (lastChartPoints.length-1))));
    p = lastChartPoints[idx];
  }
  const content = (peak?`Picco RAW: ${msTooltip(peak.value)}\nTimestamp: ${Number.isFinite(peak.at)?chartFooterTime(peak.at,true):'non disponibile (aggregato)'}\n`:'')+formatTooltipPoint(p, activeDetailMetric);
  if(tip.textContent!==content)tip.textContent=content;
  signalHover.time=peak&&Number.isFinite(peak.at)?peak.at:pointTimeMs(p);
  signalCursor(canvas,p,peak);
  positionChartTooltip(tip,canvas,evt);
}
function signalHideCursor(){for(const id of ['signalHoverLine','signalHoverPoint']){const el=$('#'+id);if(el)el.hidden=true;}}
function signalCursor(canvas,p,peak){
  const g=lastChartGeometry,ln=$('#signalHoverLine'),dot=$('#signalHoverPoint');if(!g||!ln||!dot||!p)return;
  const r=canvas.getBoundingClientRect(),parent=ln.offsetParent||canvas.parentElement,pr=parent.getBoundingClientRect();
  const row=p.row||{},first=masterTime(row.firstSampleAt||row.start),last=masterTime(row.lastSampleAt||row.end),t=pointTimeMs(p);
  const x=peak?peak.x:g.padL+(t-g.domain.min)/Math.max(1,g.domain.max-g.domain.min)*g.plotW;
  if(!Number.isFinite(x)||x<g.padL||x>g.padL+g.plotW){signalHideCursor();return;}
  ln.style.left=(r.left-pr.left+x)+'px';ln.style.top=(r.top-pr.top+g.top)+'px';ln.style.height=(g.bottom-g.top)+'px';ln.hidden=false;
  dot.hidden=p.y==null||!Number.isFinite(Number(p.y));if(!dot.hidden){dot.style.left=ln.style.left;dot.style.top=(r.top-pr.top+(peak?peak.y:g.bottom-Math.min(g.ymax,Math.max(0,Number(p.y)))/g.ymax*(g.bottom-g.top)))+'px';}
}
function positionChartTooltip(tip,canvas,evt){
  // Render outside the chart's scrolling/clipping containers. In Focus use the
  // active modal top layer, otherwise the body. The same DOM node is retained.
  const host=canvas.closest('dialog[open]')||document.body;
  if(tip.parentNode!==host)host.appendChild(tip);
  tip.classList.add('show');
  const vw=document.documentElement.clientWidth,vh=window.innerHeight;
  const width=tip.offsetWidth,height=tip.offsetHeight;
  const x=evt.clientX,y=evt.clientY;
  const xx=x+14+width>vw-6?x-width-14:x+14;
  const yy=y+12+height>vh-6?y-height-12:y+12;
  const tx=Math.max(6,Math.min(vw-width-6,xx)),ty=Math.max(6,Math.min(vh-height-6,yy));
  tip.style.left=tx+'px';tip.style.top=ty+'px';
  // Some modal engines create a containing block for fixed descendants.
  const r=tip.getBoundingClientRect();
  if(Math.abs(r.left-tx)>1)tip.style.left=(tx+tx-r.left)+'px';
  if(Math.abs(r.top-ty)>1)tip.style.top=(ty+ty-r.top)+'px';
}
function refreshChartHover(){
  if(!signalHover)return;
  if(signalHover.id!==selectedMonitor||signalHover.period!==activeHistoryPeriod||!lastChartGeometry){hideChartTooltip();return;}
  if(signalHover.kind!=='mouse'&&Number.isFinite(signalHover.time)){
    const g=lastChartGeometry,c=$('#detailMetricChart'),r=c.getBoundingClientRect();
    if(!g||signalHover.time<g.domain.min||signalHover.time>g.domain.max){hideChartTooltip();return;}
    const x=r.left+g.padL+(signalHover.time-g.domain.min)*g.plotW/(g.domain.max-g.domain.min);
    showChartTooltip({...signalHover,clientX:x,clientY:Math.max(r.top+g.top,Math.min(r.top+g.bottom,signalHover.clientY))});
  }else showChartTooltip(signalHover);
}
function hideChartTooltip(){ signalHover=null; signalHideCursor(); $('#chartTooltip')?.classList.remove('show'); }
function signalInvalidateChart(){
  hideChartTooltip();lastChartPoints=[];lastChartGeometry=null;lastHistoryRows=[];lastHistorySnapshot=null;lastHistoryWindow=null;lastHistoryAnalytics=null;signalPrepared=null;signalPollSignature=null;
  const canvas=$('#detailMetricChart');if(canvas){const ctx=canvas.getContext('2d');ctx.save();ctx.setTransform(1,0,0,1,0,0);ctx.clearRect(0,0,canvas.width,canvas.height);ctx.restore();}
}
function attachChartTooltip(){
  const c=$('#detailMetricChart');if(!c||c.dataset.tooltipReady==='1')return;c.dataset.tooltipReady='1';
  const hover=e=>{if(!e.pointerType||e.pointerType==='mouse'||(e.pointerType==='pen'&&e.buttons===0))showChartTooltip(e)};
  const leave=e=>{if((!e.pointerType||e.pointerType==='mouse'||e.pointerType==='pen')&&signalHover?.kind==='mouse')hideChartTooltip()};
  if(window.PointerEvent){c.addEventListener('pointerenter',hover);c.addEventListener('pointermove',hover);c.addEventListener('pointerleave',leave);}
  else{c.addEventListener('mouseenter',hover);c.addEventListener('mousemove',hover);c.addEventListener('mouseleave',leave);}
  c.addEventListener('pointercancel',hideChartTooltip);
  c.addEventListener('pointerdown',e=>{showChartTooltip(e);if(e.pointerType!=='mouse'&&signalHover){if(Number.isFinite(signalHover.time))signalHover.kind='touch';else hideChartTooltip()}});
  c.addEventListener('blur',()=>{if(signalHover?.kind==='keyboard')hideChartTooltip()});
  c.addEventListener('keydown',e=>{
    if(e.key==='Escape'){hideChartTooltip();return;}
    if(!lastChartPoints.length||!lastChartGeometry||!['ArrowLeft','ArrowRight','Home','End'].includes(e.key))return;e.preventDefault();
    const g=lastChartGeometry,r=c.getBoundingClientRect();
    const available=lastChartPoints.filter(p=>pointTimeMs(p)>=g.domain.min&&pointTimeMs(p)<=g.domain.max);if(!available.length)return;
    let i=signalHover?.kind==='keyboard'?available.findIndex(p=>pointTimeMs(p)===signalHover.time):-1;
    i=e.key==='Home'?0:e.key==='End'?available.length-1:Math.max(0,Math.min(available.length-1,i<0?0:i+(e.key==='ArrowRight'?1:-1)));
    const t=pointTimeMs(available[i]),x=r.left+g.padL+(t-g.domain.min)*g.plotW/(g.domain.max-g.domain.min);
    showChartTooltip({kind:'keyboard',time:t,clientX:x,clientY:r.top+g.top+12});
  });
}
function metricColor(metric){ return metric==='jitter'?'#8b5cf6':metric==='loss'?'#ef4444':metric==='uptime'?'#22c55e':metric==='health'?'#f59e0b':'#2f7bff'; }
function niceChartStep(raw){
  raw = Math.max(1, Number(raw)||1);
  const pow = Math.pow(10, Math.floor(Math.log10(raw)));
  const n = raw / pow;
  const unit = n <= 1 ? 1 : n <= 2 ? 2 : n <= 2.5 ? 2.5 : n <= 5 ? 5 : 10;
  return unit * pow;
}
function buildSmartLatencyScale(latencies, warn, crit){
  const clean = (latencies||[]).map(Number).filter(v=>Number.isFinite(v) && v>0).sort((a,b)=>a-b);
  if(!clean.length) return {min:0,max:50,step:10,offscaleThresholds:[],dataMin:0,dataMax:0,p95:0};
  const dataMin = clean[0];
  const dataMax = clean[clean.length-1];
  const q = (pct)=>clean[Math.min(clean.length-1, Math.max(0, Math.floor((clean.length-1)*pct)))];
  const p05=q(.05), p10=q(.10), p50=q(.50), p90=q(.90), p95=q(.95), p98=q(.98);

  // Uptime-Kuma style: the chart should explain the normal range first.
  // A single far-away spike must not flatten the whole series.
  const extreme = dataMax > Math.max(p98*2.4, p50 + 80);
  const visualMax = extreme ? Math.max(p98, p90 + 6) : dataMax;
  const visualMin = Math.min(dataMin, p05);
  const baseRange = Math.max(4, visualMax - visualMin);
  let minCandidate = Math.max(0, visualMin - Math.max(1.5, baseRange * .22));
  let maxCandidate = visualMax + Math.max(2.5, baseRange * .28);

  // Include thresholds only when they are close to the data. Otherwise show them as off-scale labels.
  const thresholdList = [
    {value:Number(warn||0), label:'Warning', color:'rgba(245,158,11,.72)'},
    {value:Number(crit||0), label:'Critical', color:'rgba(239,68,68,.72)'}
  ].filter(t=>Number.isFinite(t.value) && t.value>0);
  const offscaleThresholds=[];
  thresholdList.forEach(t=>{
    const yMode = chartYAxisMode();
    if(yMode === 'thresholds' && t.label === 'Warning') {
      maxCandidate = Math.max(maxCandidate, t.value * 1.04);
    } else if(yMode === 'thresholds' && t.label === 'Critical' && t.value <= Math.max((warn||0)*2.2, dataMax*2.5)) {
      maxCandidate = Math.max(maxCandidate, t.value * 1.02);
    } else if(t.value <= Math.max(maxCandidate * 1.35, dataMax * 1.10)) maxCandidate = Math.max(maxCandidate, t.value * 1.04);
    else offscaleThresholds.push(t);
  });

  const rawRange = Math.max(4, maxCandidate - minCandidate);
  let step = niceChartStep(rawRange / 5);
  let min = Math.floor(minCandidate / step) * step;
  let max = Math.ceil(maxCandidate / step) * step;
  if(dataMin > 10 && min < 1) min = Math.max(0, Math.floor((dataMin - Math.max(2, rawRange*.18))/step)*step);
  if(max - min < step*4) max = min + step*4;
  return {min,max,step,offscaleThresholds,dataMin,dataMax,p95,visualMax,visualMin,extreme};
}
function normalizeLatencyHistoryRows(rows=[]){
  // v5.0.0: defensive cleanup before rendering. This keeps backend history
  // untouched but prevents duplicate timestamps, invalid values and false 0 ms
  // points from making the canvas look duplicated or filled incorrectly.
  const byTime = new Map();
  (rows||[]).forEach((r, index)=>{
    if(!r || typeof r !== 'object') return;
    const rawTime = r.start || r.end || r.timestamp || r.time || '';
    const msTime = rawTime ? new Date(rawTime).getTime() : NaN;
    const key = Number.isFinite(msTime) ? String(msTime) : `idx-${index}`;
    const clean = {...r};
    ['avgLatencyExactMs','avgExactMs','avgLatencyMs','minLatencyExactMs','minExactMs','minLatencyMs','maxLatencyExactMs','maxExactMs','maxLatencyMs'].forEach(k=>{
      const n = Number(clean[k]);
      if(clean[k]==null || clean[k]==='' || !Number.isFinite(n) || n < 0 || (n===0&&Number(clean.received||0)<=0)) delete clean[k];
    });
    if(!byTime.has(key)){ byTime.set(key, clean); return; }
    const prev = byTime.get(key);
    // Prefer the sample with valid latency; if both are valid, keep the latest object.
    if(!rowHasValidLatency(prev) && rowHasValidLatency(clean)) byTime.set(key, clean);
    else if(rowHasValidLatency(prev) === rowHasValidLatency(clean)) byTime.set(key, {...prev, ...clean});
  });
  return Array.from(byTime.values()).sort((a,b)=>new Date(a.start||a.end||0)-new Date(b.start||b.end||0));
}
function effectiveHistoryPointLimit(rows=[], requestedLimit=graphLimit(), period=activeHistoryPeriod){
  const sorted = normalizeLatencyHistoryRows(rows||[]).filter(r=>Number.isFinite(rowTimeMs(r)));
  const requested = Math.max(8, Number(requestedLimit)||graphLimit());
  if(sorted.length < 2) return requested;
  const firstMs=rowTimeMs(sorted[0]), lastMs=rowTimeMs(sorted[sorted.length-1]);
  const span=historySpanMs(firstMs,lastMs);
  if(isPartialHistoryRange(period, firstMs, lastMs)){
    // v10.0.44: when 24h/7d/30d all show the same short real history, use a
    // stable density based on the real span. This avoids arbitrary 24h vs 7d vs
    // 30d point counts while preserving first/last/current and important events.
    if(span <= 24*60*60*1000) return Math.min(requested, 600);
    if(span <= 72*60*60*1000) return Math.min(requested, 700);
  }
  return requested;
}
function smartDownsampleLatency(rows, maxPoints=graphLimit(), period=activeHistoryPeriod){
  rows = normalizeLatencyHistoryRows(rows || []).filter(r=>Number.isFinite(rowTimeMs(r)));
  maxPoints = Math.max(8, Number(maxPoints)||graphLimit());
  maxPoints = effectiveHistoryPointLimit(rows, maxPoints, period);
  if(rows.length <= maxPoints) return rows;
  const selected = new Map();
  const add = (r)=>{ if(!r) return; const t=rowTimeMs(r); if(Number.isFinite(t)) selected.set(String(t), r); };
  add(rows[0]); add(rows[rows.length-1]);

  // v10.0.43: preserve the whole temporal range. Bucket by real time, not by
  // array tail. Each bucket keeps first/last plus important events and extrema,
  // then a final uniform time pass caps the rendered points without using slice(-N).
  const start = rowTimeMs(rows[0]);
  const end = rowTimeMs(rows[rows.length-1]);
  const span = Math.max(1, end-start);
  const actualSpanHours = span / 3600000;
  const requestedSpanHours = periodDurationMs(period) / 3600000;
  const availableIsShorter = requestedSpanHours >= 24 && actualSpanHours < Math.min(36, requestedSpanHours * .20);
  const bucketDivisor = availableIsShorter ? 2.2 : 4;
  const bucketTarget = Math.max(16, Math.floor(maxPoints/bucketDivisor));
  const buckets = Array.from({length:bucketTarget}, ()=>[]);
  rows.forEach(r=>{
    const idx = Math.max(0, Math.min(bucketTarget-1, Math.floor(((rowTimeMs(r)-start)/span)*bucketTarget)));
    buckets[idx].push(r);
  });
  buckets.forEach(bucket=>{
    if(!bucket.length) return;
    add(bucket[0]); add(bucket[bucket.length-1]);
    let min=null, max=null, problem=null;
    bucket.forEach(r=>{
      if(!problem && (isProblemStatus(r.status)||Number(r.timeoutCount||0)>0||Number(r.dnsErrorCount||0)>0||Number(r.lossPercent||0)>=Number(settings.lossThreshold||20))) problem=r;
      const v=latencyRowValue(r);
      if(v>0){
        if(!min || v < latencyRowValue(min)) min=r;
        if(!max || v > latencyRowValue(max)) max=r;
      }
    });
    add(problem); add(min); add(max);
  });
  let out = Array.from(selected.values()).sort((a,b)=>rowTimeMs(a)-rowTimeMs(b));
  if(out.length <= maxPoints) return out;

  const mustKeep = new Map();
  add(rows[0]); add(rows[rows.length-1]);
  out.forEach(r=>{
    if(isProblemStatus(r.status)||Number(r.timeoutCount||0)>0||Number(r.dnsErrorCount||0)>0||Number(r.lossPercent||0)>=Number(settings.lossThreshold||20)) mustKeep.set(String(rowTimeMs(r)), r);
  });
  mustKeep.set(String(rowTimeMs(rows[0])), rows[0]);
  mustKeep.set(String(rowTimeMs(rows[rows.length-1])), rows[rows.length-1]);
  const keepBudget = Math.min(Math.floor(maxPoints*.35), mustKeep.size);
  const important = Array.from(mustKeep.values()).sort((a,b)=>rowTimeMs(a)-rowTimeMs(b));
  const sampledImportant = important.length > keepBudget && keepBudget > 2 ? uniformPickByTime(important, keepBudget) : important;
  const result = new Map(sampledImportant.map(r=>[String(rowTimeMs(r)), r]));
  const remainingBudget = Math.max(2, maxPoints - result.size);
  uniformPickByTime(out, remainingBudget).forEach(r=>result.set(String(rowTimeMs(r)), r));
  result.set(String(rowTimeMs(rows[0])), rows[0]);
  result.set(String(rowTimeMs(rows[rows.length-1])), rows[rows.length-1]);
  return Array.from(result.values()).sort((a,b)=>rowTimeMs(a)-rowTimeMs(b));
}
function uniformPickByTime(rows=[], limit=300){
  rows = (rows||[]).filter(r=>Number.isFinite(rowTimeMs(r))).sort((a,b)=>rowTimeMs(a)-rowTimeMs(b));
  limit = Math.max(2, Number(limit)||rows.length);
  if(rows.length <= limit) return rows;
  const out=[]; const used=new Set();
  const addIdx=(idx)=>{ idx=Math.max(0, Math.min(rows.length-1, Math.round(idx))); if(!used.has(idx)){ used.add(idx); out.push(rows[idx]); } };
  addIdx(0); addIdx(rows.length-1);
  for(let i=1;i<limit-1;i++) addIdx(i*(rows.length-1)/(limit-1));
  return out.sort((a,b)=>rowTimeMs(a)-rowTimeMs(b));
}
function normalizeChartPoints(points=[]){
  const seen = new Set();
  const out = [];
  (points||[]).forEach((p, index)=>{
    if(!p || !p.row) return;
    const rawTime = p.x || p.row.start || p.row.end || '';
    const t = rawTime ? new Date(rawTime).getTime() : NaN;
    const key = Number.isFinite(t) ? String(t) : `idx-${index}`;
    if(seen.has(key)) return;
    seen.add(key);
    const valid = rowHasValidLatency(p.row);
    const y = valid ? latencyRowValue(p.row) : null;
    out.push({...p, x:rawTime, y});
  });
  return out.sort((a,b)=>new Date(a.x||a.row?.start||a.row?.end||0)-new Date(b.x||b.row?.start||b.row?.end||0));
}

function isAndroidMonitorLandscapeV1094(){
  try{
    if(!isAndroidLikeClient()) return false;
    const de=document.documentElement || {};
    const w=Math.max(1, Number(de.clientWidth||window.innerWidth||0));
    const h=Math.max(1, Number(de.clientHeight||window.innerHeight||0));
    const cssLandscape=!!(window.matchMedia && window.matchMedia('(orientation: landscape)').matches);
    // v10.0.94: screen.orientation is intentionally not authoritative. On
    // Android it can lag behind the layout viewport during rotation and was
    // able to keep the chart in its old portrait width across all browsers.
    return cssLandscape || w>h;
  }catch(_e){ return false; }
}
function resetAndroidMonitorCanvasWidthLockV1094(canvas){
  try{
    if(!canvas) return;
    // Remove every legacy pixel/max-width lock before asking layout for the
    // real width. Inline !important beats stylesheet !important, so merely
    // adding more CSS cannot fix a stale portrait pixel width.
    ['width','inline-size','max-width','min-width'].forEach(k=>canvas.style.removeProperty(k));
    canvas.style.setProperty('display','block','important');
    canvas.style.setProperty('width','100%','important');
    canvas.style.setProperty('inline-size','100%','important');
    canvas.style.setProperty('max-width','100%','important');
    canvas.style.setProperty('min-width','0','important');
  }catch(_e){}
}
function androidMonitorLandscapeContentWidthV1094(canvas){
  try{
    if(!canvas || !isAndroidMonitorLandscapeV1094()) return 0;
    const shell=canvas.closest('.pro-latency-chart') || canvas.parentElement;
    if(!shell) return 0;
    resetAndroidMonitorCanvasWidthLockV1094(canvas);
    const cs=getComputedStyle(shell);
    const pad=(parseFloat(cs.paddingLeft)||0)+(parseFloat(cs.paddingRight)||0);
    // clientWidth is the layout engine's final border-box width and therefore
    // survives browser-specific visualViewport / toolbar timing differences.
    const width=Math.max(0, Number(shell.clientWidth||shell.getBoundingClientRect().width||0)-pad);
    return Number.isFinite(width)&&width>8?Math.floor(width):0;
  }catch(_e){ return 0; }
}
function syncAndroidMonitorLandscapeGeometryV1094(){
  try{
    if(!isAndroidMonitorLandscapeV1094()) return 0;
    const canvas=document.querySelector('#detailMetricChart');
    const shell=canvas?.closest('.pro-latency-chart');
    if(!canvas||!shell) return 0;
    resetAndroidMonitorCanvasWidthLockV1094(canvas);
    shell.style.setProperty('width','100%','important');
    shell.style.setProperty('inline-size','100%','important');
    shell.style.setProperty('max-width','100%','important');
    shell.style.setProperty('min-width','0','important');
    shell.style.setProperty('max-height','none','important');
    shell.style.setProperty('height','auto','important');
    shell.style.setProperty('overflow','visible','important');
    shell.style.setProperty('contain','none','important');
    return androidMonitorLandscapeContentWidthV1094(canvas);
  }catch(_e){ return 0; }
}
function initAndroidMonitorLandscapeResizeObserverV1094(){
  try{
    if(androidMonitorLandscapeObserverV1092 || typeof ResizeObserver !== 'function') return;
    const shell=document.querySelector('#view-latency .pro-latency-chart');
    if(!shell) return;
    androidMonitorLandscapeObservedWidthV1092 = 0;
    androidMonitorLandscapeObserverV1092 = new ResizeObserver(entries=>{
      if(!isAndroidMonitorLandscapeV1094()) return;
      const canvas=document.querySelector('#detailMetricChart');
      const width=syncAndroidMonitorLandscapeGeometryV1094() || androidMonitorLandscapeContentWidthV1094(canvas);
      if(width <= 8 || Math.abs(width-androidMonitorLandscapeObservedWidthV1092) < 2) return;
      androidMonitorLandscapeObservedWidthV1092 = width;
      clearTimeout(androidMonitorLandscapeObserverTimerV1092);
      androidMonitorLandscapeObserverTimerV1092=setTimeout(()=>{
        androidMonitorLandscapeObserverTimerV1092=null;
        if(currentView!=='latency') return;
        requestAnimationFrame(()=>requestAnimationFrame(()=>{
          resetAndroidMonitorCanvasWidthLockV1094(canvas);
          if(lastHistoryRows && lastHistoryRows.length) drawHistoryCharts(lastHistoryRows,lastHistorySnapshot,lastHistoryWindow);
          else if(selectedMonitor) renderHistoricalMonitor(selectedMonitor,false);
        }));
      },48);
    });
    [shell,shell.closest('.latency-chart-panel'),shell.closest('.latency-single-page-panel'),shell.closest('.latency-detail-pane')].filter(Boolean).forEach(el=>androidMonitorLandscapeObserverV1092.observe(el));
  }catch(e){ console.warn('Android Monitor landscape ResizeObserver init failed',e); }
}
function scheduleAndroidMonitorLandscapeResyncV1094(reason='layout'){
  if(!isAndroidLikeClient()) return;
  [0,60,140,260,480,820].forEach(ms=>setTimeout(()=>{
    try{
      if(!isAndroidMonitorLandscapeV1094()) return;
      const width=syncAndroidMonitorLandscapeGeometryV1094();
      if(width<=8 || currentView!=='latency') return;
      if(lastHistoryRows?.length) drawHistoryCharts(lastHistoryRows,lastHistorySnapshot,lastHistoryWindow);
      else if(selectedMonitor) renderHistoricalMonitor(selectedMonitor,false);
    }catch(e){ console.warn('Android Monitor resync failed', reason, e); }
  },ms));
}

/* Phase 7 — per-target RTT reference, chart only. No raw samples retained. */
const signalRttPrefix='nocSignalRttBaselineV1:';
const signalRttMaxEntries=4096;
const signalRttSession=new Map();
function signalRttMode(){try{return localStorage.getItem('nocSignalRttMode')==='fixed'?'fixed':'adaptive';}catch(_e){return 'adaptive';}}
function signalRttPositive(v,fallback=150){const n=Number(v);return Number.isFinite(n)&&n>0?n:fallback;}
function signalRttAbsolute(snap={},globalValue=150){
  const global=signalRttPositive(globalValue),target=signalRttPositive(snap?.highLatencyMs,150);
  // Respect an explicitly non-default limit, including a stricter per-target limit.
  const custom=global!==150||target!==150;
  const warn=global!==150&&target!==150?Math.min(global,target):target!==150?target:global;
  return {warn,crit:Math.max(warn*1.8,250),custom,mode:'fixed'};
}
function signalRttKey(id,snap){return id&&snap?.id===id?signalRttPrefix+encodeURIComponent(id)+':'+encodeURIComponent(String(snap.host||''))+':'+encodeURIComponent(String(snap.mode||'auto')):'';}
function signalRttQuantile(values,q){const a=values.slice().sort((x,y)=>x-y),i=(a.length-1)*q,j=Math.floor(i);return a[j]+(a[Math.min(j+1,a.length-1)]-a[j])*(i-j);}
function signalRttLearn(rows,intervalSec){
  // Learn from the first contiguous block only, not a moving average or the latest plateau.
  // Require 20 replies, 12 clean intervals, 5 minutes, and >=90% clean rows.
  // One isolated failure may be ignored; never skip a failed run to learn a later plateau.
  const expected=Math.max(1000,signalRttPositive(intervalSec,30)*1000),values=[];let first=NaN,lastEnd=NaN,previousDuration=0,replies=0,seen=0,bad=0,previousBad=false;
  for(const r of rows.slice(0,512)){
    const at=masterTime(r.firstSampleAt||r.bucketStart||r.start),end=masterTime(r.lastSampleAt||r.bucketEnd||r.end||r.start),duration=Math.max(0,end-at);
    if(!Number.isFinite(at)||!Number.isFinite(end)||end<at)return null;
    if(Number.isFinite(lastEnd)&&(end<=lastEnd||at-lastEnd>Math.max(expected*3,previousDuration*2,duration*2)))return null;
    if(!Number.isFinite(first))first=at;
    lastEnd=end;previousDuration=duration;seen++;
    const received=Number(r.received),sent=Number(r.sent),loss=Number(r.lossPercent||0);
    const failures=['bucketDownCount','bucketTimeoutCount','timeoutCount','timeoutAfterSend','bucketDnsErrorCount','dnsErrorCount','missingCount','bucketGapCount','noSampleCount','schedulerSkipCount','backpressureSkipCount','backpressureSkip','expiredBeforeSend'];
    const clean=rowHasValidLatency(r)&&!r.liveCurrentOverlay&&!isProblemStatus(r.status)&&Number.isFinite(received)&&received>0&&Number.isFinite(sent)&&sent===received&&Number.isFinite(loss)&&loss===0&&!failures.some(k=>Number(r[k]||0)>0);
    if(!clean){if(previousBad||++bad>2)return null;previousBad=true;continue;}
    previousBad=false;replies+=received;values.push(latencyRowValue(r));
    if(values.length>=12&&replies>=20&&end-first>=300000){
      const median=signalRttQuantile(values,.5),mad=signalRttQuantile(values.map(v=>Math.abs(v-median)),.5),spread=signalRttQuantile(values,.9)-signalRttQuantile(values,.1);
      if(bad/seen>.10||!Number.isFinite(median)||median<0||spread>Math.max(12,median*.12))return null;
      return {median,mad,from:first,to:end,rows:values.length,replies};
    }
  }
  return null;
}
function signalRttValidRef(r){return !!r&&Number.isFinite(r.median)&&r.median>=0&&Number.isFinite(r.mad)&&r.mad>=0&&Number.isFinite(r.from)&&Number.isFinite(r.to)&&r.to-r.from>=300000&&Number.isInteger(r.rows)&&r.rows>=12&&Number.isFinite(r.replies)&&r.replies>=20;}
function signalRttRead(key){
  if(!key)return null;
  try{const raw=localStorage.getItem(key);if(raw){const r=JSON.parse(raw);if(signalRttValidRef(r))return r;}}catch(_e){}
  return signalRttSession.get(key)||null;
}
function signalRttStore(key,ref){
  if(!key||!signalRttValidRef(ref))return false;
  // Frozen baseline: never overwrite automatically, even after a sustained change.
  if(signalRttRead(key))return false;
  try{
    let n=0;for(let i=0;i<localStorage.length;i++)if(String(localStorage.key(i)).startsWith(signalRttPrefix))n++;
    if(n>=signalRttMaxEntries)return false;
    localStorage.setItem(key,JSON.stringify(ref));return true;
  }catch(_e){if(signalRttSession.size>=signalRttMaxEntries)return false;signalRttSession.set(key,ref);return true;}
}
function signalRttThresholds(rows,id,snap,globalValue,intervalSec,mode=signalRttMode()){
  const fixed=signalRttAbsolute(snap,globalValue);
  if(mode==='fixed'||fixed.custom)return fixed;
  const key=signalRttKey(id,snap);
  if(!key)return {...fixed,mode:'pending'};
  let ref=signalRttRead(key);
  if(!ref){const learned=signalRttLearn(rows.filter(r=>!r.liveCurrentOverlay),intervalSec);if(learned){signalRttStore(key,learned);ref=signalRttRead(key);}}
  if(!ref)return {...fixed,mode:'pending'};
  const {median,mad}=ref;
  // Robust absolute + relative margins; ceil so label and actual boundary agree.
  const warn=Math.ceil(median+Math.max(12,median*.12,4*mad));
  const crit=Math.max(warn+1,Math.ceil(median+Math.max(35,median*.30,8*mad)));
  return {mode:'adaptive',warn,crit,baseline:median,ref};
}
function signalRttResetSelected(){
  const snap=(monitors||[]).find(m=>m.id===selectedMonitor)||lastHistorySnapshot;
  const key=signalRttKey(selectedMonitor,snap);if(!key){toast('Seleziona prima una destinazione.');return;}
  if(!confirm('Ricalibrare la baseline RTT della destinazione selezionata? Non viene cancellato alcuno storico.'))return;
  try{localStorage.removeItem(key);}catch(_e){}signalRttSession.delete(key);signalPollSignature=null;
  toast('Baseline RTT rimossa. Verrà ricalcolata alla prossima visualizzazione del grafico.');
  if(currentView==='latency')drawHistoryCharts(lastHistoryRows,lastHistorySnapshot,lastHistoryWindow);
}
function signalRttLabel(r){
  const en=settings.language==='en';
  if(r.mode==='adaptive')return (en?'RTT baseline: ':'Baseline RTT: ')+ms(r.baseline);
  if(r.mode==='pending')return en?'RTT baseline: learning · fixed limits':'Baseline RTT: apprendimento · soglie fisse';
  return en?'Fixed RTT limits':'Soglie RTT fisse';
}

/* Atlas Signal Master unico — live adapter; no generated data. */
function masterTime(v){if(v===null||v===undefined||v==='')return NaN;const n=typeof v==='number'?v:Date.parse(v);return Number.isFinite(n)&&n>0?n:NaN;}
function masterPeakTime(r){const t=masterTime(r?.maxLatencyAt);if(Number.isFinite(t))return t;const a=masterTime(r?.start),b=masterTime(r?.end);return !r?.bucketSummary&&a===b?a:undefined;}
function masterEventTime(r,key){const t=masterTime(r?.[key]);if(Number.isFinite(t))return t;const a=masterTime(r?.start),b=masterTime(r?.end);const count=key==='firstTimeoutAt'?Number(r?.timeoutCount||r?.timeoutAfterSend||0):Number(r?.dnsErrorCount||0);return count&&!r?.bucketSummary&&a===b?a:NaN;}
function precisionPreferences(){if(typeof bulkScreenshotVariant!=='undefined' && bulkScreenshotVariant)return {full:bulkScreenshotVariant.full,fill:bulkScreenshotVariant.fill};return {full:localStorage.getItem('nocPrecisionFull')==='1'||chartYAxisMode()==='thresholds',fill:localStorage.getItem('nocMasterFill')!=='0'};}
function masterInterval(r){return [masterTime(r.bucketStart||r.start),masterTime(r.bucketEnd||r.end)];}

function precisionRows(rows,limit){
  const src=normalizeLatencyHistoryRows(rows||[]).filter(r=>Number.isFinite(rowTimeMs(r)));
  if(src.length<=limit)return src;
  const start=masterInterval(src[0])[0]||rowTimeMs(src[0]),end=Math.max(rowTimeMs(src.at(-1)),masterInterval(src.at(-1))[1]||0),span=Math.max(1,end-start),n=Math.max(2,limit),step=span/n;
  const groups=Array.from({length:n},()=>[]);for(const r of src)groups[Math.min(n-1,Math.floor((rowTimeMs(r)-start)/step))].push(r);
  return groups.filter(g=>g.length).map(g=>{
    const a=masterInterval(g[0])[0]||rowTimeMs(g[0]);
    const b=Math.max(...g.map(r=>masterInterval(r)[1]||rowTimeMs(r)));
    // Never claim that a complete server-side bucket is split at an arbitrary pixel boundary.
    return makeBucketSummaryRow(g,a,Math.max(a,b));
  });
}
// Live updates are driven exclusively by changed API samples, never an animation clock.
let signalPrepared=null, signalPollSignature=null;
function signalText(id,value){const e=$('#'+id);if(e&&e.textContent!==value)e.textContent=value;}
function signalHistorySignature(id,period,rows,snap,win){
  // Compare the actual rendered payload, including corrections to older buckets.
  // A changing serverTime or unrelated dashboard fields must not redraw the chart.
  return JSON.stringify([id,period,rows,currentSnapshotHistoryRow(snap||{},win||{}),win?.maxLatencyExactMs??win?.maxLatencyMs??null,signalRttMode(),settings.highLatencyMs,snap?.highLatencyMs,snap?.host,snap?.mode]);
}
function drawPrecisionChart(canvas,rows,period,win={},snap={}){
  if(!canvas)return;
  const opts=precisionPreferences(),p=chartPalette(),dark=document.body.classList.contains('theme-dark')||document.body.classList.contains('theme-hybrid')||!document.body.classList.contains('theme-light');
  const pal=dark?{text:'#e6edf7',muted:'#aebbd0',line:'#38bdf8',grid:'rgba(119,155,190,.16)',axis:'#50647a',inset:'#101b28',warn:'#f6b54b',crit:'#ff6b6b',dns:'#a78bfa',green:'#35d07f',band:'rgba(56,189,248,.18)'}:{text:'#172b40',muted:'#455d73',line:'#0075ad',grid:'rgba(65,97,128,.15)',axis:'#8197ac',inset:'#f1f6fa',warn:'#986000',crit:'#bd2639',dns:'#6945b3',green:'#137a48',band:'rgba(0,117,173,.17)'};
  const prepare=el=>{if(!el)return null;const r=el.getBoundingClientRect(),w=r.width,h=r.height;if(w<10||h<10)return null;const d=Math.min(devicePixelRatio||1,2,Math.sqrt(2600000/(w*h)));const W=Math.round(w*d),H=Math.round(h*d);if(el.width!==W)el.width=W;if(el.height!==H)el.height=H;const c=el.getContext('2d');c.setTransform(W/w,0,0,H/h,0,0);c.clearRect(0,0,w,h);return {c,w,h};};
  cleanCanvasState(canvas);const a=prepare(canvas);if(!a)return;const {c,w,h}=a;
  const budget=Math.max(60,Math.floor((w-65)/1.65));
  if(!signalPrepared||signalPrepared.rows!==rows||signalPrepared.budget!==budget){const sorted=normalizeLatencyHistoryRows(rows||[]);signalPrepared={rows,budget,sorted,visible:precisionRows(sorted,budget)};}
  const {sorted,visible}=signalPrepared;
  const custom=parsePrecisionRange(period),first=sorted[0],last=sorted.at(-1);let start=first?(masterTime(first.firstSampleAt)||rowTimeMs(first)):Date.now()-periodDurationMs(period),end=last?(masterTime(last.lastSampleAt)||Math.max(rowTimeMs(last),Date.parse(last.end)||0)):Date.now();if(custom){start=custom[0];end=custom[1]}if(end<=start)end=start+Math.max(30000,selectedMonitorIntervalSec()*1000);
  const dataEnd=end;
  const valid=r=>rowHasValidLatency(r),vals=visible.filter(valid),means=vals.map(latencyRowValue).sort((a,b)=>a-b),max=Math.max(Number(win.maxLatencyExactMs||win.maxLatencyMs||0),...vals.map(latencyRowMax),0),rtt=signalRttThresholds(sorted,selectedMonitor,snap,settings.highLatencyMs,selectedMonitorIntervalSec()),{warn,crit}=rtt;
  const nice=n=>{const z=Math.max(n,.1),q=10**Math.floor(Math.log10(z));return ([1,2,4,5,8,10].find(k=>k>=z/q)||10)*q};
  const zoom=Math.max(10,nice((means[Math.floor((means.length-1)*.95)]||5)*2)),full=nice(Math.max(max,crit,5)*1.05),ymax=opts.full?full:zoom;
  const small=w<480,L=small?37:49,R=small?12:18,T=29,D=49,PW=Math.max(1,w-L-R),PH=Math.max(1,h-T-D),bt=T+PH;
  const timeOf=r=>{if(r.bucketSummary)return rowTimeMs(r);const a=masterTime(r.firstSampleAt||r.start),b=masterTime(r.lastSampleAt||r.end);return Number.isFinite(a)&&Number.isFinite(b)?(a+b)/2:rowTimeMs(r)},x=t=>L+(t-start)/(end-start)*PW,y=z=>bt-z/ymax*PH,yc=z=>y(Math.min(ymax,Math.max(0,z)));
  const line=(ctx,x,y,X,Y,col,width=1,dash=[])=>{ctx.beginPath();ctx.setLineDash(dash);ctx.strokeStyle=col;ctx.lineWidth=width;ctx.moveTo(x,y);ctx.lineTo(X,Y);ctx.stroke();ctx.setLineDash([])};
  const text=(ctx,str,x,y,col,size=11,align='left',weight=500)=>{ctx.font=`${weight} ${size}px system-ui`;ctx.fillStyle=col;ctx.textAlign=align;ctx.textBaseline='middle';ctx.fillText(str,x,y)};
  const tri=(ctx,x,y,col)=>{ctx.beginPath();ctx.moveTo(x,y);ctx.lineTo(x-3.5,y+6);ctx.lineTo(x+3.5,y+6);ctx.closePath();ctx.fillStyle=col;ctx.fill()};
  const startOf=r=>Date.parse(r.bucketStart||r.start)||timeOf(r),endOf=r=>Date.parse(r.bucketEnd||r.end)||timeOf(r),gap=r=>Number(r.missingCount||r.bucketGapCount||r.noSampleCount||r.schedulerSkipCount||r.backpressureSkipCount||r.expiredBeforeSend||0)>0,timeout=r=>Number(r.bucketTimeoutCount||r.timeoutCount||r.timeoutAfterSend||0),dns=r=>Number(r.bucketDnsErrorCount||r.dnsErrorCount||0);
  const stamp=t=>new Date(t).toLocaleString(settings.language==='en'?'en-US':'it-IT',{hour:'2-digit',minute:'2-digit',day:'2-digit',month:'2-digit'});
  lastChartGeometry={padL:L,padR:R,plotW:PW,domain:{min:start,max:end},period,monitorId:selectedMonitor,top:T,bottom:bt,ymax,dataEnd,rttThresholds:rtt,aggregated:visible.some(r=>r.bucketSummary||masterTime(r.end)>masterTime(r.start)||Number(r.received)>1),peakMarkers:[]};lastChartPoints=visible.map(r=>({x:r.start,y:valid(r)?latencyRowValue(r):null,row:r}));
  c.fillStyle=pal.inset;c.fillRect(L,T,PW,PH);
  const axisBase=10**Math.floor(Math.log10(ymax/5)),axisStep=[1,2,5,10].find(v=>v*axisBase>=ymax/5)*axisBase,axisTicks=Array.from({length:Math.floor(ymax/axisStep)+1},(_,i)=>i*axisStep);if(axisTicks.at(-1)<ymax)axisTicks.push(ymax);for(const k of axisTicks){line(c,L,y(k),w-R,y(k),pal.grid);text(c,Number(k.toFixed(2)).toLocaleString('it-IT'),L-8,y(k),pal.muted,small?10:11,'right')}
  const desired=(end-start)/Math.max(2,Math.floor(PW/95)),ticks=[1,2,5,10,15,30,60,120,180,360,720,1440,2880,4320,7200,10080].map(m=>m*60000),tick=ticks.find(z=>z>=desired)||ticks.at(-1);let prevX=-999;for(let t=Math.ceil(start/tick)*tick;t<=end;t+=tick){const xx=x(t);if(xx<L+20||xx>w-R-20||xx-prevX<66)continue;prevX=xx;line(c,xx,T,xx,bt,pal.grid);let d=new Date(t);if(tick>=86400000){text(c,`${d.getDate()}/${d.getMonth()+1}`,xx,bt+25,pal.muted,11,'center')}else{text(c,d.toLocaleTimeString('it-IT',{hour:'2-digit',minute:'2-digit'}),xx,bt+23,pal.muted,10,'center');text(c,`${d.getDate()}/${d.getMonth()+1}`,xx,bt+35,pal.muted,10,'center')}}
  line(c,L,T,L,bt,pal.axis);line(c,L,bt,w-R,bt,pal.axis);text(c,'ms',L-7,T-15,pal.muted,10,'right');
  if(opts.full){for(const [z,col] of [[warn,pal.warn],[crit,pal.crit]]){line(c,L,y(z),w-R,y(z),col,1,[5,5]);text(c,`${Number(z.toFixed(2))} ms`,w-R-4,Math.max(T+8,y(z)-8),col,10,'right')}}else {const label=z=>`${Number(z.toFixed(2))}${z>ymax?'↑':''}`;text(c,small?`Soglie ${label(warn)} / ${label(crit)} ms`:`Warning ${label(warn)} ms · Critical ${label(crit)} ms`,L+3,T-15,pal.warn,small?10:11); }
  c.save();c.beginPath();c.rect(L,T,PW,PH);c.clip();
  const expected=Math.max(selectedMonitorIntervalSec()*1000,1000);let prev=null,run=[],runs=[],missing=[];
  const peakColor=z=>z>=crit?pal.crit:z>=warn?pal.warn:pal.line;
  const timeoutCount=r=>Number(r.bucketTimeoutCount??r.timeoutCount??r.timeoutAfterSend??0),dnsCount=r=>Number(r.bucketDnsErrorCount??r.dnsErrorCount??0);
  function flush(){if(run.length)runs.push(run);run=[];}
  // The backend may already return aggregates. Never join through a bucket with failures,
  // and do not claim exact within-bucket event positions not supplied by the backend.
  for(const r of visible){const xx=x(timeOf(r)),lo=latencyRowMin(r),hi=latencyRowMax(r),v=latencyRowValue(r),validRow=valid(r);
    if(prev&&startOf(r)-endOf(prev)>expected*2){missing.push([endOf(prev),startOf(r)]);flush();}
    if(!validRow||gap(r)||timeoutCount(r)||dnsCount(r)||prev&&(gap(prev)||timeoutCount(prev)||dnsCount(prev)))flush();
    if(gap(r)&&!validRow){missing.push([startOf(r),Math.max(startOf(r)+expected,endOf(r))]);}
    if(validRow){if(hi>lo){c.globalAlpha=.34;line(c,xx,yc(lo),xx,yc(hi),peakColor(hi),1);c.globalAlpha=1;}run.push(r);if(gap(r)||timeoutCount(r)||dnsCount(r))flush();}else flush();prev=r;
  }flush();
  for(const [a,b] of missing){c.fillStyle=pal.muted;c.globalAlpha=.095;c.fillRect(x(a),T,Math.max(1,x(Math.min(b,end))-x(a)),PH);c.globalAlpha=1;}
  for(const g of runs){if(opts.fill&&g.length>1){c.beginPath();c.moveTo(x(timeOf(g[0])),bt);g.forEach(r=>c.lineTo(x(timeOf(r)),yc(latencyRowValue(r))));c.lineTo(x(timeOf(g.at(-1))),bt);c.closePath();const grad=c.createLinearGradient(0,T,0,bt);grad.addColorStop(0,dark?'rgba(56,189,248,.15)':'rgba(0,117,173,.11)');grad.addColorStop(1,dark?'rgba(56,189,248,.025)':'rgba(0,117,173,.025)');c.fillStyle=grad;c.fill();}
    if(g.length>1){c.beginPath();g.forEach((r,i)=>i?c.lineTo(x(timeOf(r)),yc(latencyRowValue(r))):c.moveTo(x(timeOf(r)),yc(latencyRowValue(r))));c.strokeStyle=pal.line;c.lineWidth=1.75;c.lineJoin='round';c.stroke();}else{c.beginPath();c.arc(x(timeOf(g[0])),yc(latencyRowValue(g[0])),1.6,0,Math.PI*2);c.fillStyle=pal.line;c.fill();}}
  for(const r of vals){const hi=latencyRowMax(r),at=masterPeakTime(r),xx=x(Number.isFinite(at)?at:timeOf(r));if(hi>ymax)tri(c,xx,T+1,peakColor(hi));else if(hi>=warn){c.fillStyle=peakColor(hi);c.beginPath();c.arc(xx,y(hi),2.6,0,Math.PI*2);c.fill();}if((hi>ymax||hi>=warn)&&xx>=L&&xx<=w-R)lastChartGeometry.peakMarkers.push({x:xx,y:hi>ymax?T+4:y(hi),value:hi,at,row:r});}c.restore();
  const drawn=new Set();for(const r of sorted){for(const [key,n,dy,col] of [['firstTimeoutAt',timeoutCount(r),2,pal.crit],['firstDnsAt',dnsCount(r),8,pal.dns]]){if(!n)continue;const at=masterEventTime(r,key),xx=Math.round(x(Number.isFinite(at)?at:timeOf(r))),k=key+xx;if(xx<L||xx>w-R||drawn.has(k))continue;drawn.add(k);line(c,xx,bt+dy,xx,bt+dy+5,col,1.5);}if(gap(r))line(c,x(startOf(r)),bt+14,Math.max(x(startOf(r))+1,x(Math.min(end,endOf(r)))),bt+14,pal.muted,2);}
  for(const [a,b] of missing)line(c,x(a),bt+14,Math.max(x(a)+1,x(Math.min(end,b))),bt+14,pal.muted,2);
  const latest=sorted.findLast(valid);if(latest){const exact=masterTime(latest.lastValidAt),lastAt=masterTime(last.lastSampleAt||last.start),known=Number.isFinite(exact),raw=masterTime(latest.start)===masterTime(latest.end)&&!latest.bucketSummary,value=known?Number(latest.lastValidLatencyExactMs??latencyRowValue(latest)):latencyRowValue(latest),current=known?exact===lastAt:raw&&latest===last;const xx=x(known?exact:timeOf(latest)),yy=yc(value);if(xx>=L&&xx<=w-R){c.beginPath();c.arc(xx,yy,3.7,0,Math.PI*2);c.fillStyle=current?(value>=warn?peakColor(value):pal.green):pal.muted;c.fill();text(c,ms(value)+(current?'':known||raw?' · ultimo valido':' · media ultimo intervallo'),Math.min(w-R-7,xx-8),Math.max(T+12,yy-12),pal.text,11,'right',700);}}else text(c,'Nessun RTT valido nel periodo',L+PW/2,T+PH/2,pal.muted,small?11:14,'center',650);
  const count=visible.filter(r=>valid(r)&&latencyRowMax(r)>ymax).length;signalText('precisionMode',opts.full?'Scala lineare completa':`Scala adattiva · 0–${zoom} ms`);
  signalText('precisionThresholds',signalRttLabel(rtt));
  const rttMeta=$('#precisionThresholds');if(rttMeta)rttMeta.title=`Warning ${Number(warn.toFixed(2))} ms · Critical ${Number(crit.toFixed(2))} ms${rtt.ref?' · '+new Date(rtt.ref.from).toLocaleString()+' → '+new Date(rtt.ref.to).toLocaleString():''}`;
  signalText('precisionPeaks',vals.length?(count?`↑ ${count} intervalli fuori scala · max ${ms(max)}`:`Max ${ms(max)}`):'Nessun RTT valido');
  signalText('precisionScale',opts.full?'Scala adattiva':'Scala completa');$('#precisionScale').setAttribute('aria-pressed',String(opts.full));
  signalText('masterFill',opts.fill?'Area: ON':'Area: OFF');$('#masterFill').setAttribute('aria-pressed',String(opts.fill));
  // Hover the exact rendered bucket; raw timing is retained on single probes and peak markers.
  if(!signalPrepared.points)signalPrepared.points=visible.map(r=>({x:timeOf(r),y:valid(r)?latencyRowValue(r):null,row:r}));lastChartPoints=signalPrepared.points;
  return visible;
}
function parsePrecisionRange(p){const m=/^custom-(\d{10})-(\d{10})$/.exec(String(p));if(!m)return null;const a=+m[1]*1000,b=+m[2]*1000;return b>a&&b-a<=30*86400000&&b<=Date.now()+60000?[a,b]:null;}
function precisionCustomToken(a,b){const x=Date.parse(a),y=Date.parse(b);const p=`custom-${Math.floor(x/1000)}-${Math.floor(y/1000)}`;return parsePrecisionRange(p)?p:null;}
function setPrecisionPeriod(p){const el=$('#historyPeriod');if(!el)return;if(parsePrecisionRange(p)){let opt=el.querySelector('option[data-precision-custom]');if(!opt){opt=document.createElement('option');opt.dataset.precisionCustom='1';el.append(opt)}opt.value=p;opt.textContent='Personalizzato · '+periodLabel(p);}el.value=p;}
function wirePrecision(){const redraw=()=>drawHistoryCharts(lastHistoryRows,lastHistorySnapshot,lastHistoryWindow);$('#precisionScale').onclick=()=>{localStorage.setItem('nocPrecisionFull',precisionPreferences().full?'0':'1');if(chartYAxisMode()==='thresholds'){settings.chartYAxisMode='auto';$('#chartYAxisMode').value='auto'}redraw()};$('#masterFill').onclick=()=>{localStorage.setItem('nocMasterFill',precisionPreferences().fill?'0':'1');redraw()};let anchor=null,dialog=null;const focus=on=>{const panel=$('#detailMetricChart').closest('.chart-shell');if(on){if(dialog?.open)return;anchor=document.createComment('master-chart-anchor');panel.before(anchor);dialog=document.createElement('dialog');dialog.className='master-focus-dialog';dialog.setAttribute('aria-label','Grafico NOC Atlas in modalità Focus');anchor.parentNode.insertBefore(dialog,anchor.nextSibling);dialog.appendChild(panel);dialog.addEventListener('cancel',e=>{e.preventDefault();focus(false)});dialog.showModal();}else{if(!dialog)return;hideChartTooltip();const tip=$('#chartTooltip');if(tip&&dialog.contains(tip))document.body.appendChild(tip);dialog.close();anchor?.replaceWith(panel);dialog.remove();dialog=null;anchor=null;}document.body.classList.toggle('master-chart-focus',on);$('#masterFocus').textContent=on?'Esci focus':'Focus';$('#masterFocus').setAttribute('aria-pressed',String(on));requestAnimationFrame(redraw)};$('#masterFocus').onclick=()=>focus(!document.body.classList.contains('master-chart-focus'));document.addEventListener('keydown',e=>{if(e.key==='Escape'&&document.body.classList.contains('master-chart-focus')){e.preventDefault();focus(false)}});$('#precisionRangeApply').onclick=()=>{const p=precisionCustomToken($('#precisionFrom').value,$('#precisionTo').value);if(!p){toast('Intervallo non valido: massimo 30 giorni, fine non futura');return;}if(p!==activeHistoryPeriod)signalInvalidateChart();setPrecisionPeriod(p);activeHistoryPeriod=p;saveLatencyViewState();if(selectedMonitor)renderHistoricalMonitor(selectedMonitor,true)};}

function drawMetricChart(canvas, points, opts={}){ safeDrawCanvas(canvas, ()=>{
  cleanCanvasState(canvas);
  const mViewport = mobileViewportMetrics();
  const landscapeChart = document.body.classList.contains('mobile-landscape') || document.body.classList.contains('mobile-landscape-space-optimized');
  const androidLandscapeChartClipFix = document.body.classList.contains('android-phone-landscape') && landscapeChart;
  const androidPhoneFinal = document.body.classList.contains('android-phone');
  const androidTabletFinal = document.body.classList.contains('android-tablet');
  const desktopTallChart = !isMobileViewport() && !landscapeChart && !androidTabletFinal;
  const desktopChartDefaultHeight = desktopTallChart ? (innerHeight >= 900 ? 398 : (innerHeight <= 820 ? 346 : 368)) : 280;
  const desktopChartMaxHeight = desktopTallChart ? (innerHeight >= 900 ? 426 : (innerHeight <= 820 ? 368 : 392)) : 330;
  let chartDefaultHeight = androidLandscapeChartClipFix ? 228 : (landscapeChart ? 168 : (isMobileCompactHeight() ? 210 : (isMobileViewport() ? 300 : desktopChartDefaultHeight)));
  let chartMaxHeight = androidLandscapeChartClipFix ? 265 : (landscapeChart ? 190 : (isMobileCompactHeight() ? 235 : (isMobileViewport() ? 320 : desktopChartMaxHeight)));
  if(androidPhoneFinal){
    if(landscapeChart){
      chartDefaultHeight = Math.max(236, Math.min(284, Math.floor((mViewport.h || innerHeight || 520) * 0.50)));
      chartMaxHeight = Math.max(260, Math.min(310, Math.floor((mViewport.h || innerHeight || 520) * 0.58)));
    }else{
      chartDefaultHeight = Math.max(300, Math.min(340, Math.floor((mViewport.h || innerHeight || 760) * 0.42)));
      chartMaxHeight = Math.max(330, Math.min(372, Math.floor((mViewport.h || innerHeight || 760) * 0.48)));
    }
  }else if(androidTabletFinal){
    if(mViewport.landscape){
      chartDefaultHeight = Math.max(300, Math.min(330, Math.floor((mViewport.h || innerHeight || 700) * 0.48)));
      chartMaxHeight = Math.max(330, Math.min(362, Math.floor((mViewport.h || innerHeight || 700) * 0.54)));
    }else{
      chartDefaultHeight = Math.max(332, Math.min(372, Math.floor((mViewport.h || innerHeight || 980) * 0.36)));
      chartMaxHeight = Math.max(362, Math.min(402, Math.floor((mViewport.h || innerHeight || 980) * 0.41)));
    }
  }
  const strictAndroidLandscapeV1094 = isAndroidMonitorLandscapeV1094();
  if(strictAndroidLandscapeV1094) syncAndroidMonitorLandscapeGeometryV1094();
  const strictAndroidLandscapeWidthV1094 = strictAndroidLandscapeV1094 ? androidMonitorLandscapeContentWidthV1094(canvas) : 0;
  const p=resizeCanvasSafe(canvas,{
    defaultHeight:chartDefaultHeight,
    maxCssHeight:chartMaxHeight,
    maxPixels:2600000,
    maxDpr:1.35,
    widthFromParent: isAndroidLikeClient(),
    cssWidthOverride: strictAndroidLandscapeWidthV1094 || undefined,
    keepCssWidth100: isAndroidLikeClient()
  }); if(!p) return;
  if(isAndroidLikeClient()) resetAndroidMonitorCanvasWidthLockV1094(canvas);
  const {ctx,w,h}=p;
  const cp = chartPalette();
  const vals=normalizeChartPoints(points||[]);
  const periodForChart = opts.period || activeHistoryPeriod || '6h';
  const longRangeSummary = !!opts.longRangeSummary || opts.rendererMode === 'summary' || isLongHistoryPeriod(periodForChart);
  const valid=vals.filter(v=>rowHasValidLatency(v.row) && Number.isFinite(Number(v.y)) && Number(v.y)>0);
  if(!vals.length || !valid.length){
    ctx.clearRect(0,0,w,h);
    ctx.fillStyle=cp.text; ctx.font='13px system-ui';
    ctx.fillText('Nessun dato disponibile per il periodo selezionato', 22, 34);
    return;
  }
  const mobileChartAxis = isMobileViewport();
  const compactMobileAxis = isMobileCompactHeight() || document.body.classList.contains('mobile-landscape');
  // v10.0.95 Android landscape Y-axis gutter fix. The v10.0.94 full-width
  // canvas behaviour stays unchanged; only the internal left gutter is widened
  // enough to keep the vertical title and tick labels in separate columns.
  const androidLandscapeYAxisV1095 = strictAndroidLandscapeV1094;
  const padL = mobileChartAxis ? (androidLandscapeYAxisV1095 ? 68 : (compactMobileAxis ? 50 : 56)) : 62;
  const padR = mobileChartAxis ? (compactMobileAxis ? 16 : 20) : 34;
  const padT = compactMobileAxis ? 24 : 30;
  const domainPreview = buildChartDomain(vals, periodForChart);
  const multiLineAxis = axisTickLines(domainPreview.min, domainPreview, periodForChart).length > 1;
  const padB = mobileChartAxis ? (compactMobileAxis ? (multiLineAxis?52:44) : (multiLineAxis?66:56)) : (multiLineAxis?54:44);
  const plotW=w-padL-padR, plotH=h-padT-padB;
  const latencies=valid.map(v=>Number(v.y)).filter(v=>Number.isFinite(v) && v>0).sort((a,b)=>a-b);
  const warn=Number(opts.warning||settings.highLatencyMs||150);
  const crit=Number(opts.critical||Math.max(warn*1.8,250));
  const scale = buildSmartLatencyScale(latencies, warn, crit);
  const displayMax = scale.max, displayMin = scale.min;
  const range=Math.max(1, displayMax-displayMin);
  const yForRaw=v=>padT + plotH - ((Number(v)-displayMin)/range)*plotH;
  const yFor=v=>padT + plotH - ((Math.max(displayMin, Math.min(displayMax, Number(v)||0))-displayMin)/range)*plotH;
  const domain = domainPreview;
  // v10.0.43: position latency samples by real timestamp, not by array index.
  // This keeps 17h/24h/7d histories aligned with the displayed time range and
  // prevents downsampled data from visually pretending to cover only the tail.
  lastChartGeometry = {padL,padR,plotW,domain,period:periodForChart};
  const xFor=(i)=>{
    const t = pointTimeMs(vals[i]);
    if(Number.isFinite(t) && domain.max>domain.min) return padL + Math.max(0, Math.min(1, (t-domain.min)/(domain.max-domain.min))) * plotW;
    return padL + (vals.length===1?plotW/2:i/(vals.length-1)*plotW);
  };
  const segments=[]; let cur=[]; let lastT=NaN;
  vals.forEach((v,i)=>{
    const validPt=rowHasValidLatency(v.row) && Number.isFinite(Number(v.y)) && Number(v.y)>0;
    const tm=rowTimeMs(v.row);
    const expectedGap = longRangeSummary ? Math.max(rowGapThresholdMs(v.row), ((domain.max-domain.min)/Math.max(8, vals.length-1))*3.2) : rowGapThresholdMs(v.row);
    const tooFar=Number.isFinite(lastT) && Number.isFinite(tm) && (tm-lastT)>expectedGap;
    if(validPt && !tooFar){ cur.push([v,i]); }
    else { if(cur.length) segments.push(cur); cur=[]; if(validPt) cur.push([v,i]); }
    if(Number.isFinite(tm)) lastT=tm;
  });
  if(cur.length) segments.push(cur);

  function eventTypeForRow(r, lat){
    const st=String(r.status||'').toUpperCase();
    if(st.includes('DNS')) return {kind:'dns', color:'#8b5cf6', label:'DNS'};
    if(st.includes('DOWN') || st.includes('TIMEOUT') || Number(r.timeoutCount||0)>0) return {kind:'down', color:'#ef4444', label:'DOWN'};
    if(Number(r.lossPercent||0)>=Number(settings.lossThreshold||20)) return {kind:'loss', color:'#ef4444', label:'LOSS'};
    if(lat>=crit) return {kind:'critical', color:'#ef4444', label:'CRIT'};
    if(lat>=warn || st.includes('HIGH') || st.includes('WARNING')) return {kind:'warn', color:'#f59e0b', label:'WARN'};
    if(st.includes('RECOVERY')) return {kind:'ok', color:'#22c55e', label:'OK'};
    return null;
  }
  function drawRoundedLabel(x,y,text,color){
    const padX=6, bw=Math.max(28, ctx.measureText(text).width + padX*2), bh=18;
    let bx=Math.max(padL+2, Math.min(w-padR-bw-2, x-bw/2));
    let by=Math.max(padT+2, y-bh-10);
    ctx.save();
    ctx.fillStyle='rgba(15,23,42,.88)';
    if(document.body.classList.contains('theme-light')) ctx.fillStyle='rgba(255,255,255,.95)';
    ctx.strokeStyle=color; ctx.lineWidth=1;
    ctx.beginPath(); ctx.roundRect(bx,by,bw,bh,6); ctx.fill(); ctx.stroke();
    ctx.fillStyle=color; ctx.font='10px system-ui'; ctx.textAlign='center';
    ctx.fillText(text,bx+bw/2,by+12); ctx.textAlign='left'; ctx.restore();
  }

  function render(progress=1){
    progress = Math.max(0, Math.min(1, progress));
    const lineProgress = graphMotionMode()==='reduced' ? 1 : progress;
    const fade = graphMotionMode()==='reduced' ? Math.max(.80, progress) : Math.max(.25, progress);
    ctx.clearRect(0,0,w,h);

    // Card background and clean Uptime Kuma-like plot area.
    ctx.save();
    ctx.fillStyle=cssVar('--chart-plot-bg','transparent');
    ctx.fillRect(padL,padT,plotW,plotH);
    ctx.restore();

    ctx.lineWidth=1; ctx.font='12px system-ui';
    const tickStep = scale.step || niceChartStep(range/5);
    const ticksY=[];
    for(let v=Math.ceil(displayMin/tickStep)*tickStep; v<=displayMax+tickStep*.2; v+=tickStep){ ticksY.push(v); if(ticksY.length>8) break; }
    if(!ticksY.length) ticksY.push(displayMin, displayMax);
    ticksY.forEach(value=>{
      const y=yFor(value);
      ctx.strokeStyle=cp.grid; ctx.beginPath(); ctx.moveTo(padL,y); ctx.lineTo(w-padR,y); ctx.stroke();
      const axisText = (tickStep < 2 || range < 14) ? fmtDecimalLocale(value, 1, false) : String(Math.round(value));
      ctx.fillStyle=cp.text; ctx.textAlign='right'; ctx.fillText(axisText, padL-10, y+4); ctx.textAlign='left';
    });
    const tickTarget = mobileChartAxis ? (document.body.classList.contains('mobile-landscape-space-optimized') ? (plotW < 620 ? 3 : 4) : (compactMobileAxis ? (plotW < 520 ? 3 : 4) : (plotW < 320 ? 3 : 4))) : 8;
    const ticks = buildTimeTicks(domain, periodForChart).slice(0, tickTarget+2);
    let lastMobileLabelX = -Infinity;
    ticks.forEach((tickTime, i)=>{
      const x = padL + Math.max(0, Math.min(1, (tickTime-domain.min)/(domain.max-domain.min))) * plotW;
      ctx.strokeStyle=cp.grid; ctx.beginPath(); ctx.moveTo(x,padT); ctx.lineTo(x,padT+plotH); ctx.stroke();
      const lines = axisTickLines(tickTime, domain, periodForChart);
      const labelX = Math.max(padL+24, Math.min(w-padR-24, x));
      if(mobileChartAxis && i>0 && i<ticks.length-1 && (labelX-lastMobileLabelX)<(compactMobileAxis?118:88)) return;
      ctx.fillStyle=cp.text; ctx.font=mobileChartAxis?(compactMobileAxis?'10px system-ui':'10.5px system-ui'):'12px system-ui'; ctx.textAlign='center';
      const baseY = h-(mobileChartAxis?(compactMobileAxis?(lines.length>1?22:14):(lines.length>1?28:18)):(lines.length>1?24:14));
      lines.forEach((label, lineIdx)=>ctx.fillText(label, labelX, baseY + lineIdx*(mobileChartAxis?11:12)));
      ctx.textAlign='left';
      lastMobileLabelX = labelX;
    });
    ctx.strokeStyle=cp.axis; ctx.beginPath(); ctx.moveTo(padL,padT); ctx.lineTo(padL,padT+plotH); ctx.lineTo(w-padR,padT+plotH); ctx.stroke();
    ctx.save();
    if(androidLandscapeYAxisV1095){
      // Keep the title centred in its own gutter column. This does not change
      // chart values, Y scale, plot width ownership, X axis, thresholds or data.
      ctx.translate(11, padT+plotH/2);
      ctx.rotate(-Math.PI/2);
      ctx.fillStyle=cp.text;
      ctx.font='11px system-ui';
      ctx.textAlign='center';
      ctx.fillText('Tempo di risposta (ms)', 0, 0);
      ctx.textAlign='left';
    }else{
      ctx.translate(18, padT+plotH/2);
      ctx.rotate(-Math.PI/2);
      ctx.fillStyle=cp.text;
      ctx.font='12px system-ui';
      ctx.fillText('Tempo di risposta (ms)', -64, 0);
    }
    ctx.restore();

    // Thresholds are drawn only when useful. Off-scale thresholds stay small and do not flatten the graph.
    [[warn,'rgba(245,158,11,.72)','Warning'],[crit,'rgba(239,68,68,.72)','Critical']].forEach(([v,c,label])=>{
      if(v>displayMin && v<displayMax){ const y=yFor(v); ctx.save(); ctx.setLineDash([5,5]); ctx.strokeStyle=c; ctx.globalAlpha=.80; ctx.beginPath(); ctx.moveTo(padL,y); ctx.lineTo(w-padR,y); ctx.stroke(); ctx.restore(); ctx.fillStyle=c; ctx.font='11px system-ui'; ctx.fillText(`${label} ${Math.round(v)} ms`, padL+8, y-7); }
    });
    if(scale.offscaleThresholds && scale.offscaleThresholds.length){
      const txt = scale.offscaleThresholds.map(t=>`${t.label} ${Math.round(t.value)} ms ↑`).join(' · ');
      ctx.fillStyle='rgba(245,158,11,.92)'; ctx.font='12px system-ui'; ctx.fillText(txt, padL+8, padT+13);
    }

    const clipRight = padL + plotW * lineProgress;
    if(longRangeSummary){
      ctx.save();
      ctx.strokeStyle=cssVar('--chart-line-range','rgba(56,189,248,.22)');
      ctx.lineWidth=1;
      let rangeBars=0;
      vals.forEach((v,i)=>{
        const r=v.row||{};
        if(!r.bucketSummary || !rowHasValidLatency(r) || rangeBars>260) return;
        const lo=latencyRowMin(r), hi=latencyRowMax(r);
        if(!Number.isFinite(lo)||!Number.isFinite(hi)||hi<=0||lo<=0||Math.abs(hi-lo)<Math.max(1.5, range*.015)) return;
        const x=xFor(i); if(x>clipRight+4 && graphMotionMode()!=='reduced') return;
        ctx.beginPath(); ctx.moveTo(x, yFor(lo)); ctx.lineTo(x, yFor(hi)); ctx.stroke();
        rangeBars++;
      });
      ctx.restore();
    }

    ctx.save(); ctx.beginPath(); ctx.rect(padL, padT-2, Math.max(0, clipRight-padL), plotH+4); ctx.clip();
    segments.forEach(seg=>{
      const grad=ctx.createLinearGradient(0,padT,0,padT+plotH);
      grad.addColorStop(0,cp.fillTop); grad.addColorStop(1,cp.fillBottom);
      const first=seg[0], last=seg[seg.length-1];
      ctx.fillStyle=grad;
      ctx.globalAlpha=Math.min(.07, Math.max(.025, fade*.055));
      if(seg.length === 1){
        // v5.0.0: a single sample must not fill the whole plot. Draw one clean dot
        // plus a short horizontal hint around its real timestamp.
        const [sample, idx] = first;
        const x = xFor(idx), y = yFor(sample.y);
        ctx.globalAlpha=1;
        ctx.strokeStyle=cp.line; ctx.lineWidth=1.8; ctx.lineJoin='round'; ctx.lineCap='round';
        ctx.beginPath(); ctx.moveTo(Math.max(padL, x-10), y); ctx.lineTo(Math.min(padL+plotW, x+10), y); ctx.stroke();
        ctx.fillStyle=cp.line; ctx.beginPath(); ctx.arc(x, y, 3.2, 0, Math.PI*2); ctx.fill();
        return;
      }
      ctx.beginPath();
      seg.forEach(([v,i],j)=>{ const x=xFor(i), y=yFor(v.y); j?ctx.lineTo(x,y):ctx.moveTo(x,y); });
      ctx.lineTo(xFor(last[1]), padT+plotH); ctx.lineTo(xFor(first[1]), padT+plotH); ctx.closePath();
      ctx.fill(); ctx.globalAlpha=1;
      ctx.strokeStyle=cp.line; ctx.lineWidth=longRangeSummary ? (mobileChartAxis ? 1.25 : 1.35) : (vals.length>550?1.25:1.55); ctx.lineJoin='round'; ctx.lineCap='round';
      ctx.shadowColor=cssVar('--chart-line-glow','rgba(47,123,255,.10)'); ctx.shadowBlur=1;
      ctx.beginPath(); seg.forEach(([v,i],j)=>{ const x=xFor(i), y=yFor(v.y); j?ctx.lineTo(x,y):ctx.moveTo(x,y); }); ctx.stroke();
      ctx.shadowBlur=0;
    });
    ctx.restore();

    // v8.3.0 reference lock: draw non-latency events as timeline markers/gaps, never as fake 0 ms points.
    if(progress > .72 || graphMotionMode()==='off'){
      let eventDrawn=0;
      const eventLimit = longRangeSummary ? (mobileChartAxis ? 6 : 9) : 12;
      vals.forEach((v,i)=>{
        if(eventDrawn>=eventLimit) return;
        const r=v.row||{};
        const summaryEvent = r.bucketSummary && (Number(r.bucketTimeoutCount||0)>0 || Number(r.bucketDnsErrorCount||0)>0 || Number(r.bucketGapCount||0)>0 || Number(r.bucketDownCount||0)>0);
        if(!summaryEvent && (rowHasValidLatency(r) || !isProblemRow(r))) return;
        const st=String(r.status||'').toUpperCase();
        const x=xFor(i); if(x > clipRight + 8 && graphMotionMode()!=='reduced') return;
        const color = st.includes('DNS') || Number(r.dnsErrorCount||0)>0 || Number(r.bucketDnsErrorCount||0)>0 ? '#8b5cf6' : (Number(r.backpressureSkipCount||0)>0 || Number(r.schedulerSkipCount||0)>0 || Number(r.noSampleCount||0)>0 || Number(r.bucketGapCount||0)>0 ? '#94a3b8' : '#ef4444');
        const label = st.includes('DNS') || Number(r.dnsErrorCount||0)>0 || Number(r.bucketDnsErrorCount||0)>0 ? 'DNS' : (Number(r.backpressureSkipCount||0)>0 || Number(r.schedulerSkipCount||0)>0 || Number(r.noSampleCount||0)>0 || Number(r.bucketGapCount||0)>0 ? 'GAP' : 'TIMEOUT');
        ctx.save(); ctx.strokeStyle=color; ctx.setLineDash([3,4]); ctx.globalAlpha=.65; ctx.beginPath(); ctx.moveTo(x,padT); ctx.lineTo(x,padT+plotH); ctx.stroke(); ctx.restore();
        if(!longRangeSummary || eventDrawn < (mobileChartAxis ? 3 : 5)) drawRoundedLabel(x, padT+plotH-3, label, color);
        eventDrawn++;
      });
    }

    // V4 clean markers: keep the latency curve readable. Repeated DOWN/TIMEOUT
    // events are aggregated in the Event strip below the chart, not drawn as many
    // red vertical lines across the plot.
    if(progress > .72 || graphMotionMode()==='off'){
      let drawn=0;
      vals.forEach((v,i)=>{
        if(drawn >= (longRangeSummary ? 5 : 8)) return;
        const r=v.row||{}; const lat=Number(v.y); const ev=eventTypeForRow(r, lat); if(!Number.isFinite(lat) || !ev || ev.kind==='down' || ev.kind==='dns') return;
        const x=xFor(i); if(x > clipRight + 8 && graphMotionMode()!=='reduced') return;
        const hasLatency=rowHasValidLatency(r); if(!hasLatency) return;
        const y=yFor(lat);
        ctx.save(); ctx.fillStyle=ev.color; ctx.globalAlpha=.9; ctx.beginPath(); ctx.arc(x, y, 3.3, 0, Math.PI*2); ctx.fill(); ctx.restore();
        drawn++;
      });
      const lastValid=valid[valid.length-1];
      if(lastValid){ const idx=vals.indexOf(lastValid); const x=xFor(idx); if(x<=clipRight+8 || graphMotionMode()==='reduced'){
        ctx.fillStyle=cp.last; ctx.beginPath(); ctx.arc(x, yFor(lastValid.y), 5, 0, Math.PI*2); ctx.fill();
        ctx.strokeStyle=cssVar('--surface','#0f172a'); ctx.lineWidth=2; ctx.stroke();
        const label = formatLatency(lastValid.y, 1, false);
        const lx = Math.min(w-112, x+10), ly = Math.max(20, yFor(lastValid.y)-10);
        ctx.font='12px system-ui';
        const lw = ctx.measureText(label).width + 14;
        ctx.fillStyle=cssVar('--chart-label-bg','rgba(15,23,42,.82)');
        ctx.beginPath(); ctx.roundRect(lx-6, ly-14, lw, 21, 9); ctx.fill();
        ctx.fillStyle=cp.text; ctx.fillText(label, lx, ly);
      }}
    }
  }

  const key = opts.animKey || `${selectedMonitor || 'none'}:${opts.period || activeHistoryPeriod || '6h'}:${opts.metric || 'latency'}`;
  const firstAnimationForKey = canvas.__lastAnimKey !== key;
  canvas.__lastAnimKey = key;
  const animate = firstAnimationForKey && shouldAnimateGraph(vals.length, 'chart');
  const duration = graphAnimDuration(vals.length, 'chart');
  if(!animate || !duration){ render(1); return; }
  const started = performance.now();
  const step = (now)=>{
    try{
      const p = easeOutCubic((now-started)/duration);
      render(p);
      if(p < 1) canvas.__nocAnimFrame = requestAnimationFrame(step);
      else { canvas.__nocAnimFrame = null; render(1); }
    }catch(err){ recordCanvasError(err, canvas, {phase:'chart-animation'}); canvas.__nocAnimFrame=null; }
  };
  canvas.__nocAnimFrame = requestAnimationFrame(step);
}); attachChartTooltip(); }
function downloadTextFile(name, mime, text){ const blob=new Blob([text],{type:mime}); const a=document.createElement('a'); a.href=URL.createObjectURL(blob); a.download=name; document.body.appendChild(a); a.click(); setTimeout(()=>{URL.revokeObjectURL(a.href); a.remove();}, 1200); }
function exportChartData(format){
  const m=monitors.find(x=>x.id===selectedMonitor); if(!m){ toast('Seleziona un monitor'); return; }
  const metric=activeDetailMetric||'latency'; const period=activeHistoryPeriod||'6h';
  const rows=(lastHistoryRows||[]).map(r=>({monitor:m.name,host:m.host,period,metric,timestamp:r.start,timestampLocal:fmtTime(r.start),scheduledAt:r.scheduledAt||'',sentAt:r.sentAt||'',receivedAt:r.receivedAt||'',completedAt:r.completedAt||'',latency:latencyRowValue(r),jitter:jitterRowValue(r),packetLossRaw:r.packetLossAvailable===false?'N/D':r.lossPercent,status:r.status,icmpSent:r.sent||0,icmpReceived:r.received||0,timeoutAfterSend:r.timeoutAfterSend||0,dnsError:r.dnsErrorCount||0,backpressureSkip:r.backpressureSkipCount||0,schedulerSkip:r.schedulerSkipCount||0,noSample:r.noSampleCount||0,confidence:r.measurementConfidence||'',schedulerDelayMs:r.schedulerDelayMs||'',min:r.minLatencyMs,max:r.maxLatencyMs}));
  const base=`GraphData_${(m.host||m.name||'monitor').replace(/[^a-z0-9_-]+/gi,'_')}_${metric}_${period}`;
  if(format==='json') return downloadTextFile(base+'.json','application/json',JSON.stringify(rows,null,2));
  const header=['monitor','host','period','metric','timestamp','timestampLocal','scheduledAt','sentAt','receivedAt','completedAt','latency','jitter','packetLossRaw','status','icmpSent','icmpReceived','timeoutAfterSend','dnsError','backpressureSkip','schedulerSkip','noSample','confidence','schedulerDelayMs','min','max'];
  const csv=[header.join(',')].concat(rows.map(r=>header.map(k=>`"${String(r[k]??'').replaceAll('"','""')}"`).join(','))).join('\n');
  downloadTextFile(base+'.csv','text/csv',csv);
}

function drawLineChart(canvas, points, opts={}){ safeDrawCanvas(canvas, ()=>{ const p=prepCanvas(canvas); if(!p) return; const {ctx,w,h}=p; const cp=chartPalette(); ctx.clearRect(0,0,w,h); drawGrid(ctx,w,h); const vals=downsample((points||[]).filter(p=>p.y>=0), profileGraphPoints()); if(!vals.length) return; const max=Math.max(10,...vals.map(p=>p.y)); ctx.strokeStyle=opts.color||cp.line; ctx.lineWidth=2; ctx.beginPath(); vals.forEach((p,i)=>{ const x=14+i/(vals.length-1||1)*(w-28); const y=h-18-(p.y/max)*(h-38); i?ctx.lineTo(x,y):ctx.moveTo(x,y); }); ctx.stroke(); }); }
function drawMTRHopChart(hops){ const canvas=$('#mtrHopChart'); safeDrawCanvas(canvas, ()=>{ const p=prepCanvas(canvas); if(!p) return; const {ctx,w,h}=p; ctx.clearRect(0,0,w,h); drawGrid(ctx,w,h); if(!hops.length) return; const visible=hops.slice(0,32); const max=Math.max(10,...visible.map(x=>Math.max(mtrValue(x,'avg'),mtrValue(x,'worst')))); const barH=Math.max(8,(h-26)/Math.max(1,visible.length)-4); visible.forEach((hop,i)=>{ const y=16+i*(barH+4); const avg=mtrValue(hop,'avg')/max*(w-80); const loss=(hop.lossPercent||0)/100*(w-80); ctx.fillStyle=hop.lossPercent>0?'#ef4444':(mtrValue(hop,'avg')>150?'#f59e0b':'#38bdf8'); ctx.fillRect(54,y,Math.max(1,avg),barH); if(loss>0){ ctx.fillStyle='rgba(239,68,68,.45)'; ctx.fillRect(54,y+barH/2,Math.max(2,loss),barH/2); } ctx.fillStyle=chartPalette().text; ctx.fillText(String(hop.hop),12,y+barH); }); }); }
function drawMTRSessionChart(hist){ drawLineChart($('#mtrSessionChart'), (hist||[]).map(p=>({x:p.time,y:p.noReply?-1:firstFinite(p.avgLatencyMsExact,p.avgLatencyMs)})), {color:'#8b5cf6'}); }
function drawGrid(ctx,w,h){ ctx.strokeStyle=chartPalette().grid; ctx.lineWidth=1; ctx.font='11px system-ui'; for(let i=1;i<5;i++){ const y=i*h/5; ctx.beginPath(); ctx.moveTo(0,y); ctx.lineTo(w,y); ctx.stroke(); } }



/* v5.0.0 Definitive Clean Core Edition - LAN untouched */
/* v5.0.0 Definitive Clean Core Edition - LAN/backend/scripts untouched */
function mobileViewportMetrics(){
  const vv = window.visualViewport;
  const doc = document.documentElement || {};
  const visualW = Math.round((vv && vv.width) || 0);
  const visualH = Math.round((vv && vv.height) || 0);
  // v10.0.90: responsive classification must use the layout viewport, not the
  // visual viewport. Chrome/Firefox Android can shrink visualViewport when the
  // keyboard opens, browser chrome moves or the page is pinch-zoomed; using it
  // for device/orientation classes made the GUI jump between portrait/landscape.
  // Android overflow can enlarge innerWidth and feed the wrong shell breakpoint.
  // clientWidth is the layout viewport, not the overflowing content or pinch zoom.
  const innerW = Math.round((isAndroidLikeClient() && doc.clientWidth) || window.innerWidth || doc.clientWidth || visualW || 0);
  const innerH = Math.round(window.innerHeight || doc.clientHeight || visualH || 0);
  const w = innerW || visualW;
  const h = innerH || visualH;
  let landscape = w > h;
  try{
    const orientationType = String(window.screen?.orientation?.type || '');
    if(isAndroidLikeClient() && orientationType){
      if(orientationType.startsWith('landscape')) landscape = true;
      else if(orientationType.startsWith('portrait')) landscape = false;
    }
  }catch(_e){}
  return {w, h, visualW, visualH, innerW, innerH, landscape};
}
function updateVisualViewportVarsOnly(){
  try{
    const vv = window.visualViewport;
    const doc = document.documentElement || {};
    const visualW = Math.round((vv && vv.width) || window.innerWidth || doc.clientWidth || 0);
    const visualH = Math.round((vv && vv.height) || window.innerHeight || doc.clientHeight || 0);
    if(visualW > 0) document.documentElement.style.setProperty('--visual-vw', `${visualW}px`);
    if(visualH > 0) document.documentElement.style.setProperty('--visual-vh', `${visualH}px`);
  }catch(_e){}
}
function isAndroidLikeClient(){
  try{
    const ua = navigator.userAgent || '';
    if(/Android|SamsungBrowser/i.test(ua) || /^Android$/i.test(navigator.userAgentData?.platform || '')) return true;
    // Chromium's desktop-site mode on Android tablets can report Linux x86_64.
    // A real touch/coarse input and tablet-size physical screen are required;
    // ordinary Linux notebooks must not enter the touch shell.
    const short = physicalScreenShortSide();
    return /Linux/i.test(ua) && !/Windows|Macintosh/i.test(ua) &&
      Number(navigator.maxTouchPoints || 0)>0 && isCoarsePointer() && short>=600;
  }catch(_e){ return false; }
}
function isSamsungBrowserClient(){
  try{ return /SamsungBrowser/i.test(navigator.userAgent || ''); }catch(_e){ return false; }
}
function isAndroidPhoneClient(){
  try{
    const ua = navigator.userAgent || '';
    return /Android/i.test(ua) && /Mobile/i.test(ua);
  }catch(_e){ return false; }
}
function physicalScreenShortSide(){
  try{
    const sw = Math.round((window.screen && window.screen.width) || 0);
    const sh = Math.round((window.screen && window.screen.height) || 0);
    const vals = [sw, sh].filter(v=>Number.isFinite(v) && v>0);
    return vals.length ? Math.min(...vals) : 0;
  }catch(_e){ return 0; }
}
function isUnfoldedPhoneClient(){
  // Foldables keep the phone user agent when open: with a tablet-size screen
  // and a window of 768 px or more the phone shell overlaps the sidebar.
  return isAndroidPhoneClient() && physicalScreenShortSide()>=600 && mobileViewportMetrics().w>=768;
}
function isLikelyPhoneViewport(){
  const m = mobileViewportMetrics();
  const shortSide = physicalScreenShortSide();
  if(isUnfoldedPhoneClient()) return false;
  if(isAndroidPhoneClient()) return true;
  if(!isCoarsePointer()) return m.w <= 540;
  if(Math.min(m.w, m.h) <= 480) return true;
  if(shortSide && shortSide <= 640 && Math.max(m.w, m.h) <= 1060) return true;
  return false;
}
function isFirefoxBrowserClient(){
  try{ return /Firefox|FxiOS/i.test(navigator.userAgent || ''); }catch(_e){ return false; }
}
function isEdgeBrowserClient(){
  try{ return /EdgA|EdgiOS|Edg\//i.test(navigator.userAgent || ''); }catch(_e){ return false; }
}
function isChromeBrowserClient(){
  try{ const ua=navigator.userAgent || ''; return /Chrome|CriOS/i.test(ua) && !/SamsungBrowser|EdgA|EdgiOS|Edg\//i.test(ua); }catch(_e){ return false; }
}
function isCoarsePointer(){
  try{ return !!(window.matchMedia && window.matchMedia('(pointer: coarse)').matches); }catch(_e){ return false; }
}
function isPhoneLandscapeViewport(){
  const m = mobileViewportMetrics();
  if(!m.landscape || m.w > 1060 || m.h > 620) return false;
  if(!(isAndroidLikeClient() || isCoarsePointer())) return false;
  const shortSide = physicalScreenShortSide();
  // v10.0.64: Android phone landscape must be covered above 767 px,
  // but Android tablets/split-screen must not be forced into the phone shell.
  return !!((isAndroidPhoneClient() && !isUnfoldedPhoneClient()) || m.h <= 560 || (shortSide && shortSide <= 640));
}
function isMobileViewport(){
  const m = mobileViewportMetrics();
  const narrow = !!(window.matchMedia && window.matchMedia('(max-width: 767px)').matches);
  const android = isAndroidLikeClient();
  const phoneNarrow = m.w <= 767 && (!android || isLikelyPhoneViewport() || m.w <= 540);
  return !!(isPhoneLandscapeViewport() || phoneNarrow || (!android && narrow));
}
function isTabletViewport(){
  const m = mobileViewportMetrics();
  const coarse = isCoarsePointer();
  const android = isAndroidLikeClient();
  const likelyPhone = isLikelyPhoneViewport() || isPhoneLandscapeViewport();
  const mqTablet = !!(window.matchMedia && window.matchMedia('(min-width: 768px) and (max-width: 1280px)').matches);
  const androidTablet = android && coarse && !likelyPhone && m.w >= 600 && m.w <= 1280;
  const genericTablet = !android && coarse && !isMobileViewport() && m.w >= 768 && m.w <= 1280;
  return !isMobileViewport() && (androidTablet || genericTablet || (mqTablet && !android));
}
function isMobileCompactHeight(){
  const m = mobileViewportMetrics();
  return isMobileViewport() && m.h > 0 && m.h <= 520;
}
function ensureViewportMeta(){
  try{
    let meta = document.querySelector('meta[name="viewport"]');
    const content = 'width=device-width, initial-scale=1, viewport-fit=cover';
    if(!meta){ meta = document.createElement('meta'); meta.name='viewport'; document.head.appendChild(meta); }
    if(meta.content !== content) meta.content = content;
  }catch(_e){}
}
function updateMobileViewportVars(){
  try{
    const m = mobileViewportMetrics();
    const mobile = isMobileViewport();
    const tablet = isTabletViewport();
    const landscape = m.landscape && (mobile || tablet || m.w <= 1280);
    const compactHeight = (m.h > 0 && m.h <= 520 && m.w <= 1060);
    const android = isAndroidLikeClient();
    const samsung = isSamsungBrowserClient();
    const firefox = isFirefoxBrowserClient();
    const edge = isEdgeBrowserClient();
    const chrome = isChromeBrowserClient();
    const desktopBrowser = !mobile && !tablet;
    const phone = android && mobile;
    const phonePortrait = phone && !landscape;
    const phoneLandscape = android && isPhoneLandscapeViewport();
    const tabletAndroid = android && tablet;
    const tabletPortrait = tabletAndroid && !landscape;
    const tabletLandscape = tabletAndroid && landscape;
    const androidFinal = android && (mobile || tablet);
    const uxCompact = mobile && (android || samsung || compactHeight || m.w <= 430 || landscape);
    const mobileNavHeight = phone ? (phoneLandscape || compactHeight ? '52px' : '62px') : (compactHeight ? '56px' : '72px');
    document.documentElement.style.setProperty('--noc-vw', `${m.w}px`);
    document.documentElement.style.setProperty('--noc-vh', `${m.h}px`);
    document.documentElement.style.setProperty('--app-vh', `${m.h}px`);
    document.documentElement.style.setProperty('--visual-vh', `${m.visualH || m.h}px`);
    document.documentElement.style.setProperty('--visual-vw', `${m.visualW || m.w}px`);
    document.documentElement.style.setProperty('--mobile-nav-height', mobileNavHeight);
    document.documentElement.style.setProperty('--bottom-nav-height', mobileNavHeight);
    document.documentElement.style.setProperty('--mobile-landscape-nav-height', phoneLandscape ? '52px' : '54px');
    document.documentElement.style.setProperty('--safe-bottom', 'env(safe-area-inset-bottom,0px)');
    document.documentElement.style.setProperty('--noc-safe-bottom-extra', landscape ? '4px' : '0px');
    clearAndroidLegacyResponsiveClasses();
    if(!androidFinal) clearAndroidFinalResponsiveClassesV1065();
    setRootClass('desktop-browser', desktopBrowser);
    setRootClass('firefox-browser', firefox);
    setRootClass('firefox-android', firefox && androidFinal);
    setRootClass('edge-browser', edge);
    setRootClass('edge-android', edge && androidFinal);
    setRootClass('chrome-browser', chrome);
    setRootClass('chrome-android', chrome && androidFinal);
    setRootClass('samsung-browser', samsung && androidFinal);
    // v10.0.92 stable Android identity: independent of responsive phone/tablet state.
    setRootClass('android-client-v1092', android);
    setRootClass('android-native-horizontal-scroll-v1096', androidFinal);
    // One vertical document scroll owner. Keep horizontal pan local to data tables.
    // Explicitly clear old markers on resize/rotation and after page restoration.
    setRootClass('android-main-workspace-xscroll-v1097', false);
    setRootClass('android-document-xscroll-v1098', false);
    setRootClass('android-document-scroll-r9', androidFinal);
    setRootClass('android-landscape-v1092', android && !!m.landscape);
    setRootClass('mobile-ui', mobile);
    setRootClass('tablet-ui', tablet);
    setRootClass('mobile-ux-compact', uxCompact);
    setRootClass('mobile-landscape', mobile && landscape);
    setRootClass('mobile-portrait', mobile && !landscape);
    setRootClass('mobile-compact-height', mobile && compactHeight);
    setRootClass('mobile-landscape-space-optimized', mobile && landscape && (android || samsung || compactHeight || m.h <= 560));
    setRootClass('tablet-landscape', tablet && landscape);
    setRootClass('android-mobile', phone);
    setRootClass('android-responsive-final-v1065', androidFinal);
    setRootClass('android-bottom-settings-v1066', phone);
    setRootClass('android-secondary-nav-v1067', phone);
    setRootClass('android-secondary-nav-v1068', phone);
    setRootClass('android-phone', phone);
    setRootClass('android-phone-portrait', phonePortrait);
    setRootClass('android-phone-landscape', phoneLandscape);
    setRootClass('android-tablet', tabletAndroid);
    setRootClass('android-tablet-portrait', tabletPortrait);
    setRootClass('android-tablet-landscape', tabletLandscape);
    const v1045NativeWinMTR = android && mobile;
    const v1045ChromeNativeWinMTR = chrome && android && mobile;
    setRootClass('winmtr-mobile-card-v1065', phone && !v1045ChromeNativeWinMTR);
    // v10.0.88: restore the exact v10.0.38/v10.0.45 runtime classes known-good on real Chrome Android.
    setRootClass('winmtr-table-chrome-scroll-fix-v1038', v1045NativeWinMTR);
    setRootClass('chrome-android-winmtr-scroll-fix-v1038', v1045ChromeNativeWinMTR);
    setRootClass('android-native-xscroll-v1086', false);
    setRootClass('chrome-android-native-xscroll-v1086', false);
  }catch(_e){}
}
function applyMobileAppShellState(){
  const mobile = isMobileViewport();
  const tablet = isTabletViewport();
  const wasMobile = document.body.classList.contains('mobile-app-shell');
  document.body.classList.toggle('mobile-app-shell', mobile);
  document.body.classList.toggle('tablet-app-shell', tablet);
  document.documentElement.classList.toggle('mobile-app-shell', mobile);
  document.documentElement.classList.toggle('tablet-app-shell', tablet);
  if(mobile){
    document.body.classList.remove('sidebar-expanded','sidebar-compact','rightdock-expanded','rightdock-compact','controlpanel-compact');
    document.body.classList.add('sidebar-hidden','rightdock-hidden','controlpanel-hidden');
    // v10.0.82: smartphone Android senza drawer/topbar ☰; sezioni secondarie da Impostazioni.
    try{ setMobileSectionMenuOpen(false); }catch(_e){}
  } else {
    // Restore the saved desktop/tablet sidebar/dock after leaving a phone layout.
    // Do not write to storage: a viewport change is not a user preference.
    if(wasMobile){
      document.body.classList.remove('sidebar-expanded','sidebar-compact','sidebar-hidden','rightdock-expanded','rightdock-compact','rightdock-hidden','controlpanel-expanded','controlpanel-compact','controlpanel-hidden');
      document.body.classList.add(`sidebar-${currentSidebarMode()}`,`rightdock-${currentRightDockMode()}`,`controlpanel-${currentControlPanelMode()}`);
      updateSidebarUi(currentSidebarMode());
      updateRightDockUi(currentRightDockMode());
      updateControlPanelUi(currentControlPanelMode());
    }
    setMobileSectionMenuOpen(false);
    document.body.classList.remove('mobile-nav-hidden-scroll','mobile-menu-open-v1065','mobile-drawer-scroll-lock-v1065','android-bottom-settings-v1066','android-secondary-nav-v1067','android-secondary-nav-v1068');
    document.documentElement.classList.remove('mobile-menu-open-v1065','mobile-drawer-scroll-lock-v1065','android-bottom-settings-v1066','android-secondary-nav-v1067','android-secondary-nav-v1068');
    clearAndroidLegacyResponsiveClasses();
  }
}
function mobileBottomNavCanonicalView(view=currentView){
  const v = String(view || 'dashboard').trim();
  if(v === 'destinations' || v === 'about') return 'settings';
  return v;
}
function updateMobileNavActive(view=currentView){
  const activeView = mobileBottomNavCanonicalView(view);
  $$('.mobile-nav-btn').forEach(btn=>btn.classList.toggle('active', btn.dataset.view === activeView));
}

function normalizeMobileNavMode(mode){
  mode = String(mode || '').toLowerCase().trim();
  if(mode === 'nonfixed' || mode === 'non-fissa' || mode === 'scroll') mode = 'static';
  if(mode !== 'fixed' && mode !== 'autohide' && mode !== 'static') mode = 'autohide';
  return mode;
}
function currentMobileNavMode(){
  return normalizeMobileNavMode($('#setMobileNavMode')?.value || settings.mobileNavMode || localStorage.getItem('nocMobileNavMode') || 'autohide');
}

/* ========================================================================
   v10.0.88 Chrome Android v10.0.45 Native Scroll Path Restore Fix

   This release does NOT emulate the old behavior with a new gesture engine.
   It restores the actual v10.0.38/v10.0.45 runtime path that is known-good
   on the real Chrome Android device:
   - original chrome-android-winmtr-scroll-fix-v1038 class is active again;
   - original winmtr-table-chrome-scroll-fix-v1038 class is active again;
   - no Touch Events / Pointer Events drag controller;
   - no preventDefault() for WinMTR;
   - no manual scrollLeft writes;
   - portrait keeps the real table instead of cards only on Chrome Android.
   ======================================================================== */
let chromeAndroidV1045RestoreTimerV1088 = null;
function refreshChromeAndroidV1045NativeWinMTRV1088(reason='refresh'){
  try{
    const android=!!isAndroidLikeClient();
    const mobile=!!isMobileViewport();
    const chrome=!!isChromeBrowserClient();
    const active=!!document.querySelector('#view-mtr.view.active');
    const enabled=android && mobile;
    const chromeEnabled=enabled && chrome;

    // Reassert the exact historical classes after any responsive/shell cleanup.
    setRootClass('winmtr-table-chrome-scroll-fix-v1038', enabled);
    setRootClass('chrome-android-winmtr-scroll-fix-v1038', chromeEnabled);
    setRootClass('android-native-xscroll-v1086', false);
    setRootClass('chrome-android-native-xscroll-v1086', false);
    setRootClass('android-onefinger-scroll-v1085', false);
    setRootClass('chrome-android-onefinger-x-v1085', false);
    setRootClass('android-nonsamsung-native-scroll-v1082', false);
    setRootClass('chrome-android-xscroll-primary-v1084', false);

    // Chrome Android uses the real table in portrait too; other browsers keep their current UX.
    if(chromeEnabled) setRootClass('winmtr-mobile-card-v1065', false);

    const wrap=document.querySelector('#mtrHopWrap');
    const table=wrap?.querySelector('.mtr-hop-table');
    const cards=document.querySelector('#mtrMobileCards');
    if(chromeEnabled && active){
      if(cards) cards.style.removeProperty('display');
      if(wrap){
        // Remove only inline ownership left by prior experimental versions.
        ['display','width','max-width','min-width','overflow-x','overflow-y','overscroll-behavior-x','overscroll-behavior-y','touch-action','scroll-behavior','pointer-events','transform','contain','max-height','min-height','height','user-select','-webkit-user-select','-webkit-overflow-scrolling'].forEach(p=>wrap.style.removeProperty(p));
        wrap.classList.remove('noc-clean-xscroll-v1081','noc-native-xscroll-v1082','noc-chrome-xscroll-fallback-v1083','noc-chrome-xscroll-primary-v1084','noc-chrome-xscroll-dragging-v1084','noc-onefinger-scrollport-v1085','noc-chrome-onefinger-x-v1085','noc-chrome-onefinger-dragging-v1085','noc-native-xscroll-v1086');
      }
      if(table){
        ['display','width','min-width','max-width','table-layout','transform','touch-action'].forEach(p=>table.style.removeProperty(p));
        table.classList.remove('noc-clean-xscroll-table-v1081','noc-native-xscroll-table-v1082','noc-onefinger-scrolltable-v1085','noc-native-xscroll-table-v1086');
        table.querySelectorAll('th,td').forEach(cell=>['white-space','word-break','overflow-wrap','touch-action'].forEach(p=>cell.style.removeProperty(p)));
      }
      bindMtrStableScrollSurfaceV1088();
    }

    const cs=wrap?getComputedStyle(wrap):null;
    window.__nocChromeAndroidV1045RestoreV1088={
      build:FRONTEND_VERSION,reason,android,mobile,chrome,enabled:chromeEnabled,active,
      originalV1038Class:document.body.classList.contains('chrome-android-winmtr-scroll-fix-v1038'),
      wrap:wrap?{display:cs.display,touchAction:cs.touchAction,overflowX:cs.overflowX,overflowY:cs.overflowY,scrollWidth:wrap.scrollWidth,clientWidth:wrap.clientWidth,scrollLeft:wrap.scrollLeft}:null,
      customGestureController:false,manualScrollLeftController:false
    };
  }catch(e){ console.warn('v10.0.88 v10.0.45 native WinMTR path restore failed',reason,e); }
}
function scheduleChromeAndroidV1045NativeWinMTRV1088(reason='schedule'){
  try{ clearTimeout(chromeAndroidV1045RestoreTimerV1088); chromeAndroidV1045RestoreTimerV1088=setTimeout(()=>refreshChromeAndroidV1045NativeWinMTRV1088(reason),60); }catch(_e){}
}
window.nocChromeAndroidScrollDebugV1088=function(){ refreshChromeAndroidV1045NativeWinMTRV1088('debug'); return window.__nocChromeAndroidV1045RestoreV1088; };

function applyMobileNavMode(){
  const mode = currentMobileNavMode();
  document.body.classList.remove('mobile-nav-fixed','mobile-nav-autohide','mobile-nav-static','mobile-nav-hidden-scroll');
  document.body.classList.add('mobile-nav-' + mode);
  if($('#setMobileNavMode')) $('#setMobileNavMode').value = mode;
  localStorage.setItem('nocMobileNavMode', mode);
}
let mobileNavLastScrollY = 0;
let mobileNavScrollTimer = null;
function handleMobileNavScroll(){
  if(!isMobileViewport() || currentMobileNavMode() !== 'autohide'){
    document.body.classList.remove('mobile-nav-hidden-scroll');
    return;
  }
  const y = window.scrollY || document.documentElement.scrollTop || 0;
  const goingDown = y > mobileNavLastScrollY + 8;
  const nearTop = y < 40;
  if(goingDown && !nearTop) document.body.classList.add('mobile-nav-hidden-scroll');
  else document.body.classList.remove('mobile-nav-hidden-scroll');
  mobileNavLastScrollY = y;
  clearTimeout(mobileNavScrollTimer);
  mobileNavScrollTimer = setTimeout(()=>document.body.classList.remove('mobile-nav-hidden-scroll'), 1600);
}

function requestMobileRedraw(reason='mobile'){
  window.clearTimeout(window.__nocMobileRedrawTimer);
  window.__nocMobileRedrawTimer = window.setTimeout(()=>{
    try{
      updateMobileViewportVars();
      if(currentView === 'dashboard'){
        try{ if(lastDashboardStatus) renderDashboard(lastDashboardStatus); renderDashboardUsefulMetrics(); renderOperationsIntelligence(); }catch(_e){}
      }
      if(currentView === 'destinations') scheduleDestinationsFullHeightListFit();
      if(currentView === 'latency'){
        if(lastHistoryRows && lastHistoryRows.length) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow);
        else if(selectedMonitor) renderHistoricalMonitor(selectedMonitor, true);
      }
      if(currentView === 'mtr') { applyMTRTableLayout(); renderSelectedMTR(); }
    }catch(e){ console.warn('mobile redraw failed', reason, e); }
  }, isMobileCompactHeight() ? 90 : 140);
}
function applyResponsiveMode(reason='responsive-mode'){
  document.body.classList.add('mobile-responsive-polish-active');
  ensureViewportMeta();
  updateMobileViewportVars();
  const mobile = isMobileViewport();
  const tablet = isTabletViewport();
  if(!mobile && !tablet) clearAndroidLegacyResponsiveClasses();
  document.body.classList.toggle('mobile-ui', mobile);
  document.body.classList.toggle('tablet-ui', tablet);
  document.documentElement.classList.toggle('mobile-ui', mobile);
  document.documentElement.classList.toggle('tablet-ui', tablet);
  applyMobileAppShellState();
  syncNocResponsiveLiveShell();
  updateMobileNavActive(currentView);
  applyMobileNavMode();
  requestMobileRedraw(reason);
}


function isPhoneAndroidShell(){
  try{ return document.body.classList.contains('android-phone') && document.body.classList.contains('mobile-app-shell'); }catch(_e){ return false; }
}
function isMobileDrawerClient(){
  // v10.0.82: drawer smartphone disattivato. Le sezioni secondarie sono in Impostazioni.
  return false;
}
function handleSidebarToggleControl(){
  if(isMobileViewport()){
    document.body.classList.remove('mobile-nav-hidden-scroll','mobile-menu-open-v1065','mobile-drawer-scroll-lock-v1065');
    document.documentElement.classList.remove('mobile-menu-open-v1065','mobile-drawer-scroll-lock-v1065');
    return;
  }
  cycleSidebarMode();
}
function setMobileSectionMenuOpen(open){
  const enabled = isMobileDrawerClient();
  const state = !!(open && enabled);
  clearAndroidLegacyResponsiveClasses();
  document.body.classList.toggle('mobile-menu-open-v1065', state);
  document.documentElement.classList.toggle('mobile-menu-open-v1065', state);
  document.body.classList.toggle('mobile-drawer-scroll-lock-v1065', state);
  document.documentElement.classList.toggle('mobile-drawer-scroll-lock-v1065', state);
  const menuBtn = document.querySelector('[data-mobile-menu]');
  const topMenuBtn = document.querySelector('#collapseBtn');
  if(menuBtn) menuBtn.setAttribute('aria-expanded', state ? 'true' : 'false');
  if(topMenuBtn && isMobileDrawerClient()){
    topMenuBtn.setAttribute('aria-expanded', state ? 'true' : 'false');
    topMenuBtn.setAttribute('aria-controls', 'sidebar');
    topMenuBtn.setAttribute('aria-label', state ? 'Chiudi menu sezioni' : 'Apri menu sezioni');
    topMenuBtn.title = state ? 'Chiudi menu sezioni' : 'Apri menu sezioni';
  }
}
function toggleMobileSectionMenu(){ setMobileSectionMenuOpen(!document.body.classList.contains('mobile-menu-open-v1065')); }

function initMobileNavigation(){
  const nav = $('#mobileBottomNav');
  if(!nav) return;
  nav.addEventListener('click', (ev)=>{
    const btn = ev.target.closest('.mobile-nav-btn');
    if(!btn) return;
    if(btn.dataset.mobileMenu){
      ev.preventDefault();
      document.body.classList.remove('mobile-nav-hidden-scroll');
      toggleMobileSectionMenu();
      return;
    }
    if(!btn.dataset.view) return;
    ev.preventDefault();
    document.body.classList.remove('mobile-nav-hidden-scroll');
    switchView(btn.dataset.view);
  });
  $('#setMobileNavMode')?.addEventListener('change', ()=>{ applyMobileNavMode(); requestMobileRedraw('mobile-nav-mode'); });
  document.addEventListener('click', (ev)=>{
    if(!document.body.classList.contains('mobile-menu-open-v1065')) return;
    const target = ev.target;
    if(target && (target.closest('#sidebar') || target.closest('[data-mobile-menu]'))) return;
    setMobileSectionMenuOpen(false);
  }, {passive:true});
  document.addEventListener('keydown', (ev)=>{ if(ev.key === 'Escape') setMobileSectionMenuOpen(false); });
  window.addEventListener('scroll', handleMobileNavScroll, {passive:true});
  updateMobileNavActive(currentView);
  applyResponsiveMode();
  let mobileResizeTimer = null;
  let mobileOrientationTimers = [];
  let visualViewportTimer = null;
  const markMobileRotating = ()=>{
    document.body.classList.add('mobile-rotating');
    document.documentElement.classList.add('mobile-rotating');
    clearTimeout(window.__nocMobileRotatingTimer);
    window.__nocMobileRotatingTimer = setTimeout(()=>{
      document.body.classList.remove('mobile-rotating');
      document.documentElement.classList.remove('mobile-rotating');
    }, 760);
  };
  const scheduleResponsive = (delay=120, reason='resize')=>{
    clearTimeout(mobileResizeTimer);
    mobileResizeTimer=setTimeout(()=>applyResponsiveMode(reason), delay);
  };
  const scheduleOrientationStages = ()=>{
    markMobileRotating();
    mobileOrientationTimers.forEach(t=>clearTimeout(t));
    mobileOrientationTimers = [60,280,680].map((delay,idx)=>setTimeout(()=>{
      applyResponsiveMode(['orientationchange-fast','orientationchange-settle','orientationchange-final'][idx]);
    }, delay));
  };
  const scheduleVisualViewportVars = (delay=48)=>{
    clearTimeout(visualViewportTimer);
    visualViewportTimer=setTimeout(updateVisualViewportVarsOnly, delay);
  };
  window.addEventListener('resize', ()=>scheduleResponsive(120,'resize'));
  window.addEventListener('orientationchange', ()=>{
    updateMobileViewportVars();
    scheduleOrientationStages();
  });
  if(window.visualViewport){
    // v10.0.90: keyboard/address-bar/pinch visual viewport changes update only
    // visual CSS vars. They must not reclassify phone/tablet or redraw WinMTR.
    window.visualViewport.addEventListener('resize', ()=>scheduleVisualViewportVars(32), {passive:true});
    window.visualViewport.addEventListener('scroll', ()=>scheduleVisualViewportVars(64), {passive:true});
  }
  window.addEventListener('pageshow', ()=>scheduleResponsive(120,'pageshow-layout'));
  document.addEventListener('visibilitychange', ()=>{ if(!document.hidden) scheduleResponsive(160,'visibility-layout'); });
}

const VIEW_TITLES = {
  dashboard:'NOC Command Center',
  latency:'Live Monitor',
  destinations:'Destinazioni',
  mtr:'Diagnostica / WinMTR',
  events:'Eventi',
  settings:'Impostazioni',
  about:'Diagnostica App',
  alerts:'Alert'
};
const VIEW_SUBTITLES = {
  dashboard:'Centro operativo premium per monitoraggio, diagnostica, incidenti, export e impostazioni.',
  latency:'Latenza live, grafico, packet loss, uptime e lista monitor in tempo reale.',
  destinations:'Inventario separato per aggiunta, import, filtri, selezione e manutenzione monitor.',
  mtr:'Diagnostica percorso, WinMTR Lite, route status, hop analysis ed export tecnico.',
  events:'Eventi tecnici e incidenti in una sola vista filtrabile.',
  settings:'Tema, performance, storico, soglie e sicurezza locale.',
  about:'Build, sicurezza, percorsi e diagnostica locale.',
  alerts:'Alert tecnici e soglie operative.'
};
function mainWorkspace(){ return $('main.main') || $('.main') || document.scrollingElement || document.documentElement; }
function resetWorkspaceScroll(activeView){
  const targets = [document.scrollingElement, document.documentElement, document.body, mainWorkspace(), activeView].filter(Boolean);
  targets.forEach(el=>{ try{ el.scrollTop = 0; el.scrollLeft = 0; }catch(_e){} });
}
function ensureViewFallback(view, activeView){
  if(!activeView) return false;
  const hasContent = String(activeView.textContent || '').trim().length > 0 || activeView.querySelector('canvas,table,form,button,input,select,textarea,pre,a');
  if(!hasContent){
    console.warn('NOC view fallback: view without visible content', view);
    activeView.innerHTML = `<section class="panel empty-state"><strong>Sezione ${esc(view)} non disponibile</strong><small>La vista esiste ma non ha contenuti caricati. Apri la console DEBUG per i dettagli.</small></section>`;
  }
  return true;
}
function auditNavigationIntegrity(){
  const main = mainWorkspace();
  const views = $$('.view');
  const viewIds = new Set(views.map(v=>String(v.id||'').replace(/^view-/, '')).filter(Boolean));
  const issues = [];
  views.forEach(v=>{ if(main && main !== document.scrollingElement && main !== document.documentElement && !main.contains(v)) issues.push(`${v.id} fuori da main`); });
  $$('[data-view]').forEach(btn=>{ const name = btn.dataset.view; if(name && !viewIds.has(name)) issues.push(`data-view non valido: ${name}`); });
  if(issues.length) console.warn('NOC navigation audit', issues);
  else console.info('NOC navigation audit OK', [...viewIds]);
  return issues;
}
function switchView(view){
  view = String(view || 'dashboard').trim() || 'dashboard';
  if(view === 'reports') view = 'dashboard'; // migrate old navigation preference
  let activeView = $(`#view-${view}`);
  if(!activeView){
    console.warn('Vista non trovata, fallback dashboard:', view);
    view = 'dashboard';
    activeView = $('#view-dashboard');
    toast('Vista non disponibile: torno alla dashboard');
  }
  if(view!=='latency')hideChartTooltip();
  if(view!=='latency'&&document.body.classList.contains('master-chart-focus'))$('#masterFocus')?.click();
  currentView = view;
  if(view !== 'latency' && document.body.classList.contains('noc-live-dock-open')) setNocResponsiveLiveDock(false);
  if(view !== 'latency') setLatencyAddFormOpen(false);
  $$('.view').forEach(v=>v.classList.toggle('active', v === activeView));
  $$('.nav').forEach(b=>b.classList.toggle('active', b.dataset.view === view));
  updateMobileNavActive(view);
  document.body.classList.remove('mobile-nav-hidden-scroll');
  setMobileSectionMenuOpen(false);
  const title = $('#pageTitle');
  if(title) title.textContent = VIEW_TITLES[view] || t(view) || view;
  const sub = $('#pageSubtitle');
  if(sub) sub.textContent = VIEW_SUBTITLES[view] || 'Helix Ops Right Dock';
  resetWorkspaceScroll(activeView);
  ensureViewFallback(view, activeView);
  if(view === 'mtr') { renderSelectedMTR(); updateMTRReport(); updateSessions(); }
  if(view === 'latency' && selectedMonitor) renderHistoricalMonitor(selectedMonitor);
  if(view === 'destinations'){ renderDestinationsPage(); loadTargetSuspensionState(); }
  if(view === 'events') renderUnifiedEvents();
  requestMobileRedraw('switchView');
  scheduleChromeAndroidV1045NativeWinMTRV1088('switch-view');
}


let fullScreenshotBusy = false;

function safeScreenshotText(it, en){ return (settings.language === 'en') ? en : it; }
function remapScreenshotSelector(selector){
  // CSSOM provides selectors separately from declarations. :where has zero
  // specificity; :not(nonexistent-type) restores the original type weight.
  return String(selector || '').replace(/(^|[\s,>+~(])(html|body)(?=([.#:\[\s>{+~),]|$))/g,
    (_match,prefix,tag)=>`${prefix}:where(.noc-screenshot-${tag}):not(noc-screenshot-unmatched)`)
    .replace(/:root\b/g,'.noc-screenshot-html');
}
function remapScreenshotRule(rule){
  if(typeof rule.selectorText==='string' && rule.style){
    return `${remapScreenshotSelector(rule.selectorText)}{${rule.style.cssText}}`;
  }
  if(rule.cssRules && /^@(media|supports|container|layer|scope)\b/i.test(rule.cssText)){
    const head=rule.cssText.slice(0,rule.cssText.indexOf('{'));
    return `${head}{${Array.from(rule.cssRules,remapScreenshotRule).join('\n')}}`;
  }
  return rule.cssText;
}
function escapeSvgStyleText(v){
  return String(v || '').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}
function isTransparentCssColor(v){
  v = String(v || '').trim().toLowerCase();
  return !v || v === 'transparent' || v === 'rgba(0, 0, 0, 0)' || v === 'rgba(0,0,0,0)' || /rgba\([^)]*,\s*0\s*\)$/.test(v);
}
function screenshotResolvedTheme(){
  try{
    if(document.body.classList.contains('theme-deepblue')) return 'deepblue';
    if(document.body.classList.contains('theme-hybrid')) return 'hybrid';
    if(document.body.classList.contains('theme-dark')) return 'dark';
    if(document.body.classList.contains('theme-light')) return 'light';
    return resolvedUiTheme(document.body.dataset.uiTheme || $('#themeMode')?.value || $('#setThemeMode')?.value || settings.uiTheme || localStorage.getItem('nocUiTheme') || 'hybrid');
  }catch{}
  return 'light';
}
function screenshotBackgroundColor(){
  try{
    const bodyStyle = getComputedStyle(document.body);
    const htmlStyle = getComputedStyle(document.documentElement);
    const candidates = [
      bodyStyle.backgroundColor,
      bodyStyle.getPropertyValue('--bg'),
      htmlStyle.backgroundColor,
      htmlStyle.getPropertyValue('--bg')
    ];
    for(const c of candidates){ if(!isTransparentCssColor(c)) return String(c).trim(); }
  }catch{}
  if(screenshotResolvedTheme() === 'deepblue') return '#0C1828';
  return screenshotResolvedTheme() === 'hybrid' ? '#121923' : (screenshotResolvedTheme() === 'dark' ? '#0b1020' : '#f5f7fb');
}
function screenshotTextColor(){
  try{
    const bodyStyle = getComputedStyle(document.body);
    const fromVar = String(bodyStyle.getPropertyValue('--text') || '').trim();
    if(fromVar && !isTransparentCssColor(fromVar)) return fromVar;
    const c = bodyStyle.color;
    if(c && !isTransparentCssColor(c)) return c;
  }catch{}
  if(screenshotResolvedTheme() === 'deepblue') return '#E4ECF6';
  return screenshotResolvedTheme() === 'hybrid' ? '#e6edf7' : (screenshotResolvedTheme() === 'dark' ? '#f1f5f9' : '#0f172a');
}
function copyComputedCssVariables(src, dst){
  try{
    const st = getComputedStyle(src);
    for(let i=0;i<st.length;i++){
      const name = st[i];
      if(name && name.startsWith('--')){
        const value = st.getPropertyValue(name);
        if(value) dst.style.setProperty(name, value.trim());
      }
    }
  }catch(e){ console.warn('screenshot css variable copy skipped', e); }
}
function collectScreenshotCSS(width, height){
  const chunks = [];
  for(const sheet of Array.from(document.styleSheets || [])){
    try{
      if(sheet.cssRules){
        chunks.push(Array.from(sheet.cssRules,remapScreenshotRule).join('\n'));
      }
    }catch{}
  }
  const bg = screenshotBackgroundColor();
  const fg = screenshotTextColor();
  chunks.push(`
    .noc-screenshot-html,.noc-screenshot-root{margin:0!important;padding:0!important;width:${width}px!important;min-width:${width}px!important;max-width:${width}px!important;min-height:${height}px!important;background:${bg}!important;overflow:hidden!important;}
    .noc-screenshot-root{position:relative!important;color:${fg}!important;}
    .noc-screenshot-body{position:relative!important;margin:0!important;width:${width}px!important;min-width:${width}px!important;max-width:${width}px!important;min-height:${height}px!important;background:${bg}!important;color:${fg}!important;overflow:hidden!important;contain:none!important;}
    .noc-screenshot-body *{box-sizing:border-box;animation:none!important;transition:none!important;caret-color:transparent!important;scroll-behavior:auto!important;}
    .noc-screenshot-body script,.noc-screenshot-body template,.noc-screenshot-body .toast,.noc-screenshot-body .screenshot-hidden-live{display:none!important;visibility:hidden!important;opacity:0!important;pointer-events:none!important;}
    .noc-screenshot-body .view:not(.active){display:none!important;}
    .noc-screenshot-body .view.active{visibility:visible!important;opacity:1!important;contain:none!important;}
    .noc-screenshot-body canvas,.noc-screenshot-body img,.noc-screenshot-body svg{max-width:100%;}
    .noc-screenshot-body .main{overflow:visible!important;overflow-y:visible!important;}
    .noc-screenshot-body .screenshot-fixed-visible{transform:none!important;}
    .noc-screenshot-body .screenshot-preserve-scroll{scrollbar-width:thin!important;}
    .noc-screenshot-body .screenshot-scroll-locked{overflow:hidden!important;scrollbar-width:none!important;}
    .noc-screenshot-body .screenshot-virtual-list-visible-window .sentinel-virtual-spacer{height:auto!important;min-height:0!important;}
    .noc-screenshot-body .screenshot-virtual-list-visible-window .sentinel-virtual-window{position:relative!important;transform:translateY(0)!important;top:0!important;}
    .noc-screenshot-body .screenshot-scroll-window{will-change:auto!important;}
  `);
  return chunks.join('\n');
}
// Snapshot only the properties that affect glyphs, not the live layout or renderer.
const SCREENSHOT_TYPOGRAPHY_R10 = ['font-family','font-size','font-weight','font-style','font-stretch','font-variant-numeric','font-variant-ligatures','font-feature-settings','font-kerning','font-optical-sizing','letter-spacing','word-spacing','line-height','text-transform','text-align','color'];
function screenshotComputedPropertiesR10(el, props){
  const st=getComputedStyle(el);
  return props.map(name=>[name,st.getPropertyValue(name)]).filter(([,value])=>value);
}
function screenshotApplyPropertiesR10(el, props){
  for(const [name,value] of props) el.style.setProperty(name,value,'important');
}
function screenshotMetricSnapshotR10(){
  const grid=document.querySelector('#nocLiveLayout .latency-metric-cards');
  if(!grid || !grid.getClientRects().length)return null;
  const cs=getComputedStyle(grid);
  const cards=[...grid.querySelectorAll('.card.stat')];
  const snapshots=cards.map(card=>({
    box:screenshotComputedPropertiesR10(card,['padding-top','padding-right','padding-bottom','padding-left','border-radius','min-height','row-gap','column-gap']),
    text:[...card.querySelectorAll('span,strong,em,b,small')].map(el=>screenshotComputedPropertiesR10(el,SCREENSHOT_TYPOGRAPHY_R10))
  }));
  return {columns:cs.gridTemplateColumns.split(/\s+/).filter(t=>parseFloat(t)>0).length||1,gap:cs.gap,cards:snapshots};
}
function screenshotTextElementR10(el){
  return el===document.body || /^(BUTTON|INPUT|SELECT|TEXTAREA|OPTION)$/.test(el.tagName) || [...el.childNodes].some(n=>n.nodeType===3 && n.textContent.trim());
}
function screenshotTypographySnapshotR10(){
  const byElement=new WeakMap(),byId=new Map();
  for(const el of [document.body,...document.body.querySelectorAll('*')]){
    if(!screenshotTextElementR10(el) || !el.getClientRects().length)continue;
    const props=screenshotComputedPropertiesR10(el,SCREENSHOT_TYPOGRAPHY_R10);
    byElement.set(el,props);if(el.id)byId.set(el.id,props);
  }
  return {byElement,byId,metrics:screenshotMetricSnapshotR10()};
}
function screenshotCopyTypographyR10(source, clone, snapshot){
  const metrics=snapshot?.metrics;
  const originals=[source,...source.querySelectorAll('*')];
  const copies=[clone,...clone.querySelectorAll('*')];
  originals.forEach((el,i)=>{
    const target=copies[i];
    if(!target?.style || !el.getClientRects().length)return;
    if(i===0 || screenshotTextElementR10(el)){
      const props=snapshot?.byElement.get(el) || (el.id && snapshot?.byId.get(el.id)) || screenshotComputedPropertiesR10(el,SCREENSHOT_TYPOGRAPHY_R10);
      screenshotApplyPropertiesR10(target,props);
    }
  });
  const grid=clone.querySelector('#nocLiveLayout .latency-metric-cards') || clone.querySelector('.latency-metric-cards');
  if(!grid || !metrics)return;
  grid.style.setProperty('grid-template-columns',`repeat(${metrics.columns},minmax(0,1fr))`,'important');
  grid.style.setProperty('gap',metrics.gap,'important');
  [...grid.querySelectorAll('.card.stat')].forEach((card,i)=>{
    const old=metrics.cards[i];if(!old)return;
    screenshotApplyPropertiesR10(card,old.box);
    screenshotApplyPropertiesR10(card,[['box-sizing','border-box'],['min-width','0'],['max-width','100%'],['height','auto'],['max-height','none']]);
    [...card.querySelectorAll('span,strong,em,b,small')].forEach((el,j)=>{
      if(old.text[j])screenshotApplyPropertiesR10(el,old.text[j]);
      screenshotApplyPropertiesR10(el,[['min-width','0'],['max-width','100%'],['white-space','normal'],['overflow-wrap','anywhere'],['overflow','visible'],['text-overflow','clip']]);
      if(el.tagName==='STRONG'){
        el.style.setProperty('display','block','important');
        el.style.setProperty('width','auto','important');
      }
    });
  });
}
function cloneFormState(source, clone){
  try{
    const src = Array.from(source.querySelectorAll('input,textarea,select,details'));
    const dst = Array.from(clone.querySelectorAll('input,textarea,select,details'));
    src.forEach((el, idx)=>{
      const target = dst[idx];
      if(!target) return;
      const tag = String(el.tagName || '').toLowerCase();
      if(tag === 'input'){
        const type = String(el.type || '').toLowerCase();
        if(type === 'checkbox' || type === 'radio'){
          if(el.checked) target.setAttribute('checked','checked'); else target.removeAttribute('checked');
          target.checked = el.checked;
        }else{
          target.setAttribute('value', el.value || '');
          target.value = el.value || '';
        }
      }else if(tag === 'textarea'){
        target.textContent = el.value || '';
        target.value = el.value || '';
      }else if(tag === 'select'){
        target.value = el.value;
        Array.from(target.options || []).forEach((opt, i)=>{
          const selected = !!(el.options && el.options[i] && el.options[i].selected);
          opt.selected = selected;
          if(selected) opt.setAttribute('selected','selected'); else opt.removeAttribute('selected');
        });
      }else if(tag === 'details'){
        target.open = el.open;
        if(el.open) target.setAttribute('open',''); else target.removeAttribute('open');
      }
    });
  }catch(e){ console.warn('form state screenshot sync skipped', e); }
}
function cloneCanvasContent(source, clone){
  const srcCanvases = Array.from(source.querySelectorAll('canvas'));
  const cloneCanvases = Array.from(clone.querySelectorAll('canvas'));
  srcCanvases.forEach((canvas, idx)=>{
    const target = cloneCanvases[idx];
    if(!target) return;
    try{
      const img = document.createElement('img');
      img.src = canvas.toDataURL('image/png');
      img.width = canvas.width || canvas.clientWidth || 800;
      img.height = canvas.height || canvas.clientHeight || 260;
      img.style.width = (canvas.clientWidth || canvas.width || 800) + 'px';
      img.style.height = (canvas.clientHeight || canvas.height || 260) + 'px';
      img.style.maxWidth = '100%';
      img.className = canvas.className || '';
      target.replaceWith(img);
    }catch(e){ console.warn('canvas screenshot conversion skipped', e); }
  });
}

function materializeScrollableScreenshotState(source, clone, mode=screenshotCaptureModeV813){
  try{
    const srcNodes = [source, ...Array.from(source.querySelectorAll('*'))];
    const dstNodes = [clone, ...Array.from(clone.querySelectorAll('*'))];
    srcNodes.forEach((el, idx)=>{
      const target = dstNodes[idx];
      if(!target || target === clone || el === document.body || el === document.documentElement) return;
      const cs = getComputedStyle(el);
      const isScrollable = /(auto|scroll)/.test(cs.overflow + cs.overflowY + cs.overflowX) && (el.scrollHeight > el.clientHeight + 2 || el.scrollWidth > el.clientWidth + 2 || el.scrollTop || el.scrollLeft);
      if(!isScrollable) return;
      const rect = el.getBoundingClientRect();
      if(rect.width <= 1 || rect.height <= 1) return;
      const cls = el.classList || {contains:()=>false};
      const isVirtualMonitorList = cls.contains('virtualized-monitor-list') || target.querySelector('.sentinel-virtual-spacer .sentinel-virtual-window');
      const isPrimaryLayoutScroll = el === document.querySelector('.main') || el === document.querySelector('.shell') || el === screenshotActiveViewV1034() || cls.contains('main') || cls.contains('shell') || cls.contains('view');
      if(screenshotIsWysiwygModeV1036(mode) && isPrimaryLayoutScroll && !isVirtualMonitorList){
        // v10.0.53: espande solo i contenitori principali della pagina,
        // cioe quello che esiste davvero nella vista corrente. Non espande
        // pannelli secondari/listbox/finestre scrollabili interne.
        const fullW = Math.ceil(Math.max(rect.width || 0, el.clientWidth || 0));
        const fullH = Math.ceil(Math.max(el.scrollHeight || 0, rect.height || 0, el.clientHeight || 0));
        target.classList && target.classList.add('screenshot-expand-layout-v1052');
        target.style.setProperty('width', Math.max(1, fullW) + 'px', 'important');
        target.style.setProperty('max-width', '100%', 'important');
        target.style.setProperty('height', Math.max(1, fullH) + 'px', 'important');
        target.style.setProperty('min-height', Math.max(1, fullH) + 'px', 'important');
        target.style.setProperty('max-height', 'none', 'important');
        target.style.setProperty('overflow', 'visible', 'important');
        target.style.setProperty('overflow-y', 'visible', 'important');
        target.scrollTop = 0;
        target.scrollLeft = 0;
        return;
      }
      target.classList && target.classList.add('screenshot-scroll-locked');
      target.style.setProperty('width', Math.round(rect.width) + 'px', 'important');
      target.style.setProperty('height', Math.round(rect.height) + 'px', 'important');
      target.style.setProperty('max-height', Math.round(rect.height) + 'px', 'important');
      target.style.setProperty('overflow', 'hidden', 'important');
      target.style.setProperty('overflow-x', 'hidden', 'important');
      target.style.setProperty('overflow-y', 'hidden', 'important');
      target.style.setProperty('scrollbar-width', 'none', 'important');
      if(isVirtualMonitorList){
        target.classList && target.classList.add('screenshot-virtual-list-visible-window');
        const spacer = target.querySelector('.sentinel-virtual-spacer');
        const win = target.querySelector('.sentinel-virtual-window');
        if(spacer){
          spacer.style.setProperty('height', 'auto', 'important');
          spacer.style.setProperty('min-height', '0', 'important');
          spacer.style.setProperty('position', 'relative', 'important');
        }
        if(win){
          win.style.setProperty('position', 'relative', 'important');
          win.style.setProperty('transform', 'translateY(0)', 'important');
          win.style.setProperty('left', '0', 'important');
          win.style.setProperty('right', '0', 'important');
          win.style.setProperty('top', '0', 'important');
        }
        return;
      }
      const scrollTop = Math.max(0, Math.round(el.scrollTop || 0));
      const scrollLeft = Math.max(0, Math.round(el.scrollLeft || 0));
      if(!scrollTop && !scrollLeft) return;
      const wrapper = document.createElement('div');
      wrapper.className = 'screenshot-scroll-window';
      wrapper.style.setProperty('transform', `translate(${-scrollLeft}px, ${-scrollTop}px)`, 'important');
      wrapper.style.setProperty('transform-origin', '0 0', 'important');
      wrapper.style.setProperty('width', Math.max(el.scrollWidth || rect.width, rect.width) + 'px', 'important');
      wrapper.style.setProperty('min-height', Math.max(el.scrollHeight || rect.height, rect.height) + 'px', 'important');
      while(target.firstChild) wrapper.appendChild(target.firstChild);
      target.appendChild(wrapper);
    });
  }catch(e){ console.warn('scroll state screenshot materialization skipped', e); }
}
function elementReallyHiddenForScreenshot(el){
  try{
    if(!el || el === document.body || el === document.documentElement) return false;
    if(el.hidden || el.getAttribute('hidden') !== null || el.getAttribute('aria-hidden') === 'true') return true;
    const st = getComputedStyle(el);
    const opacity = Number.parseFloat(st.opacity || '1');
    if(st.display === 'none' || st.visibility === 'hidden' || opacity <= 0.01) return true;
    const rect = el.getBoundingClientRect();
    const vw = window.innerWidth || document.documentElement.clientWidth || 0;
    const vh = window.innerHeight || document.documentElement.clientHeight || 0;
    const cls = el.classList || {contains:()=>false};
    const floatingOrDrawer = cls.contains('latency-side') || cls.contains('right-dock-menu') || cls.contains('dropdown') || cls.contains('popover') || cls.contains('modal') || cls.contains('drawer') || cls.contains('menu') || el.getAttribute('role') === 'dialog' || el.getAttribute('role') === 'menu';
    if(floatingOrDrawer){
      if(st.pointerEvents === 'none') return true;
      if(rect.width <= 1 || rect.height <= 1) return true;
      if(rect.right <= 0 || rect.bottom <= 0 || rect.left >= vw || rect.top >= vh) return true;
    }
  }catch{}
  return false;
}
function syncLiveVisibilityState(source, clone){
  try{
    const srcNodes = [source, ...Array.from(source.querySelectorAll('*'))];
    const dstNodes = [clone, ...Array.from(clone.querySelectorAll('*'))];
    srcNodes.forEach((el, idx)=>{
      const target = dstNodes[idx];
      if(!target || target === clone) return;
      if(elementReallyHiddenForScreenshot(el)){
        target.classList && target.classList.add('screenshot-hidden-live');
        try{
          target.style.setProperty('display','none','important');
          target.style.setProperty('visibility','hidden','important');
          target.style.setProperty('opacity','0','important');
          target.style.setProperty('pointer-events','none','important');
        }catch{}
        return;
      }
      const cls = el.classList || {contains:()=>false};
      const floating = cls.contains('latency-side') || cls.contains('right-dock-menu') || cls.contains('dropdown') || cls.contains('popover') || cls.contains('modal') || el.getAttribute('role') === 'dialog' || el.getAttribute('role') === 'menu';
      if(floating){
        try{
          const rect = el.getBoundingClientRect();
          const cs = getComputedStyle(el);
          if(cs.position === 'fixed'){
            target.classList && target.classList.add('screenshot-fixed-visible');
            target.style.setProperty('position','fixed','important');
            target.style.setProperty('left', Math.round(rect.left) + 'px','important');
            target.style.setProperty('top', Math.round(rect.top) + 'px','important');
            target.style.setProperty('right','auto','important');
            target.style.setProperty('bottom','auto','important');
            target.style.setProperty('width', Math.round(rect.width) + 'px','important');
            target.style.setProperty('max-width', Math.round(rect.width) + 'px','important');
            target.style.setProperty('height', Math.round(rect.height) + 'px','important');
            target.style.setProperty('max-height', Math.round(rect.height) + 'px','important');
          }
        }catch{}
      }
      try{
        const cs = getComputedStyle(el);
        const scrollable = /(auto|scroll)/.test(cs.overflow + cs.overflowY + cs.overflowX) && ((el.scrollTop || el.scrollLeft) || el.scrollHeight > el.clientHeight || el.scrollWidth > el.clientWidth);
        if(scrollable){
          target.classList && target.classList.add('screenshot-preserve-scroll');
          target.scrollTop = el.scrollTop || 0;
          target.scrollLeft = el.scrollLeft || 0;
        }
      }catch{}
    });
  }catch(e){ console.warn('live visibility screenshot sync skipped', e); }
}
async function canvasToPngDataURL(canvas){
  if(canvas.toBlob){
    const blob = await new Promise((resolve,reject)=>{
      try{ canvas.toBlob(b=>b?resolve(b):reject(new Error('PNG blob non generato')), 'image/png'); }
      catch(e){ reject(e); }
    });
    return await new Promise((resolve,reject)=>{
      const reader = new FileReader();
      reader.onload = ()=>resolve(reader.result);
      reader.onerror = ()=>reject(reader.error || new Error('lettura PNG fallita'));
      reader.readAsDataURL(blob);
    });
  }
  return canvas.toDataURL('image/png');
}
async function saveScreenshotData(imageData, section, target){
  return post('/api/screenshots/save', {section, target, timestamp:new Date().toISOString(), imageData});
}

/* v8.1.3 Screenshot WYSIWYG / long-name capture override */
let screenshotCaptureModeV813 = 'full';
let screenshotCaptureActiveV813 = false;
let screenshotHideNavigationV1033 = false;
const SCREENSHOT_CLEAN_MODES_V1033 = new Set(['clean','current','monitor','chart','no-side']);
const SCREENSHOT_WYSIWYG_MODES_V1036 = new Set(['full']);

const SCREENSHOT_WIDTH_LOCK_MIN_MOBILE_V1034 = 360;
const SCREENSHOT_WIDTH_LOCK_MIN_DESKTOP_V1034 = 720;
function screenshotIsCleanModeV1034(mode=screenshotCaptureModeV813){
  const m = String(mode || 'clean');
  // v10.0.38: Screenshot completo is WYSIWYG, not clean/no-navigation.
  if(SCREENSHOT_WYSIWYG_MODES_V1036.has(m)) return false;
  return SCREENSHOT_CLEAN_MODES_V1033.has(m);
}
function screenshotIsWysiwygModeV1036(mode=screenshotCaptureModeV813){
  return SCREENSHOT_WYSIWYG_MODES_V1036.has(String(mode || 'full'));
}
function screenshotIsMobileV1034(){
  try{
    return document.body.classList.contains('android-phone') || document.body.classList.contains('android-tablet') || document.body.classList.contains('android-mobile') || document.body.classList.contains('mobile-portrait') || document.body.classList.contains('mobile-landscape') || (window.matchMedia && window.matchMedia('(hover:none) and (pointer:coarse)').matches);
  }catch{}
  return false;
}
function screenshotActiveViewV1034(){
  return document.querySelector(`#view-${currentView}.view`) || document.querySelector('.view.active') || document.querySelector('#view-dashboard');
}
function screenshotShellV1034(){
  return document.querySelector('.main') || document.querySelector('.shell') || document.querySelector('.app-shell') || document.body;
}
function screenshotBoxWidthV1034(el){
  if(!el) return 0;
  try{
    const r = el.getBoundingClientRect ? el.getBoundingClientRect() : null;
    return Math.ceil(Math.max(el.scrollWidth || 0, el.offsetWidth || 0, el.clientWidth || 0, r?.width || 0));
  }catch{}
  return 0;
}
function screenshotBoxHeightV1034(el){
  if(!el) return 0;
  try{
    const r = el.getBoundingClientRect ? el.getBoundingClientRect() : null;
    return Math.ceil(Math.max(el.scrollHeight || 0, el.offsetHeight || 0, el.clientHeight || 0, r?.height || 0));
  }catch{}
  return 0;
}

function screenshotScrollableBottomV1051(root){
  // v10.0.53: non stimare l'altezza partendo da ogni scroll interno.
  // Lo screenshot deve catturare la pagina reale/renderizzata e non espandere
  // liste, pannelli o contenitori secondari che nella UI sono finestre scrollabili.
  return 0;
}
function resolveScreenshotTargetV1034(source, mode=screenshotCaptureModeV813){
  const m = String(mode || 'clean');
  const clean = screenshotIsCleanModeV1034(m);
  const active = screenshotActiveViewV1034();
  const shell = screenshotShellV1034();
  const viewportWidth = Math.ceil(window.innerWidth || document.documentElement?.clientWidth || document.body?.clientWidth || 390);
  let target = source || active || shell || document.body;
  const w = screenshotBoxWidthV1034(target);
  // v10.0.34 width lock: if the chosen node is a narrow inner column, capture
  // the active view or the app shell instead. This is only used for screenshots.
  if(clean && target !== document.body && (w < 280 || w < Math.min(320, viewportWidth * 0.72))){
    const activeW = screenshotBoxWidthV1034(active);
    if(active && activeW >= 280) target = active;
    else if(shell) target = shell;
  }
  if(clean && m === 'clean' && active) target = active;
  return target || document.body;
}
function screenshotSafeWidthV1034(source, mode=screenshotCaptureModeV813){
  const doc = document.documentElement;
  const body = document.body;
  const viewportWidth = Math.ceil(window.innerWidth || doc?.clientWidth || body?.clientWidth || 390);
  const mobile = screenshotIsMobileV1034();
  const minWidth = mobile ? SCREENSHOT_WIDTH_LOCK_MIN_MOBILE_V1034 : SCREENSHOT_WIDTH_LOCK_MIN_DESKTOP_V1034;
  const active = screenshotActiveViewV1034();
  const shell = screenshotShellV1034();
  const candidates = [viewportWidth, screenshotBoxWidthV1034(source), screenshotBoxWidthV1034(active), screenshotBoxWidthV1034(shell), minWidth].filter(Boolean);
  let width = Math.ceil(Math.max(...candidates));
  if(source && source !== document.body && mode !== 'full' && mode !== 'no-side') width += 36;
  // Keep mobile captures faithful but never allow tiny broken columns.
  const upper = mobile ? 1400 : 12000;
  return Math.min(Math.max(width, minWidth), upper);
}
function screenshotContentHeightV1034(source, width, mode=screenshotCaptureModeV813){
  const doc = document.documentElement;
  const body = document.body;
  const viewportHeight = Math.ceil(window.innerHeight || doc?.clientHeight || body?.clientHeight || 800);
  const clean = screenshotIsCleanModeV1034(mode);
  const scoped = source && source !== document.body && mode !== 'no-side';
  if(scoped || clean){
    const target = source && source !== document.body ? source : (screenshotActiveViewV1034() || source || body);
    const h = screenshotBoxHeightV1034(target);
    // v10.0.34 crop: use content height, not the full viewport, to avoid large
    // empty tails in clean report screenshots.
    return Math.min(Math.max(Math.ceil(h + 36), 260), 36000);
  }
  let height = Math.max(viewportHeight, doc?.scrollHeight || 0, body?.scrollHeight || 0);
  const main = document.querySelector('.main');
  if(main){
    try{
      const r = main.getBoundingClientRect();
      const scrollY = window.scrollY || doc?.scrollTop || body?.scrollTop || 0;
      height = Math.max(height, Math.ceil(r.top + scrollY + Math.max(main.scrollHeight || 0, main.offsetHeight || 0, r.height)));
    }catch{}
  }
  const activeView = screenshotActiveViewV1034();
  if(activeView){
    try{
      const r = activeView.getBoundingClientRect();
      const scrollY = window.scrollY || doc?.scrollTop || body?.scrollTop || 0;
      height = Math.max(height, Math.ceil(r.top + scrollY + Math.max(activeView.scrollHeight || 0, activeView.offsetHeight || 0, r.height)) + 24);
    }catch{}
  }
  if(screenshotIsWysiwygModeV1036(mode)){
    height = Math.max(height, screenshotScrollableBottomV1051(body), screenshotScrollableBottomV1051(activeView));
  }
  return Math.min(Math.max(height, viewportHeight), 48000);
}
function applyScreenshotClonePrivacyV1034(root, mode=screenshotCaptureModeV813){
  const clean = screenshotIsCleanModeV1034(mode);
  if(!root || !clean) return;
  root.classList && root.classList.add('screenshot-clean-v1034','screenshot-width-lock-v1034','screenshot-crop-content-v1034');
  if(String(currentView || '').toLowerCase() === 'settings') root.classList && root.classList.add('screenshot-privacy-mode-v1034');
  try{
    // Clean reports should not expose local Windows paths, session details, QR
    // links or password fields. Normal UI and real settings are not changed.
    if(String(currentView || '').toLowerCase() === 'settings'){
      ['#pathsInfo','#dashboardAccessInfo','#applicationHealthInfo'].forEach(sel=>{
        root.querySelectorAll(sel).forEach(el=>{
          el.textContent = safeScreenshotText('Nascosto nello screenshot privacy.', 'Hidden in privacy screenshot.');
          el.classList.add('screenshot-sensitive-masked-v1034');
        });
      });
      root.querySelectorAll('.lan-qr-wrap,#lanQrCanvas').forEach(el=>el.classList.add('screenshot-sensitive-hidden-v1034'));
      root.querySelectorAll('input[type="password"]').forEach(el=>{ el.setAttribute('value',''); el.setAttribute('placeholder', safeScreenshotText('Nascosto in screenshot privacy','Hidden in privacy screenshot')); });
    }
    root.querySelectorAll('.mobile-bottom-nav').forEach(el=>el.classList.add('screenshot-hidden-navigation-v1034'));
    root.querySelectorAll('.v813-screenshot-menu,.v1033-screenshot-menu,.v1035-screenshot-menu,.toast,.chart-tooltip').forEach(el=>el.remove());
  }catch(e){ console.warn('screenshot privacy cleanup skipped', e); }

}
function applyScreenshotClonePrivacyV1036(root, mode=screenshotCaptureModeV813){
  if(!root || !screenshotIsWysiwygModeV1036(mode)) return;
  root.classList && root.classList.add('screenshot-wysiwyg-v1036','screenshot-width-lock-v1036','screenshot-crop-content-v1036');
  try{
    // WYSIWYG full capture keeps visible UI structure. On Settings only, mask
    // sensitive local paths/session details without hiding the entire blocks.
    if(String(currentView || '').toLowerCase() === 'settings'){
      root.classList && root.classList.add('screenshot-privacy-mode-v1036');
      ['#pathsInfo','#dashboardAccessInfo','#applicationHealthInfo'].forEach(sel=>{
        root.querySelectorAll(sel).forEach(el=>{
          el.textContent = safeScreenshotText('•••• Nascosto nello screenshot.', '•••• Hidden in screenshot.');
          el.classList.add('screenshot-sensitive-masked-v1036');
        });
      });
      root.querySelectorAll('input[type="password"]').forEach(el=>{
        el.setAttribute('value','');
        el.setAttribute('placeholder', safeScreenshotText('•••• nascosto nello screenshot','•••• hidden in screenshot'));
      });
      root.querySelectorAll('a[href],input[value],textarea').forEach(el=>{
        const txt = String(el.value || el.getAttribute('href') || el.textContent || '');
        if(/(token=|X-NOC-Token|[A-Z]:\\|\\\\|\/mnt\/|\/home\/|https?:\/\/)/i.test(txt)){
          if('value' in el) el.value = '••••';
          if(el.hasAttribute('href')) el.setAttribute('href','#');
          if(el.textContent) el.textContent = '••••';
          el.classList.add('screenshot-sensitive-masked-v1036');
        }
      });
    }
    root.querySelectorAll('.v813-screenshot-menu,.v1033-screenshot-menu,.v1035-screenshot-menu,.toast,.chart-tooltip').forEach(el=>el.remove());
  }catch(e){ console.warn('screenshot WYSIWYG privacy cleanup skipped', e); }
}

function screenshotModeLabelV813(mode){
  switch(mode){
    case 'clean': return safeScreenshotText('pulito-senza-navigazione','clean-no-navigation');
    case 'current': return safeScreenshotText('vista-corrente-pulita','clean-current-view');
    case 'monitor': return safeScreenshotText('monitor-selezionato','selected-monitor');
    case 'chart': return safeScreenshotText('grafico','chart');
    case 'no-side': return safeScreenshotText('vista-senza-pannello','no-side-panel');
    default: return safeScreenshotText('vista-completa','full-view');
  }
}
function screenshotCleanSectionLabelV1033(view=currentView){
  const v = String(view || 'dashboard').toLowerCase();
  if(v === 'dashboard') return 'NOC_Dashboard';
  if(v === 'latency') return 'NOC_Monitor_Live';
  if(v === 'destinations') return 'NOC_Destinazioni';
  if(v === 'mtr') return 'NOC_WinMTR';
  if(v === 'events') return 'NOC_Eventi';
  if(v === 'status') return 'NOC_Storico_Stato';
  if(v === 'settings') return 'NOC_Impostazioni';
  return 'NOC_' + v.replace(/[^a-z0-9]+/gi, '_').replace(/^_+|_+$/g, '');
}
function activeScreenshotElement(mode=screenshotCaptureModeV813){
  const m = String(mode || 'full');
  // v10.0.38: Screenshot completo is WYSIWYG. Capture the app DOM as it is
  // visible, including topbar/header/pill and mobile bottom navigation.
  if(m === 'full') return document.body || screenshotActiveViewV1034() || $('#view-dashboard');
  if(m === 'monitor') return resolveScreenshotTargetV1034(document.querySelector('#view-latency .latency-detail-pane') || document.querySelector('#view-latency .latency-single-page-panel') || screenshotActiveViewV1034() || document.body, m);
  if(m === 'chart') return resolveScreenshotTargetV1034(document.querySelector('#view-latency .latency-single-page-panel') || document.querySelector('#view-latency .pro-latency-chart') || screenshotActiveViewV1034() || document.body, m);
  if(m === 'current' || m === 'clean') return resolveScreenshotTargetV1034(screenshotActiveViewV1034() || $('#view-dashboard') || document.body, m);
  if(m === 'no-side') return resolveScreenshotTargetV1034(screenshotActiveViewV1034() || $('#view-dashboard') || document.body, m);
  return resolveScreenshotTargetV1034(screenshotActiveViewV1034() || $('#view-dashboard') || document.body, m);
}
function screenshotPageMetrics(){
  const mode = screenshotCaptureModeV813 || 'full';
  const initialSource = activeScreenshotElement(mode);
  const source = resolveScreenshotTargetV1034(initialSource, mode);
  const width = screenshotSafeWidthV1034(source, mode);
  const height = screenshotContentHeightV1034(source, width, mode);
  return {width, height};
}

function screenshotExtraCSSV813(width,height){
  const bg = screenshotBackgroundColor();
  return `
    .noc-screenshot-body .v813-screenshot-menu{display:none!important;}
    .noc-screenshot-body.screenshot-hide-navigation .mobile-bottom-nav,
    .noc-screenshot-body.screenshot-clean-v1033 .mobile-bottom-nav{display:none!important;visibility:hidden!important;opacity:0!important;pointer-events:none!important;}
    .noc-screenshot-body.screenshot-clean-v1033 .main{padding-bottom:18px!important;}
    .noc-screenshot-body.screenshot-clean-v1033 .topbar{position:relative!important;top:auto!important;}
    .noc-screenshot-body.screenshot-no-right-panel .sentinel-right-panel{display:none!important;}
    .noc-screenshot-body.screenshot-no-right-panel .latency-kuma-page{grid-template-columns:1fr!important;}
    .noc-screenshot-body.screenshot-no-right-panel .sentinel-center-pane{padding-right:20px!important;}
    .noc-screenshot-body.screenshot-scope-monitor,.noc-screenshot-body.screenshot-scope-chart,.noc-screenshot-body.screenshot-scope-current{padding:18px!important;background:${bg}!important;}
    .noc-screenshot-body.screenshot-scope-current>.view{width:100%!important;max-width:none!important;display:block!important;visibility:visible!important;opacity:1!important;}
    .noc-screenshot-body.screenshot-scope-monitor>.latency-detail-pane{width:100%!important;max-width:none!important;display:grid!important;gap:18px!important;}
    .noc-screenshot-body.screenshot-scope-chart>.latency-single-page-panel{width:100%!important;max-width:none!important;}
    .noc-screenshot-body .latency-selected-hero{min-height:auto!important;overflow:visible!important;}
    .noc-screenshot-body .latency-hero-main{display:grid!important;grid-template-columns:minmax(0,1fr) auto!important;align-items:start!important;gap:16px!important;min-height:auto!important;}
    .noc-screenshot-body .latency-hero-title,.noc-screenshot-body .latency-hero-title h2,.noc-screenshot-body .latency-hero-title p,.noc-screenshot-body .latency-hero-title small{position:relative!important;z-index:1!important;white-space:normal!important;overflow:visible!important;max-width:100%!important;}
    .noc-screenshot-body .latency-hero-title h2{display:block!important;line-height:1.16!important;-webkit-line-clamp:unset!important;}
    .noc-screenshot-body .latency-hero-status{position:relative!important;z-index:2!important;min-width:132px!important;align-self:start!important;}
    .noc-screenshot-body .sentinel-monitor-card .sentinel-monitor-info strong{white-space:normal!important;display:-webkit-box!important;-webkit-line-clamp:2!important;-webkit-box-orient:vertical!important;}
    .noc-screenshot-body .pro-latency-chart,.noc-screenshot-body .chart-shell.pro-latency-chart{overflow:visible!important;min-height:260px!important;max-height:none!important;}
    .noc-screenshot-body .pro-latency-chart canvas,.noc-screenshot-body .pro-latency-chart img{width:100%!important;max-width:100%!important;min-height:220px!important;height:auto!important;object-fit:contain!important;}
    .noc-screenshot-body.screenshot-clean-v1033 .screenshot-excluded{display:none!important;}
    .noc-screenshot-body.screenshot-clean-v1034,.noc-screenshot-body.screenshot-width-lock-v1034{width:${width}px!important;min-width:${width}px!important;max-width:${width}px!important;overflow:visible!important;}
    .noc-screenshot-body.screenshot-clean-v1034 .mobile-bottom-nav,.noc-screenshot-body.screenshot-hide-navigation-v1034 .mobile-bottom-nav,.noc-screenshot-body .screenshot-hidden-navigation-v1034{display:none!important;visibility:hidden!important;opacity:0!important;pointer-events:none!important;}
    .noc-screenshot-body.screenshot-clean-v1034 .topbar,.noc-screenshot-body.screenshot-clean-v1034 .sentinel-topbar{display:none!important;visibility:hidden!important;height:0!important;min-height:0!important;margin:0!important;padding:0!important;overflow:hidden!important;}
    .noc-screenshot-body.screenshot-clean-v1034 .main,.noc-screenshot-body.screenshot-clean-v1034 .shell{padding-bottom:12px!important;min-height:auto!important;height:auto!important;overflow:visible!important;}
    .noc-screenshot-body.screenshot-clean-v1034 .screenshot-selected-scope{width:100%!important;max-width:100%!important;min-width:0!important;margin:0!important;overflow:visible!important;}
    .noc-screenshot-body.screenshot-crop-content-v1034{min-height:${height}px!important;height:auto!important;}
    .noc-screenshot-body.screenshot-privacy-mode-v1034 .screenshot-sensitive-hidden-v1034,.noc-screenshot-body.screenshot-privacy-mode-v1034 .lan-qr-wrap{display:none!important;visibility:hidden!important;}
    .noc-screenshot-body.screenshot-privacy-mode-v1034 .screenshot-sensitive-masked-v1034{white-space:pre-wrap!important;min-height:auto!important;color:var(--muted,#94a3b8)!important;}
    .noc-screenshot-body.screenshot-clean-v1034 .pro-latency-chart,.noc-screenshot-body.screenshot-clean-v1034 .chart-shell.pro-latency-chart{min-height:260px!important;max-height:none!important;overflow:visible!important;contain:none!important;}
    .noc-screenshot-body.screenshot-clean-v1034 #detailMetricChart{min-height:220px!important;max-height:none!important;object-fit:contain!important;}

    .noc-screenshot-body.screenshot-clean-v1035,.noc-screenshot-body.screenshot-width-lock-v1035{width:${width}px!important;min-width:${width}px!important;max-width:${width}px!important;overflow:visible!important;contain:none!important;}
    .noc-screenshot-body.screenshot-clean-v1035 .mobile-bottom-nav,.noc-screenshot-body.screenshot-hide-navigation-v1035 .mobile-bottom-nav{display:none!important;visibility:hidden!important;opacity:0!important;pointer-events:none!important;}
    .noc-screenshot-body.screenshot-clean-v1035 .topbar,.noc-screenshot-body.screenshot-clean-v1035 .sentinel-topbar,.noc-screenshot-body.screenshot-clean-v1035 .v813-screenshot-menu,.noc-screenshot-body.screenshot-clean-v1035 .v1033-screenshot-menu,.noc-screenshot-body.screenshot-clean-v1035 .v1035-screenshot-menu{display:none!important;visibility:hidden!important;height:0!important;min-height:0!important;margin:0!important;padding:0!important;overflow:hidden!important;}
    .noc-screenshot-body.screenshot-clean-v1035 .screenshot-selected-scope{width:100%!important;min-width:0!important;max-width:100%!important;margin:0!important;overflow:visible!important;contain:none!important;}
    .noc-screenshot-body.screenshot-clean-v1035 .pro-latency-chart,.noc-screenshot-body.screenshot-clean-v1035 .chart-shell.pro-latency-chart{min-height:260px!important;max-height:none!important;overflow:visible!important;contain:none!important;}
    .noc-screenshot-body.screenshot-privacy-mode-v1035 .screenshot-sensitive-hidden-v1034,.noc-screenshot-body.screenshot-privacy-mode-v1035 .lan-qr-wrap{display:none!important;visibility:hidden!important;}

    /* v10.0.38 - Screenshot WYSIWYG Full Capture Fix */
    .noc-screenshot-body.screenshot-wysiwyg-v1036,.noc-screenshot-body.screenshot-width-lock-v1036{width:${width}px!important;min-width:${width}px!important;max-width:${width}px!important;overflow:hidden!important;contain:none!important;}
    .noc-screenshot-body.screenshot-wysiwyg-v1036 .topbar,.noc-screenshot-body.screenshot-wysiwyg-v1036 .sentinel-topbar,.noc-screenshot-body.screenshot-wysiwyg-v1036 .mobile-bottom-nav{visibility:visible!important;opacity:1!important;}
    .noc-screenshot-body.screenshot-wysiwyg-v1036 .mobile-bottom-nav{pointer-events:auto!important;}
    .noc-screenshot-body.screenshot-wysiwyg-v1036 .main,.noc-screenshot-body.screenshot-wysiwyg-v1036 .shell{overflow:visible!important;overflow-y:visible!important;min-height:auto!important;height:auto!important;}
    .noc-screenshot-body.screenshot-wysiwyg-v1036 .pro-latency-chart,.noc-screenshot-body.screenshot-wysiwyg-v1036 .chart-shell.pro-latency-chart{min-height:260px!important;max-height:none!important;overflow:visible!important;contain:none!important;}
    .noc-screenshot-body.screenshot-wysiwyg-v1036 #detailMetricChart,.noc-screenshot-body.screenshot-wysiwyg-v1036 canvas{max-width:100%!important;max-height:none!important;object-fit:contain!important;}
    .noc-screenshot-body.screenshot-wysiwyg-v1036 .screenshot-expand-layout-v1052{height:auto!important;min-height:auto!important;max-height:none!important;overflow:visible!important;overflow-y:visible!important;contain:none!important;}
    .noc-screenshot-body.screenshot-wysiwyg-v1036 .screenshot-scroll-window{transform:none!important;min-height:auto!important;}
    .noc-screenshot-body.screenshot-privacy-mode-v1036 .screenshot-sensitive-masked-v1036{white-space:pre-wrap!important;color:var(--muted,#94a3b8)!important;border:1px dashed rgba(148,163,184,.35)!important;border-radius:10px!important;padding:8px!important;}
  `;
}
async function prepareScreenshotModeV813(mode='full'){
  screenshotCaptureActiveV813 = true;
  screenshotCaptureModeV813 = mode || 'full';
  const wysiwygV1036 = screenshotIsWysiwygModeV1036(screenshotCaptureModeV813);
  screenshotHideNavigationV1033 = !wysiwygV1036 && SCREENSHOT_CLEAN_MODES_V1033.has(screenshotCaptureModeV813);
  document.body.classList.add('screenshot-mode','screenshot-mode-v813','screenshot-exporting-v1033','screenshot-exporting-v1034','screenshot-exporting-v1035','screenshot-exporting-v1036','screenshot-width-lock-v1034','screenshot-width-lock-v1035','screenshot-width-lock-v1036','screenshot-crop-content-v1034','screenshot-crop-content-v1035','screenshot-crop-content-v1036');
  document.body.classList.toggle('screenshot-wysiwyg-v1036', wysiwygV1036);
  document.body.classList.toggle('screenshot-clean-v1033', screenshotHideNavigationV1033 || screenshotCaptureModeV813 === 'clean');
  document.body.classList.toggle('screenshot-clean-v1034', screenshotHideNavigationV1033 || screenshotCaptureModeV813 === 'clean');
  document.body.classList.toggle('screenshot-hide-navigation', screenshotHideNavigationV1033);
  document.body.classList.toggle('screenshot-hide-navigation-v1034', screenshotHideNavigationV1033);
  document.body.classList.toggle('screenshot-no-right-panel', screenshotCaptureModeV813 === 'no-side');
  document.body.classList.toggle('screenshot-scope-current', screenshotCaptureModeV813 === 'current' || screenshotCaptureModeV813 === 'clean');
  document.body.classList.toggle('screenshot-privacy-mode-v1034', screenshotHideNavigationV1033 && String(currentView || '').toLowerCase() === 'settings');
  document.body.classList.toggle('screenshot-privacy-mode-v1035', screenshotHideNavigationV1033 && String(currentView || '').toLowerCase() === 'settings');
  document.body.classList.toggle('screenshot-clean-v1035', screenshotHideNavigationV1033);
  document.body.classList.toggle('screenshot-hide-navigation-v1035', screenshotHideNavigationV1033);
  try{
    hideChartTooltip && hideChartTooltip();
    closeScreenshotMenu && closeScreenshotMenu();
    if(currentView === 'latency' && selectedMonitor){
      renderLatencySelectedHero(selectedMonitor);
      if(lastHistoryRows && lastHistoryRows.length) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow);
      // Do not dispatch a synthetic window resize during export: that wakes
      // the live shell/scroll handlers and can change the capture layout.
    }
  }catch(e){ console.warn('screenshot prepare redraw skipped', e); }
  await (document.fonts && document.fonts.ready ? document.fonts.ready.catch(()=>{}) : Promise.resolve());
  await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)));
}
function cleanupScreenshotModeV813(){
  const wasActive=screenshotCaptureActiveV813;
  screenshotCaptureActiveV813 = false;
  screenshotHideNavigationV1033 = false;
  document.body.classList.remove('screenshot-mode','screenshot-mode-v813','screenshot-no-right-panel','screenshot-clean-v1033','screenshot-clean-v1034','screenshot-clean-v1035','screenshot-hide-navigation','screenshot-hide-navigation-v1034','screenshot-hide-navigation-v1035','screenshot-exporting-v1033','screenshot-exporting-v1034','screenshot-exporting-v1035','screenshot-exporting-v1036','screenshot-scope-current','screenshot-wysiwyg-v1036','screenshot-width-lock-v1034','screenshot-width-lock-v1035','screenshot-width-lock-v1036','screenshot-crop-content-v1034','screenshot-crop-content-v1035','screenshot-crop-content-v1036','screenshot-privacy-mode-v1034','screenshot-privacy-mode-v1035','screenshot-privacy-mode-v1036');
  try{ if(wasActive && currentView === 'latency' && selectedMonitor && lastHistoryRows && lastHistoryRows.length) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow); }catch(e){ console.warn('screenshot cleanup redraw skipped', e); }
}
function cloneLivePageForScreenshot(typographySnapshot=null){
  const mode = screenshotCaptureModeV813 || 'full';
  const source = resolveScreenshotTargetV1034(activeScreenshotElement(mode), mode);
  const metrics = screenshotPageMetrics();
  const width = metrics.width;
  const height = metrics.height;
  const scoped = source && source !== document.body && mode !== 'no-side';
  const bodyClone = document.createElement('div');
  bodyClone.setAttribute('xmlns','http://www.w3.org/1999/xhtml');
  const cleanModeV1034 = screenshotIsCleanModeV1034(mode);
  const privacyModeV1034 = cleanModeV1034 && String(currentView || '').toLowerCase() === 'settings';
  const wysiwygModeV1036 = screenshotIsWysiwygModeV1036(mode);
  bodyClone.className = `noc-screenshot-body screenshot-mode-v813 ${document.body.className || ''} ${mode==='no-side'?'screenshot-no-right-panel':''} ${mode==='monitor'?'screenshot-scope-monitor':''} ${mode==='chart'?'screenshot-scope-chart':''} ${(mode==='current'||mode==='clean')?'screenshot-scope-current':''} ${wysiwygModeV1036?'screenshot-wysiwyg-v1036 screenshot-width-lock-v1036 screenshot-crop-content-v1036':''} ${screenshotHideNavigationV1033?'screenshot-clean-v1033 screenshot-hide-navigation screenshot-hide-navigation-v1034 screenshot-hide-navigation-v1035':''} ${cleanModeV1034?'screenshot-clean-v1034 screenshot-clean-v1035 screenshot-width-lock-v1034 screenshot-width-lock-v1035 screenshot-crop-content-v1034 screenshot-crop-content-v1035':''} ${privacyModeV1034?'screenshot-privacy-mode-v1034 screenshot-privacy-mode-v1035':''}`.trim();
  for(const {name, value} of Array.from(document.body.attributes || [])){
    if(name === 'class' || name === 'style') continue;
    try{ bodyClone.setAttribute(name, value); }catch{}
  }
  bodyClone.dataset.uiTheme = document.body.dataset.uiTheme || settings.uiTheme || currentUiTheme();
  copyComputedCssVariables(document.documentElement, bodyClone);
  copyComputedCssVariables(document.body, bodyClone);
  screenshotApplyPropertiesR10(bodyClone,typographySnapshot?.byElement.get(document.body) || screenshotComputedPropertiesR10(document.body,SCREENSHOT_TYPOGRAPHY_R10));
  if(scoped){
    const clonedSource = source.cloneNode(true);
    clonedSource.classList && clonedSource.classList.add('screenshot-selected-scope');
    bodyClone.appendChild(clonedSource);
    screenshotCopyTypographyR10(source, clonedSource, typographySnapshot);
    syncLiveVisibilityState(source, clonedSource);
    materializeScrollableScreenshotState(source, clonedSource, mode);
    clonedSource.querySelectorAll('script,template,.toast,.v813-screenshot-menu').forEach(el=>el.remove());
    cloneFormState(source, clonedSource);
    cloneCanvasContent(source, clonedSource);
    applyScreenshotClonePrivacyV1034(bodyClone, mode);
    applyScreenshotClonePrivacyV1036(bodyClone, mode);
  }else{
    bodyClone.innerHTML = document.body.innerHTML;
    screenshotCopyTypographyR10(document.body, bodyClone, typographySnapshot);
    syncLiveVisibilityState(document.body, bodyClone);
    materializeScrollableScreenshotState(document.body, bodyClone, mode);
    bodyClone.querySelectorAll('script,template,.toast,.v813-screenshot-menu').forEach(el=>el.remove());
    cloneFormState(document.body, bodyClone);
    cloneCanvasContent(document.body, bodyClone);
    bodyClone.querySelectorAll('.noc-bulk-overlay,#bulkScreenshotBtn').forEach(el=>el.remove());
    applyScreenshotClonePrivacyV1034(bodyClone, mode);
    applyScreenshotClonePrivacyV1036(bodyClone, mode);
  }
  bodyClone.style.width = width + 'px';
  bodyClone.style.minWidth = width + 'px';
  bodyClone.style.maxWidth = width + 'px';
  bodyClone.style.minHeight = height + 'px';
  bodyClone.style.background = screenshotBackgroundColor();
  bodyClone.style.color = screenshotTextColor();
  bodyClone.style.overflow = 'hidden';
  const clonedMain = bodyClone.querySelector('.main');
  if(clonedMain){
    clonedMain.style.setProperty('min-height', height + 'px', 'important');
    clonedMain.style.setProperty('height', 'auto', 'important');
    clonedMain.style.setProperty('overflow', 'visible', 'important');
    clonedMain.style.setProperty('overflow-y', 'visible', 'important');
  }
  const root = document.createElement('div');
  root.setAttribute('xmlns','http://www.w3.org/1999/xhtml');
  root.className = `noc-screenshot-root noc-screenshot-html ${document.documentElement.className || ''}`.trim();
  copyComputedCssVariables(document.documentElement, root);
  screenshotApplyPropertiesR10(root,typographySnapshot?.byElement.get(document.body) || screenshotComputedPropertiesR10(document.body,SCREENSHOT_TYPOGRAPHY_R10));
  root.style.width = width + 'px';
  root.style.minWidth = width + 'px';
  root.style.maxWidth = width + 'px';
  root.style.minHeight = height + 'px';
  root.style.background = screenshotBackgroundColor();
  root.style.overflow = 'hidden';
  root.appendChild(bodyClone);
  return {root, width, height, source};
}
async function renderNodeToPngDataURL(){
  let canvas=null,img=null;
  try{
    // Fonts and live card geometry must be sampled before export CSS is active.
    if(document.fonts?.ready) await document.fonts.ready;
    await new Promise(resolve=>requestAnimationFrame(resolve));
    const typographySnapshot=screenshotTypographySnapshotR10();
    await prepareScreenshotModeV813(screenshotCaptureModeV813 || 'full');
    await (document.fonts && document.fonts.ready ? document.fonts.ready.catch(()=>{}) : Promise.resolve());
    await new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve)));
    const {root, width, height} = cloneLivePageForScreenshot(typographySnapshot);
    const maxDim = 24000;
    const renderWidth = Math.min(width, maxDim);
    const renderHeight = Math.min(height, maxDim);
    const maxPixels = 36000000;
    const nativeScale = Math.min(2, Math.max(1, window.devicePixelRatio || 1));
    const areaScale = Math.sqrt(maxPixels / Math.max(1, renderWidth * renderHeight));
    const scale = Math.min(nativeScale, areaScale);
    const decodeScale=Math.min(1,areaScale);
    const decodeWidth=Math.max(1,Math.floor(renderWidth*decodeScale));
    const decodeHeight=Math.max(1,Math.floor(renderHeight*decodeScale));
    const css = escapeSvgStyleText(collectScreenshotCSS(renderWidth, renderHeight) + screenshotExtraCSSV813(renderWidth, renderHeight));
    const html = new XMLSerializer().serializeToString(root);
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${decodeWidth}" height="${decodeHeight}" viewBox="0 0 ${renderWidth} ${renderHeight}"><foreignObject x="0" y="0" width="100%" height="100%"><style xmlns="http://www.w3.org/1999/xhtml">${css}</style>${html}</foreignObject></svg>`;
    const url = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg);
    img = new Image();
    img.decoding = 'async';
    await new Promise((resolve,reject)=>{ img.onload=resolve; img.onerror=reject; img.src=url; });
    canvas = document.createElement('canvas');
    canvas.width = Math.max(1, Math.floor(renderWidth * scale));
    canvas.height = Math.max(1, Math.floor(renderHeight * scale));
    const ctx = canvas.getContext('2d', {alpha:false});
    if(!ctx) throw new Error('Canvas non disponibile');
    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = 'high';
    ctx.fillStyle = screenshotBackgroundColor();
    ctx.fillRect(0,0,canvas.width,canvas.height);
    ctx.scale(scale, scale);
    ctx.drawImage(img, 0, 0, renderWidth, renderHeight);
    return await canvasToPngDataURL(canvas);
  } finally {
    if(img){img.onload=null;img.onerror=null;img.removeAttribute('src');}
    if(canvas){canvas.width=0;canvas.height=0;}
    cleanupScreenshotModeV813();
  }
}
function closeScreenshotMenu(){
  document.querySelectorAll('.v813-screenshot-menu,.v1033-screenshot-menu,.v1035-screenshot-menu,.v1035-screenshot-menu').forEach(m=>m.remove());
}
function openScreenshotOptions(){
  // v10.0.35: menu removed. The existing public hook now runs the single
  // final action directly for backward compatibility with old bindings.
  closeScreenshotMenu();
  return captureFullSectionScreenshot('full');
}
function screenshotSectionName(){
  const mode = screenshotCaptureModeV813 || 'full';
  const view = String(currentView || 'dashboard').toLowerCase();
  if(mode === 'monitor') return 'NOC_Monitor_Selected';
  if(mode === 'chart') return 'NOC_Monitor_Live_Chart';
  if(mode === 'no-side') return 'NOC_Monitor_No_Side_Panel';
  return screenshotCleanSectionLabelV1033(view);
}
function screenshotTargetName(){
  const mode = screenshotCaptureModeV813 || 'full';
  try{
    if(currentView === 'latency' && selectedMonitor){
      const m = (monitors || []).find(x=>x.id === selectedMonitor);
      const base = (m && (m.name || m.host)) || selectedMonitor;
      return mode === 'full' ? base : `${base} - ${screenshotModeLabelV813(mode)}`;
    }
    if(currentView === 'mtr' && selectedMtrTarget){
      const t = (mtrOverview.targets || []).find(x=>x.id === selectedMtrTarget);
      return (t && (t.name || t.host)) || selectedMtrTarget;
    }
  }catch{}
  if(mode && mode !== 'clean' && mode !== 'full') return screenshotModeLabelV813(mode);
  return '';
}
async function captureFullSectionScreenshot(mode='full'){
  if(fullScreenshotBusy || bulkScreenshotBusy) return;
  screenshotCaptureModeV813 = mode || 'full';
  const btn = $('#fullScreenshotBtn');
  const source = activeScreenshotElement(screenshotCaptureModeV813);
  if(!source){ toast(safeScreenshotText('Pagina attiva non trovata','Active page not found')); return; }
  fullScreenshotBusy = true;
  try{
    if(btn) btn.disabled = true;
    const imageData = await renderNodeToPngDataURL();
    const resp = await saveScreenshotData(imageData, screenshotSectionName(), screenshotTargetName());
    const path = resp && (resp.relative_path || resp.filename) || 'exports/screenshots/';
    toast(`${t('screenshotSaved') || safeScreenshotText('Screenshot salvato','Screenshot saved')}: ${path} · ${safeScreenshotText('solo nella cartella del programma','program folder only')}`);
  }catch(e){
    console.error('full screenshot failed', e);
    cleanupScreenshotModeV813();
    toast(t('screenshotError') || safeScreenshotText('Screenshot non riuscito. Riprova dopo il caricamento completo della vista.','Screenshot failed. Try again after the view has fully loaded.'));
  }finally{
    cleanupScreenshotModeV813();
    closeScreenshotMenu();
    fullScreenshotBusy = false;
    if(btn) btn.disabled = false;
  }
}


/* Screenshot automatici: coda limitata, stessi renderer/endpoint autenticati del manuale.
   L'interfaccia viene bloccata durante la cattura per impedire di confondere
   monitor, periodo o contenuto del grafico. Non modifica lo storico. */
let bulkScreenshotBusy = false;
let bulkScreenshotStop = false;
const bulkScreenshotSelection = new Set();
const bulkScreenshotPeriods = new Set(['7d']);
let bulkScreenshotResults = [];
// Export-only overrides: never persist theme, axis or area preferences.
let bulkScreenshotVariant = null;
const bulkScreenshotChoices = Object.freeze({theme:['hybrid','dark','light','deepblue'],scale:['adaptive','full'],area:['on','off']});
function bulkScreenshotVariants(){
  const values=key=>bulkScreenshotChoices[key].filter(value=>$(`#nocBulkOverlay input[data-bulk-${key}="${value}"]`)?.checked);
  return values('theme').flatMap(theme=>values('scale').flatMap(scale=>values('area').map(area=>({theme,full:scale==='full',fill:area==='on',key:`${theme}_${scale}_area-${area}`}))));
}
function bulkScreenshotDefaultVariants(){
  const prefs=precisionPreferences(), selected={theme:screenshotResolvedTheme(),scale:prefs.full?'full':'adaptive',area:prefs.fill?'on':'off'};
  for(const key of Object.keys(bulkScreenshotChoices))for(const value of bulkScreenshotChoices[key]){
    const el=$(`#nocBulkOverlay input[data-bulk-${key}="${value}"]`);if(el)el.checked=selected[key]===value;
  }
}
function bulkScreenshotApplyVariant(variant){
  const previous=bulkScreenshotVariant?.theme;
  bulkScreenshotVariant=variant;
  if(previous!==variant.theme){
    for(const id of ['#themeMode','#setThemeMode']){const el=$(id);if(el)el.value=variant.theme;}
    applyShellClasses();
  }
  lastChartGeometry=null;
  drawHistoryCharts(lastHistoryRows,lastHistorySnapshot,lastHistoryWindow);
}
function bulkScreenshotFileTarget(m,id,variant){
  // The existing server sanitizes and truncates Target to 80 chars. Prefix
  // the fixed allowlisted configuration so it survives even long target names.
  return `${variant.key}_${m.name||m.host||id}`;
}

function bulkScreenshotDialog(){ return document.querySelector('#nocBulkOverlay'); }
function bulkScreenshotVisible(){
  const q = String($('#nocBulkSearch')?.value || '').trim().toLowerCase();
  return monitors.filter(m=>`${m.name||''} ${m.host||''} ${m.group||''}`.toLowerCase().includes(q));
}
function bulkScreenshotTotal(){ return bulkScreenshotSelection.size * bulkScreenshotPeriods.size * bulkScreenshotVariants().length; }
function bulkScreenshotRender(){
  const list=$('#nocBulkList'); if(!list) return;
  const visible=bulkScreenshotVisible();
  const fragment=document.createDocumentFragment();
  visible.forEach(m=>{
    const row=document.createElement('label'); row.className='noc-bulk-target';
    const check=document.createElement('input');check.type='checkbox';check.checked=bulkScreenshotSelection.has(m.id);check.disabled=bulkScreenshotBusy;
    check.addEventListener('change',()=>{ if(check.checked) bulkScreenshotSelection.add(m.id); else bulkScreenshotSelection.delete(m.id); bulkScreenshotCounts(); });
    const text=document.createElement('span'); const heading=document.createElement('strong');heading.textContent=m.name||m.host||m.id;
    const sub=document.createElement('small');sub.textContent=`${m.host||''} · ${m.group||'-'}`;
    text.append(heading,sub);row.append(check,text);fragment.append(row);
  });
  list.replaceChildren(fragment);
  $('#nocBulkVisible').textContent=`${visible.length} trovate · ${monitors.length} totali`;
  bulkScreenshotCounts();
}
function bulkScreenshotCounts(){
  const count=$('#nocBulkCount');if(count)count.textContent=`${bulkScreenshotSelection.size} destinazioni × ${bulkScreenshotPeriods.size} periodi × ${bulkScreenshotVariants().length} configurazioni = ${bulkScreenshotTotal()} PNG`;
  const start=$('#nocBulkStart');if(start)start.disabled=bulkScreenshotBusy||bulkScreenshotTotal()===0;
}
function openBulkScreenshotDialog(){
  if(fullScreenshotBusy)return;
  if(!bulkScreenshotBusy){
    bulkScreenshotDefaultVariants();
    bulkScreenshotSelection.clear();
    if(selectedMonitor && monitors.some(m=>m.id===selectedMonitor)) bulkScreenshotSelection.add(selectedMonitor);
  }
  const el=bulkScreenshotDialog();if(!el)return;
  el.hidden=false;el.setAttribute('aria-hidden','false');
  bulkScreenshotRender();
  $('#nocBulkClose')?.focus();
}
function closeBulkScreenshotDialog(){
  if(bulkScreenshotBusy) return;
  const el=bulkScreenshotDialog();if(el){el.hidden=true;el.setAttribute('aria-hidden','true');$('#bulkScreenshotBtn')?.focus();}
}
function bulkScreenshotStatus(done,failed,total,detail=''){
  const prog=$('#nocBulkProgress');if(prog){prog.max=Math.max(1,total);prog.value=done+failed;}
  const status=$('#nocBulkStatus');if(status)status.textContent=`Completati ${done} · Errori ${failed} · Rimanenti ${Math.max(0,total-done-failed)}${detail?' · '+detail:''}`;
}
async function bulkScreenshotAwaitIdle(timeoutMs=20000){
  const started=Date.now();
  while(historyFetchInFlight){
    if(Date.now()-started>timeoutMs) throw new Error('La richiesta precedente dello storico non si è conclusa');
    await new Promise(r=>setTimeout(r,100));
  }
}
function bulkScreenshotSessionID(){
  const d=new Date();
  const pad=n=>String(n).padStart(2,'0');
  const stamp=`${d.getFullYear()}${pad(d.getMonth()+1)}${pad(d.getDate())}_${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}`;
  const bytes=new Uint8Array(4);crypto.getRandomValues(bytes);
  return stamp+'_'+Array.from(bytes,x=>x.toString(16).padStart(2,'0')).join('');
}
async function runBulkScreenshotJob(){
  if(fullScreenshotBusy || bulkScreenshotBusy || bulkScreenshotTotal()===0) return;
  const ids=Array.from(bulkScreenshotSelection);
  const periods=Array.from(bulkScreenshotPeriods).map(p=>p==='custom'?precisionCustomToken($('#nocBulkFrom').value,$('#nocBulkTo').value):p);if(periods.some(p=>!p)){toast('Intervallo personalizzato non valido');return;}
  const variants=bulkScreenshotVariants();
  const total=ids.length*periods.length*variants.length;
  const session=bulkScreenshotSessionID();
  const initial={view:currentView,monitor:selectedMonitor,period:activeHistoryPeriod,focus:document.body.classList.contains('master-chart-focus'),themes:['#themeMode','#setThemeMode'].map(id=>[id,$(id)?.value]),scroll:[...new Set([document.scrollingElement,document.documentElement,document.body,mainWorkspace(),$(`#view-${currentView}`)].filter(Boolean))].map(el=>[el,el.scrollLeft,el.scrollTop])};
  bulkScreenshotBusy=true;bulkScreenshotStop=false;bulkScreenshotResults=[];
  const start=$('#nocBulkStart'),stop=$('#nocBulkStop'),close=$('#nocBulkClose');
  if(start)start.disabled=true;if(stop)stop.disabled=false;if(close)close.disabled=true;
  $$('#nocBulkOverlay input,#nocBulkOverlay button[data-noc-bulk-select]').forEach(x=>x.disabled=true);
  stop?.focus();
  let done=0,failed=0,globalError='';
  const fail=(id,m,period,variant,e)=>{
    failed++;bulkScreenshotResults.push({id,name:m?.name,period,variant:variant.key,ok:false,error:String(e?.message||e)});
  };
  bulkScreenshotStatus(0,0,total,`Sessione ${session}`);
  try{
    if(initial.focus)$('#masterFocus').click();
    await bulkScreenshotAwaitIdle();
    switchView('latency');
    for(const id of ids){
      for(const period of periods){
        if(bulkScreenshotStop) break;
        let m=monitors.find(x=>x.id===id);
        let historyError=null;
        try{
          if(!m)throw new Error('Destinazione rimossa');
          await bulkScreenshotAwaitIdle();
          // Clear the previous monitor before any scheduled redraw: a stale
          // series must never train the adaptive RTT reference of another ID.
          signalInvalidateChart();
          selectedMonitor=id;activeHistoryPeriod=period;
          const selector=$('#historyPeriod');if(selector)setPrecisionPeriod(period);
          lastHistoryFetchKey='';lastDetailRenderKey='';
          renderLatencySelectedHero(id);
          await renderHistoricalMonitor(id,true,true);
          if(lastHistoryFetchKey!==`${id}:${period}` || selectedMonitor!==id || activeHistoryPeriod!==period || lastHistorySnapshot?.id!==id){
            throw new Error('Grafico non aggiornato per la destinazione/periodo richiesti');
          }
        }catch(e){historyError=e;}
        // One history fetch per destination/period; all configurations use
        // that same response. PNG capture and save are strictly sequential.
        for(const variant of variants){
          if(bulkScreenshotStop)break;
          try{
            if(historyError)throw historyError;
            if(!monitors.some(x=>x.id===id))throw new Error('Destinazione rimossa');
            bulkScreenshotApplyVariant(variant);
            screenshotCaptureModeV813='full';
            const data=await renderNodeToPngDataURL();
            if(bulkScreenshotStop)break;
            if(selectedMonitor!==id||activeHistoryPeriod!==period||lastHistorySnapshot?.id!==id||lastChartGeometry?.monitorId!==id||lastChartGeometry?.period!==period||screenshotResolvedTheme()!==variant.theme){throw new Error('Configurazione grafica non confermata');}
            const resp=await post('/api/screenshots/save',{
              section:'NOC_Monitor_Live', target:bulkScreenshotFileTarget(m,id,variant),
              timestamp:new Date().toISOString(), imageData:data,
              bulkSession:session, bulkPeriod:period, monitorId:id
            });
            if(!resp?.ok) throw new Error('Il salvataggio non è stato confermato');
            done++;
            bulkScreenshotResults.push({id,name:m.name,period,variant:variant.key,ok:true,path:resp.relative_path,size:resp.size});
          }catch(e){
            fail(id,m,period,variant,e);
            console.warn('Screenshot automatico non riuscito',id,period,variant.key,e);
            if(screenshotCaptureActiveV813)try{cleanupScreenshotModeV813();}catch(_e){}
          }
          bulkScreenshotStatus(done,failed,total,`${m?.name||m?.host||id} · ${period} · ${variant.key}`);
          if(!bulkScreenshotStop)await new Promise(r=>setTimeout(r,80));
        }
      }
      if(bulkScreenshotStop) break;
    }
  }catch(e){
    globalError=String(e?.message||e);
    bulkScreenshotResults.push({ok:false,error:globalError,global:true});
    console.warn('Errore generale screenshot automatici',e);
  }finally{
    try{cleanupScreenshotModeV813();}catch(e){console.warn('cleanup screenshot automatici',e);}
    bulkScreenshotVariant=null;
    try{
      for(const [id,value] of initial.themes){const el=$(id);if(el&&value!==undefined)el.value=value;}
      // Restore navigation and preferences even if an old request hangs.
      // Invalidate that request before clearing its chart data.
      precisionHistoryRequest++;
      signalInvalidateChart();
      selectedMonitor=initial.monitor;activeHistoryPeriod=initial.period;
      lastHistoryFetchKey='';lastDetailRenderKey='';
      const selector=$('#historyPeriod');if(selector)setPrecisionPeriod(initial.period);
      applyShellClasses();
      switchView(initial.view);
      await bulkScreenshotAwaitIdle(8000);
      if(initial.monitor&&initial.view==='latency')await renderHistoricalMonitor(initial.monitor,true,true);
      if(initial.focus&&initial.view==='latency'&&!document.body.classList.contains('master-chart-focus'))$('#masterFocus').click();
      for(const [el,x,y] of initial.scroll){el.scrollLeft=x;el.scrollTop=y;}
    }catch(e){globalError=globalError||String(e?.message||e);console.warn('ripristino screenshot automatici',e);}
    finally{
      bulkScreenshotBusy=false;
      if(stop)stop.disabled=true;
      if(close)close.disabled=false;
      $$('#nocBulkOverlay input,#nocBulkOverlay button[data-noc-bulk-select]').forEach(x=>x.disabled=false);
      bulkScreenshotRender();
      const outcome=bulkScreenshotStop?'Interrotto su richiesta':globalError?'Procedura terminata con errore':failed?'Procedura conclusa con errori':'Procedura conclusa';
      bulkScreenshotStatus(done,failed,total,outcome);
      const summary=$('#nocBulkSummary');
      if(summary){
        const errors=bulkScreenshotResults.filter(r=>!r.ok);
        summary.textContent=`Sessione ${session}\nPNG salvati: ${done}/${total}\nErrori: ${failed}\nRimanenti: ${Math.max(0,total-done-failed)}\nCartella: data/exports/Screenshot_Automatici/${session}\n${globalError?'Errore generale: '+globalError+'\n':''}${errors.slice(0,25).map(r=>`${r.name||r.id||'Generale'} [${r.period||'-'} · ${r.variant||'-'}]: ${r.error}`).join('\n')}`;
      }
      close?.focus();
    }
  }
}
function wireBulkScreenshot(){
  const el=bulkScreenshotDialog();if(!el)return;
  $('#nocBulkClose').onclick=closeBulkScreenshotDialog;
  $('#nocBulkStart').onclick=runBulkScreenshotJob;
  $('#nocBulkStop').onclick=()=>{bulkScreenshotStop=true;$('#nocBulkStop').disabled=true;};
  $('#nocBulkSearch').oninput=bulkScreenshotRender;
  $('#nocBulkSelectVisible').onclick=()=>{bulkScreenshotVisible().forEach(m=>bulkScreenshotSelection.add(m.id));bulkScreenshotRender();};
  $('#nocBulkSelectAll').onclick=()=>{monitors.forEach(m=>bulkScreenshotSelection.add(m.id));bulkScreenshotRender();};
  $('#nocBulkSelectNone').onclick=()=>{bulkScreenshotSelection.clear();bulkScreenshotRender();};
  $$('#nocBulkOverlay input[data-bulk-theme],#nocBulkOverlay input[data-bulk-scale],#nocBulkOverlay input[data-bulk-area]').forEach(ch=>ch.onchange=bulkScreenshotCounts);
  // Keep keyboard focus inside the modal without locking document scrolling.
  document.addEventListener('keydown',ev=>{
    if(el.hidden)return;
    if((ev.ctrlKey||ev.metaKey)&&['b','e','m'].includes(String(ev.key).toLowerCase())){ev.preventDefault();ev.stopPropagation();return;}
    if(ev.key!=='Tab')return;
    const focusable=[...el.querySelectorAll('button:not(:disabled),input:not(:disabled)')].filter(x=>x.getClientRects().length);
    if(!focusable.length)return;
    const first=focusable[0],last=focusable.at(-1),active=document.activeElement;
    if(!el.contains(active)||(ev.shiftKey&&active===first)||(!ev.shiftKey&&active===last)){ev.preventDefault();(ev.shiftKey?last:first).focus();}
  },true);
  $$('#nocBulkOverlay input[data-bulk-period]').forEach(ch=>ch.onchange=()=>{
    if(ch.checked)bulkScreenshotPeriods.add(ch.dataset.bulkPeriod);
    else bulkScreenshotPeriods.delete(ch.dataset.bulkPeriod);
    bulkScreenshotCounts();
  });
}

function wire(){
  wireBulkScreenshot(); wirePrecision(); attachChartTooltip();
  const rttMode=$('#setSignalRttMode');if(rttMode){rttMode.value=signalRttMode();rttMode.onchange=()=>{try{localStorage.setItem('nocSignalRttMode',rttMode.value);}catch(_e){rttMode.value=signalRttMode();toast('Preferenza RTT non salvabile in questo browser.');return;}signalPollSignature=null;if(currentView==='latency')drawHistoryCharts(lastHistoryRows,lastHistorySnapshot,lastHistoryWindow);};}
  const rttReset=$('#resetSignalRttBaseline');if(rttReset)rttReset.onclick=signalRttResetSelected;
  auditNavigationIntegrity();
  syncDestinationExportLinks();
  document.addEventListener('click',(ev)=>{
    const link = ev.target && ev.target.closest ? ev.target.closest('[data-auth-download]') : null;
    if(!link) return;
    ev.preventDefault();
    const path = link.dataset.authDownload || link.getAttribute('href') || '';
    if(!path) return;
    authenticatedDownload(path).catch(e=>toast(e.message || 'Export non disponibile'));
  });
  $$('.nav').forEach(b=>b.addEventListener('click',()=>switchView(b.dataset.view)));
  $$('.quick-nav').forEach(b=>b.addEventListener('click',()=>switchView(b.dataset.view)));
  if($('#dashboardHealthRangeSelect')) $('#dashboardHealthRangeSelect').onchange=(ev)=>setDashboardCompactRange(ev.target.value);
  if($('#dashboardQuickRefreshBtn')) $('#dashboardQuickRefreshBtn').onclick=refreshAll;
  if($('#dashboardQuickExportBtn')) $('#dashboardQuickExportBtn').onclick=exportOperationsReport;

  ['latencySideSearch'].forEach(id=>{ const el=$('#'+id); if(el){el.addEventListener('input',()=>scheduleMonitorRender()); el.addEventListener('change',renderMonitors);} }); ['stateFilter','groupFilter','tagFilter','sortBy'].forEach(id=>{ const el=$('#'+id); if(el){el.addEventListener('input',()=>renderMonitors(true)); el.addEventListener('change',()=>renderMonitors(true));} });
  if($('#alertFilter')) $('#alertFilter').addEventListener('change',()=>renderAlerts(eventsCache)); if($('#incidentFilter')) $('#incidentFilter').addEventListener('change',()=>renderIncidents(incidentsCache)); if($('#eventUnifiedFilter')) $('#eventUnifiedFilter').addEventListener('change',renderUnifiedEvents); if($('#eventUnifiedSearch')) $('#eventUnifiedSearch').addEventListener('input',renderUnifiedEvents);
  $('#refreshBtn').onclick=refreshAll; if($('#exportOperationsReportBtn')) $('#exportOperationsReportBtn').onclick=exportOperationsReport; $('#retryBackendBtn').onclick=()=>heartbeat(true); $('#diagBtn').onclick=showDiagnostics; if($('#fullScreenshotBtn')) $('#fullScreenshotBtn').onclick=()=>captureFullSectionScreenshot('full'); if($('#bulkScreenshotBtn')) $('#bulkScreenshotBtn').onclick=openBulkScreenshotDialog; if($('#addMonitorBtn')) $('#addMonitorBtn').onclick=addMonitor; if($('#destQuickAddBtn')) $('#destQuickAddBtn').onclick=addDestinationFromManager; if($('#destQuickClearBtn')) $('#destQuickClearBtn').onclick=resetDestinationQuickAddForm; $('#latencyAddToggle') && ($('#latencyAddToggle').onclick=toggleLatencyAddForm); $('#cancelAddMonitorBtn') && ($('#cancelAddMonitorBtn').onclick=()=>setLatencyAddFormOpen(false)); document.addEventListener('keydown',(e)=>{ if(e.key==='Escape') setLatencyAddFormOpen(false); }, {passive:true}); setLatencyAddFormOpen(false); if($('#importBtn')) $('#importBtn').onclick=()=>{ const input=$('#importFile'); if(input?.files?.[0]) importLatencyFile(input); else input?.click(); }; if($('#importFile')) $('#importFile').onchange=()=>importLatencyFile($('#importFile')); if($('#destImportBtn')) $('#destImportBtn').onclick=openDestinationImportPicker; if($('#destImportFile')) $('#destImportFile').onchange=()=>importLatencyFile($('#destImportFile')); $('#startLatencyBtn').onclick=()=>post('/api/latency/start').then(refreshAll); $('#stopLatencyBtn').onclick=()=>post('/api/latency/stop').then(refreshAll); if($('#destSuspendTargetsBtn')) $('#destSuspendTargetsBtn').onclick=suspendAllDestinations; if($('#destResumeTargetsBtn')) $('#destResumeTargetsBtn').onclick=resumeSuspendedDestinations;
  if($('#monitorView')) $('#monitorView').onchange=async()=>{ settings.monitorView=preferredMonitorView(); localStorage.setItem('nocMonitorView', settings.monitorView); try{ await post('/api/settings', Object.assign({}, settings, {monitorView: settings.monitorView})); }catch{} renderMonitors(); };
  if($('#columnBtn')) $('#columnBtn').onclick=()=>toast('Colonne: usa Standard per dati principali, Advanced per tutti i dati tecnici.');
  $('#mtrAddTargetBtn').onclick=addMTRTarget; $('#mtrImportBtn').onclick=importMTRFile; $('#mtrStartAllBtn').onclick=()=>post('/api/mtr/start-all').then(refreshAll); $('#mtrStopAllBtn').onclick=()=>post('/api/mtr/stop-all').then(refreshAll);
  if($('#mtrTableLayout')) $('#mtrTableLayout').onchange=async()=>{ applyMTRTableLayout(); renderSelectedMTR(); await persistMTRLayout(); };
  if($('#mtrCompactRows')) $('#mtrCompactRows').onchange=async()=>{ applyMTRTableLayout(); await persistMTRLayout(); };
  if($('#mtrExpandTableBtn')) $('#mtrExpandTableBtn').onclick=async()=>{ const sel=$('#mtrTableLayout'); if(sel){ sel.value = sel.value==='expanded' ? 'comfort' : 'expanded'; } applyMTRTableLayout(); renderSelectedMTR(); await persistMTRLayout(); };
  if($('#mtrTogglePanelsBtn')) $('#mtrTogglePanelsBtn').onclick=async()=>{ $('#view-mtr')?.classList.toggle('mtr-panels-hidden'); applyMTRTableLayout(); await persistMTRLayout(); };
  if($('#mtrFilterQuick')) $('#mtrFilterQuick').onchange=()=>{ mtrQuickFilter=$('#mtrFilterQuick').value; localStorage.setItem('nocMtrQuickFilter', mtrQuickFilter); renderSelectedMTR(); };
  if($('#mtrCloseDetailBtn')) $('#mtrCloseDetailBtn').onclick=()=>{ $('#view-mtr')?.classList.toggle('mtr-panels-hidden', true); applyMTRTableLayout(); };
  if($('#mtrHtmlExportBtn')) $('#mtrHtmlExportBtn').onclick=exportMTRHtml;
  if($('#mtrPngExportBtn')) $('#mtrPngExportBtn').onclick=exportMTRPng;
  $('#saveSessionBtn').onclick=saveSession; $('#copyReportBtn').onclick=()=>navigator.clipboard.writeText(lastReport||$('#mtrReport').textContent).then(()=>toast('OK')).catch(()=>toast('Clipboard non disponibile'));
  $('#saveSettingsBtn').onclick=saveSettings; if($('#refreshHealthBtn')) $('#refreshHealthBtn').onclick=()=>loadApplicationHealth(true); if($('#refreshLanInfoBtn')) $('#refreshLanInfoBtn').onclick=loadDashboardAccessInfo; if($('#openLanUrlBtn')) $('#openLanUrlBtn').onclick=()=>{ const url=(dashboardAccessInfo&&((dashboardAccessInfo.primaryLanUrl)||(dashboardAccessInfo.primaryLocalUrl)))||location.origin; window.open(url,'_blank','noopener'); }; if($('#openHttpsUrlBtn')) $('#openHttpsUrlBtn').onclick=()=>{ const url=(dashboardAccessInfo&&((dashboardAccessInfo.httpsLanUrl)||(dashboardAccessInfo.httpsLocalUrl)))||''; if(url) window.open(url,'_blank','noopener'); else toast('HTTPS non attivo: abilitalo e riavvia NOC Atlas'); }; if($('#copyHttpsUrlBtn')) $('#copyHttpsUrlBtn').onclick=()=>{ const url=(dashboardAccessInfo&&((dashboardAccessInfo.httpsLanUrl)||(dashboardAccessInfo.httpsLocalUrl)))||''; if(url) copyText(url); else toast('HTTPS non attivo'); }; if($('#setDashboardAccessMode')) $('#setDashboardAccessMode').onchange=()=>syncDashboardAccessFields('mode'); if($('#setDashboardBindIp')) $('#setDashboardBindIp').onchange=()=>syncDashboardAccessFields('bind'); if($('#loginBtn')) $('#loginBtn').onclick=loginDashboard; if($('#copyLanUrlBtn')) $('#copyLanUrlBtn').onclick=()=>copyText((dashboardAccessInfo&&((dashboardAccessInfo.primaryLanUrl)||(dashboardAccessInfo.primaryLocalUrl)))||location.origin); if($('#historyPeriod')) $('#historyPeriod').onchange=()=>{ if($('#historyPeriod').value==='custom'){ $('#precisionRange').hidden=false;return;} $('#precisionRange').hidden=!parsePrecisionRange($('#historyPeriod').value);if(normalizePeriod($('#historyPeriod').value)!==activeHistoryPeriod)signalInvalidateChart();activeHistoryPeriod=normalizePeriod($('#historyPeriod').value); setPrecisionPeriod(activeHistoryPeriod); saveLatencyViewState(); if(selectedMonitor) renderHistoricalMonitor(selectedMonitor, true); }; if($('#detailMetricSelect')) $('#detailMetricSelect').onchange=()=>{ activeDetailMetric=$('#detailMetricSelect').value; if(selectedMonitor) renderHistoricalMonitor(selectedMonitor, true); }; if($('#chartModeSelect')) $('#chartModeSelect').onchange=()=>{ if(selectedMonitor) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow); }; if($('#graphMotionMode')) $('#graphMotionMode').onchange=()=>{ localStorage.setItem('nocGraphMotion', normalizeGraphMotion($('#graphMotionMode').value)); syncGraphMotionSelect(); saveLatencyViewState(); if(selectedMonitor) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow); }; if($('#chartXAxisMode')) $('#chartXAxisMode').onchange=()=>{ localStorage.setItem('nocChartXAxisMode', $('#chartXAxisMode').value); settings.chartXAxisMode=$('#chartXAxisMode').value; if($('#setChartXAxisMode')) $('#setChartXAxisMode').value=settings.chartXAxisMode; if(selectedMonitor) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow); }; if($('#chartYAxisMode')) $('#chartYAxisMode').onchange=()=>{ localStorage.setItem('nocChartYAxisMode', $('#chartYAxisMode').value); settings.chartYAxisMode=$('#chartYAxisMode').value; if($('#setChartYAxisMode')) $('#setChartYAxisMode').value=settings.chartYAxisMode; if(selectedMonitor) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow); }; if($('.latency-advanced')) $('.latency-advanced').addEventListener('toggle',()=>saveLatencyViewState()); if($('.destination-manager-panel')) $('.destination-manager-panel').addEventListener('toggle',()=>{ const p=$('.latency-side'); const d=$('.destination-manager-panel'); if(d&&d.open&&p) setTimeout(()=>{ try{ d.scrollIntoView({block:'nearest',behavior:'smooth'}); }catch(e){ d.scrollIntoView(false); } },30); }); if($('#chartRefreshBtn')) $('#chartRefreshBtn').onclick=()=>{ if(selectedMonitor) renderHistoricalMonitor(selectedMonitor, true); }; if($('#mobileStartLatencyBtn')) $('#mobileStartLatencyBtn').onclick=()=>post('/api/latency/start').then(refreshAll); if($('#mobileStopLatencyBtn')) $('#mobileStopLatencyBtn').onclick=()=>post('/api/latency/stop').then(refreshAll); if($('#mobileResetGraphBtn')) $('#mobileResetGraphBtn').onclick=resetSelectedMonitorGraph; if($('#resetSelectedGraphBtn')) $('#resetSelectedGraphBtn').onclick=resetSelectedMonitorGraph; if($('#resetAllGraphsBtn')) $('#resetAllGraphsBtn').onclick=resetAllGraphs; if($('#resetSelectedGraphsBtn')) $('#resetSelectedGraphsBtn').onclick=resetSelectedDestinationGraphs; if($('#resetAllGraphsPanelBtn')) $('#resetAllGraphsPanelBtn').onclick=resetAllGraphs; if($('#sentinelOpsBtn')) $('#sentinelOpsBtn').onclick=()=>{ toggleControlPanelHidden(); }; if($('#controlPanelCloseBtn')) $('#controlPanelCloseBtn').onclick=()=>setControlPanelMode('hidden'); if($('#controlPanelCompactBtn')) $('#controlPanelCompactBtn').onclick=()=>setControlPanelMode(currentControlPanelMode()==='compact'?'expanded':'compact'); if($('#controlPanelReopenBtn')) $('#controlPanelReopenBtn').onclick=()=>setControlPanelMode('expanded'); if($('#railAddMonitorBtn')) $('#railAddMonitorBtn').onclick=()=>openMonitorToolsDrawer(); if($('#railStartLatencyBtn')) $('#railStartLatencyBtn').onclick=()=>post('/api/latency/start').then(refreshAll); if($('#railStopLatencyBtn')) $('#railStopLatencyBtn').onclick=()=>post('/api/latency/stop').then(refreshAll); if($('#railSearchBtn')) $('#railSearchBtn').onclick=()=>setControlPanelMode('expanded'); if($('#railImportBtn')) $('#railImportBtn').onclick=()=>{ setControlPanelMode('expanded'); $('#importFile')?.click(); }; if($('#sentinelNewMonitorBtn')) $('#sentinelNewMonitorBtn').onclick=()=>openMonitorToolsDrawer(); if($('#uxModeBtn')) $('#uxModeBtn').onclick=()=>setUxMode(currentUxMode()==='advanced'?'base':'advanced'); if($('#selectVisibleDestBtn')) $('#selectVisibleDestBtn').onclick=selectVisibleDestinations; if($('#clearSelectedDestBtn')) $('#clearSelectedDestBtn').onclick=clearDestinationSelection; if($('#deleteSelectedDestBtn')) $('#deleteSelectedDestBtn').onclick=deleteSelectedDestinations; if($('#selectProblemDestBtn')) $('#selectProblemDestBtn').onclick=selectProblemDestinations; if($('#deleteProblemDestBtn')) $('#deleteProblemDestBtn').onclick=deleteProblemDestinations; if($('#selectDuplicatesBtn')) $('#selectDuplicatesBtn').onclick=selectDuplicateDestinations; if($('#deleteDuplicatesBtn')) $('#deleteDuplicatesBtn').onclick=deleteDuplicateDestinations; if($('#resetDestinationFiltersBtn')) $('#resetDestinationFiltersBtn').onclick=resetAllDestinationFilters; if($('#destPageDeleteHistory')) $('#destPageDeleteHistory').onchange=()=>{ const x=$('#deleteHistoryOnRemove'); if(x) x.checked=$('#destPageDeleteHistory').checked; }; if($('#dockDeleteSelectedBtn')) $('#dockDeleteSelectedBtn').onclick=deleteSelectedDestinations; if($('#dockSelectVisibleBtn')) $('#dockSelectVisibleBtn').onclick=selectVisibleDestinations; if($('#dockClearSelectionBtn')) $('#dockClearSelectionBtn').onclick=clearDestinationSelection; bindRightDockMenu(); document.addEventListener('click', closeRightDockMenu); document.addEventListener('keydown',(ev)=>{ if(ev.key==='Escape') closeRightDockMenu(); }); if($('#sentinelRightSearch')) $('#sentinelRightSearch').oninput=()=>{ const v=$('#sentinelRightSearch').value||''; if($('#latencySideSearch')) $('#latencySideSearch').value=v; scheduleMonitorRender(); }; $$('.sentinel-filter-pills button').forEach(b=>b.onclick=()=>{ $$('.sentinel-filter-pills button').forEach(x=>x.classList.remove('active')); b.classList.add('active'); const f=b.dataset.filter||'all'; if($('#stateFilter')) $('#stateFilter').value=f==='all'?'all':f; renderMonitors(true); }); if($('#exportGraphCsv')) $('#exportGraphCsv').onclick=()=>exportChartData('csv'); if($('#exportGraphJson')) $('#exportGraphJson').onclick=()=>exportChartData('json'); 
  $('#setDefaultIntervalPreset').onchange=()=>{ syncIntervalVisibility(); };
  $('#monIntervalPreset').onchange=()=>{ syncIntervalVisibility(); };
  $('#setProfile').onchange=()=>{ const val=$('#setProfile').value; tunePerformanceUI(val); if(val==='Custom') return; const d=profileDefaults(val); setIntervalControls('setDefaultInterval', d.interval); $('#setRefresh').value=d.refresh; $('#setGraphPoints').value=d.graph; $('#setMaxPing').value=d.maxPing; /* Keep the requested MTR limit independent of profile. */ if(val==='Low CPU') toast(t('lowCpuIntervalWarning')||'Low CPU: consigliati almeno 30 secondi.'); if(val==='Large Scale / 2000+ Targets'||val==='Large Scale / 2000+ IP') toast('Large Scale 2000+: 30s · 128 worker · verificare ritardi e backpressure.'); else if(val==='Large Scale / 1000+ Targets'||val==='Large Scale / 1000+ IP') toast('Large Scale 1000+: 30s · 64 worker · monitorare i contatori di backpressure.'); else if(val==='Large Scale / 500+ Targets'||val==='Large Scale / 500+ IP') toast('Large Scale 500+: profilo conservativo per 500+ target, 30s consigliati.'); else if(val==='Large Scale / 300+ Targets'||val==='Large Scale / 300+ IP') toast('Large Scale 300+: scheduler distribuito e refresh UI ottimizzato per 30s.'); else if(val==='Large Scale / 200+ Targets'||val==='Large Scale / 200+ IP') toast(t('largeScale200Hint')||'Large Scale 200+: refresh adattivo e scheduler distribuito.'); else if(val==='Large Scale / 100+ IP'||val==='Large Scale') toast(t('largeScaleHint')||'Large Scale: consigliati 20/30 secondi per 100+ IP.'); };
  ['setRefresh','setGraphPoints','setMaxPing','setDefaultIntervalPreset','setDefaultIntervalCustom'].forEach(id=>{ const el=$('#'+id); if(el){ el.addEventListener('input', markPerformanceCustom); el.addEventListener('change', markPerformanceCustom); } });
  $('#shutdownBtn').onclick=()=>{ if(confirm('Chiudere la suite?')) post('/api/app/shutdown').then(()=>toast('Suite in chiusura...')); };
  $('#copyUrlBtn').onclick=()=>navigator.clipboard.writeText(location.href).then(()=>toast('URL copiato')).catch(()=>toast(location.href));
  if($('#collapseBtn')) $('#collapseBtn').onclick=handleSidebarToggleControl; if($('#sideToggleBtn')) $('#sideToggleBtn').onclick=handleSidebarToggleControl; if($('#rightDockModeBtn')) $('#rightDockModeBtn').onclick=()=>{ if(document.body.classList.contains('noc-responsive-live-shell')) setNocResponsiveLiveDock(false); else cycleRightDockMode(); }; document.addEventListener('keydown',(e)=>{ const k=String(e.key||'').toLowerCase(); if((e.ctrlKey||e.metaKey) && k==='b'){ e.preventDefault(); handleSidebarToggleControl(); } if((e.ctrlKey||e.metaKey) && k==='e'){ e.preventDefault(); toggleRightDockHidden(); } if((e.ctrlKey||e.metaKey) && k==='m'){ e.preventDefault(); toggleControlPanelHidden(); } });
  $('#layoutMode').onchange=()=>{ const mode=normalizeLayoutMode($('#layoutMode').value); setLayout(mode); settings.layoutMode=mode; };
  if($('#themeMode')) $('#themeMode').onchange=()=>setTheme($('#themeMode').value);
  if($('#setThemeMode')) $('#setThemeMode').onchange=()=>setTheme($('#setThemeMode').value);
  if($('#setSidebarMode')) $('#setSidebarMode').onchange=()=>setSidebarMode($('#setSidebarMode').value);
  if($('#setSidebarWidth')) $('#setSidebarWidth').onchange=()=>{ applySidebarWidth($('#setSidebarWidth').value, true); redrawLatencyChartAfterLayoutChange('sidebar-width-setting'); };
  if($('#setRightDockMode')) $('#setRightDockMode').onchange=()=>setRightDockMode($('#setRightDockMode').value);
  if($('#setControlPanelMode')) $('#setControlPanelMode').onchange=()=>setControlPanelMode($('#setControlPanelMode').value); if($('#setDashboardAccessMode')) $('#setDashboardAccessMode').onchange=()=>{ if($('#setDashboardAccessMode').value==='local' && $('#setDashboardBindIp')) $('#setDashboardBindIp').value='127.0.0.1'; if($('#setDashboardAccessMode').value!=='local' && $('#setDashboardBindIp')) $('#setDashboardBindIp').value='0.0.0.0'; };
  $('#langSelect').onchange=async()=>{ $('#setLanguage').value=$('#langSelect').value; await saveSettings(); };
}

window.selectMonitor=selectMonitor; window.startMonitor=startMonitor; window.stopMonitor=stopMonitor; window.resetMonitor=resetMonitor; window.resetAllGraphs=resetAllGraphs; window.resetSelectedMonitorGraph=resetSelectedMonitorGraph; window.duplicateMonitor=duplicateMonitor; window.deleteMonitor=deleteMonitor; window.toggleDestinationSelection=toggleDestinationSelection; window.resetAllDestinationFilters=resetAllDestinationFilters; window.suspendAllDestinations=suspendAllDestinations; window.resumeSuspendedDestinations=resumeSuspendedDestinations; window.setDashboardCompactRange=setDashboardCompactRange;
window.captureFullSectionScreenshot=captureFullSectionScreenshot; window.openScreenshotOptions=openScreenshotOptions; window.selectMTRTarget=selectMTRTarget; window.selectMTRHop=selectMTRHop; window.startMTRTarget=startMTRTarget; window.stopMTRTarget=stopMTRTarget; window.deleteMTRTarget=deleteMTRTarget;


function updateSentinelClock(){ const el=$('#sentinelClock'); if(el) el.textContent = new Date().toLocaleString(settings.language === 'en' ? 'en-US' : 'it-IT'); }
setInterval(()=>{ if(!document.hidden) updateSentinelClock(); }, 1000);
updateSentinelClock();

initSidebarSections();
initMobileNavigation();
initAndroidMonitorLandscapeResizeObserverV1094();
scheduleAndroidMonitorLandscapeResyncV1094('initial-load');
initRightDock();
setSidebarMode(currentSidebarMode(), false);
initSidebarResize();
setRightDockMode(currentRightDockMode(), false);
initRightDockResize();
setControlPanelMode(currentControlPanelMode(), false);
setUxMode(currentUxMode());
wire();
initNocResponsiveLiveDock();
syncIntervalVisibility();
syncGraphMotionSelect();
window.addEventListener('resize', ()=>{ clearTimeout(layoutResizeTimer); layoutResizeTimer=setTimeout(()=>{ layoutResizeTimer=null; try{ updateMobileViewportVars(); applyMobileAppShellState(); syncNocResponsiveLiveShell(); applySidebarWidth(currentSidebarWidth(), false); applyRightDockWidth(currentRightDockWidth(), false); if(currentView==='latency'){ renderMonitors(); } else if(currentView==='mtr'){ applyMTRTableLayout(); renderSelectedMTR(); } }catch(e){ recordCanvasError(e, null, {phase:'resize-redraw'}); } }, 320); });
bootstrapTokenSession().then(loadSettings).then(loadLatencyViewState).then(()=>heartbeat(true)).then(()=>{ if(selectedMonitor){ const periodSel=$('#historyPeriod'); if(periodSel) periodSel.value=activeHistoryPeriod; renderDetail(selectedMonitor); } scheduleChromeAndroidV1045NativeWinMTRV1088('initial-load'); }).catch(e=>toast(e.message));
setInterval(()=>{ if(!document.hidden) heartbeat(false); }, 3000);
setInterval(()=>{ if(!document.hidden && currentView==='mtr') updateMTRReport(); }, 2500);
document.addEventListener('visibilitychange', ()=>{
  if(document.hidden){ hideChartTooltip(); return; }
  lastFullLatencyFetchAt = 0;
  heartbeat(false);
  refreshAll();
  scheduleLatencyGraphRedraw('visible');
  scheduleChromeAndroidV1045NativeWinMTRV1088('visible');
  if(currentView==='mtr') updateMTRReport();
});
window.addEventListener('beforeunload', ()=>saveLatencyViewState(true));

// v10.0.43: redraw long-run charts after browser resume/orientation changes so screenshots
// and reopened tabs do not keep stale canvas dimensions.
function scheduleLatencyGraphRedraw(reason='refresh'){
  try{
    if(chartRedrawTimer) clearTimeout(chartRedrawTimer);
    chartRedrawTimer = setTimeout(()=>{
      chartRedrawTimer = null;
      if(currentView === 'latency' && lastHistoryRows && lastHistoryRows.length) drawHistoryCharts(lastHistoryRows, lastHistorySnapshot, lastHistoryWindow);
      else if(currentView === 'latency' && selectedMonitor) renderHistoricalMonitor(selectedMonitor, false);
    }, reason==='screenshot'?80:160);
  }catch(e){ console.warn('chart redraw schedule failed', reason, e); }
}

window.addEventListener('resize', ()=>{ if(currentView==='destinations') scheduleDestinationsFullHeightListFit(); scheduleLatencyGraphRedraw('resize'); scheduleAndroidMonitorLandscapeResyncV1094('resize'); scheduleChromeAndroidV1045NativeWinMTRV1088('resize'); });
window.addEventListener('orientationchange', ()=>{ scheduleLatencyGraphRedraw('orientation'); scheduleAndroidMonitorLandscapeResyncV1094('orientation'); scheduleChromeAndroidV1045NativeWinMTRV1088('orientation'); });
if(window.visualViewport){ window.visualViewport.addEventListener('resize', ()=>{ if(isAndroidMonitorLandscapeV1094()) scheduleAndroidMonitorLandscapeResyncV1094('visual-viewport'); }, {passive:true}); }
if('serviceWorker' in navigator && (window.isSecureContext || location.hostname==='localhost' || location.hostname==='127.0.0.1')){
  window.addEventListener('load', ()=>navigator.serviceWorker.register('/sw.js?v=1.0.0-stable-responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231',{updateViaCache:'none'}).then(reg=>reg.update().catch(()=>null)).catch(err=>console.info('PWA opzionale non attiva',err)));
}
