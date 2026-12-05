const W=1280,H=720,FONT='Archivo, "DejaVu Sans", sans-serif';
const cv=document.getElementById('c'),ctx=cv.getContext('2d');
let seed=1;const srand=s=>{seed=s};const rnd=()=>(seed=seed*16807%2147483647)/2147483647;
const clamp=(x,a=0,b=1)=>Math.max(a,Math.min(b,x)),lerp=(a,b,t)=>a+(b-a)*t,ease=x=>{x=clamp(x);return x*x*(3-2*x)},seg=(p,a,b)=>clamp((p-a)/(b-a));
const mk=(w,h)=>{const c=document.createElement('canvas');c.width=w;c.height=h;return c};
const TAU=Math.PI*2;
const fr=n=>Math.round(n).toLocaleString('fr-FR');const sup=n=>String(n).split('').map(c=>'⁰¹²³⁴⁵⁶⁷⁸⁹'[c]).join('');

/* ---------- Fonds étoilés ---------- */
function stars(w,h,n,s,big){srand(s);const c=mk(w,h),g=c.getContext('2d');g.fillStyle='#02030a';g.fillRect(0,0,w,h);
 for(let i=0;i<n;i++){const x=rnd()*w,y=rnd()*h,r=(big?.8:.3)+rnd()**3*(big?2.2:1.8),b=rnd(),k=rnd();
  g.fillStyle=k<.15?`rgba(255,200,160,${.4+b*.6})`:k<.32?`rgba(170,200,255,${.4+b*.6})`:`rgba(255,255,255,${.3+b*.7})`;g.beginPath();g.arc(x,y,r,0,TAU);g.fill()}
 return c}
function nebula(c,cols,s,n=40,fil){srand(s);const g=c.getContext('2d');g.globalCompositeOperation='lighter';
 for(let i=0;i<n;i++){const x=c.width*(.2+rnd()*.6),y=c.height*(.15+rnd()*.7),r=60+rnd()*260,col=cols[i%cols.length];const gr=g.createRadialGradient(x,y,0,x,y,r);gr.addColorStop(0,col.replace('A',(.05+rnd()*.07).toFixed(3)));gr.addColorStop(1,col.replace('A','0'));g.fillStyle=gr;g.fillRect(x-r,y-r,2*r,2*r)}
 if(fil){for(let i=0;i<fil;i++){const x=c.width/2+(rnd()-.5)*500,y=c.height/2+(rnd()-.5)*340;g.strokeStyle=rnd()<.5?'rgba(255,140,80,.10)':'rgba(120,180,255,.08)';g.lineWidth=1+rnd()*2;g.beginPath();g.moveTo(x,y);g.bezierCurveTo(x+(rnd()-.5)*200,y+(rnd()-.5)*200,x+(rnd()-.5)*300,y+(rnd()-.5)*300,x+(rnd()-.5)*360,y+(rnd()-.5)*360);g.stroke()}}
 g.globalCompositeOperation='source-over';return c}
const SKY=stars(W+400,H,900,3);
const CRAB=nebula(mk(W,H),['rgba(255,120,70,A)','rgba(90,150,255,A)','rgba(255,200,140,A)'],5,45,260);
const PINKNEB=nebula(mk(W,H),['rgba(255,60,140,A)','rgba(110,90,255,A)'],9,30);
const LENSSRC=nebula(stars(W,H,700,21,true),['rgba(120,140,255,A)','rgba(255,120,170,A)','rgba(255,190,120,A)'],13,26);
const LSD=LENSSRC.getContext('2d').getImageData(0,0,W,H).data;
function sky(t,dim=1){ctx.globalAlpha=dim;ctx.drawImage(SKY,-((t*6)%400),0);ctx.globalAlpha=1}
function glow(x,y,r,col,a=1){const g=ctx.createRadialGradient(x,y,0,x,y,r);g.addColorStop(0,col);g.addColorStop(1,'rgba(0,0,0,0)');ctx.globalAlpha=a;ctx.globalCompositeOperation='lighter';ctx.fillStyle=g;ctx.fillRect(x-r,y-r,2*r,2*r);ctx.globalCompositeOperation='source-over';ctx.globalAlpha=1}
function flash(a,col='255,255,255'){if(a<=0)return;ctx.fillStyle=`rgba(${col},${clamp(a)})`;ctx.fillRect(0,0,W,H)}

