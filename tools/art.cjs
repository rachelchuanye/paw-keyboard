// Regenerate the embedded PNG layers with Node and sharp. Coordinates are sticker units.
const sharp = require('sharp');
const fs = require('node:fs');
const root = 'src/assets/';
const ink='#694d45', cream='#ffedcb', peach='#edaa73', white='#fffaf0';
const svg=(s,w=320,h=240)=>Buffer.from(`<svg xmlns="http://www.w3.org/2000/svg" width="${w*2}" height="${h*2}" viewBox="0 0 ${w} ${h}" stroke-linejoin="round" stroke-linecap="round">${s}</svg>`);
const path=(d,c,stroke=ink,width=3)=>`<path d="${d}" fill="${c}" stroke="${stroke}" stroke-width="${width}"/>`;
const line=(d,c=ink,w=2)=>path(d,'none',c,w);
const oval=(x,y,rx,ry,c)=>`<ellipse cx="${x}" cy="${y}" rx="${rx}" ry="${ry}" fill="${c}"/>`;
const sticker=(d,c)=>path(d,c,white,9)+path(d,c);
function desk(){
 let s=sticker('M38 169 Q39 164 45 164 L217 164 Q222 164 224 169 L237 200 Q240 211 231 212 L34 212 Q26 211 28 202 Z','#86ac9d');
 s+=path('M38 169 Q39 164 45 164 L217 164 Q222 164 224 169 L235 198 Q236 204 230 204 L35 204 Q30 204 31 199 Z','#bfd5bc');
 for (let r=0;r<3;r++)for(let j=0;j<(r===2?5:10);j++){
 let x=43-r*3+j*18,y=171+r*10,len=r===2&&j===2?101:13;
 if(r===2&&j>=3)x+=88;
 s+=path(`M${x} ${y}h${len}l1.5 6.6h-${len+3}z`,j===9?'#f4b19a':r===2&&j===2?'#e0ead2':'#fff2d6','#779789',1.2);
 }
 s+='<g transform="translate(-8 0)">';
 s+=line('M273 170 C273 155 298 174 299 153 Q300 147 295 144',white,6)+line('M273 170 C273 155 298 174 299 153 Q300 147 295 144','#a18b7c',2);
 s+=sticker('M250 189 C252 174 260 167 272 168 C283 168 290 180 289 194 Q288 207 270 209 Q245 210 250 189Z','#e7b5a1');
 s+=path('M251 190 C254 174 262 169 273 170 Q287 171 288 189 Q286 200 267 201 Q249 201 251 190Z','#ffddbe','#ad8171',1.4)+line('M270 172l-3 14','#aa8574',1.8)+oval(269,178,2.5,4,'#a48478');
 return s+'</g>';
}
function base(dog){
 let s='';
 const fur=dog?'#c89165':peach;
 s+=sticker(dog?'M182 147 Q228 153 231 120 Q238 102 247 114 Q265 154 216 174 L180 174Z':'M179 148 C224 152 225 132 225 115 C224 97 246 98 249 114 Q258 161 211 174 L178 174Z',fur);
 if(!dog)s+=line('M229 117q8 5 18 1 M229 129q7 6 16 4','#c88758',5);
 s+=sticker('M58 166 C50 138 66 117 100 117 L162 115 C195 114 219 132 222 163 Q222 181 202 183 L79 183 Q57 182 58 166Z',fur);
 const head=dog?'M57 99 C53 62 77 39 114 37 Q162 28 187 60 Q205 78 199 112 C196 145 163 158 124 156 Q69 158 57 124Z':'M56 95 Q54 71 62 38 Q64 25 74 31 L104 49 Q132 40 152 48 L178 28 Q188 22 190 36 L194 83 Q210 101 198 125 Q184 152 133 154 Q83 158 61 133 Q49 116 56 95Z';
 s+=sticker(head,dog?'#e7bd8c':cream);
 s+='<defs><clipPath id="face">'+path(head,'white','none')+'</clipPath></defs><g clip-path="url(#face)">';
 s+=dog?path('M47 27H124 Q112 57 123 73 C135 104 113 119 86 124 L47 126Z','#b77e56','none'):path('M42 20H152 Q135 50 132 68 Q123 91 98 87 Q73 86 64 109 L44 109Z',peach,'none')+path('M156 48l40 -29 5 66q-26 4 -45 -37Z','#eeb17e','none')+line('M97 46l8 16 M112 44l5 12','#cf8b5e',5);
 s+='</g>'+line(head);
 if(dog){
 s+=sticker('M76 48 C55 42 45 61 40 86 C34 111 36 124 47 127 C62 131 75 105 79 83 Q86 59 76 48Z','#a46e50')+line('M49 112q-3 -13 6 -33','#885b48',3);
 s+=sticker('M175 46 Q191 38 204 61 Q221 86 219 107 C218 123 205 126 197 116 Q177 90 171 64 Q167 51 175 46Z','#ae7755')+line('M205 106q-1 -15 -11 -33','#91644b',3);
 s+=oval(129,124,34,22,'#ffdfb1')+line('M123 131q6 18 14 0','#e59387',6);
 }else{
 s+=path('M65 65l4 -27 22 19q-15 -2 -26 8Z','#ecaba0','none')+path('M166 54l16 -19 4 29Z','#ecaba0','none');
 s+=line('M62 109l-11 -3 M65 118l-13 2 M188 109l13 -5 M187 119l14 1','#91766a',2);
 }
 s+=oval(82,119,9,4,'#e9ab91')+oval(173,119,9,4,'#e9ab91');
 s+=path('M121 116 Q128 112 135 116 Q135 121 128 124 Q121 121 121 116Z',dog?'#5f4940':'#c58179',ink,1.5)+line('M128 124v4q-5 7 -11 1 M128 128q6 6 11 0');
 return s+desk();
}
function paw(dog,right,mouse,i){
 // Local silhouette runs continuously from the shoulder to the moving toe.
 let t=i/6,x=(right?201:87)+(mouse?54*t:(right?-5:3)*t), y=164+(mouse?21:17)*t, a=right?191+(mouse?18*t:0):85;
 return path(`M${a-(dog?13:11)} 150 Q${a-10} ${156+(mouse?12*t:0)} ${x-14} ${y-1} C${x-19} ${y+15} ${x+12} ${y+18} ${x+15} ${y+6} Q${x+18} ${y-1} ${x+11} ${y-7} Q${a+14} ${148+(mouse?6*t:0)} ${a+9} 148`,dog?'#f8dbb2':cream)+line(`M${x-7} ${y+12}q-1 -4 1 -6 M${x+1} ${y+13}q-1 -4 1 -6`,'#bc9d85',1.6);
}
async function save(name,s,w,h,crop){
 let im=sharp(svg(s,w,h)); if(crop)im=im.extract(crop);
 await im.png().toFile(root+name+'.png');
}
(async()=>{
 for(const dog of [false,true]){
 const id=dog?'dog':'cat';
 await save(id,base(dog));
 for(const [kind,right,mouse] of [['left',false,false],['right',true,false],['click',true,true]])
 for(let i=0;i<=6;i++){
 let left=right?170:57; await save(id+'-'+kind+i,paw(dog,right,mouse,i),320,240,{left:left*2,top:144*2,width:(right?113:53)*2,height:59*2});
 }
 }
 await sharp(svg(oval(16,16,15,15,'#a8c6b3')+oval(16,20,8,6,ink)+oval(7,14,2.6,3.2,ink)+oval(12,9,2.6,3.4,ink)+oval(19,8,2.6,3.4,ink)+oval(25,12,2.6,3.2,ink),32,32)).resize(32,32).png().toFile(root+'tray.png');
 await save('eye',oval(7,8,6.2,7.6,ink)+oval(5.4,5.4,2.2,2.2,'#fff9e7'),14,16);
 await save('blink',line('M1 9Q7 3 13 9',ink,2.8),14,16);
})().catch(e=>{console.error(e);process.exit(1)});
