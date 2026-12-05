const {chromium}=require('playwright');const fs=require('fs');
(async()=>{const b=await chromium.launch();const p=await b.newPage({viewport:{width:1280,height:720},locale:'fr-FR'});const errs=[];p.on('pageerror',e=>errs.push(e.message));p.on('console',m=>{if(m.type()==='error')errs.push(m.text())});
await p.goto('file://'+__dirname+'/'+(process.env.PAGE||'films.html'));await p.evaluate(async()=>{await document.fonts.load('800 20px Archivo');await document.fonts.load('600 20px Archivo');await document.fonts.ready});await p.waitForTimeout(500);
const films=process.argv[2]?process.argv[2].split(','):['pulsar','magnetar','trou','quasar','supernova'];const ts=(process.argv[3]||'1.5,12,27,33,44,50,53.5').split(',').map(Number);
for(const f of films)for(const t of ts){const t0=Date.now();const d=await p.evaluate(([f,t])=>{renderFrame(f,t);return document.getElementById('c').toDataURL('image/jpeg',.85)},[f,t]);fs.writeFileSync(`${process.env.OUT}/${f}_${t}.jpg`,Buffer.from(d.split(',')[1],'base64'));console.log(f,t,Date.now()-t0,'ms')}
console.log('errs',errs);await b.close()})();