/* ---------- Étoile à neutrons ---------- */
function rot3(m,al,phi){const x1=m[0]*Math.cos(al)+m[1]*Math.sin(al),y1=-m[0]*Math.sin(al)+m[1]*Math.cos(al),z1=m[2];return[x1*Math.cos(phi)+z1*Math.sin(phi),y1,-x1*Math.sin(phi)+z1*Math.cos(phi)]}
function beam(cx,cy,r,v,L,a){const tx=cx+v[0]*L,ty=cy-v[1]*L,nx=-v[1],ny=-v[0],w=L*.16;const g=ctx.createLinearGradient(cx,cy,tx,ty);g.addColorStop(0,`rgba(140,220,255,${.85*a})`);g.addColorStop(1,'rgba(140,220,255,0)');
 ctx.globalCompositeOperation='lighter';ctx.fillStyle=g;ctx.beginPath();ctx.moveTo(cx+nx*r*.15,cy+ny*r*.15);ctx.lineTo(tx+nx*w,ty+ny*w);ctx.lineTo(tx-nx*w,ty-ny*w);ctx.lineTo(cx-nx*r*.15,cy-ny*r*.15);ctx.fill();ctx.globalCompositeOperation='source-over'}
function field(cx,cy,r,al,phi,t,inten){ctx.save();ctx.globalCompositeOperation='lighter';ctx.lineWidth=Math.max(1,r*.025);ctx.setLineDash([r*.25,r*.18]);ctx.lineDashOffset=-t*r*1.2;
 for(const L of [1.5,2.2,3.1,4.3,6]){for(let k=0;k<6;k++){const ps=k/6*TAU;const tm=Math.asin(Math.sqrt(1/L));ctx.strokeStyle=`rgba(255,80,150,${(.18+.4*inten)*(1.1-L/8)})`;ctx.beginPath();let pen=false;
  for(let i=0;i<=48;i++){const th=tm+(Math.PI-2*tm)*i/48,rr=L*r*Math.sin(th)**2;const p=rot3([rr*Math.sin(th)*Math.cos(ps),rr*Math.cos(th),rr*Math.sin(th)*Math.sin(ps)],al,phi);
   const hid=p[2]<0&&p[0]*p[0]+p[1]*p[1]<r*r;if(hid){pen=false;continue}const X=cx+p[0],Y=cy-p[1];if(pen)ctx.lineTo(X,Y);else{ctx.moveTo(X,Y);pen=true}}ctx.stroke()}}
 ctx.restore()}
function nstar(cx,cy,r,t,o={}){const spin=o.spin??.8,al=o.tilt??.8,phi=t*spin*TAU;
 glow(cx,cy,r*6,'rgba(140,200,255,.35)');
 const pole=rot3([0,1,0],al,phi),poles=[pole,pole.map(x=>-x)];let fl=0;
 if(o.field)field(cx,cy,r,al,phi,t,o.field);
 if(o.beams)for(const v of poles)if(v[2]<0)beam(cx,cy,r,v,o.L||r*9,o.beams);
 const g=ctx.createRadialGradient(cx-r*.3,cy-r*.35,r*.1,cx,cy,r);g.addColorStop(0,'#ffffff');g.addColorStop(.55,'#d4ecff');g.addColorStop(1,'#5aa8e6');ctx.fillStyle=g;ctx.beginPath();ctx.arc(cx,cy,r,0,TAU);ctx.fill();
 ctx.save();ctx.beginPath();ctx.arc(cx,cy,r,0,TAU);ctx.clip();ctx.strokeStyle='rgba(60,120,190,.25)';ctx.lineWidth=Math.max(1,r*.03);
 for(let k=0;k<6;k++){const a=phi+k*Math.PI/6,rx=Math.abs(Math.cos(a))*r;ctx.beginPath();ctx.ellipse(cx,cy,rx,r,0,0,TAU);ctx.stroke()}
 for(const v of poles)if(v[2]>0){const x=cx+v[0]*r,y=cy-v[1]*r;const hg=ctx.createRadialGradient(x,y,0,x,y,r*.45);hg.addColorStop(0,'rgba(255,255,255,.95)');hg.addColorStop(1,'rgba(160,220,255,0)');ctx.fillStyle=hg;ctx.fillRect(x-r,y-r,2*r,2*r)}
 if(o.crack){ctx.strokeStyle=`rgba(255,240,200,${o.crack})`;ctx.lineWidth=Math.max(1.5,r*.05);srand(77);for(let k=0;k<5;k++){let x=cx+(rnd()-.5)*r,y=cy+(rnd()-.5)*r;ctx.beginPath();ctx.moveTo(x,y);for(let j=0;j<5;j++){x+=(rnd()-.5)*r*.5;y+=(rnd()-.5)*r*.5;ctx.lineTo(x,y)}ctx.stroke()}}
 ctx.restore();
 ctx.strokeStyle='rgba(230,245,255,.7)';ctx.lineWidth=Math.max(1,r*.05);ctx.beginPath();ctx.arc(cx,cy,r*1.04,0,TAU);ctx.stroke();
 if(o.beams)for(const v of poles){if(v[2]>=0)beam(cx,cy,r,v,o.L||r*9,o.beams);fl=Math.max(fl,seg(v[2],.55,.7))}
 return fl*(o.beams||0)}

