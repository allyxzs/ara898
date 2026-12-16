package main

// Pagina é a planta interativa da galeria: papel milimetrado, paredes
// grossas, obras numeradas clicáveis e o texto de parede ao lado.
const Pagina = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 898 — Curadoria de Exposições</title>
<style>
 body{margin:0;background:#e9e1cd;color:#26303a;font-family:Georgia,serif}
 header{padding:22px 30px 6px;display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:8px}
 h1{margin:0;font-size:34px;letter-spacing:.5px} .sub{font-family:monospace;color:#6b6250}
 main{display:grid;grid-template-columns:1fr 340px;gap:18px;padding:16px 30px 30px}
 @media(max-width:900px){main{grid-template-columns:1fr}}
 .planta{background:#f4efe2;background-image:linear-gradient(#e2d9c4 1px,transparent 1px),linear-gradient(90deg,#e2d9c4 1px,transparent 1px);background-size:28px 28px;border:2px solid #26303a;padding:18px;box-shadow:6px 6px 0 #cbbfa3}
 .salas{display:grid;gap:16px}
 .sala{border:7px solid #26303a;background:#fbf8ef;min-height:300px;position:relative;padding:10px}
 .sala h2{margin:2px 0 10px;text-align:center;font-size:20px}
 .parede{display:flex;justify-content:space-around;margin:14px 4px}
 .parede span{font-family:monospace;font-size:11px;color:#6b6250;align-self:center}
 .obra{width:44px;height:44px;border-radius:50%;border:2.5px solid #26303a;background:#fdf6e3;font-family:monospace;font-size:16px;cursor:pointer}
 .obra:hover,.obra.ativa{background:#b3402e;color:#fdf6e3}
 .porta{position:absolute;bottom:-7px;left:50%;transform:translateX(-50%);width:52px;height:7px;background:#f4efe2}
 .cartela{background:#fdfaf2;border:1px solid #b8ab8d;padding:20px;box-shadow:4px 4px 0 #cbbfa3;height:fit-content}
 .cartela h3{margin:0 0 4px;font-size:24px}.meta{font-family:monospace;font-size:12px;color:#6b6250}
 .fluxo{height:16px;border:1.5px solid #26303a;background:#e8dfc9;margin:8px 0}
 .fluxo i{display:block;height:100%;background:#b3402e}
 button.acao{font-family:monospace;background:#26303a;color:#fdf6e3;border:0;padding:10px 14px;cursor:pointer}
 textarea{width:100%;min-height:110px;font-family:monospace;font-size:11px;background:#fffdf6;border:1px solid #b8ab8d}
 .alerta{color:#b3402e;font-family:monospace;font-size:13px}
</style></head><body>
<header><div><h1 id="titulo">Curadoria de Exposições</h1><div class="sub" id="resumo">carregando a planta…</div></div>
<div class="sub">ARA 898 · 127.0.0.1:8980 · local e privado</div></header>
<main>
 <section class="planta"><div class="salas" id="salas"></div>
  <p class="sub" id="narrativa"></p><div id="alertas"></div></section>
 <aside class="cartela" id="cartela"><h3>Texto de parede</h3>
  <p>Clique numa obra numerada da planta para ler a cartela dela.</p>
  <div class="meta">fluxo de visitantes</div><div class="fluxo"><i id="barra" style="width:0%"></i></div>
  <div class="meta" id="fluxo"></div>
  <hr><p class="meta">Analise a sua mostra (JSON):</p>
  <textarea id="json" aria-label="JSON da mostra"></textarea>
  <p><button class="acao" id="analisar">Analisar mostra</button></p>
  <p class="alerta" id="erro"></p></aside>
</main>
<script>
let dados=null;
function desenha(a){
 dados=a;
 document.getElementById('titulo').textContent=a.titulo;
 document.getElementById('resumo').textContent=a.total_obras+' obras · '+a.total_salas+' salas · '+
   String(a.metragem_linear_m).replace('.',',')+' m de parede · visita de '+String(a.tempo_visita_min).replace('.',',')+' min';
 document.getElementById('narrativa').textContent='Narrativa: '+a.narrativa.join(' → ');
 document.getElementById('barra').style.width=Math.min(a.fluxo_pct,100)+'%';
 document.getElementById('fluxo').textContent=a.visitantes_hora+'/'+a.capacidade_hora+' visitantes/hora ('+
   String(a.fluxo_pct).replace('.',',')+'%) · gargalo: '+a.sala_gargalo;
 document.getElementById('alertas').innerHTML=a.alertas.map(x=>'<p class="alerta">! '+x+'</p>').join('');
 const salas=document.getElementById('salas');
 salas.style.gridTemplateColumns='repeat('+a.salas.length+',1fr)';
 salas.innerHTML='';
 for(const s of a.salas){
   const div=document.createElement('div');div.className='sala';
   div.innerHTML='<h2>'+s.nome+'</h2>';
   for(const parede of ['A','B']){
     const linha=document.createElement('div');linha.className='parede';
     linha.innerHTML='<span>parede '+parede+'</span>';
     for(const o of a.percurso.filter(o=>o.sala===s.numero&&o.parede===parede)){
       const b=document.createElement('button');b.className='obra';b.textContent=o.numero;
       b.title=o.titulo;b.onclick=()=>mostra(o,b);linha.appendChild(b);
     }
     div.appendChild(linha);
   }
   const porta=document.createElement('div');porta.className='porta';div.appendChild(porta);
   salas.appendChild(div);
 }
 if(a.percurso.length) mostra(a.percurso[0],document.querySelector('.obra'));
}
function mostra(o,botao){
 document.querySelectorAll('.obra').forEach(b=>b.classList.remove('ativa'));
 if(botao) botao.classList.add('ativa');
 const c=document.getElementById('cartela');
 c.querySelector('h3').textContent=o.numero+'. '+o.titulo;
 const p=c.querySelector('p');p.textContent=o.texto_parede;
 let meta=document.getElementById('meta-obra');
 if(!meta){meta=document.createElement('div');meta.id='meta-obra';meta.className='meta';p.after(meta);}
 meta.textContent=o.artista+' ('+o.ano+') · sala '+o.nome_sala+' · parede '+o.parede+' · tema '+o.tema+
   ' · texto '+o.status_texto+' ('+o.palavras_texto+' palavras)';
}
fetch('/api/demo').then(r=>r.json()).then(a=>{
 desenha(a);
 document.getElementById('json').value=JSON.stringify({titulo:a.titulo,curadoria:a.curadoria,
  data_referencia:a.data_referencia,visitantes_hora:a.visitantes_hora,
  salas:[{numero:1,nome:'Origens',area_m2:80,parede_util_m:26},{numero:2,nome:'Travessia',area_m2:65,parede_util_m:22},{numero:3,nome:'Horizonte',area_m2:90,parede_util_m:30}],
  obras:a.percurso.map(o=>({id:o.id,titulo:o.titulo,artista:o.artista,ano:o.ano,sala:o.sala,parede:o.parede,posicao:o.posicao,largura_m:o.largura_m,tema:o.tema}))},null,1);
});
document.getElementById('analisar').onclick=async()=>{
 const erro=document.getElementById('erro');erro.textContent='';
 try{
   const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
     body:document.getElementById('json').value});
   const a=await r.json();
   if(!r.ok) throw new Error(a.erro||'erro');
   desenha(a);
 }catch(e){erro.textContent=e.message;}
};
</script></body></html>`
