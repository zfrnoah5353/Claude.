// Rend chaque film image par image et l'encode en MP4 avec ffmpeg.
// Usage : OUT=dossier node render.js pulsar,magnetar
const {chromium}=require('playwright');const {spawn}=require('child_process');
const FPS=30;
(async()=>{const b=await chromium.launch();const p=await b.newPage({viewport:{width:1280,height:720},locale:'fr-FR'});
await p.goto('file://'+__dirname+'/'+(process.env.PAGE||'films.html'));await p.evaluate(async()=>{await document.fonts.load('800 20px Archivo');await document.fonts.load('600 20px Archivo');await document.fonts.ready});
for(const f of process.argv[2].split(',')){const len=await p.evaluate(()=>LEN),N=len*FPS;
 const ff=spawn('ffmpeg',['-loglevel','error','-y','-f','image2pipe','-framerate',String(FPS),'-c:v','mjpeg','-i','-','-c:v','libx264','-preset','medium','-crf','20','-pix_fmt','yuv420p','-movflags','+faststart',`${process.env.OUT}/${f}.mp4`],{stdio:['pipe','inherit','inherit']});
 const t0=Date.now();
 for(let i=0;i<N;i++){const d=await p.evaluate(([f,t])=>{renderFrame(f,t);return document.getElementById('c').toDataURL('image/jpeg',.93)},[f,i/FPS]);
  if(!ff.stdin.write(Buffer.from(d.slice(d.indexOf(',')+1),'base64')))await new Promise(r=>ff.stdin.once('drain',r));
  if(i%300===0)console.log(f,i,'/',N,((Date.now()-t0)/1000).toFixed(0)+'s')}
 ff.stdin.end();await new Promise(r=>ff.on('close',r));console.log('fini',f,((Date.now()-t0)/1000).toFixed(0)+'s')}
await b.close()})();