/* ---------- Trou noir ---------- */
const LW=640,LH=360,lensC=mk(LW,LH),lensG=lensC.getContext('2d'),lensImg=lensG.createImageData(LW,LH);
function lens(cx,cy,Rs,RE,shift){const d=lensImg.data,Rs2=Rs*Rs,RE2=RE*RE;let k=0;
 for(let y=0;y<LH;y++){const Y=y*2+1-cy;for(let x=0;x<LW;x++,k+=4){const X=x*2+1-cx,b2=X*X+Y*Y;if(b2<Rs2){d[k]=d[k+1]=d[k+2]=0;d[k+3]=255;continue}
  const f=1-RE2/b2;let sx=(cx+X*f+shift)|0,sy=(cy+Y*f)|0;sx=((sx%W)+W)%W;sy=((sy%H)+H)%H;const j=(sy*W+sx)*4;const m=b2<RE2*2.2?1.25:1;d[k]=LSD[j]*m;d[k+1]=LSD[j+1]*m;d[k+2]=LSD[j+2]*m;d[k+3]=255}}
 lensG.putImageData(lensImg,0,0);ctx.drawImage(lensC,0,0,W,H)}
srand(31);const DP=Array.from({length:1100},()=>({r:1.5+rnd()**.7*2.8,a:rnd()*TAU,b:.3+rnd()*.7}));
function disk(cx,cy,Rs,t,half,br,tilt,hot){ctx.save();ctx.beginPath();if(half==='back')ctx.rect(0,0,W,cy);else ctx.rect(0,cy,W,H-cy);ctx.clip();ctx.globalCompositeOperation='lighter';
 const N=20;for(let i=0;i<N;i++){const q=i/N,rr=lerp(1.5,4.3,q)*Rs;const c=hot?[lerp(235,140,q),lerp(245,190,q),255]:[255,lerp(240,90,q),lerp(200,40,q)];const a=br*(.6*(1-q)+.08);
  const g=ctx.createLinearGradient(cx-rr,0,cx+rr,0);g.addColorStop(0,`rgba(${c},${clamp(a*1.5)})`);g.addColorStop(1,`rgba(${c},${a*.35})`);ctx.strokeStyle=g;ctx.lineWidth=(2.8/N)*Rs*1.4;ctx.beginPath();ctx.ellipse(cx,cy,rr,rr*tilt,0,0,TAU);ctx.stroke()}
 for(const p of DP){const a=p.a+t*1.6/p.r**1.5,s=Math.sin(a);if(half==='back'?s>=0:s<0)continue;const x=cx+p.r*Rs*Math.cos(a),y=cy+p.r*Rs*tilt*s;ctx.fillStyle=`rgba(255,${hot?240:200},${hot?255:150},${br*p.b*(.55-.4*Math.cos(a))})`;ctx.fillRect(x,y,2,2)}
 ctx.restore()}
