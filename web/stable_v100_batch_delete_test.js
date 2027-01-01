'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const js = fs.readFileSync('web/app.js', 'utf8');
const html = fs.readFileSync('web/index.html', 'utf8');
const sw = fs.readFileSync('web/sw.js', 'utf8');
const key = 'responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231';
for (const s of [js, html, sw]) assert.ok(s.includes(key), 'front-end cache is not synchronized');
const first = js.indexOf('async function deleteDestinationIds(');
const next = js.indexOf('async function deleteSelectedDestinations()', first);
assert.ok(first >= 0 && next > first);
const fn = js.slice(first, next);
async function caseOf(resp, expectedRemaining, expectedSelected, expectedToast) {
  const selectedDestinationIds = new Set(['a','b']);
  const messages=[];
  let refreshes=0;
  const ctx = {
    selectedDestinationIds,
    selectedMonitor: 'a',
    destinationById: id => ({id, name:id, host:id}),
    confirmDeleteText: ()=>'confirm',
    confirm: () => true,
    post: async()=>resp,
    refreshAll: async()=>{refreshes++},
    toast: s=>messages.push(s),
    console:{warn:()=>{}},
  };
  vm.createContext(ctx);
  vm.runInContext(fn,ctx);
  await vm.runInContext("deleteDestinationIds(['a','b'],false)",ctx);
  assert.deepEqual([...selectedDestinationIds].sort(),expectedRemaining);
  assert.equal(ctx.selectedMonitor,expectedSelected);
  assert.ok(messages.some(x=>x.includes(expectedToast)),messages.join('|'));
  assert.equal(refreshes,1);
}
(async()=>{
  await caseOf({ok:false,deleted:1,deletedIds:['a'],failed:['b: monitor non trovato']}, ['b'],'','1 errori');
  await caseOf({ok:true,deleted:2,deletedIds:['a','b'],failed:[]}, [],'','Destinazioni rimosse: 2');
  console.log('Batch delete partial-result UI checks: PASS');
})().catch(e=>{console.error(e);process.exitCode=1;});
