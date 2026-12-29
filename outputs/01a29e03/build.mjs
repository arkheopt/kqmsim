import fs from "node:fs/promises";import {FileBlob,SpreadsheetFile} from "@oai/artifact-tool";const w=await SpreadsheetFile.importXlsx(await FileBlob.load("D:/Pintura/anastasya_combo_comparison.xlsx"));
const a=w.worksheets.getItemAt(0).getUsedRange().values;
const teams=[7,11,15],group=(arr,fn)=>[...Map.groupBy(arr,fn).values()],best=(arr,t)=>arr.reduce((x,y)=>x[t]>=y[t]?x:y);
let n=a.filter(r=>r[1]=="NEW");for(let r of n){r.row=a.indexOf(r)+1;let v=r[3].replace(/(\d+)\[([^\]]+)\]/g,(_,k,x)=>(x+" ").repeat(+k)).trim().replace(/[DW]$/,"").split(/\s+/);r.start=v.slice(0,4).join(" ");r.end=v.slice(-3).join(" ");r.clean=v.join(" ");r.orig=+!/[DW]\]*$/.test(r[3]);}
let u=group(n.sort((x,y)=>y.orig-x.orig||x[0]-y[0]),r=>r[21]).map(g=>g[0]),gg=group(u,r=>r[4]),win=gg.flatMap(g=>g.filter(r=>(r.ts=teams.filter(t=>r[t]===best(g,t)[t])).length)).sort((x,y)=>y[4]-x[4]);
const s=w.worksheets.add("Combos útiles"),R=x=>s.getRange(x),cols="BCDEFGHIJKLM",names=["T1  SSC F2P","T2  SSC Yae","T3  SSC Mitya"],ref=(c,r)=>"'Combo Comparison'!"+c+r.row;
s.showGridLines=false;s.tabColor="#10847E";
[20,213,93,111,94,177,104,102,93,151,116,112,92].forEach((v,i)=>R("ABCDEFGHIJKLM"[i]+"1").format.columnWidthPx=v);
R("B2:M147").format={font:{name:"Calibri",size:10,color:"#16354D"},rowHeight:18,verticalAlignment:"center"};
function bar(i,x,bg="#173954",size=12){let r=R("B"+i+":M"+i);r.merge();r.values=[[x]];r.format={fill:bg,font:{bold:true,color:"#FFFFFF",size},rowHeight:size+12,verticalAlignment:"center"}}
function head(i,h){let r=R("B"+i+":M"+i);r.values=[h];r.format={fill:"#DBEAF0",font:{bold:true,color:"#19394A",size:10},horizontalAlignment:"center",verticalAlignment:"center",wrapText:true,rowHeight:29}}
function note(i,x){bar(i,x,"#EFF5F7",10);R("B"+i+":M"+i).format.font={color:"#325067",size:10,bold:false}}
bar(2,"Anastasya   /   Combos nuevos por equipo","#12334D",17);
note(3,"90 combos con 81 valores de MV/s. La lista filtrable empieza en la fila 57. El ID corresponde a Rank en Combo Comparison.");
bar(5,"Tiempo objetivo según el DPS del equipo","#087571");
head(6,["Equipo","Mejor ID","DPS máx.","Objetivo (s)","Inicio","Mín. top 5 (s)","Máx. top 5 (s)","MV/s","Final","1.º A1","2.º A1","3.º A1"]);
for(let j=0;j<3;j++){
let t=teams[j],top=win.filter(r=>r.ts.includes(t)).sort((x,y)=>y[t]-x[t]).slice(0,5),r=top[0],l=c=>"="+ref(c,r),times=top.map(x=>ref("G",x)).join(",");
R("B"+(7+j)).write([[names[j],l("A"),l("HLP"[j]),l("G"),r.start,"=MIN("+times+")","=MAX("+times+")",l("E"),r.end,...r[t+2].split(">")]]);
}
R("D7:D9").setNumberFormat("#,##0.0");R("E7:E9").setNumberFormat("0.00");R("G7:H9").setNumberFormat("0.00");R("I7:I9").setNumberFormat("0.00000");R("E7:E9").format.fill="#C8F1E8";R("B7:E9").format.font.bold=true;
note(10,"El objetivo es la duración del combo con más DPS. El mínimo y el máximo corresponden a los cinco mejores de cada equipo. El orden A1 se lee de izquierda a derecha.");
note(11,"Cada tabla ordena los patrones por el DPS máximo del combo completo. La media y el número de combos indican cuántos resultados respaldan cada patrón.");
for(let [k,i,label] of [["start",13,"Inicios de cuatro bloques"],["end",30,"Finales de tres bloques"]]){
bar(i,label);
head(i+1,names.flatMap(x=>[x,"DPS máx.","DPS medio","Combos"]));
teams.forEach((t,j)=>{
let rows=group(win.filter(r=>r.ts.includes(t)),r=>r[k]).sort((x,y)=>best(y,t)[t]-best(x,t)[t]).map(g=>{
let refs=g.map(r=>ref("HLP"[j],r)).join(",");return [g[0][k],"=MAX("+refs+")","=AVERAGE("+refs+")","=COUNT("+refs+")"]});
R(cols[j*4]+(i+2)).write(rows);
R(cols[j*4+1]+(i+2)+":"+cols[j*4+2]+(i+1+rows.length)).setNumberFormat("#,##0.0");
R(cols[j*4]+(i+2)+":"+cols[j*4+3]+(i+2)).format.fill="#CAF1E8";
});
for(let p=i+4;p<=(k=="start"?27:55);p+=2)R("B"+p+":M"+p).format.fill="#EFF5F8";
}
bar(56,"Combos ganadores por MV/s","#087571");
head(57,["Combo limpio","ID","MV/s","Tiempo (s)","Inicio","DPS T1","DPS T2","DPS T3","Final","Gana en","Dificultad","Fila base"]);
let data=win.map(r=>{let l=c=>"="+ref(c,r);return [r.clean,l("A"),l("E"),l("G"),r.start,l("H"),l("L"),l("P"),r.end,r.ts.map(t=>"T"+(teams.indexOf(t)+1)).join(" "),l("C"),r.row]});
R("B58").write(data);