function blackhole(cx,cy,Rs,t,o={}){const br=o.disk??1,tilt=o.tilt??.2;
 lens(cx,cy,Rs,Rs*1.45,t*8);
 if(br>0){disk(cx,cy,Rs,t,'back',br,tilt,o.hot);
  ctx.save();ctx.globalCompositeOperation='lighter';const ag=ctx.createLinearGradient(cx-Rs*1.4,0,cx+Rs*1.4,0);const c=o.hot?'200,225,255':'255,190,110';ag.addColorStop(0,`rgba(${c},${.8*br})`);ag.addColorStop(1,`rgba(${c},${.3*br})`);
  ctx.strokeStyle=ag;ctx.lineWidth=Rs*.36;ctx.beginPath();ctx.ellipse(cx,cy,Rs*1.36,Rs*1.3,0,Math.PI,TAU);ctx.stroke();ctx.lineWidth=Rs*.1;ctx.beginPath();ctx.ellipse(cx,cy,Rs*1.12,Rs*1.1,0,0,Math.PI);ctx.stroke();ctx.restore()}
 ctx.fillStyle='#000';ctx.beginPath();ctx.arc(cx,cy,Rs,0,TAU);ctx.fill();ctx.strokeStyle='rgba(255,225,190,.85)';ctx.lineWidth=Math.max(1.5,Rs*.02);ctx.beginPath();ctx.arc(cx,cy,Rs*1.02,0,TAU);ctx.stroke();
 if(br>0)disk(cx,cy,Rs,t,'front',br,tilt,o.hot);
 if(o.jets){for(const sg of [-1,1]){const g=ctx.createLinearGradient(cx,cy,cx,cy+sg*H);g.addColorStop(0,`rgba(150,215,255,${.9*o.jets})`);g.addColorStop(1,'rgba(150,215,255,0)');ctx.globalCompositeOperation='lighter';ctx.fillStyle=g;ctx.beginPath();ctx.moveTo(cx-Rs*.08,cy);ctx.lineTo(cx-Rs*.5,cy+sg*H);ctx.lineTo(cx+Rs*.5,cy+sg*H);ctx.lineTo(cx+Rs*.08,cy);ctx.fill();
  for(let k=0;k<6;k++){const d=((t*260+k*130)%H);glow(cx,cy+sg*d,Rs*.25+d*.05,`rgba(200,235,255,${.6*o.jets})`)}ctx.globalCompositeOperation='source-over'}}
 if(o.bloom)glow(cx,cy,Math.min(Rs*7,900),`rgba(255,250,235,${.75*o.bloom})`)}

/* ---------- Humain ---------- */
function heatCol(h){const a=[232,236,242],b=[255,120,50],c=[255,240,200];const m=h<.6?a.map((v,i)=>lerp(v,b[i],h/.6)):b.map((v,i)=>lerp(v,c[i],(h-.6)/.4));return `rgb(${m.map(Math.round)})`}
function rr(x,y,w,h,r){ctx.beginPath();ctx.roundRect(x,y,w,h,r);ctx.fill()}
function human(x,y,h,rot,st,heat,al=1){if(al<=0)return;ctx.save();ctx.globalAlpha=al;ctx.translate(x,y);ctx.rotate(rot);
 if(st>12){const L=h*st;const g=ctx.createLinearGradient(0,-L/2,0,L/2);g.addColorStop(0,'rgba(255,220,180,0)');g.addColorStop(.5,heatCol(heat));g.addColorStop(1,'rgba(255,120,60,0)');ctx.fillStyle=g;ctx.fillRect(-1.5,-L/2,3,L);srand(5);for(let i=0;i<40;i++){ctx.fillStyle=heatCol(heat);ctx.fillRect((rnd()-.5)*8,(rnd()-.5)*L,1.5,1.5)}ctx.restore();return}
 ctx.scale(h/Math.sqrt(st),h*st);ctx.fillStyle=heatCol(heat);
 rr(-.11,.05,.09,.42,.04);rr(.02,.05,.09,.42,.04);rr(-.16,-.27,.32,.36,.07);rr(-.25,-.25,.08,.32,.04);rr(.17,-.25,.08,.32,.04);
 ctx.beginPath();ctx.arc(0,-.38,.13,0,TAU);ctx.fill();ctx.fillStyle=`rgba(30,50,85,${1-heat})`;ctx.beginPath();ctx.ellipse(.02,-.38,.085,.06,0,0,TAU);ctx.fill();
 ctx.fillStyle=`rgba(255,255,255,${.6*(1-heat)})`;ctx.beginPath();ctx.ellipse(-.02,-.4,.025,.015,0,0,TAU);ctx.fill();ctx.restore()}

/* ---------- Terre ---------- */
function noiseGen(s){srand(s);const N=256,g=new Float32Array(N*N);for(let i=0;i<N*N;i++)g[i]=rnd();return(x,y,P)=>{const xi=Math.floor(x),yi=Math.floor(y),xf=x-xi,yf=y-yi,x0=((xi%P)+P)%P,x1=(x0+1)%P,y0=yi&255,y1=(yi+1)&255;const a=g[y0*N+x0],b=g[y0*N+x1],c=g[y1*N+x0],d=g[y1*N+x1];const u=xf*xf*(3-2*xf),v=yf*yf*(3-2*yf);return a+(b-a)*u+(c-a)*v+(a-b-c+d)*u*v}}
const nz=noiseGen(42),nc=noiseGen(7);
const TW=512,TH=256,TEX=new Uint8ClampedArray(TW*TH*3),CLD=new Float32Array(TW*TH);
for(let y=0;y<TH;y++)for(let x=0;x<TW;x++){let e=0,c=0,a=1,f=4;for(let o=0;o<5;o++){e+=a*nz(x/TW*f,y/TH*f/2*1+o*10,f);c+=a*nc(x/TW*f*2,y/TH*f+o*7,f*2);a*=.5;f*=2}e/=1.94;c/=1.94;const lat=Math.abs(y/TH-.5)*2,k=(y*TW+x)*3;
 let col;if(lat>.86)col=[235,240,245];else if(e>.53)col=e>.64?[150,120,85]:lat<.35&&e<.6?[70,120,60]:[110,130,70];else col=[20+e*40,70+e*80,140+e*90];TEX.set(col,k);CLD[y*TW+x]=clamp((c-.55)*3)}
