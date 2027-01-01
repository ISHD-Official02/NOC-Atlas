'use strict';
const fs=require('node:fs'),assert=require('node:assert/strict');
const css=fs.readFileSync('web/style.css','utf8');
const html=fs.readFileSync('web/index.html','utf8');
const app=fs.readFileSync('web/app.js','utf8');
const sw=fs.readFileSync('web/sw.js','utf8');
assert.match(css, /#nocBulkOverlay \.noc-bulk-dialog\.panel\s*\{[\s\S]*?overflow-y:auto!important/);
assert.match(css, /#nocBulkOverlay #nocBulkClose\s*\{[\s\S]*?white-space:nowrap!important/);
assert.match(css, /#nocBulkOverlay #nocBulkSearch\s*\{[\s\S]*?grid-column:1 \/ -1/);
assert.match(css, /-webkit-overflow-scrolling:touch/);
assert.match(html, /1\.0\.0-stable-responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231/);
assert.match(app, /1\.0\.0-stable-responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231/);
assert.match(sw, /1\.0\.0-stable-responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231/);
assert.equal((html.match(/id="nocBulkClose"/g)||[]).length,1);
console.log('NOC Atlas Android modal regression checks: PASS');

assert.match(css, /body:has\(#nocBulkOverlay:not\(\[hidden\]\)\) #mobileBottomNav\s*\{[\s\S]*?display:none!important/);
