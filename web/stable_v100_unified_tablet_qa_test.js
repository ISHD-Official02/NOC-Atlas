'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const js = fs.readFileSync(path.join(__dirname, 'app.js'), 'utf8');
const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8');
const css = fs.readFileSync(path.join(__dirname, 'style.css'), 'utf8');
const sw = fs.readFileSync(path.join(__dirname, 'sw.js'), 'utf8');
const cache = 'responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231';
for(const source of [js,html,sw]) assert.ok(source.includes(cache),'Cache mismatch');
assert.match(html,/id="sentinelMonitorFooter"/);
assert.match(html,/id="nocOpenEventsBtn"/);
assert.ok(css.includes('right-dock-panel:not(.active)'));
assert.match(css,/height:clamp\(340px,45dvh,390px\)/);
// Evaluate the production Eventi dock renderer, not an alternative reimplementation.
function extractFunction(name){
  const start=js.indexOf(`function ${name}(`);
  assert.ok(start>=0,`Missing ${name}`);
  const end=js.indexOf('\nfunction ',start+9);
  assert.ok(end>start,`Boundary ${name}`);
  return js.slice(start,end);
}
const timeline={innerHTML:''};
const filter={value:'selected'};
const selected={id:'1',name:'Milano - IT',host:'192.0.2.1'};
const ctx={
  monitors:[selected,{id:'2',name:'Berlino - DE',host:'192.0.2.2'}],
  selectedMonitor:'1',
  eventsCache:[
    {time:'2026-11-20T10:00:00Z',level:'DOWN',monitorId:'1',monitor:'Milano - IT',host:'192.0.2.1',message:'Connessione assente'},
    {time:'2026-11-20T11:00:00Z',level:'RECOVERY',monitorId:'1',monitor:'Milano - IT',host:'192.0.2.1',message:'Ripristinato'},
    {time:'2026-11-20T12:00:00Z',level:'CRITICAL',monitorId:'2',monitor:'Berlino - DE',host:'192.0.2.2',message:'<script>alert(1)</script>'}
  ],
  incidentsCache:[],
  $:selector=>selector==='#sentinelEventTimeline'?timeline:selector==='#sentinelEventFilter'?filter:null,
  fmtTime:v=>String(v),
  esc:v=>String(v).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;')
};
vm.createContext(ctx);
vm.runInContext('const fluidMarkupState=new WeakMap();\n'+['setFluidMarkup','unifiedEventRows','renderRightDockEvents','cleanEventMonitorLabel'].map(extractFunction).join('\n'),ctx);
ctx.renderRightDockEvents();
assert.ok(timeline.innerHTML.includes('Connessione assente'));
assert.ok(timeline.innerHTML.includes('Ripristinato'));
assert.ok(!timeline.innerHTML.includes('Berlino'));
filter.value='all';ctx.renderRightDockEvents();
assert.ok(timeline.innerHTML.includes('Berlino'));
assert.ok(!timeline.innerHTML.includes('<script>'),'Unescaped event message');
filter.value='critical';ctx.renderRightDockEvents();
assert.ok(timeline.innerHTML.includes('Connessione assente'));
assert.ok(timeline.innerHTML.includes('Berlino'));
assert.ok(!timeline.innerHTML.includes('Ripristinato'));
filter.value='recovery';ctx.renderRightDockEvents();
assert.ok(timeline.innerHTML.includes('Ripristinato'));
assert.ok(!timeline.innerHTML.includes('Connessione assente'));
ctx.selectedMonitor='non-existent';filter.value='selected';ctx.renderRightDockEvents();
assert.ok(timeline.innerHTML.includes('Seleziona un monitor'));
console.log('NOC Atlas unified tablet — Eventi real data, filters, escaping, cache, CSS: PASS');