const gC=mk(400,400),gG=gC.getContext('2d');
function globe(r,rotA,heat,atmo,ice=0,lights=0){r=Math.max(4,Math.round(r));const D=2*r,img=gG.createImageData(D,D),d=img.data;const L=[-.55,-.35,.75];
 for(let j=0;j<D;j++)for(let i=0;i<D;i++){const nx=(i-r+.5)/r,ny=(j-r+.5)/r,dd=nx*nx+ny*ny;if(dd>1)continue;const nzv=Math.sqrt(1-dd);const lat=Math.asin(-ny),lon=Math.atan2(nx,nzv)+rotA;
  const u=((lon/TAU%1)+1)%1*TW|0,v=clamp((.5-lat/Math.PI)*TH,0,TH-1)|0,k=(v*TW+u)*3,cl=CLD[v*TW+((u+((rotA*30)|0))%TW)]*atmo;const sh=.18+.82*Math.max(0,nx*L[0]+ny*L[1]+nzv*L[2]);
  let R=lerp(TEX[k],245,cl),G=lerp(TEX[k+1],248,cl),B=lerp(TEX[k+2],252,cl);R*=sh;G*=sh;B*=sh;
  if(ice>0){const w=200*sh+35;R=lerp(R,w*.92,ice);G=lerp(G,w*.97,ice);B=lerp(B,w+20,ice)}
  if(lights>0&&sh<.35&&TEX[k+2]<120&&nz(u/3,v/3,171)>.6){R+=200*lights;G+=150*lights;B+=70*lights}
  if(heat>0){const hn=clamp((nz(u/40,v/40,13)+.5*nz(u/12,v/12,43)+.25*nz(u/5,v/5,103))/1.75*1.3-.15);const hr=lerp(120,255,hn),hg=lerp(30,140,hn*hn),hb=20;R=lerp(R,hr,heat);G=lerp(G,hg,heat);B=lerp(B,hb,heat)}
  const o=(j*D+i)*4;d[o]=R;d[o+1]=G;d[o+2]=B;d[o+3]=255}
 gG.clearRect(0,0,400,400);gG.putImageData(img,0,0);return D}
function earth(x,y,r,t,o={}){const sx=o.sx||1,sy=o.sy||1,atmo=o.atmo??1;if(atmo>0)glow(x,y,r*1.35*Math.max(sx,sy),`rgba(110,170,255,${.55*atmo})`);
 const D=globe(r,t*.25,o.heat||0,atmo,o.ice||0,o.lights||0);ctx.save();ctx.translate(x,y);ctx.rotate(o.ang||0);ctx.scale(sx,sy);ctx.drawImage(gC,0,0,D,D,-D/2,-D/2,D,D);
 if(o.crack){ctx.beginPath();ctx.arc(0,0,r,0,TAU);ctx.clip();ctx.strokeStyle=`rgba(255,150,60,${o.crack})`;ctx.lineWidth=2.5;srand(9);for(let k=0;k<9;k++){let px=(rnd()-.5)*r*1.4,py=(rnd()-.5)*r*1.4;ctx.beginPath();ctx.moveTo(px,py);for(let s=0;s<6;s++){px+=(rnd()-.5)*r*.45;py+=(rnd()-.5)*r*.45;ctx.lineTo(px,py)}ctx.stroke()}glow(0,0,r,`rgba(255,120,40,${.4*o.crack})`)}
 ctx.restore()}
