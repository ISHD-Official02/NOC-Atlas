// Regression tests of the 26/12/2026 audit (code outside the renderer).
const fs=require('fs'),path=require('path'),vm=require('vm'),assert=require('assert');
const src=fs.readFileSync(path.join(__dirname,'..','web','app.js'),'utf8');
const fn=name=>{const i=src.search(new RegExp(`(async )?function ${name}\\(`));assert(i>=0,name);let d=0,k=src.indexOf('{',src.indexOf(')',i));for(let j=k;j<src.length;j++){if(src[j]==='{')d++;else if(src[j]==='}'&&--d===0)return src.slice(i,j+1);}};
const phone='Mozilla/5.0 (Linux; Android 16; X) Chrome/143.0.0.0 Mobile Safari/537.36',tablet=phone.replace(' Mobile','');
function likelyPhone(ua,w,h,sw,sh){
  const c={navigator:{userAgent:ua},window:{screen:{width:sw??w,height:sh??h}},mobileViewportMetrics:()=>({w,h,landscape:w>h}),isCoarsePointer:()=>true};
  vm.runInNewContext(['isAndroidPhoneClient','physicalScreenShortSide','isUnfoldedPhoneClient','isLikelyPhoneViewport'].map(fn).join('\n')+';out=isLikelyPhoneViewport()',c);return c.out;
}
for(const [w,h] of [[384,824],[824,384],[360,740],[932,430],[412,915]])assert.equal(likelyPhone(phone,w,h),true,`telefono ${w}x${h}`);
assert.equal(likelyPhone(phone,832,750),false,'pieghevole aperto');
assert.equal(likelyPhone(phone,900,1000),false,'pieghevole grande');
assert.equal(likelyPhone(phone,750,832),true,'finestra sotto 768 px: layout telefono invariato');
assert.equal(likelyPhone(phone,900,400,400,900),true,'telefono in orizzontale');
for(const [w,h] of [[800,1280],[1280,800]])assert.equal(likelyPhone(tablet,w,h),false,`tablet ${w}x${h}`);
const c={};vm.runInNewContext(fn('apiWriteTimeoutMs')+';f=apiWriteTimeoutMs',c);
assert.equal(c.f('/api/latency/monitors/add'),20000);
for(const u of ['/api/latency/graphs/reset','/api/latency/monitors/import','/api/latency/monitors/delete-batch'])assert.equal(c.f(u),120000,u);
console.log('audit 2026-12-26: PASS');
