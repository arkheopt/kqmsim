const a=require('@oai/artifact-tool'),fs=require('fs');
(async()=>{for(let l of ['ES','EN']){
let d=await a.DocumentFile.importDocx(await a.FileBlob.load('Hyperbloom-'+l+'.docx'));
let c=new OffscreenCanvas(408,528),ctx=c.getContext('2d');ctx.scale(.5,.5);
let pages=a.layoutDocumentPages(d,ctx);console.log(l,pages.length);
for(let i=0;i<pages.length;i++){ctx.fillStyle='white';ctx.fillRect(0,0,816,1056);a.drawDocumentToCtx(d,ctx,{pageIndex:i,clear:false});fs.writeFileSync(l+i+'.png',new Uint8Array(await (await c.convertToBlob()).arrayBuffer()))}
}})().catch(e=>console.log(e.message))