srand(55);const EP=Array.from({length:1400},()=>{const pr=Math.sqrt(rnd()),pa=rnd()*TAU,k=rnd();return{pr,pa,u:rnd(),c:k<.45?[40,100,190]:k<.62?[70,130,60]:k<.85?[140,110,75]:[230,235,240]}});
function stream(ex,ey,er,ox,oy,prog,orbR,tilt=.35,hot=1,pal){ctx.save();ctx.globalCompositeOperation='lighter';const th0=Math.atan2(ey-oy,ex-ox);
 for(const p of EP){const q=ease(clamp(prog*1.7-p.u*.7));const sx=ex+p.pr*er*Math.cos(p.pa),sy=ey+p.pr*er*Math.sin(p.pa);const d0=Math.hypot(sx-ox,(sy-oy)/tilt);const R=lerp(d0,orbR*(.5+p.u),q),th=th0+q*(3+p.u*3);
  const x=lerp(sx,ox+R*Math.cos(th),Math.min(1,q*3)),y=lerp(sy,oy+R*Math.sin(th)*tilt,Math.min(1,q*3));const h=q*hot,c=(pal||p.c).map((v,i)=>lerp(v,[255,190,110][i],h));ctx.fillStyle=`rgba(${c.map(Math.round)},${.9-q*.3})`;ctx.fillRect(x,y,2.2,2.2)}
 ctx.restore()}

/* ---------- Texte ---------- */
function txt(s,x,y,size,col='#fff',align='left',w=800){ctx.font=`${w} ${size}px ${FONT}`;ctx.textAlign=align;ctx.fillStyle=col;ctx.fillText(s,x,y)}
function wrap(s,max,size,w=600){ctx.font=`${w} ${size}px ${FONT}`;const words=s.split(' '),lines=[];let cur='';for(const wd of words){const tst=cur?cur+' '+wd:wd;if(ctx.measureText(tst).width>max&&cur){lines.push(cur);cur=wd}else cur=tst}lines.push(cur);return lines}
function caption(s,a){if(!s||a<=0)return;const lines=wrap(s,1000,30);const lh=40,h=lines.length*lh+28,y0=H-h-34;ctx.globalAlpha=a;ctx.fillStyle='rgba(5,6,14,.72)';ctx.beginPath();ctx.roundRect(W/2-540,y0,1080,h,14);ctx.fill();lines.forEach((l,i)=>txt(l,W/2,y0+44+i*lh,30,'#fff','center',600));ctx.globalAlpha=1}
function hud(rows,a=1){ctx.save();ctx.shadowColor='rgba(0,0,0,.75)';ctx.shadowBlur=8;ctx.globalAlpha=a;rows.forEach(([k,v],i)=>{txt(k,W-40,48+i*62,17,'#aab0c8','right',600);txt(v,W-40,76+i*62,28,'#fff','right',800)});ctx.restore()}
function chapterTitle(film,ci,lt,dur){const n=film.ch[ci].title;ctx.save();ctx.shadowColor='rgba(0,0,0,.75)';ctx.shadowBlur=8;txt(`${film.name}  ·  ${ci+1}/3  ${n}`,40,52,20,'#cfd3e6','left',600);ctx.restore();
 const a=lt<.3?lt/.3:lt<1.9?1:clamp((2.4-lt)/.5);if(a>0){ctx.globalAlpha=a;ctx.fillStyle='rgba(0,0,0,.45)';ctx.fillRect(0,H/2-90,W,170);txt(`${ci+1}.`,W/2,H/2-28,34,film.col,'center',800);txt(n,W/2,H/2+30,58,'#fff','center',800);ctx.globalAlpha=1}}

const CH=[[3,19],[19,36],[36,52]],LEN=55;

function supergiant(cx,cy,r,t,a){glow(cx,cy,r*1.8,`rgba(255,110,60,${.45*a})`);ctx.globalAlpha=a;const g=ctx.createRadialGradient(cx-r*.2,cy-r*.2,r*.1,cx,cy,r);g.addColorStop(0,'#ffcf8a');g.addColorStop(.6,'#ff6a35');g.addColorStop(1,'#a8261a');ctx.fillStyle=g;ctx.beginPath();ctx.arc(cx,cy,r,0,TAU);ctx.fill();
 ctx.save();ctx.clip();srand(12);for(let i=0;i<60;i++){const a2=rnd()*TAU,d=Math.sqrt(rnd())*r,s=r*(.06+rnd()*.12)*(1+.2*Math.sin(t*1.3+i));const x=cx+d*Math.cos(a2),y=cy+d*Math.sin(a2);const bg=ctx.createRadialGradient(x,y,0,x,y,s);bg.addColorStop(0,rnd()<.5?'rgba(255,220,150,.35)':'rgba(120,20,10,.35)');bg.addColorStop(1,'rgba(0,0,0,0)');ctx.fillStyle=bg;ctx.fillRect(x-s,y-s,2*s,2*s)}ctx.restore();ctx.globalAlpha=1}
