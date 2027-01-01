from pathlib import Path
from playwright.sync_api import sync_playwright
import json,os
exec(Path(__file__).with_name('browser.py').read_text().split('results=[]')[0])
results=[]
with sync_playwright() as p:
 b=p.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu'])
 for theme,w,ht,period in [('dark',1486,1024,'1h'),('light',390,844,'7d'),('dark',844,390,'30d'),('light',834,1194,'7d'),('dark',1194,834,'24h')]:
  page=b.new_page(viewport={'width':w,'height':ht},has_touch=w<1000); errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
  page.set_content(h,wait_until='domcontentloaded',timeout=12000)
  page.evaluate('''([theme,period])=>{settings={language:'it',highLatencyMs:150,defaultLatencyIntervalSec:30,performanceProfile:'Realtime',uiRefreshMs:1000};document.body.classList.remove('theme-hybrid','theme-dark','theme-light');document.body.classList.add('theme-'+theme);currentView='latency';document.querySelectorAll('.view').forEach(e=>e.classList.toggle('active',e.id==='view-latency'));selectedMonitor='fixture';activeHistoryPeriod=period;setPrecisionPeriod(period);applyResponsiveMode('qa');syncNocResponsiveLiveShell();window.base=Math.floor(Date.now()/1000)*1000-180000;window.phase=0;window.analyticsCalls=0;window.payload=()=>{let rows=Array.from({length:3+phase},(_,i)=>{const a=base+i*30000,t=new Date(a).toISOString(),end=new Date(a+29999).toISOString(),agg=period!=='1h';return {start:t,end:agg?end:t,sampleTimestamp:t,scheduledAt:new Date(a-5).toISOString(),sentAt:new Date(a-4).toISOString(),receivedAt:t,completedAt:t,avgLatencyExactMs:3.25+i,minLatencyExactMs:agg?2.25+i:3.25+i,maxLatencyExactMs:agg?4.25+i:3.25+i,maxLatencyAt:t,firstSampleAt:t,lastSampleAt:agg?end:t,lastValidAt:agg?end:t,lastValidLatencyExactMs:agg?3.75+i:3.25+i,sent:agg?4:1,received:agg?3:1,packetLossAvailable:true,lossPercent:agg?25:0,status:'UP',schedulerDelayMs:1,measurementConfidence:'HIGH',sampleCount:agg?4:1,timeoutCount:agg?1:0}});let last=rows.at(-1),snapshot={id:'fixture',name:'QA fixture',host:'192.0.2.1',state:'UP',lastCheck:last.lastSampleAt,lastLatencyExactMs:last.lastValidLatencyExactMs,lastLatencyMs:last.lastValidLatencyExactMs,sent:rows.reduce((n,r)=>n+r.sent,0),received:rows.reduce((n,r)=>n+r.received,0),intervalMs:30000,enabled:true,healthScore:100};return {serverTime:new Date().toISOString(),snapshot,history:rows,windows:{[period]:{sent:snapshot.sent,received:snapshot.received,latencySamples:snapshot.received,maxLatencyExactMs:last.maxLatencyExactMs,lossPercent:period==='1h'?0:25,packetLossAvailable:true,uptimePercent:100}}}};monitors=[payload().snapshot];api=async path=>{if(path.includes('/analytics')){analyticsCalls++;return payload()}if(path.includes('/history/status'))return {};if(path.includes('/monitors/light'))return [payload().snapshot];if(path.includes('/latency/changes'))return {monitors:[payload().snapshot],updated:new Date().toISOString()};if(path.includes('/mtr/targets'))return {targets:[]};if(path.includes('/events')||path.includes('/incidents')||path.includes('worst-destinations'))return [];return {paths:{}}};clearInterval(refreshTimer);localStorage.setItem('nocGraphMotion','auto');}''',[theme,period])
  page.evaluate('''async()=>{await renderHistoricalMonitor('fixture',true);attachChartTooltip()}''')
  page.locator('#detailMetricChart').scroll_into_view_if_needed();page.wait_for_timeout(1100)
  # count actual drawing calls after initial layout settles
  page.evaluate('''()=>{window.drawCount=0;const old=drawPrecisionChart;drawPrecisionChart=(...a)=>{drawCount++;return old(...a)}}''')
  result=page.evaluate('''()=>{const r=$('#detailMetricChart').getBoundingClientRect(),g=lastChartGeometry,q=lastChartPoints[1];return {x:r.left+g.padL+g.plotW*(pointTimeMs(q)-g.domain.min)/(g.domain.max-g.domain.min),y:Math.min(innerHeight-12,Math.max(12,r.top+g.top+12)),before:lastHistoryRows.length,axisBefore:g.domain.max,pixel:$('#detailMetricChart').toDataURL(),drawCount,calls:analyticsCalls}}''')
  # For short landscape viewport center of the plot is visible after scroll_into_view.
  page.mouse.move(result['x'],result['y'])
  page.wait_for_timeout(100)
  result.update(page.evaluate('''()=>{const tip=$('#chartTooltip'),r=tip.getBoundingClientRect();return {hover_before:tip.textContent,visible_before:tip.classList.contains('show'),bbox:[r.left,r.top,r.right,r.bottom],transition:getComputedStyle(tip).transitionDuration,hoverDraws:drawCount}}'''))
  page.evaluate("async()=>{await renderHistoricalMonitor('fixture',true);await renderHistoricalMonitor('fixture',true)}")
  page.wait_for_timeout(700)
  result.update(page.evaluate('''()=>({axisDuring:lastChartGeometry.domain.max,rowsDuring:lastHistoryRows.length,pixelDuring:$('#detailMetricChart').toDataURL(),drawsDuring:drawCount,visibleDuring:$('#chartTooltip').classList.contains('show'),cursorVisible:!$('#signalHoverLine').hidden})'''))
  page.evaluate('''async()=>{phase=1;await renderHistoricalMonitor('fixture',true)}''');page.wait_for_timeout(150)
  result.update(page.evaluate('''()=>{const tip=$('#chartTooltip');return {after:lastHistoryRows.length,calls:analyticsCalls,hover_after:tip.textContent,visible_after:tip.classList.contains('show'),last:lastChartPoints.at(-1).row.avgLatencyExactMs,graphEnd:lastChartGeometry.domain.max,expectedEnd:Date.parse(lastHistoryRows.at(-1).lastSampleAt),drawsAfter:drawCount}}'''))
  # Real polling loop, with same data and then new data (no direct redraw calls).
  page.evaluate('''()=>{phase=2;lastHistoryFetchAt=0;setRefreshTimer()}''')
  try:page.wait_for_function('lastHistoryRows.length===5',timeout=10000)
  except Exception:pass
  result['auto']=page.evaluate('''()=>{clearInterval(refreshTimer);return {rows:lastHistoryRows.length,visible:$('#chartTooltip').classList.contains('show'),draws:drawCount}}''')
  labels=['Bucket:','Campioni:','Media bucket:','Min/Max bucket:','Ultimo valido bucket:','Packet Loss RAW:']
  result['theme']=theme;result['period']=period;result['viewport']=[w,ht];result['errors']=errors
  result['ok']=result['before']==3 and result['after']==4 and result['visible_before'] and result['visibleDuring'] and result['visible_after'] and all(k in result['hover_before'] and k in result['hover_after'] for k in labels) and result['axisDuring']==result['axisBefore'] and result['pixel']==result['pixelDuring'] and result['drawsDuring']==0 and result['hoverDraws']==0 and result['drawsAfter']==1 and result['graphEnd']==result['expectedEnd'] and result['auto']['rows']==5 and result['auto']['visible'] and not errors and result['bbox'][0]>=-1 and result['bbox'][1]>=-1 and result['bbox'][2]<=w+1 and result['bbox'][3]<=ht+1
  if period!='1h': result['ok']=result['ok'] and '4 (3 validi)' in result['hover_before'] and '25' in result['hover_before'] and '4,75' in result['hover_before']
  # save full viewport evidence before other interactions
  page.screenshot(path=str(out/f'definitive_live_{theme}_{w}x{ht}.png'),full_page=False)
  page.locator('#detailMetricChart').focus();page.keyboard.press('Home');page.keyboard.press('ArrowRight');k=page.evaluate("()=>({kind:signalHover?.kind,visible:$('#chartTooltip').classList.contains('show')})");page.keyboard.press('Escape');escaped=page.evaluate("()=>!$('#chartTooltip').classList.contains('show')&&$('#signalHoverLine').hidden")
  result['keyboard']={'before':k,'escape':escaped};result['ok']=result['ok'] and k['kind']=='keyboard' and k['visible'] and escaped
  page.mouse.move(1,1);result['left']=page.evaluate("()=>!$('#chartTooltip').classList.contains('show')");result['ok']=result['ok'] and result['left']
  result['pixelsUnchanged']=result.pop('pixel')==result.pop('pixelDuring');results.append(result);page.close()
 b.close()
(out/'definitive_live.json').write_text(json.dumps(results,indent=2));print('PASS',sum(r['ok'] for r in results),'/',len(results));print(json.dumps([r for r in results if not r['ok']],indent=2));assert all(r['ok'] for r in results)
