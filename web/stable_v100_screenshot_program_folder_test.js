'use strict';
const fs = require('fs');
const src = fs.readFileSync(__dirname + '/app.js', 'utf8');
function assert(cond, msg){ if(!cond) throw new Error(msg); }

assert(src.includes("post('/api/screenshots/save'"), 'durable program-folder screenshot save missing');
assert(!src.includes('downloadSavedScreenshotLocally('), 'browser/device duplicate screenshot download must be removed');
assert(src.includes('solo nella cartella del programma'), 'program-folder-only confirmation missing');
console.log('NOC Atlas v1.0.0 screenshot program-folder-only regression checks: PASS');