srand(91);const SP=Array.from({length:1600},()=>({a:rnd()*TAU,d:.75+rnd()*.3,c:rnd(),s:rnd()}));
function snShell(cx,cy,R,t,a){ctx.save();ctx.globalCompositeOperation='lighter';for(const p of SP){const n=1+.12*Math.sin(p.a*7+p.s*9)+.06*Math.sin(p.a*17);const rr=R*p.d*n,x=cx+rr*Math.cos(p.a),y=cy+rr*Math.sin(p.a)*.92;const col=p.c<.45?'255,120,80':p.c<.75?'255,80,150':p.c<.9?'120,170,255':'255,230,190';ctx.fillStyle=`rgba(${col},${.55*a})`;ctx.fillRect(x,y,2.4,2.4)}
 const g=ctx.createRadialGradient(cx,cy,R*.5,cx,cy,R*1.05);g.addColorStop(0,'rgba(255,90,120,0)');g.addColorStop(.85,`rgba(255,120,90,${.18*a})`);g.addColorStop(1,'rgba(255,120,90,0)');ctx.fillStyle=g;ctx.fillRect(cx-R*1.1,cy-R*1.1,R*2.2,R*2.2);ctx.restore()}
const HILL=Array.from({length:65},(_,i)=>nz(i/6,3,64));
function scape(t,fl,hot,wave,neu){const sx=W*.68,sy=H*.3;
 const top=fl>0?[lerp(40,250,fl),lerp(60,250,fl),lerp(110,255,fl)]:[40,60,110],bot=[lerp(lerp(230,255,fl),255,hot),lerp(lerp(140,250,fl),120,hot),lerp(lerp(110,240,fl),40,hot)];
 const tp=top.map((v,i)=>lerp(v,[200,70,30][i],hot));const g=ctx.createLinearGradient(0,0,0,H*.7);g.addColorStop(0,`rgb(${tp.map(Math.round)})`);g.addColorStop(1,`rgb(${bot.map(Math.round)})`);ctx.fillStyle=g;ctx.fillRect(0,0,W,H);
 if(fl<.2){ctx.globalAlpha=.5*(1-fl*5);sky(t,.5);ctx.globalAlpha=1}
 if(fl<1){glow(sx,sy,160,`rgba(255,120,60,${.6*(1-fl)})`);ctx.fillStyle='#ff6a35';ctx.globalAlpha=1-fl;ctx.beginPath();ctx.arc(sx,sy,46,0,TAU);ctx.fill();ctx.globalAlpha=1}
 if(fl>0){glow(sx,sy,lerp(60,1400,fl),`rgba(255,255,250,${fl})`);ctx.fillStyle='#fff';ctx.beginPath();ctx.arc(sx,sy,lerp(46,70,fl),0,TAU);ctx.fill()}
 if(neu>0){ctx.strokeStyle=`rgba(200,230,255,${.35*neu})`;ctx.lineWidth=1;srand(Math.floor(t*30));for(let i=0;i<40;i++){const y=rnd()*H,x=rnd()*W;ctx.beginPath();ctx.moveTo(x,y);ctx.lineTo(x-90,y+50);ctx.stroke()}}
 if(wave>0){const wx=lerp(W*1.3,-W*.3,wave);const wg=ctx.createLinearGradient(wx-300,0,wx+200,0);wg.addColorStop(0,'rgba(255,120,60,0)');wg.addColorStop(.6,'rgba(255,160,90,.95)');wg.addColorStop(1,'rgba(255,240,210,1)');ctx.fillStyle=wg;ctx.fillRect(wx-300,0,W*2,H)}
 const oy=H*.66;const sea=ctx.createLinearGradient(0,oy,0,H);const sc=[lerp(30,255,fl),lerp(70,240,fl),lerp(120,230,fl)].map((v,i)=>lerp(v,[255,110,40][i],hot));sea.addColorStop(0,`rgb(${sc.map(Math.round)})`);sea.addColorStop(1,`rgb(${sc.map(v=>Math.round(v*.4))})`);ctx.fillStyle=sea;ctx.fillRect(0,oy,W,H-oy);
 ctx.fillStyle=`rgba(255,255,255,${.25+.5*fl})`;ctx.fillRect(sx-30,oy+4,60,3);ctx.fillRect(sx-20,oy+16,40,3);
 if(hot>0){ctx.save();ctx.globalCompositeOperation='lighter';srand(3);for(let i=0;i<220;i++){const x=rnd()*W,y0=oy-((t*40+rnd()*300)%300);ctx.fillStyle=`rgba(255,230,210,${.15*hot})`;ctx.beginPath();ctx.arc(x+Math.sin(t+i)*10,y0,6+rnd()*14,0,TAU);ctx.fill()}ctx.restore()}
 const land=[lerp(lerp(20,60,fl),120,hot),lerp(lerp(28,50,fl),40,hot),lerp(lerp(40,45,fl),20,hot)];ctx.fillStyle=`rgb(${land.map(Math.round)})`;ctx.beginPath();ctx.moveTo(0,H);for(let i=0;i<=64;i++){const x=i/64*W*.55,y=oy-30-HILL[i]*150*(1-i/64);ctx.lineTo(x,y)}ctx.lineTo(W*.55,oy+6);ctx.lineTo(W*.55,H);ctx.fill();
 if(hot>0)glow(W*.2,oy-40,300,`rgba(255,90,30,${.4*hot})`)}
