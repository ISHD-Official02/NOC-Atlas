'use strict';
const fs = require('fs');
const src = fs.readFileSync(__dirname + '/app.js', 'utf8');
function assert(cond, msg){ if(!cond) throw new Error(msg); }

// Stable contract: long-range point caps remain bounded even after weeks.
assert(src.includes("if(period === '7d') return 560;"), '7d server-to-render safety cap missing');
assert(src.includes("if(period === '30d') return 600;"), '30d server-to-render safety cap missing');
assert(src.includes('else if(w >= 1180) cap = 430;'), 'desktop visual cap missing');
assert(src.includes('if(mobile && !landscape) cap = 210;'), 'mobile portrait visual cap missing');
assert(src.includes('else if(mobile && landscape) cap = 340;'), 'mobile landscape visual cap missing');
assert(src.includes('const latencyWeight = valid.reduce'), 'weighted long-range latency aggregation missing');
assert(src.includes('latencyRowValue(r)*Math.max(1, Number(r.received||0))'), 'long-range average is not weighted by received samples');

// Stable contract: the 10.0.95 Android landscape gutter fix must remain present.
assert(src.includes('const padL = mobileChartAxis ? (androidLandscapeYAxisV1095 ? 68'), 'Android landscape Y-axis gutter regression');
assert(src.includes('keepCssWidth100: isAndroidLikeClient()'), 'Android full-width canvas regression');

console.log('NOC Atlas v1.0.0 stable graph regression checks: PASS');