R("B58:M147").format.rowHeight=49;R("B58:B147").format.wrapText=true;R("D58:D147").setNumberFormat("0.000000");R("E58:E147").setNumberFormat("0.00");R("G58:I147").setNumberFormat("#,##0.0");
for(let j=0;j<3;j++)R("GHI"[j]+"58:"+"GHI"[j]+"147").conditionalFormats.addCustom('=COUNTIF($K58,"*T'+(j+1)+'*")>0',{fill:"#CCF3E7",font:{bold:true,color:"#075F57"}});
note(28,"Cada equipo aporta un ganador por cada MV/s exacto. Los patrones se cuentan tras expandir las repeticiones y retirar D o W del último ataque.");
note(4,"De 174 filas NEW, 125 tienen secuencias distintas en Clean GCSL. Si varios combos comparten MV/s, se conserva cada uno que lidera al menos un equipo.");
for(let r of win){r.type=r.clean.includes("N1D N1D")?"N1D spam":/N3D N3[DE]/.test(r.clean)?"N3D Spam":r.clean.includes("N5")?"N5":"Otro";r.e=r.clean.split(" ").filter(x=>x!="hE"&&x.endsWith("E")).length;if(r.e!=(r[21].match(/unseal/g)||[]).length)throw Error(r[0])}function pick(t){let ar=win.filter(r=>r.ts.includes(t)).sort((x,y)=>y[t]-x[t]);let options=[];function search(p,used){if(p.length==10){if(new Set(used).size>=3)options.push(p);return}for(let d of new Set(ar.map(r=>r.type))){if(used.at(-1)===d)continue;let k=p.length==9?1:3,g=ar.slice(ar.indexOf(p.at(-1))+1).filter(r=>r.type==d).slice(0,k);if(g.length==k)search(p.concat(g),used.concat(d))}}search([],[]);let score=p=>p.reduce((s,x)=>s+x[t],0);return [options.sort((x,y)=>score(y)-score(x))[0],ar]}
R("L58:L147").values=win.map(r=>[r.type]);
R("N57").format.columnWidthPx=115;R("N57").values=[["Elementales"]];R("N57").format={fill:"#DBEAF0",font:{bold:true,size:10},horizontalAlignment:"center"};
R("N58:N147").values=win.map(r=>[r.e+" / 3"]);R("N58:N147").format.horizontalAlignment="center";
let tb=s.tables.add("B57:N147",true,"CombosGanadores");tb.style="TableStyleLight9";tb.showFilterButton=true;
function flag(x,c){x.conditionalFormats.addCustom('='+c+'="3 / 3"',{fill:"#FFE6A6",font:{bold:true,color:"#784600"}})}
flag(R("N58:N147"),"N58");
const h=w.worksheets.add("Top 10 por equipo"),H=x=>h.getRange(x);h.showGridLines=false;h.tabColor="#F4AC43";
[19,78,80,425,126,110,102,111,113,102].forEach((v,i)=>H("ABCDEFGHIJ"[i]+"1").format.columnWidthPx=v);
H("B2:J85").format={font:{name:"Calibri",size:10,color:"#183953"},verticalAlignment:"center",rowHeight:19};
function line(i,x,bg="#ECF3F7",size=10){let r=H("B"+i+":J"+i);r.merge();r.values=[[x]];r.format={fill:bg,font:{bold:size>10,color:size>10?"#FFFFFF":"#183953",size},rowHeight:size+12,verticalAlignment:"center"}}
line(2,"Anastasya   /   Top 10 por equipo","#15374F",17);
line(3,"La dificultad cambia en los puestos 4, 7 y 10. El puesto global indica la posición por DPS entre los 81 ganadores del equipo. El top 10 sin bloques empieza en la fila 46.");
line(4,"Prioridad de etiquetas   1. N1D spam si aparece N1D N1D.   2. N3D Spam si aparece N3D N3D o N3D N3E.   3. N5 si aparece N5.   Otro indica que no coincide ningún patrón.");
line(5,"El distintivo dorado 3 / 3 indica tres elementales sin contar hE. La pérdida compara el DPS del combo con el máximo de su equipo.");
line(45,"Los diez mejores por DPS sin restricciones de dificultad","#15374F",14);
for(let j=0;j<3;j++){
let t=teams[j],[p,ar]=pick(t);
for(let z=0;z<2;z++){
let i=(z?46:7)+13*j,k=i+2,arr=z?ar.slice(0,10):p;
line(i,names[j]+(z?"    /    DPS absoluto":"    /    Dificultad por bloques"),"#087571",12);
let hd=H("B"+(i+1)+":J"+(i+1));hd.values=[["Puesto","ID","Combo limpio","Dificultad","Elementales","Tiempo (s)","DPS equipo","Pérdida","Puesto global"]];hd.format={fill:"#D8E7EF",font:{bold:true,size:10,color:"#183953"},horizontalAlignment:"center",verticalAlignment:"center",rowHeight:23};
H("B"+k).write(arr.map((r,n)=>[n+1,"="+ref("A",r),r.clean,r.type,r.e+" / 3","="+ref("G",r),"="+ref("HLP"[j],r),"=1-H"+(k+n)+"/$H$"+k,ar.indexOf(r)+1]));
let body=H("B"+k+":J"+(k+9));body.format.rowHeight=33;body.format.horizontalAlignment="center";
let co=H("D"+k+":D"+(k+9));co.format.wrapText=true;co.format.horizontalAlignment="left";
for(let n=0;n<10;n++)if((z?n:Math.floor(n/3))%2)H("B"+(k+n)+":J"+(k+n)).format.fill="#EDF4F8";
H("G"+k+":G"+(k+9)).setNumberFormat("0.00");H("H"+k+":H"+(k+9)).setNumberFormat("#,##0.0");H("I"+k+":I"+(k+9)).setNumberFormat("0.00%");flag(H("F"+k+":F"+(k+9)),"F"+k);
}}
w.recalculate();
console.log(R("B7:M9").values,R("B15:E15").values);
await (await SpreadsheetFile.exportXlsx(w)).save("Anastasya_Top10.xlsx");
let v=await SpreadsheetFile.importXlsx(await FileBlob.load("Anastasya_Top10.xlsx"));
console.log((await v.inspect({kind:"region",sheetId:s.name,range:"B58:M59",maxChars:450})).ndjson);
for(let x of v.worksheets.items)console.log(x.name,x.getUsedRange().values.filter(r=>r.some(z=>z!=null)).length);
await fs.writeFile("view.png",new Uint8Array(await (await w.render({sheetName:h.name,range:"A1:J18",scale:0.78})).arrayBuffer()));