function tail(ex,ey,er,sx,sy,k,strip,t){if(k<=0)return;ctx.save();ctx.globalCompositeOperation='lighter';const ang=Math.atan2(ey-sy,ex-sx);srand(8);for(let i=0;i<900;i++){const u=rnd(),d=er*.9+u*k*900,sp=(rnd()-.5)*(er*1.6+u*260),x=ex+Math.cos(ang)*d-Math.sin(ang)*sp,y=ey+Math.sin(ang)*d+Math.cos(ang)*sp;const c=rnd()<.6?[150,200,255]:[255,200,160];ctx.fillStyle=`rgba(${lerp(c[0],255,strip)},${lerp(c[1],140,strip)},${lerp(c[2],80,strip)},${.5*(1-u)})`;ctx.fillRect(x,y,2,2)}ctx.restore()}

function renderFrame(id,t){const f=FILMS[id];ctx.globalAlpha=1;ctx.globalCompositeOperation='source-over';ctx.filter='none';ctx.setLineDash([]);ctx.fillStyle='#000';ctx.fillRect(0,0,W,H);
 if(t<CH[0][0]){sky(t);const a=Math.min(1,t/.6,(CH[0][0]-t)/.5);ctx.globalAlpha=a;txt(f.name,W/2,H*.45,88,'#fff','center',800);txt(f.sub,W/2,H*.45+56,30,f.col,'center',600);txt(f.menu||'1. Ce qu’on verrait   2. Un humain tombe   3. La Terre tombe',W/2,H*.45+110,22,'#aab0c8','center',600);ctx.globalAlpha=1;return}
 if(t>=CH[2][1]){sky(t);const a=Math.min(1,(t-CH[2][1])/.6);ctx.globalAlpha=a;wrap(f.end,1000,40,800).forEach((l,i)=>txt(l,W/2,H*.42+i*52,40,'#fff','center',800));txt('Simulation artistique : physique réelle, échelles et couleurs adaptées.',W/2,H*.42+150,22,'#aab0c8','center',600);ctx.globalAlpha=1;return}
 const ci=CH.findIndex(([a,b])=>t>=a&&t<b),[a,b]=CH[ci],p=(t-a)/(b-a),c=f.ch[ci];
 ctx.save();c.draw(p,t);ctx.restore();ctx.globalAlpha=1;ctx.globalCompositeOperation='source-over';ctx.filter='none';
 const n=c.cap.length,i=Math.min(n-1,Math.floor(p*n)),lp=p*n-i,dur=(b-a)/n,at=lp*dur;const ca=Math.min(1,at/.4,(dur-at)/.4);if(t-a>2.2)caption(c.cap[i],ca);
 chapterTitle(f,ci,t-a,b-a);
 const fade=Math.min(1,(t-a)/.35,(b-t)/.35);if(fade<1)flash(1-fade,'0,0,0')}


/* lentille à plusieurs trous noirs : L=[[x,y,Rs,RE],...] */
function lensN(L,shift){const d=lensImg.data;let k=0;for(let y=0;y<LH;y++){const Yp=y*2+1;for(let x=0;x<LW;x++,k+=4){const Xp=x*2+1;let fx=0,fy=0,dark=false;for(const [cx,cy,Rs,RE] of L){const X=Xp-cx,Y=Yp-cy,b2=X*X+Y*Y;if(b2<Rs*Rs){dark=true;break}fx+=X*RE*RE/b2;fy+=Y*RE*RE/b2}if(dark){d[k]=d[k+1]=d[k+2]=0;d[k+3]=255;continue}let sx=(Xp-fx+shift)|0,sy=(Yp-fy)|0;sx=((sx%W)+W)%W;sy=((sy%H)+H)%H;const j=(sy*W+sx)*4;d[k]=LSD[j];d[k+1]=LSD[j+1];d[k+2]=LSD[j+2];d[k+3]=255}}lensG.putImageData(lensImg,0,0);ctx.drawImage(lensC,0,0,W,H)}
