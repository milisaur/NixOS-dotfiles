#!/usr/bin/env node
'use strict';
// Executed on the homeserver, never on a remote service. Only loopback HTTP.
const fs=require('node:fs/promises'),path=require('node:path');
let C;try{C=require('./kompass-core.js')}catch{C=require('../web/kompass-core.js')}
const MAX=8*1024*1024;
async function readAPI(port,request=fetch){
 if(!Number.isInteger(port)||port<1||port>65535)throw Error('Invalid Scriptorium port');
 const url=`http://127.0.0.1:${port}/kompass/api`,opts={redirect:'error',signal:AbortSignal.timeout(20000),cache:'no-store'};
 const r=await request(url,opts);if(!r.ok)throw Error(`Local API HTTP ${r.status}`);
 const data=await r.json();if(data?.state?.version!==1||!C.validDate(data.date)||typeof data.csrf!=='string')throw Error('Unexpected local API response');
 const raw=r.headers.get('set-cookie')||'';const cookie=raw.split(';')[0];if(!cookie.startsWith('scriptorium_csrf='))throw Error('Local session cookie missing');
 return {url,data,cookie,opts};
}
async function ingest(port,filename,request=fetch){
 if(!path.isAbsolute(filename))throw Error('Export path must be absolute');
 const stat=await fs.stat(filename);if(!stat.isFile()||stat.size>MAX)throw Error('Export must be a regular file below 8 MiB');
 const txt=await fs.readFile(filename,'utf8');if(Buffer.byteLength(txt)>MAX)throw Error('Export too large');
 const parsed=filename.toLowerCase().endsWith('.json')||txt.trim().startsWith('{')?C.importJSON(txt):C.importCSV(txt);
 const {url,data,cookie,opts}=await readAPI(port,request);const merged=C.mergeMood(data.state.moods,parsed.list);
 if(merged.added||merged.updated){const next=C.clone(data.state);next.moods=merged.list;const r=await request(url,{...opts,method:'POST',headers:{'Content-Type':'application/json','Cookie':cookie,'X-Scriptorium-CSRF':data.csrf},body:JSON.stringify({revision:data.revision,state:next})});if(r.status===409)throw Error('Concurrent local edit; import will retry next run. Nothing overwritten.');if(!r.ok)throw Error(`Local import HTTP ${r.status}`)}
 return {added:merged.added,updated:merged.updated,duplicates:merged.duplicates,conflicts:merged.conflicts,skipped:parsed.skipped};
}
async function report(port,directory,request=fetch){
 if(!path.isAbsolute(directory))throw Error('Report path must be absolute');
 const {data}=await readAPI(port,request);const week=C.weekStart(data.date),isSunday=new Date(data.date+'T12:00:00Z').getUTCDay()===0,start=isSunday?week:C.addDays(week,-7);const history={...data.calendarHistory};if(C.fresh(data.snapshot,data.date)&&!Object.hasOwn(history,data.date))history[data.date]=data.snapshot.Events||[];
 const result=C.weekReport(data.state,history,start);await fs.mkdir(directory,{recursive:true,mode:0o700});const file=path.join(directory,`week-${start}.txt`),tmp=file+`.tmp-${process.pid}-${C.id()}`;
 try{await fs.writeFile(tmp,C.reportText(result),{encoding:'utf8',mode:0o600,flag:'wx'});await fs.rename(tmp,file)}finally{await fs.rm(tmp,{force:true})}
 return {file,entries:result.n};
}
module.exports={readAPI,ingest,report};
if(require.main===module){(async()=>{const port=Number(process.env.SCRIPTORIUM_PORT||8787);if(process.argv[2]==='import'){const file=process.env.MOODACTYL_FILE||process.argv[3];if(!file)throw Error('Set MOODACTYL_FILE or provide a path.');const r=await ingest(port,file);console.log(`Moodactyl: ${r.added} new, ${r.updated} updated, ${r.duplicates} duplicates, ${r.conflicts} ambiguous skipped, ${r.skipped} invalid skipped.`)}else if(process.argv[2]==='report'){const dir=process.env.SCRIPTORIUM_REPORT_DIR||process.argv[3]||'/var/lib/scriptorium/reports';const r=await report(port,dir);console.log(`Private weekly report generated (${r.entries} check-ins).`)}else throw Error('Usage: kompass-tools.cjs import FILE | report DIRECTORY')})().catch(e=>{console.error(e.message);process.exitCode=1})}
