'use strict';
const fs=require('fs');
const path=require('path');
const vm=require('vm');
const assert=require('node:assert/strict');
const read=name=>fs.readFileSync(path.join(__dirname,name),'utf8');
const css=read('style.css'), js=read('app.js'), html=read('index.html'), sw=read('sw.js');
assert(js.includes("setRootClass('android-native-horizontal-scroll-v1096', androidFinal)"));
assert(js.includes("setRootClass('android-main-workspace-xscroll-v1097', false)"));
assert(js.includes("setRootClass('android-document-xscroll-v1098', false)"));
assert(js.includes("setRootClass('android-document-scroll-r9', androidFinal)"));
assert(!css.includes('width:max(100vw,760px)'));assert(!css.includes('width:max(100vw,1180px)'));
const final=css.slice(css.indexOf('/* Phase 4: native Android document scroll.'));
assert.match(final,/html\.android-document-scroll-r9:not\(\.noc-screenshot-html\)\s*\{[^}]*overflow-x:hidden!important;overflow-y:auto!important/);
assert.match(final,/\.view\.active\s*\{[^}]*height:auto!important;[^}]*overflow:visible!important/);
assert.match(final,/\.tablet-app-shell:not\(\.noc-screenshot-body\) \.main\s*\{[^}]*width:auto!important/);
assert.match(final,/:is\(\.table-wrap,\.mtr-hop-wrap,[^)]*\)\s*\{[^}]*overflow-x:auto!important;touch-action:pan-x pan-y pinch-zoom!important/);
assert(css.includes('min-width:1360px!important;'),'MTR local table scroll delta lost');
assert(css.includes('body.noc-command-center-v10.android-native-horizontal-scroll-v1096 #view-mtr .mtr-workspace'));
for(const marker of ['noc-xscroll-pointer-controller-v1097','noc-xscroll-touch-controller-v1097','noc-xscroll-pointer-controller-v1098','noc-xscroll-touch-controller-v1098']) assert(!js.includes(marker));
const revision='1.0.0-stable-responsive-premium-phone-final-20261128-signal-master-r10-statistics-deepblue-adaptive-rtt-native-20261209-portrait-capture-gui-fluid-route-clean-20261213-audit-20261231';
for(const token of ['/style.css?v=','/app.js?v='])assert(html.includes(token+revision));
assert(js.includes('/sw.js?v='+revision));assert(sw.includes('noc-atlas-'+revision));
assert(!js.includes('downloadSavedScreenshotLocally(resp)'));assert(js.includes("post('/api/screenshots/save'"));
// Execute the actual viewport/classification code with a simulated layout viewport,
// including Android overflow, orientation changes, Samsung UA, tablet and desktop.
const extract=(name,next)=>js.slice(js.indexOf('function '+name+'('),js.indexOf('function '+next+'('));
const funcs=extract('mobileViewportMetrics','updateVisualViewportVarsOnly')+extract('isAndroidLikeClient','isMobileCompactHeight')+extract('isMobileCompactHeight','ensureViewportMeta')+extract('updateMobileViewportVars','applyMobileAppShellState');
for(const c of [
 {name:'Chrome portrait overflow',w:384,h:832,iw:760,android:true,mobile:true,coarse:true,landscape:false,phone:true},
 {name:'Chrome landscape overflow',w:832,h:384,iw:1180,android:true,mobile:true,coarse:true,landscape:true,phone:true},
 {name:'Samsung portrait',w:384,h:832,iw:760,android:true,mobile:true,coarse:true,landscape:false,phone:true,samsung:true},
 {name:'tablet portrait',w:800,h:1280,iw:1180,android:true,mobile:false,coarse:true,landscape:false,tablet:true},
 {name:'tablet landscape',w:1280,h:800,iw:1280,android:true,mobile:false,coarse:true,landscape:true,tablet:true},
 {name:'desktop',w:1440,h:900,iw:1440,android:false,mobile:false,coarse:false,landscape:true}
]){
 const classes=new Map(),vars=new Map();
 const ua=c.android?'Android '+(c.mobile?'Mobile ':'')+(c.samsung?'SamsungBrowser/29.0 ':'')+'Chrome/145.0':'Desktop Chrome/145.0';
 const ctx=vm.createContext({navigator:{userAgent:ua},window:{innerWidth:c.iw,innerHeight:c.h,visualViewport:{width:c.w/2,height:c.h/2},screen:{width:c.w,height:c.h,orientation:{type:c.landscape?'landscape-primary':'portrait-primary'}},matchMedia:q=>({matches:q==='(pointer: coarse)'?c.coarse:q.includes('max-width: 767px')?c.w<=767:q.includes('min-width: 768px')?c.w>=768&&c.w<=1280:false})},document:{documentElement:{clientWidth:c.w,clientHeight:c.h,style:{setProperty:(k,v)=>vars.set(k,v)}}},setRootClass:(k,v)=>classes.set(k,!!v),clearAndroidLegacyResponsiveClasses:()=>{},clearAndroidFinalResponsiveClassesV1065:()=>{}});
 vm.runInContext(funcs+'\nupdateMobileViewportVars();',ctx);
 assert.equal(vars.get('--noc-vw'),c.w+'px',c.name+' layout width');
 assert.equal(classes.get('android-document-scroll-r9'),!!(c.phone||c.tablet),c.name+' document owner');
 assert.equal(classes.get('android-phone'),!!c.phone,c.name+' phone');
 assert.equal(classes.get('android-tablet'),!!c.tablet,c.name+' tablet');
 assert.equal(classes.get('android-document-xscroll-v1098'),false,c.name+' old document owner');
 assert.equal(classes.get('android-main-workspace-xscroll-v1097'),false,c.name+' old main owner');
 console.log('PASS viewport/classification:',c.name);
}
console.log('PASS native Android document scroll policy; browser interaction still requires real browser QA');
