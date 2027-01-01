'use strict';
// Regression checks for the responsive on-demand destination dock.
// These intentionally protect layout invariants without touching monitor/WinMTR logic.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const css=fs.readFileSync(path.join(__dirname,'style.css'),'utf8');
const js=fs.readFileSync(path.join(__dirname,'app.js'),'utf8');
const html=fs.readFileSync(path.join(__dirname,'index.html'),'utf8');
const sw=fs.readFileSync(path.join(__dirname,'sw.js'),'utf8');
const revision='responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231';
for (const file of [css,js,html,sw].slice(1)) assert.ok(file.includes(revision),'frontend cache revision mismatch');
assert.match(css,/body\.noc-responsive-live-shell #rightDock \.sentinel-monitor-card\s*\{[\s\S]*?grid-template-areas:"state info metric action"!important;/);
assert.match(css,/grid-template-columns:12px minmax\(0,1fr\) minmax\(72px,96px\) 24px!important/);
assert.match(css,/grid-template-areas:"check state info metric action"!important/);
assert.match(css,/body\.noc-responsive-live-shell #rightDock #sentinelMonitorFooter\.noc-monitor-foot\s*\{[\s\S]*?position:static!important/);
assert.match(css,/body\.noc-responsive-live-shell #rightDock #sentinelMonitorList\s*\{[\s\S]*?overflow-y:auto!important/);
assert.match(css,/max-height:500px/);
assert.match(js,/classList\.contains\('noc-responsive-live-shell'\)/);
assert.match(html,/id="sentinelMonitorFooter"/);
assert.match(html,/id="nocCloseLiveDock"/);
assert.match(html,/id="nocOpenLiveMonitors"/);
assert.match(html,/id="nocOpenLiveEvents"/);
console.log('NOC Atlas responsive dock geometry, accessible controls, cache invariants: PASS');
