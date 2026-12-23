/* Pure, dependency-free planning and analysis. Also used by the Node tests. */
'use strict';
(function(root){
const C={};
C.clone=x=>JSON.parse(JSON.stringify(x));
C.empty=()=>({version:1,days:{},records:[],moods:[]});
C.validDate=s=>typeof s==='string' && /^\d{4}-\d{2}-\d{2}$/.test(s) && !Number.isNaN(Date.parse(s+'T00:00:00Z')) && new Date(s+'T00:00:00Z').toISOString().slice(0,10)===s;
C.addDays=(s,n)=>{const d=new Date(s+'T12:00:00Z');d.setUTCDate(d.getUTCDate()+n);return d.toISOString().slice(0,10)};
C.weekStart=s=>C.addDays(s,-((new Date(s+'T12:00:00Z').getUTCDay()+6)%7));
C.clockOK=s=>typeof s==='string'&&/^([01]\d|2[0-3]):[0-5]\d$/.test(s);
C.id=()=>globalThis.crypto?.randomUUID?.()||`${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}-${Math.random().toString(36).slice(2)}`;
C.statuses={open:'Open',done:'Completed',adjusted:'Adjusted (open)',moved:'Rescheduled',cancelled:'Cancelled'};
C.energies={low:'Low',mid:'Medium',high:'High'};
C.loads={light:'Light',heavy:'Heavy'};
C.active=i=>i.status==='open'||i.status==='adjusted';
C.studyDone=p=>(p?.items||[]).filter(i=>i.kind==='study'&&i.status==='done').length;
C.day=()=>({confirmed:false,energy:'',load:'',items:[],next:'',lunch:'',alternative:'',midday:'',tomorrow:'',reflection:'',history:[]});
C.fresh=(s,day,now=Date.now())=>!!s&&s.Date===day&&Number.isFinite(Date.parse(s.Updated))&&now-Date.parse(s.Updated)<=86400000&&now-Date.parse(s.Updated)>=-300000&&!String(s.Message).startsWith('DEMO DATA');
C.clock=(val,zone='Europe/Berlin')=>{const d=new Date(val);if(!Number.isFinite(d.getTime()))return '';return new Intl.DateTimeFormat('en-GB',{timeZone:zone,hour:'2-digit',minute:'2-digit',hourCycle:'h23'}).format(d)};
C.localDate=(val,zone='Europe/Berlin')=>{const parts=new Intl.DateTimeFormat('en-CA',{timeZone:zone,year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(new Date(val));const get=t=>parts.find(p=>p.type===t)?.value;return `${get('year')}-${get('month')}-${get('day')}`};
C.eventItem=e=>({id:'cal:'+e.Key,title:e.Title||'Calendar event',source:'calendar',calendar:e.Calendar||'claude',kind:e.Calendar==='Routinen'?'rest':e.Calendar==='Lernblöcke'?'study':/\b(mentoriat|pvl|frist|deadline|termin|appointment)\b/i.test(e.Title||'')?'fixed':/\b(math|mathe|mg\s*\d|m3b|lernblock|analysis|algebra|java|psycholog)/i.test(e.Title||'')?'study':'fixed',start:C.clock(e.Start),end:C.clock(e.End),goal:e.Description||'',status:'open',note:'',sourceStart:e.Start,sourceEnd:e.End,sourceTitle:e.Title});
C.weekItem=r=>({id:'week:'+r.id,title:r.title,source:'week',kind:r.kind||'study',start:r.start||'',end:r.end||'',goal:r.goal||r.notes||'',status:'open',note:''});
C.manualItem=(title='',kind='other')=>({id:'local:'+C.id(),title,source:'local',kind,start:'',end:'',goal:'',status:'open',note:''});
C.normalizeTitle=t=>String(t||'').trim().toLowerCase().replace(/[^\p{L}\p{N}]+/gu,' ').trim();
C.freshContext=(c,date,now=Date.now())=>c.Status==='ok'&&c.From<=date&&date<=c.Through&&now-Date.parse(c.Updated)<=86400000&&now-Date.parse(c.Updated)>=-300000;
C.isTimedDay=(e,date)=>!e.AllDay&&C.localDate(e.Start)===date&&C.localDate(e.End)===date&&C.clock(e.Start)<C.clock(e.End);
C.planEligible=(e,date)=>C.isTimedDay(e,date)&&!String(e.Title||'').toLowerCase().includes('(optional)')&&!['breakfast','lunch','dinner','frühstück','mittagessen','abendessen'].includes(String(e.Title||'').trim().toLowerCase());
C.agenda=(s,calendars,date,now=Date.now())=>{
 const sources=(calendars||[]).filter(c=>C.freshContext(c,date,now)),events=sources.flatMap(c=>c.Events||[]);
 if(C.fresh(s,date,now))events.push(...(s.Events||[]).filter(e=>!sources.some(c=>c.Name===(e.Calendar||'claude'))));
 return events.sort((a,b)=>Date.parse(a.Start)-Date.parse(b.Start));
};
C.importItems=(p,s,records,date,now=Date.now(),calendars=[])=>{
 const result=C.clone(p), ids=new Set(result.items.map(i=>i.id));
 let additions=[];
 additions.push(...C.agenda(s,calendars,date,now).filter(e=>C.planEligible(e,date)).map(C.eventItem));
 additions.push(...records.filter(r=>r.type==='week'&&r.date===date&&r.status!=='archived').map(C.weekItem));
 for(const a of additions){if(ids.has(a.id))continue; // Exact title/time match avoids a duplicate calendar/weekly item.
  if(result.items.some(i=>C.normalizeTitle(i.title)===C.normalizeTitle(a.title)&&i.start===a.start&&i.end===a.end))continue;
  result.items.push(a);ids.add(a.id);
 }
 result.items.sort((a,b)=>(a.start||'99').localeCompare(b.start||'99'));return result;
};
C.rules=(energy,load,previous,date)=>{
 const minimum='Water, medication as prescribed, meals, feed and walk Chunky, brush teeth.';
 const off=!!date&&new Date(date+'T12:00:00Z').getUTCDay()===0;
 const recover=!!previous?.confirmed&&previous.energy==='low'&&previous.load==='heavy';
 const table={
  'low/light':['Survival',[],[],false], 'low/heavy':['Must-only',[],[],true],
  'mid/light':['Mid · Light',['Math 1'],['M3b'],false], 'mid/heavy':['Mid · Heavy',[],['1 study block'],true],
  'high/light':['High · Light',['Math 1','Math 2','M3b 1'],['Other blocks optional'],false], 'high/heavy':['High · Heavy',['Math 1'],['1 study block'],true]
 };
 let r=table[energy+'/'+load]; if(!r)return {mode:'Choose energy and workload',required:[],optional:[],fixed:false,minimum,off,recover,known:false};
 let [mode,required,optional,fixed]=r;
 if(recover){if(load==='heavy'){required=[];optional=[]}mode+=' · Recovery limit: Light';} // Preserve fixed obligations; don't silently increase study load.
 if(off){required=[];optional=[];mode+=' · Free Sunday';}
 return {mode,required,optional,fixed,minimum,off,recover,known:true};
};
C.canRaise=(old,p)=>!old?.confirmed||!old.energy||({low:0,mid:1,high:2}[p.energy]<={low:0,mid:1,high:2}[old.energy])||C.studyDone(p)>C.studyDone(old);
C.validatePlan=(p,old)=>{
 if(!C.energies[p.energy]||!C.loads[p.load])return 'Choose energy and workload.';
 if(!C.canRaise(old,p))return 'Raise energy/workload only after completing a study block since the last confirmation. You can reduce at any time.';
 if(p.items.length>200)return 'Too many entries for one day.';
 for(const i of p.items){if(!i.title.trim())return 'Every block needs a title.';if(!Object.hasOwn(C.statuses,i.status))return 'Unknown status.';if((i.start||i.end)&&(!C.clockOK(i.start)||!C.clockOK(i.end)||i.start>=i.end))return `Check time range: ${i.title}`;if(i.status==='moved'&&!i.note.trim())return `For rescheduling “${i.title}”, record the destination.`;}
 return '';
};
C.conflicts=items=>{const seen=[];const a=items.filter(i=>C.active(i)&&C.clockOK(i.start)&&C.clockOK(i.end));for(let i=0;i<a.length;i++)for(let j=i+1;j<a.length;j++)if(a[i].start<a[j].end&&a[j].start<a[i].end)seen.push([a[i].title,a[j].title]);return seen};
C.next=(p,clock)=>{
 if(p?.next?.trim())return p.next.trim();
 const next=(p?.items||[]).find(i=>C.active(i)&&(!i.end||i.end>=clock));
 return next?`${next.title}: ${next.goal?.trim()?next.goal.trim().split('\n')[0]:'Open the material and identify the first small step.'}`:'No next action set. Check essential commitments only; free time remains free.';
};
C.reorient=(p,reason,energy,clock)=>{
 const active=(p?.items||[]).filter(C.active);const next=active.find(i=>!i.end||i.end>=clock);
 if(reason==='midday')return {title:'Protect the lunch break',step:'Leave a midday bookmark. Take care of Chunky first, then eat and drink. Audiobook or rest; no planning during the break.',review:false};
 if(energy==='low'||reason==='tired')return {title:'Reduce pressure, do not catch up',step:'Save where you stopped. Check a basic need or take a quiet break. Only then review the smallest genuinely fixed commitment.',review:true};
 if(reason==='stuck')return {title:'One obstacle at a time',step:next?`For “${next.title}”: what is given, and what are you looking for? Write down one approach or one open question.`:'Write down the one difficulty blocking you. Choose a small first step or ask for help.',review:false};
 if(reason==='early')return {title:'Finished early',step:'Confirm what you actually completed. Use the free time for a break; no automatic extra task.',review:false};
 if(reason==='late')return {title:'Do not catch up on everything',step:'Leave unfinished items open. Review fixed appointments and protected breaks. Choose an adjustment and confirm it if appropriate.',review:true};
 if(reason==='change')return {title:'Decide on an adjustment',step:'Which commitment is fixed and which is flexible? Open the draft and review its effects before confirming.',review:true};
 return {title:'One next step',step:next?`Open “${next.title}” and take the first concrete step.`:'Choose rest or one small next step. No new task is automatically required.',review:false};
};
C.planDiff=(old,p)=>{
 const out=[];if(!old?.confirmed)out.push('First confirmed day plan');
 if(old?.energy!==p.energy)out.push(`Energy: ${C.energies[old?.energy]||'—'} → ${C.energies[p.energy]||'—'}`);
 if(old?.load!==p.load)out.push(`Workload: ${C.loads[old?.load]||'—'} → ${C.loads[p.load]||'—'}`);
 const by=new Map((old?.items||[]).map(i=>[i.id,i]));
 for(const i of p.items){const before=by.get(i.id);if(!before)out.push(`New in local plan: ${i.start?i.start+'–'+i.end+' · ':''}${i.title} (${C.statuses[i.status]})${i.goal?' · Goal: '+i.goal:''}${i.note?' · '+i.note:''}`);else if(JSON.stringify(before)!==JSON.stringify(i)){
  const changes=[];if(i.title!==before.title)changes.push(`Title: ${before.title} → ${i.title}`);if(i.kind!==before.kind)changes.push(`Type: ${before.kind} → ${i.kind}`);if(i.status!==before.status)changes.push(`${C.statuses[before.status]} → ${C.statuses[i.status]}`);if(i.start!==before.start||i.end!==before.end)changes.push(`Time: ${before.start||'—'}–${before.end||'—'} → ${i.start||'—'}–${i.end||'—'}`);if(i.goal!==before.goal)changes.push(`Goal: ${before.goal||'—'} → ${i.goal||'—'}`);if(i.note!==before.note)changes.push(`Note: ${before.note||'—'} → ${i.note||'—'}`);if(changes.length)out.push(`${before.title}: ${changes.join(' · ')}`);
 }by.delete(i.id)}
 for(const i of by.values())out.push(`Removed from local plan: ${i.title}`);
 for(const [k,l] of [['next','Next action'],['lunch','Lunch'],['alternative','Meal alternative'],['midday','Midday bookmark'],['tomorrow','Tomorrow bookmark'],['reflection','Day reflection']])if((old?.[k]||'')!==(p[k]||''))out.push(`${l}: ${p[k]||'—'}`);
 return out;
};
C.confirmPlan=(old,p,now)=>{const diff=C.planDiff(old,p);return {...C.clone(p),confirmed:true,updated:now,history:[...(old?.history||[]),{at:now,changes:diff}].slice(-100)}};
// RFC 4180, BOM, quoted fields, doubled quotes, embedded line breaks.
C.csvRows=text=>{const s=String(text).replace(/^\uFEFF/,'');let rows=[],row=[],cell='',quoted=false,closed=false;
 for(let k=0;k<s.length;k++){const ch=s[k];if(quoted){if(ch==='"'){if(s[k+1]==='"'){cell+='"';k++}else{quoted=false;closed=true}}else cell+=ch;continue}
 if(ch==='"'){if(cell!==''||closed)throw Error('Invalid CSV quotation mark.');quoted=true;continue}
 if(ch===','||ch==='\n'||ch==='\r'){row.push(cell);cell='';closed=false;if(ch!==','){if(ch==='\r'&&s[k+1]==='\n')k++;rows.push(row);row=[]}continue}
 if(closed)throw Error('Unexpected text after CSV quotation mark.');cell+=ch;
 }if(quoted)throw Error('CSV truncated (unclosed quotation mark).');if(row.length||cell!==''||closed){row.push(cell);rows.push(row)}return rows.filter(r=>r.some(x=>x!==''))};
const cols='date,time,zone,head,energy,anxiety,senses,named_senses,inside,feelings,feelings_unknown,slept,eaten,drunk,moved,note,suggestion,day_rating'.split(',');
const num=v=>v!==null&&v!==undefined&&v!==''&&Number.isInteger(Number(v))&&Number(v)>=1&&Number(v)<=10?Number(v):null;
const bool=v=>v===true||v==='true'?true:v===false||v==='false'?false:null;
const str=v=>v==null?'':String(v).slice(0,4000);
const zoneOK=z=>{try{new Intl.DateTimeFormat('en',{timeZone:z});return typeof z==='string'&&z.length>0}catch{return false}};
C.moodCanonical=m=>({date:m.date,time:m.time,zone:m.zone,head:str(m.head),energy:num(m.energy),anxiety:num(m.anxiety),senses:str(m.senses),named_senses:str(m.named_senses),inside:str(m.inside),feelings:str(m.feelings),feelings_unknown:bool(m.feelings_unknown),slept:bool(m.slept),eaten:bool(m.eaten),drunk:bool(m.drunk),moved:bool(m.moved),note:str(m.note),suggestion:str(m.suggestion),day_rating:num(m.day_rating)});
C.importCSV=text=>{const rows=C.csvRows(text);if(!rows.length)throw Error('Empty CSV.');const headers=rows.shift().map(x=>x.trim());if(headers.length!==cols.length||cols.some(c=>!headers.includes(c)))throw Error('Not the expected Moodactyl CSV format.');const list=[];let skipped=0;for(const r of rows){if(r.length!==headers.length)throw Error('CSV row with incorrect column count.');const o=Object.fromEntries(headers.map((x,i)=>[x,r[i]]));if(!C.validDate(o.date)||!C.clockOK(o.time)||!zoneOK(o.zone)){skipped++;continue}list.push({...C.moodCanonical(o),kind:'entry',source:'csv'})}return {list,skipped}};
C.importJSON=text=>{const b=JSON.parse(text);if(b?.app!=='app.moodactyl'||b?.version!==3||!Array.isArray(b.entries)||!Array.isArray(b.dayRatings))throw Error('Only Moodactyl JSON backup version 3 is supported.');let skipped=0;const list=[];const ratings=new Map();for(const r of b.dayRatings){if(C.validDate(r.day)&&num(r.rating)!==null){const k=r.day;const old=ratings.get(k);if(!old||Number(r.ratedAt)>=Number(old.ratedAt))ratings.set(k,r)}else skipped++}for(const [date,r] of ratings)list.push({kind:'rating',source:'json',date,rating:num(r.rating),ratedAt:Number(r.ratedAt)||0});
 for(const e of b.entries){if(typeof e.uuid!=='string'||!e.uuid.trim()||!Number.isFinite(e.startedAt)||!zoneOK(e.zoneId)){skipped++;continue}let time,date;try{time=C.clock(e.startedAt,e.zoneId);date=C.localDate(e.startedAt,e.zoneId);if(time<'04:00')date=C.addDays(date,-1)}catch{skipped++;continue}
 list.push({...C.moodCanonical({date,time,zone:e.zoneId,head:e.head,energy:e.energy,anxiety:e.anxiety,senses:e.senses,named_senses:Array.isArray(e.namedSenses)?e.namedSenses.join(';'):'',inside:e.inside,feelings:Array.isArray(e.feelings)?e.feelings.join(';'):'',feelings_unknown:e.feelingsUnknown,slept:e.slept,eaten:e.eaten,drunk:e.drunk,moved:e.moved,note:e.note,suggestion:e.suggestion,day_rating:ratings.get(date)?.rating}),kind:'entry',source:'json',uuid:e.uuid,startedAt:e.startedAt,lastTouchedAt:Number(e.lastTouchedAt)||0});
 }return {list,skipped}};
const fingerprint=m=>{const x=C.moodCanonical(m);delete x.day_rating;return JSON.stringify(x)};
C.mergeMood=(old,incoming)=>{const list=C.clone(old), byUUID=new Map(), byPrint=new Map(), byMoment=new Map(), ratings=new Map();let added=0,updated=0,duplicates=0,conflicts=0;
 function index(x,i){if(x.kind==='rating'){ratings.set(x.date,i);return}if(x.uuid)byUUID.set(x.uuid,i);const p=fingerprint(x);if(!byPrint.has(p))byPrint.set(p,i);const t=x.date+'|'+x.time+'|'+x.zone;if(!byMoment.has(t))byMoment.set(t,i)}
 list.forEach(index);
 for(const x of incoming){if(x.kind==='rating'){const i=ratings.get(x.date);if(i===undefined){list.push(x);index(x,list.length-1);added++}else if(x.ratedAt>list[i].ratedAt){list[i]=x;updated++}else if(x.ratedAt===list[i].ratedAt&&x.rating!==list[i].rating)conflicts++;else duplicates++;continue}
  const i=x.uuid?byUUID.get(x.uuid):undefined; if(i!==undefined){if(x.lastTouchedAt>list[i].lastTouchedAt){const previous=list[i];list[i]=x;updated++;if(byPrint.get(fingerprint(previous))===i)byPrint.delete(fingerprint(previous));index(x,i)}else if(x.lastTouchedAt===list[i].lastTouchedAt&&fingerprint(x)!==fingerprint(list[i]))conflicts++;else duplicates++;continue}
  const p=fingerprint(x),j=byPrint.get(p);
  if(j!==undefined&&(!x.uuid||!list[j].uuid)){if(x.uuid&&!list[j].uuid){list[j]=x;index(x,j);updated++}else if(x.day_rating!==null&&list[j].day_rating===null){list[j].day_rating=x.day_rating;updated++}else duplicates++;continue}
  if(j!==undefined&&x.uuid===list[j].uuid){duplicates++;continue}
  // CSV has no UUID or seconds: a modified entry at the same minute is ambiguous.
  if(!x.uuid&&byMoment.has(x.date+'|'+x.time+'|'+x.zone)){conflicts++;continue}
  if(x.uuid&&byMoment.has(x.date+'|'+x.time+'|'+x.zone)&&!list[byMoment.get(x.date+'|'+x.time+'|'+x.zone)].uuid){conflicts++;continue}
  list.push(x); index(x,list.length-1);added++;
 }
 return {list,added,updated,duplicates,conflicts};
};
const mean=xs=>xs.length?xs.reduce((a,b)=>a+b,0)/xs.length:null;
const counts=xs=>{const m=Object.create(null);for(const x of xs)if(x)m[x]=(m[x]||0)+1;return m};
C.weekReport=(state,history,start)=>{const end=C.addDays(start,6);const dates=Array.from({length:7},(_,i)=>C.addDays(start,i));const mood=state.moods.filter(m=>m.kind==='entry'&&m.date>=start&&m.date<=end);const present=mood.filter(m=>Number.isFinite(m.energy));const row=d=>{const day=mood.filter(m=>m.date===d);const p=state.days[d];const calendar=Object.hasOwn(history,d)?history[d]||[]:null;let during=[];for(const m of day){if(m.zone!=='Europe/Berlin')continue;const physical=m.time<'04:00'?C.addDays(m.date,1):m.date;const events=history[physical]||[];if(events.some(e=>{if(e.AllDay)return false;const i=C.eventItem(e);return i.kind==='study'&&i.start<=m.time&&m.time<i.end}))during.push(m.energy)}return {date:d,n:day.length,energy:mean(day.map(x=>x.energy).filter(Number.isFinite)),calendar:calendar===null?null:calendar.length,planned:p?.confirmed?p.items.filter(i=>i.kind==='study').length:null,done:p?.confirmed?p.items.filter(i=>i.kind==='study'&&i.status==='done').length:null,during:mean(during.filter(Number.isFinite)),duringN:during.filter(Number.isFinite).length,anxiety:mean(day.map(x=>x.anxiety).filter(Number.isFinite)),anxietyN:day.filter(x=>Number.isFinite(x.anxiety)).length,senses:counts(day.map(x=>x.senses)),feelings:counts(day.flatMap(x=>String(x.feelings||'').split(';')))}};
 const needs={};for(const k of ['slept','eaten','drunk','moved'])needs[k]={yes:mood.filter(x=>x[k]===true).length,no:mood.filter(x=>x[k]===false).length,unknown:mood.filter(x=>x[k]===null||x[k]===undefined).length};
 const bands=[['Morning','04:00','12:00'],['Afternoon','12:00','18:00'],['Evening','18:00','24:00'],['Night','00:00','04:00']].map(([label,a,b])=>{const v=present.filter(x=>x.time>=a&&x.time<b);return {label,n:v.length,energy:mean(v.map(x=>x.energy))}});
 const interventions=state.records.filter(r=>r.type==='care'&&r.status!=='archived'&&r.date>=start&&r.date<=end);const measures={};for(const r of interventions){if(!Object.hasOwn(measures,r.title))Object.defineProperty(measures,r.title,{value:{helped:0,neutral:0,worse:0,unknown:0},enumerable:true});const k=['helped','neutral','worse'].includes(r.outcome)?r.outcome:'unknown';measures[r.title][k]++}
 const ratings=new Map();for(const m of mood)if(Number.isFinite(m.day_rating))ratings.set(m.date,m.day_rating);for(const m of state.moods)if(m.kind==='rating'&&m.date>=start&&m.date<=end)ratings.set(m.date,m.rating);
 return {start,end,n:mood.length,energy:mean(present.map(x=>x.energy)),energyN:present.length,days:dates.map(row),bands,needs,senses:counts(mood.map(m=>m.senses)),namedSenses:counts(mood.flatMap(m=>String(m.named_senses||'').split(';'))),feelings:counts(mood.flatMap(m=>String(m.feelings||'').split(';'))),unknownFeelings:mood.filter(m=>m.feelings_unknown===true).length,rating:mean([...ratings.values()]),ratingN:ratings.size,measures};
};
C.reportText=r=>{const f=v=>v==null?'unknown':v.toFixed(1),lines=[`Scriptorium · Weekly report ${r.start} to ${r.end}`,`Check-ins: ${r.n}; Energy Ø ${f(r.energy)} (n=${r.energyN}); Day rating Ø ${f(r.rating)} (n=${r.ratingN}).`,'','Daily profiles:'];for(const b of r.bands)lines.push(`${b.label}: Energy Ø ${f(b.energy)} (n=${b.n})`);lines.push('','Days (local plan / imported calendar only):');for(const d of r.days)lines.push(`${d.date}: ${d.n} Check-ins, Energy Ø ${f(d.energy)}, ${d.calendar??'unknown'} calendar events, study blocks ${d.planned??'unknown'}, completed ${d.done??'unknown'}, Energy during study ${f(d.during)} (n=${d.duringN}); Anxiety avg. ${f(d.anxiety)} (n=${d.anxietyN}); Sensory load ${Object.entries(d.senses).map(([k,n])=>k+': '+n).join(', ')||'—'}; Feelings ${Object.entries(d.feelings).map(([k,n])=>k+': '+n).join(', ')||'—'}`);lines.push('','Basic needs (yes / no / unknown):');for(const [k,v] of Object.entries(r.needs))lines.push(`${k}: ${v.yes} / ${v.no} / ${v.unknown}`);for(const [label,x] of [['Sensory load',r.senses],['Named senses',r.namedSenses],['Feelings',r.feelings]]){lines.push('',label+':');for(const [k,n] of Object.entries(x))lines.push(`${k}: ${n}`)}lines.push('','Subjective effect of recorded care measures:');for(const [k,v] of Object.entries(r.measures))lines.push(`${k}: helpful ${v.helped}, neutral ${v.neutral}, burdensome ${v.worse}, unknown ${v.unknown}`);lines.push('','Available data only. Imported calendars may be incomplete; scheduled study events do not prove actual studying. No causal inference.');return lines.join('\n')+'\n'};
C.calendarChanges=(p,s,date,now=Date.now(),calendars=[])=>{
 if(!p?.confirmed)return [];
 const available=new Set((calendars||[]).filter(c=>C.freshContext(c,date,now)).map(c=>c.Name));
 if(C.fresh(s,date,now)){available.add('claude');if((s.Events||[]).some(e=>e.Calendar==='Lernblöcke'))available.add('Lernblöcke')}
 const ev=new Map(C.agenda(s,calendars,date,now).filter(e=>C.planEligible(e,date)).map(e=>['cal:'+e.Key,e]));const notes=[];
 for(const i of p.items.filter(i=>i.source==='calendar')){
 const x=ev.get(i.id);if(!x&&available.has(i.calendar||'claude'))notes.push(`No longer in current import: ${i.title}`);else if(x&&(i.sourceStart!==x.Start||i.sourceEnd!==x.End||(i.sourceTitle&&i.sourceTitle!==x.Title)))notes.push(`Changed externally: ${i.title} → ${x.Title}, ${C.clock(x.Start)}–${C.clock(x.End)}`);ev.delete(i.id)}
 for(const x of ev.values())if(!p.items.some(i=>C.normalizeTitle(i.title)===C.normalizeTitle(x.Title)&&i.start===C.clock(x.Start)&&i.end===C.clock(x.End)))notes.push(`New in current import: ${x.Title} (${C.clock(x.Start)}–${C.clock(x.End)})`);return notes
};
C.trend=(state,history,start,weeks=6)=>Array.from({length:weeks},(_,i)=>C.weekReport(state,history,C.addDays(start,-7*(weeks-i-1))));
C.mealCheck=(records,start)=>{const end=C.addDays(start,6),stock=new Map(records.filter(r=>r.type==='stock'&&r.status!=='archived').map(r=>[C.normalizeTitle(r.title),r.status]));const check=new Set(),meals=[];for(const r of records.filter(r=>r.type==='meal'&&r.status==='active'&&r.date>=start&&r.date<=end)){meals.push(r);for(const ingredient of String(r.ingredients||'').split(/[;,\n]/).map(s=>s.trim()).filter(Boolean)){const st=stock.get(C.normalizeTitle(ingredient));if(!st||st==='unknown')check.add(ingredient)}}return {check:[...check],meals}};
C.shopping=records=>{const supply=records.filter(r=>r.type==='stock'&&r.status!=='archived');const missing=supply.filter(r=>r.status==='low'||r.status==='missing').map(r=>r.title);return [...new Set(missing)]};
C.due=(records,day)=>records.filter(r=>['admin','study','review','contact','home','chunky','semester','finance'].includes(r.type)&&r.due&&r.due<=day&&!['done','archived'].includes(r.status));
C.leisure=(energy,records)=>{if(energy==='low')return ['Audiobook and cuddles with Chunky','SOKO Stuttgart or simply rest'];const hobbies=records.filter(r=>r.type==='hobby'&&r.status==='active').map(r=>r.title);return (hobbies.length?hobbies:['Crochet','Music','Drawing or a shared adventure']).slice(0,3)};
C.exportContext=(state,day,snapshot,clock,now=Date.now())=>{const p=state.days[day];const out=[`Scriptorium · ${day} · Europe/Berlin`,C.fresh(snapshot,day,now)?`Calendar/Habitica snapshot: ${snapshot.Updated}. Imported calendars only; other commitments may be missing.`:'No current external snapshot.',p?.confirmed?`Confirmed local plan: ${C.energies[p.energy]} / ${C.loads[p.load]}`:'No confirmed local day plan.'];if(p?.confirmed){for(const i of p.items)out.push(`- ${i.start?i.start+'–'+i.end+' ':''}${i.title}: ${C.statuses[i.status]}${i.goal?' · Goal: '+i.goal:''}${i.note?' · '+i.note:''}`);out.push('Next action: '+C.next(p,clock))}if(p?.midday)out.push('Midday bookmark: '+p.midday);if(p?.tomorrow)out.push('Tomorrow: '+p.tomorrow);const y=state.days[C.addDays(day,-1)];if(y?.tomorrow)out.push('Starting point set yesterday: '+y.tomorrow);out.push('Local plan decisions have not been transferred to Google Calendar or Habitica. Do not assume unconfirmed completions.');return out.join('\n')};
if(typeof module!=='undefined'&&module.exports)module.exports=C;else root.KompassCore=C;
})(globalThis);
