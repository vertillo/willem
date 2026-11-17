export function validateCover({mime,bytes,width,height}) {
  if(!['image/png','image/jpeg','image/webp'].includes(mime))return {ok:false,error:'Choose a PNG, JPEG or WebP image.'};
  if(!Number.isFinite(bytes)||bytes<=0||bytes>5*1024*1024)return {ok:false,error:'Choose an image up to 5 MiB.'};
  if(!Number.isInteger(width)||!Number.isInteger(height)||width<1||height<1||width>4096||height>4096)
    return {ok:false,error:'Image dimensions must be between 1 and 4096 pixels.'};
  return {ok:true};
}
export async function readCover(file) {
  const basic=validateCover({mime:file.type,bytes:file.size,width:1,height:1});
  if(!basic.ok)throw new Error(basic.error);
  const url=URL.createObjectURL(file);
  try {
    const image=new Image();image.src=url;
    try {await image.decode();}catch{throw new Error('This file could not be decoded as an image. Choose another cover.');}
    const result=validateCover({mime:file.type,bytes:file.size,width:image.naturalWidth,height:image.naturalHeight});
    if(!result.ok)throw new Error(result.error);
    const factor=Math.min(1,512/image.naturalWidth,512/image.naturalHeight);
    const canvas=document.createElement('canvas');canvas.width=Math.max(1,Math.round(image.naturalWidth*factor));canvas.height=Math.max(1,Math.round(image.naturalHeight*factor));
    const context=canvas.getContext('2d');if(!context)throw new Error('Image preview is unavailable in this browser.');
    context.fillStyle='#ffffff';context.fillRect(0,0,canvas.width,canvas.height);context.drawImage(image,0,0,canvas.width,canvas.height);
    const dataUrl=canvas.toDataURL('image/jpeg',.85);
    if(dataUrl.length>256*1024)throw new Error('This preview is too large to save in the demo. Choose a simpler or smaller image.');
    return {dataUrl,mime:'image/jpeg',width:canvas.width,height:canvas.height,bytes:dataUrl.length};
  } finally {URL.revokeObjectURL(url);}
}
