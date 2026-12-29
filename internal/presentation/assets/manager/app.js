'use strict';
const $ = id => document.getElementById(id);
const dlg = $('confirm');
let busy = false, sending = false, reading = false, ended = false;
let lastPrompt = '', gpuKey = '', hardwareKey = '', currentPage = 'home', report = {}, operationAction = '';
function page(value) {
    currentPage = value;
    document.querySelectorAll('.page').forEach(x => x.classList.toggle('hidden', x.id !== value));
    document.querySelectorAll('nav button').forEach(x => x.classList.toggle('active', x.dataset.page === value));
    document.querySelector('main').scrollTop = 0;
    document.querySelector('.update-link').classList.toggle('hidden', value !== 'home');
    showOperation();
}
function showOperation() {
    $('operation').classList.toggle('hidden', !operationAction);
}
function text(id, value) { $(id).textContent = tr(value || ''); }
function tn(tag, value, cls) { const node = document.createElement(tag); node.textContent = tr(value); if (cls) node.className = cls; return node; }
async function post(path, data) {
    const response = await fetch(path, {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(data)});
    if (!response.ok) throw Error(await response.text());
}
function req(action) { return {Action:action, Profile:$('profile').value, App:$('app').value, GPU:action==='render-test'?$('metricGPU').value:$('gpu').value}; }
function buttons() {
    document.querySelectorAll('[data-action]').forEach(b => b.disabled = busy || sending || (b.dataset.action.startsWith('restore-') && !report.Supported));
}
async function action(name, observationTarget = "") {
    if (busy || sending) return;
    operationAction = name;
    if(['compatibility','compatibility-live'].includes(name)){appFilters={search:'',state:'all',category:'all'};expandedApps.clear();}
    sending = true;
    busy = true;
    text('status', 'Trabajando…'); renderResult({Busy:true});
    text('log', '');
    buttons(); showOperation();
    try { await post('action',{...req(name),ObservationTarget:observationTarget}); }
    catch (error) { busy = false; text('status', error.message); renderResult({Error:error.message}); }
    finally { sending = false; buttons(); await refresh(); }
}
function settingsTab(value) {
    for (const name of ['system','preferences','assistance','about']) $('settings-'+name).classList.toggle('hidden', name !== value);
    document.querySelectorAll('[data-settings]').forEach(b => b.classList.toggle('active', b.dataset.settings === value));
}
function openSystem(target) {
    page('settings'); settingsTab('system');
    if (target) { const details=target.matches('details')?target:target.querySelector('details'); if(details) details.open=true; target.scrollIntoView({block:'nearest'}); }
}
function detailRows(root, pairs) {
    root.replaceChildren();
    for (const [label,value] of pairs) {
        const row=tn('div','','info-row'); row.append(tn('span',label,'muted'),tn('span',String(value ?? 'No disponible') || 'No disponible')); root.append(row);
    }
}
function detailsBlock(label, pairs) {
    const details=tn('details',''); const content=tn('div','');
    details.append(tn('summary',label),content); detailRows(content,pairs); return details;
}
function deviceRow(kind, title, subtitle) {
    const button=tn('button','','card device-row'); button.type='button';
    const symbol=tn('span',kind,'device-symbol'); symbol.setAttribute('aria-hidden','true');
    const body=tn('span',''); body.append(tn('b',title),tn('small',subtitle));
    const arrow=tn('span','›'); arrow.setAttribute('aria-hidden','true');
    button.append(symbol,body,arrow); return button;
}
function renderHardware(r) {
    const packages=r.Packages || {}, gs=r.GPUs || [], system=r.System || {};
    const key=JSON.stringify([gs,system,packages,r.ScannedAt,r.Updates,language]);
    if (key === hardwareKey) return;
    hardwareKey=key;
    text('checkState',updateSummary(r));
    $('checkTime').textContent=r.Updates?.CheckedAt ? tr(r.Updates.UpstreamCheckedAt?'Última consulta en línea':'Última consulta local')+': '+new Date(r.Updates.UpstreamCheckedAt||r.Updates.CheckedAt).toLocaleString(language==='qu'?'es':language) : '';
    const g=$('gpus'), gpuDetails=$('systemGPU'); const opened=new Map([...gpuDetails.children].map(card=>[card.dataset.pci,[...card.querySelectorAll('details')].map(d=>d.open)])); g.replaceChildren(); gpuDetails.replaceChildren();
    for (const gpu of gs) {
        const card=tn('div','','card'); card.classList.add('device-card'); const head=tn('div','','device-heading'), title=tn('div',''); title.append(tn('span','GPU','kicker'),tn('h2',gpu.Name),tn('small',[gpu.VRAM,gpu.Kind].filter(Boolean).join(' · '))); head.append(title,tn('span','GPU','device-symbol gpu-symbol')); card.append(head);
        card.append(detailsBlock('Información de hardware', [['Nombre del producto',gpu.Name],['Tipo de gráficos',gpu.Kind],['Xe-Cores (especificación)',gpu.XeCores||null],['Reloj de gráficos',gpu.Clock==null?null:gpu.Clock+' MHz'],['Identificación del proveedor',gpu.Vendor],['ID del dispositivo',gpu.ID],['Revisión',gpu.Revision],['ID de subsistema',gpu.Subsystem],['ID de fabricante de subsistema',gpu.SubsystemVendor],['VRAM física (especificación)',gpu.VRAMPhysical],['Memoria de vídeo utilizable',gpu.VRAM],['VRAM usada (estimación)',gpu.VRAMUsed],['VRAM disponible (estimación)',gpu.VRAMFree],['PCI',gpu.PCI],['Nodo DRM',gpu.Node],['Controlador del kernel',gpu.Driver],['Interconexión PCIe (nodo)',gpu.Link]]));
        card.append(detailsBlock('Información de software', [['Versión de Graphics Software',document.body.dataset.version],['Versión de controlador de gráficos (Mesa)',packages.Mesa],['Versión de la API Vulkan',gpu.VulkanAPI],['Versión de la API OpenGL',gpu.OpenGLAPI],['Versión de la API OpenCL',gpu.OpenCLAPI],['Vulkan Loader (paquete)',packages['Vulkan Loader']],['Intel Compute Runtime',packages['Compute sistema']],['Intel Media Driver',packages['Media sistema']]]));
        card.dataset.pci=gpu.PCI; (opened.get(gpu.PCI)||[]).forEach((value,index)=>{card.querySelectorAll('details')[index].open=value;}); gpuDetails.append(card);
        const row=deviceRow('GPU',gpu.Name,[gpu.VRAM,gpu.Kind,gpu.Driver].filter(Boolean).join(' · ')); row.onclick=()=>openSystem(card); g.append(row);
    }
    if (!gs.length) g.textContent=tr('No se detectaron nodos de GPU Intel.');
    $('cpuHome').replaceChildren(tn('b',system.CPU || 'Procesador'),tn('small',system.Threads ? system.Threads+' '+tr('Hilos') : 'No disponible'));
    text('cpuModel',system.CPU || 'Procesador'); $('cpuSummary').textContent=[system.Cache,system.BaseClock].filter(Boolean).join(' · '); detailRows($('systemCPU'),[['Nombre del producto',system.CPU],['Velocidad del procesador (base)',system.BaseClock],['Núcleos',system.Cores || null],['Hilos',system.Threads || null],['RAM del sistema (visible para Linux)',system.Memory],['Velocidad de RAM del sistema',null],['Tipo de RAM del sistema',null],['Caché informada por CPU',system.Cache]]);
    const batteries=$('batteries'); batteries.replaceChildren();
    for (const battery of system.Batteries || []) {
        const entry=tn('div','','info-row'); entry.append(tn('span',battery.Name+' · '+battery.Status),tn('strong',battery.Percent+'%')); batteries.append(entry);
    }
    $('batteryCard').classList.toggle('hidden',!batteries.children.length);
    renderDriverUpdates($('cards'),r);
}
function updateAssistance(c) {
    const visible = (id, value) => $(id).classList.toggle('hidden', !value);
    visible('nativeRecoveryGroup', c.Native);
    visible('mediaGlobalRestore', c.MediaGlobalActive);
    visible('metricsGroup', c.Metrics);
    visible('globalTrialCard', c.GlobalTrial);
    visible('globalGraphicsStatus', c.Global || c.GlobalActive);
    visible('homeTrialNotice', c.GlobalTrial);
    text('homeTrialHint', c.GlobalTrialReady ? 'Confirma que el escritorio funciona para conservar el nuevo controlador.' : 'Reinicia una vez para probar el nuevo controlador.');
    visible('globalConfirmButton', c.GlobalTrialReady);
    text('globalTrialHint', c.GlobalTrialReady ? 'Si el escritorio y tus aplicaciones funcionan, confirma este arranque.' : 'Reinicia una vez para probar el nuevo controlador. El anterior se conserva para recuperación.');
    visible('globalGroup', !c.GlobalTrial && (c.Global || c.GlobalActive));
    visible('globalActivateButton', c.Global && !c.GlobalActive);
    visible('globalRestoreButton', c.GlobalActive && !c.GlobalTrial);
    visible('integrationGroup', c.Native || c.Linglong);
    visible('integrationEnable', c.Native && !c.Monitoring);
    visible('integrationDisable', c.Native && c.Monitoring);
    visible('syncRuntimes', c.Native && c.Runtimes);
    visible('linglongRepair', c.Linglong);
    visible('linglongRemove', c.Linglong);
    visible('integrationStatus', c.Native);
}
function update(r) {
    report = r; busy = r.Busy; renderHealthOverview(r);
    text('globalGraphicsStatus', (r.Packages || {})['Integración gráfica global'] || 'Sin activación global');
    text('integrationStatus',r.IntegrationStatus||'Sin informe de vigilancia.');
    updateAssistance(r.Assistance || {});
    if (operationAction && r.LastAction === operationAction) {
        text('status', r.Error ? friendlyError(r.Error) : r.Status);
        $('progress').classList.toggle('busy', busy);
        $('log').textContent = r.Log || '';
    }
    renderHardware(r);
    const warnings = $('warnings'); warnings.replaceChildren();
    for (const warning of r.Warnings || []) warnings.append(tn('p',warning,'warning'));
    $('compatCard').classList.toggle('hidden', !warnings.children.length);
    const gs = r.GPUs || [], key = gs.map(x => x.PCI).join('|') + language;
    if (key !== gpuKey) {
        gpuKey = key; const select = $('gpu'), previous = select.value;
        select.replaceChildren(new Option(tr('Automática'),'auto'));
        for (const x of gs) select.add(new Option(x.Name,x.PCI));
        if ([...select.options].some(x=>x.value===previous)) select.value=previous;
    }
    if (r.Prompt && r.Prompt !== lastPrompt) {
        lastPrompt = r.Prompt; text('prompt',r.Prompt);
        if (!dlg.open) dlg.showModal(); $('yes').disabled = false; $('no').disabled = false;
    } else if (!r.Prompt) { lastPrompt = ''; if (dlg.open) dlg.close(); }
    buttons(); showOperation(); updateNotifications(); syncMetricGPU(); renderDisplays(r); if(operationAction && r.LastAction===operationAction) renderResult(r);
}
async function refresh() {
    if (ended || reading || sending) return;
    reading = true;
    try { const r = await fetch('status?window=1',{cache:'no-store'}); if (r.ok && !sending) update(await r.json()); }
    catch (error) { if (operationAction) text('status','No se pudo comunicar con el ejecutable local.'); }
    finally { reading = false; }
}
async function answer(yes) {
    $('yes').disabled = true; $('no').disabled = true;
    try { await post('answer',{Yes:yes}); dlg.close(); }
    catch (error) { text('prompt',error.message); $('yes').disabled=false; $('no').disabled=false; }
}
$('yes').onclick = () => answer(true); $('no').onclick = () => answer(false);
dlg.oncancel = e => { e.preventDefault(); answer(false); };
document.querySelectorAll('[data-page]').forEach(b=>b.onclick=()=>page(b.dataset.page));
document.querySelectorAll('[data-settings]').forEach(b=>b.onclick=()=>settingsTab(b.dataset.settings));
$('cpuJump').onclick=()=>openSystem($('cpuCard'));
$('reviewTrial').onclick=()=>{page('settings');settingsTab('assistance');$('globalTrialCard').scrollIntoView({block:'nearest'});};
settingsTab('system');
function navLabels() { document.querySelectorAll('nav button .nav-label').forEach(label=>{label.parentElement.title=label.textContent;label.parentElement.setAttribute('aria-label',label.textContent);}); }
document.querySelectorAll('[data-action]').forEach(b=>b.onclick=()=>action(b.dataset.action));
const themeQuery = window.matchMedia('(prefers-color-scheme: light)');
function applyTheme() { document.documentElement.dataset.theme = $('theme').value === 'auto' ? (themeQuery.matches?'light':'dark') : $('theme').value; }
if (themeQuery.addEventListener) themeQuery.addEventListener('change', applyTheme);
let saveChain = Promise.resolve();
function saveSettings() {
    const value = {...preferences,language:$('language').value,theme:$('theme').value};
    saveChain = saveChain.then(()=>post('preferences',value)).then(()=>{$('settingsError').classList.add('hidden');}).catch(()=>{text('settingsError','No se pudieron guardar las preferencias.');$('settingsError').classList.remove('hidden');});
}
$('resetPrefs').onclick=()=>{if(!window.confirm(tr('¿Restablecer todas las preferencias?')))return;const profiles=preferences.profiles;preferences=defaultPreferences();preferences.profiles=profiles;$('language').value='auto';$('theme').value='auto';applyPreferences(); renderProfiles();setLanguage('auto');navLabels();applyTheme();if ('Busy' in report)update(report);saveSettings();};
$('theme').onchange = ()=>{applyTheme();saveSettings();};
$('language').onchange = ()=>{setLanguage($('language').value); navLabels(); applyPreferences(); renderProfiles(); if ('Busy' in report) {lastPrompt='';update(report);} saveSettings();};
async function init() {
    translateStatic();
    $('theme').disabled=true; $('language').disabled=true;
    try {
        const response=await fetch('preferences',{cache:'no-store'});
        if (!response.ok) throw Error('preferences');
        const prefs=await response.json(); preferences={...defaultPreferences(),...prefs}; $('language').value=prefs.language; $('theme').value=prefs.theme;
    } catch (error) { $('language').value='auto'; $('theme').value='auto'; }
    setLanguage($('language').value); navLabels(); applyTheme(); $('theme').disabled=false; $('language').disabled=false;
    applyPreferences(); renderProfiles(); if(preferences.hideMenu&1) page('settings'); await refresh(); setInterval(refresh,900); setInterval(sampleMetrics,1000);
}
window.addEventListener('pagehide',event=>{ended=true;if(!event.persisted)fetch('window-closed',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}',keepalive:true}).catch(()=>{});});
function defaultPreferences(){return {hideMenu:0,reduceMotion:false,tray:false,muteNotifications:false,updateMode:'notification',dismissed:'',profiles:[]};}
let preferences=defaultPreferences();
const menuKeys=['home','profiles','graphics','display','tests','video','notifications'];
const menuLabels=['Inicio/Controladores','Perfiles','Gráficos','Pantalla','Rendimiento','Vídeo','Notificaciones'];
function applyPreferences(){
    $('animations').checked=!preferences.reduceMotion; document.documentElement.toggleAttribute('data-reduced-motion',!!preferences.reduceMotion);
    $('tray').checked=preferences.tray; $('notificationsEnabled').checked=!preferences.muteNotifications; $('updateMode').value=preferences.updateMode||'notification';
    $('menuPrefs').replaceChildren();
    menuKeys.forEach((key,index)=>{const nav=document.querySelector(`nav [data-page="${key}"]`);nav.classList.toggle('hidden',!!(preferences.hideMenu&(1<<index))); const row=tn('div','','pref-row'); const title=tn('span',menuLabels[index]);const label=tn('label','','switch');const input=document.createElement('input');input.type='checkbox';input.checked=!(preferences.hideMenu&(1<<index));input.setAttribute('aria-label',tr(menuLabels[index]));input.onchange=()=>{preferences.hideMenu=input.checked?preferences.hideMenu&~(1<<index):preferences.hideMenu|(1<<index);applyPreferences(); renderProfiles();saveSettings();};label.append(input,tn('span',''));row.append(title,label);$('menuPrefs').append(row);});
    updateNotifications();
}
$('animations').onchange=()=>{preferences.reduceMotion=!$('animations').checked;applyPreferences();saveSettings();};
$('tray').onchange=()=>{preferences.tray=$('tray').checked;saveSettings();};
$('notificationsEnabled').onchange=()=>{preferences.muteNotifications=!$('notificationsEnabled').checked;updateNotifications();saveSettings();};
$('updateMode').onchange=()=>{preferences.updateMode=$('updateMode').value;updateNotifications();saveSettings();};
function noticeKey() {return driverUpdateRows(report).filter(row=>row.RepositoryStatus==='newer'||row.UpstreamStatus==='newer').map(row=>row.ID+':'+row.Candidate+':'+row.Upstream).join('|');}
function updateNotifications(){
    const list=$('notificationsList'); if(!list)return;const key=noticeKey();
    const visible=key&&key!==preferences.dismissed&&!preferences.muteNotifications&&preferences.updateMode!=='manual';
    $('notifyCount').textContent=visible?'1':'';$('notifyCount').classList.toggle('hidden',!visible);$('notificationTitle').textContent=tr('Notificaciones')+' ('+(visible?1:0)+')';$('clearNotices').disabled=!visible;
    if(list.dataset.key===String(visible?key:'')+'|'+language)return;list.dataset.key=String(visible?key:'')+'|'+language;list.replaceChildren();
    if(!visible){list.append(tn('p','No hay notificaciones','muted'));return;}
    const row=tn('div','','card pref-row'), content=tn('div','');content.append(tn('b','Hay versiones más recientes'));
    for(const item of driverUpdateRows(report).filter(item=>item.RepositoryStatus==='newer'||item.UpstreamStatus==='newer')) content.append(tn('small',item.Name+': '+[item.RepositoryStatus==='newer'?item.Candidate:'',item.UpstreamStatus==='newer'?item.Upstream:''].filter(Boolean).join(' / ')));
    content.append(tn('small','Requiere validación'));const open=tn('button','Revisar','text-button');open.onclick=()=>page('home');const remove=tn('button','Eliminar','text-button');remove.onclick=clearNotifications;row.append(content,open,remove);list.append(row);
}
function clearNotifications(){preferences.dismissed=noticeKey();saveSettings();updateNotifications();}
$('clearNotices').onclick=clearNotifications;
$('notificationOrder').disabled=true;
const legal=$('legalDialog');$('closeLegal').onclick=()=>legal.close();
const legalTitles={project:'Contrato de licencia de software',drivers:'Controladores y componentes gráficos','third-party':'Bibliotecas de terceros'};
document.querySelectorAll('[data-legal]').forEach(button=>button.onclick=async()=>{
    const group=button.dataset.legal; text('legalTitle',legalTitles[group]); const root=$('legalContent');root.replaceChildren(tn('p','Cargando…'));legal.showModal();root.scrollTop=0;
    try{const response=await fetch('licenses');if(!response.ok)throw Error('licenses');const documents=(await response.json())[group]||[];root.replaceChildren();for(const entry of documents){const article=tn('article','','license-entry');article.append(tn('h3',entry.Name));if(entry.Homepage)article.append(tn('p','Homepage: '+entry.Homepage));if(entry.License)article.append(tn('p',entry.License));const body=tn('div','','license-text'); for(const block of entry.Text.split(/\r?\n[ \t]*\r?\n/)){if(!block.trim())continue;const structured=/^(?:\s{2,}|Copyright|SPDX|Files:|License:|Homepage:|[-*]\s|\d+\.)/m.test(block);const paragraph=tn('div','','license-paragraph');paragraph.textContent=structured?block:block.replace(/\r?\n[ \t]*/g,' ');if(structured)paragraph.classList.add('structured');body.append(paragraph);}article.append(body);root.append(article);}if(!documents.length)root.append(tn('p','No se encontraron avisos locales para este grupo.'));}catch(error){root.replaceChildren(tn('p','No se pudieron leer las licencias instaladas.'));}
});
const metricDefinitions=[['fps','FPS mostrados','FPS'],['p99','FPS mostrados (percentil 99)','FPS'],['utilization','Utilización de la GPU','%'],['clock','Frecuencia de la GPU','MHz'],['voltage','Voltaje de la GPU','V'],['power','Potencia de la GPU','W'],['memory','VRAM usada','GiB'],['cpu','Uso de la CPU','%'],['session','Motor más activo (sesión)','%'],['render','Cálculo/renderizado (sesión)','%'],['free','VRAM disponible','GiB'],['temperature','Temperatura de GPU','°C'],['fan','Ventilador','RPM']];
let performanceView="metrics";
function performanceTab(value){performanceView=value;const metrics=value==="metrics";$("performanceMetrics").classList.toggle("hidden",!metrics);$("performanceBenchmarks").classList.toggle("hidden",metrics);$("resetMetrics").classList.toggle("hidden",!metrics);$("metricOptions").classList.toggle("hidden",!metrics);document.querySelectorAll("[data-performance]").forEach(b=>{const active=b.dataset.performance===value;b.classList.toggle("active",active);b.setAttribute("aria-pressed",String(active));});if(metrics)resetMetrics();}
document.querySelectorAll("[data-performance]").forEach(b=>b.onclick=()=>performanceTab(b.dataset.performance));
const metricHistory=new Map();let previousCPU=null,metricsBusy=false,metricGPUKey='',metricPowerSource='';const selectedMetrics=new Set(metricDefinitions.map(x=>x[0]));
function syncMetricGPU(){const gs=report.GPUs||[],key=gs.map(g=>g.PCI).join('|');if(key===metricGPUKey)return;metricGPUKey=key;const previous=$('metricGPU').value;$('metricGPU').replaceChildren(...gs.map(g=>new Option(g.Name,g.PCI)));if(gs.some(g=>g.PCI===previous))$('metricGPU').value=previous;resetMetrics();}
function resetMetrics(){metricHistory.clear();previousCPU=null;drawMetrics();}
$('metricGPU').onchange=resetMetrics;$('resetMetrics').onclick=resetMetrics;
function drawMetrics(){const grid=$('metricGrid');grid.replaceChildren();for(const [key,label,unit] of metricDefinitions){if(!selectedMetrics.has(key))continue;const history=metricHistory.get(key)||[],last=history.at(-1);const card=tn('div','','card metric-card'),title=tn('div','','metric-heading');title.append(tn('span',label),tn('strong',last==null?'—':last.toLocaleString(language==='qu'?'es':language,{maximumFractionDigits:2})+' '+unit));card.append(title,tn('small',last==null?(key==='fps'||key==='p99'?'Requiere medición de fotogramas':key==='memory'||key==='free'?'Sin medición global disponible':'No disponible'):key==='session'||key==='render'?'Estimación de clientes visibles':key==='power'&&metricPowerSource==='energy'?'Calculada por energía':'Muestra actual'));const graph=document.createElementNS('http://www.w3.org/2000/svg','svg');graph.setAttribute('viewBox','0 0 240 100');graph.setAttribute('class','metric-graph');graph.setAttribute('aria-hidden','true');const values=history.filter(x=>x!=null);if(values.length>1){const max=unit==='%'?100:Math.max(...values,1);let path='',pen=false;history.forEach((v,i)=>{if(v==null){pen=false;return;}path+=(pen?'L':'M')+(i*240/59)+' '+(96-92*Math.min(1,v/max))+' ';pen=true;});const line=document.createElementNS(graph.namespaceURI,'path');line.setAttribute('d',path);line.setAttribute('fill','none');line.setAttribute('stroke',key==='cpu'?'#80d969':'#a457ff');line.setAttribute('stroke-width','2');graph.append(line);}card.append(graph);grid.append(card);}}
async function sampleMetrics(){if(currentPage!=='tests'||performanceView!=='metrics'||metricsBusy||ended)return;metricsBusy=true;try{const response=await fetch('metrics',{cache:'no-store'});if(!response.ok)throw Error('metrics');const result=await response.json(),gpu=result.GPUs[$('metricGPU').value]||{},cpu=result.CPU;metricPowerSource=gpu.PowerSource||'';$('metricsVRAMHelp').classList.toggle('hidden',!gpu.XeMemoryUnavailable);$('metricsVRAMAction').classList.toggle('hidden',!gpu.XeMemoryUnavailable||!report.Assistance?.Metrics);let cpuUsage=null;if(previousCPU&&cpu.Total>previousCPU.Total&&cpu.Idle>=previousCPU.Idle){const delta=cpu.Total-previousCPU.Total, idle=cpu.Idle-previousCPU.Idle;if(idle<=delta)cpuUsage=100*(1-idle/delta);}previousCPU=cpu;const values={clock:gpu.Clock,voltage:gpu.Voltage,power:gpu.Power,memory:gpu.Memory,free:gpu.MemoryFree,temperature:gpu.Temperature,fan:gpu.Fan,utilization:gpu.Utilization,session:gpu.SessionBusy,render:gpu.SessionRender,cpu:cpuUsage};for(const [key] of metricDefinitions){const history=metricHistory.get(key)||[];history.push(values[key]??null);if(history.length>60)history.shift();metricHistory.set(key,history);}drawMetrics();}catch(error){$('metricsNotice').textContent=tr('No se pudieron leer las métricas del sistema.');}finally{metricsBusy=false;}}
function chooseMetrics(){const root=$('metricChoices');root.replaceChildren();for(const [key,label] of metricDefinitions){const row=tn('label','','pref-row');const input=document.createElement('input');input.type='checkbox';input.checked=selectedMetrics.has(key);input.onchange=()=>{if(input.checked)selectedMetrics.add(key);else selectedMetrics.delete(key);drawMetrics();};row.append(tn('span',label),input);root.append(row);}$('metricDialog').showModal();}
$('selectMetrics').onclick=chooseMetrics;$('metricOptions').onclick=chooseMetrics;$('closeMetric').onclick=()=>$('metricDialog').close();$('gridMetrics').onclick=()=>$('metricGrid').classList.remove('list');$('listMetrics').onclick=()=>$('metricGrid').classList.add('list');drawMetrics();
const profileCards=$('profileCards'); let activeProfile=-1, profileList=false, selectedDisplay='', lastResultState='';
function renderProfiles(){
    const list=(preferences.profiles||[]).map((entry,index)=>({entry,index})); const q=$('profileSearch').value.toLowerCase(), filter=$('profileFilter').value;
    const rows=list.filter(({entry})=>(filter==='all'||entry.mode===filter)&&entry.name.toLowerCase().includes(q)); rows.sort((a,b)=>a.entry.name.localeCompare(b.entry.name)*($('profileOrder').value==='za'?-1:1));
    profileCards.replaceChildren();profileCards.classList.toggle('list',profileList);
    for(const {entry,index} of rows){const card=tn('button','','card profile-tile');card.type='button';const symbol=tn('span',entry.name.slice(0,2).toUpperCase(),'profile-symbol');card.append(symbol,tn('b',entry.name),tn('small',entry.mode));card.onclick=()=>editProfile(index);profileCards.append(card);}
    if(!rows.length)profileCards.append(tn('p','No hay perfiles que coincidan. Agrega una aplicación para comenzar.','muted'));
}
function editProfile(index){activeProfile=index;const entry=(preferences.profiles||[])[index]||{};$('profileEditor').classList.remove('hidden');text('profileError','');$('profileName').value=entry.name||'';$('app').value=entry.path||'';$('profile').value=entry.mode||'system';$('gpu').value=entry.gpu||'auto';$('deleteProfile').classList.toggle('hidden',index<0);$('profileName').focus();}
$('addProfile').onclick=()=>editProfile(-1);$('closeProfile').onclick=()=>$('profileEditor').classList.add('hidden');let discovered=[];
function drawDiscovered(){const root=$('discoveredApps'),q=$('discoverySearch').value.toLowerCase();root.replaceChildren();for(const item of discovered.filter(a=>a.Name.toLowerCase().includes(q))){const b=tn('button',item.Name,'card discovery-entry');b.onclick=()=>{$('appDiscovery').close();editProfile(-1);$('profileName').value=item.Name;$('app').value=item.Path;};root.append(b);}if(!root.children.length)root.append(tn('p','No se encontraron aplicaciones nativas compatibles.','muted'));}
$('findApps').onclick=async()=>{$('appDiscovery').showModal();$('discoveredApps').replaceChildren(tn('p','Cargando…'));try{const res=await fetch('apps',{cache:'no-store'});if(!res.ok)throw Error('apps');discovered=await res.json();drawDiscovered();}catch(error){$('discoveredApps').replaceChildren(tn('p','No se pudo consultar el menú de aplicaciones.'));}};
$('discoverySearch').oninput=drawDiscovered;$('closeDiscovery').onclick=()=>$('appDiscovery').close();
$('deleteProfile').onclick=()=>{if(activeProfile<0)return;const list=[...(preferences.profiles||[])];list.splice(activeProfile,1);preferences.profiles=list;saveSettings();renderProfiles();$('profileEditor').classList.add('hidden');};
$('profileSearch').oninput=renderProfiles;$('profileFilter').onchange=renderProfiles;$('profileOrder').onchange=renderProfiles;$('profilesGrid').onclick=()=>{profileList=false;renderProfiles();};$('profilesList').onclick=()=>{profileList=true;renderProfiles();};
$('saveProfile').onclick=()=>{const entry={name:$('profileName').value.trim(),path:$('app').value.trim(),mode:$('profile').value,gpu:$('gpu').value||'auto'};if(!entry.name||!entry.path.startsWith('/')){text('profileError','Indica un nombre y una ruta absoluta.');return;}const list=[...(preferences.profiles||[])];if(activeProfile<0){if(list.length>=20){text('profileError','Máximo de 20 perfiles.');return;}list.push(entry);}else list[activeProfile]=entry;preferences.profiles=list;saveSettings();renderProfiles();$('profileEditor').classList.add('hidden');};
function renderDisplays(r){const list=r.Displays||[];if(!list.some(d=>d.Name===selectedDisplay))selectedDisplay=list[0]?.Name||'';const choices=$('displayChoices');choices.replaceChildren();for(const d of list){const b=tn('button',d.Name);b.classList.toggle('primary',d.Name===selectedDisplay);b.onclick=()=>{selectedDisplay=d.Name;renderDisplays(r);};choices.append(b);}const d=list.find(x=>x.Name===selectedDisplay);detailRows($('displayInfo'),d?[['Conector',d.Name],['Resolución',d.Resolution],['Tipo',d.Internal?'Interna':'Externa']]:[['Pantalla','No detectada mediante XRandR']]);$('displayPower').classList.toggle('hidden',!d?.Internal||!(r.System?.Batteries||[]).length);}
$('resetGraphics').onclick=()=>{$('frameSync').selectedIndex=0;};
function videoPreview(){const mode=$('videoPreviewMode').value;$('videoCustom').classList.toggle('hidden',mode!=='custom');const v=mode==='custom'?Number($('videoBrightness').value)/100:Number(mode);$('videoPreview').style.filter='brightness('+v+')';}
$('videoPreviewMode').onchange=videoPreview;$('videoBrightness').oninput=videoPreview;$('resetVideo').onclick=()=>{$('videoPreviewMode').value='1';$('videoBrightness').value='100';videoPreview();};
// State is derived from actual check evidence, not command completion alone.
function countedHealthChecks(checks,action){return ['compatibility','compatibility-live'].includes(action)?(checks||[]).filter(c=>c.Application||c.State==='fail'):checks;}
function healthCounts(checks){const counts={pass:0,fail:0,skip:0,info:0,na:0};for(const c of checks||[])if(Object.prototype.hasOwnProperty.call(counts,c.State))counts[c.State]++;return counts;}
function observationCountLine(checks){const row=tn('div','','health-counts');for(const [state,label,color] of [['active','Uso de GPU confirmado','pass'],['idle','Sin actividad medida','info'],['access','Acceso GPU, sin medición','info'],['running','GPU no confirmada','info'],['not-observed','No observada','skip']]){const n=checks.filter(c=>c.Application&&c.Observation===state).length;const value=tn('span','','health-'+color);value.append(tn('b',String(n)),document.createTextNode(' '+tr(label)));row.append(value);}return row;}
function healthHeadline(counts){if(counts.fail)return 'Requiere atención';if(!counts.pass)return 'Sin validación funcional';if(counts.skip||counts.info)return 'Sin errores en las pruebas realizadas';return 'Pruebas superadas';}
const healthLabels={pass:'Correcto',fail:'Requiere atención',skip:'Sin comprobar',info:'Informativo',na:'No aplica'};
function healthCountLine(counts){const row=tn('div','','health-counts');for(const key of ['pass','fail','skip','info','na']){const value=tn('span','','health-'+key);value.append(tn('b',String(counts[key])),document.createTextNode(' '+tr(healthLabels[key])));row.append(value);}return row;}
let healthOverviewKey='',healthDetailKey='';
function renderHealthOverview(r){const h=r.Health||{}, root=$('healthOverview'),checks=h.Checks||[],key=JSON.stringify([h,language]);if(key===healthOverviewKey)return;healthOverviewKey=key;root.replaceChildren();if(!checks.length){root.append(tn('b','Sin pruebas en esta sesión'),tn('small','Ejecuta una comprobación para conocer el estado real.'));return;}const counts=healthCounts(countedHealthChecks(checks,h.Action));root.append(tn('b',h.CheckedAt?(h.Action==='compatibility-live'?'Observación de GPU finalizada':healthHeadline(counts)):'Comprobación en curso'),h.Action==='compatibility-live'?observationCountLine(checks):healthCountLine(counts));root.append(tn('small',h.Action==='health-all'?'Comprobación gráfica completa':['compatibility','compatibility-live'].includes(h.Action)?'Compatibilidad de aplicaciones':'Última prueba individual','health-scope'));if(h.CheckedAt)root.append(tn('small',new Date(h.CheckedAt).toLocaleString()+' · '+tr('Duración total')+': '+(h.Millis/1000).toFixed(1)+' s','health-scope'));}
let appFilters={search:'',state:'all',category:'all'}, expandedApps=new Set();
function appCategoryIcon(c){const paths={'Navegación':'<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a15 15 0 0 1 0 18M12 3a15 15 0 0 0 0 18"/>','Multimedia':'<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m10 9 5 3-5 3z"/>','Gráficos':'<path d="m4 18 5-8 4 5 3-4 4 7z"/><circle cx="16" cy="7" r="2"/>','Desarrollo':'<path d="m8 6-6 6 6 6m8-12 6 6-6 6m-2-15-4 18"/>','Juegos':'<rect x="3" y="7" width="18" height="10" rx="5"/><path d="M8 10v4m-2-2h4m6-1h.01m2 2h.01"/>'};const node=tn('span','','app-result-icon');if(/^data:image\/(?:png|svg\+xml);base64,[A-Za-z0-9+/=]+$/.test(c.Icon||'')){const img=document.createElement('img');img.src=c.Icon;img.alt='';node.append(img);}else{node.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true">'+(paths[c.Category]||'<rect x="4" y="4" width="16" height="16" rx="3"/><path d="M8 9h8M8 13h8"/>')+'</svg>';}return node;}
function appDetailBody(c){const body=tn('div','','app-detail-body');body.append(tn('small',c.Detail));if(c.Evidence)body.append(tn('small',c.Evidence));for(const sub of c.Subchecks||[]){const detail=tn('div','','health-subcheck');detail.append(tn('b',sub.Name),tn('span',healthLabels[sub.State]||'Sin comprobar','health-tag health-'+sub.State),appDetailBody(sub));body.append(detail);}if(c.ApplicationID&&c.Workload){const guide=tn('div','','health-subcheck');guide.append(tn('b','Comprobar durante el uso'),tn('small',c.Workload));const button=tn('button','Observar esta aplicación (30 s)');button.type='button';button.onclick=()=>action('compatibility-live',c.ApplicationID);guide.append(button);body.append(guide);}return body;}
function renderAppResults(root,checks,action){const apps=checks.filter(c=>c.Application),extra=checks.filter(c=>!c.Application);const appCounts=healthCounts(apps);root.append(action==='compatibility-live'?observationCountLine(apps):healthCountLine(healthCounts(countedHealthChecks(checks,'compatibility'))));const coverage=tn('p','','app-coverage');if(action==='compatibility-live'){coverage.append(tn('b',String(apps.filter(c=>c.Observation==='active').length)+' / '+String(apps.length)),document.createTextNode(' '+tr('aplicaciones con actividad GPU medida')),tn('small','La observación no repite las pruebas automáticas. Los resultados anteriores se muestran por separado en los detalles.'),tn('small',tr('Pruebas automáticas superadas en esta sesión')+': '+apps.filter(c=>(c.Subchecks||[]).some(s=>s.Name==='Última prueba automática de esta sesión'&&s.State==='pass')).length));}else{coverage.append(tn('b',String(appCounts.pass+appCounts.fail)+' / '+String(apps.length)),document.createTextNode(' '+tr('aplicaciones con resultado funcional')));if(appCounts.skip||appCounts.info)coverage.append(tn('small','Las aplicaciones pendientes no se consideran defectuosas.'));}root.append(coverage);const toolbar=tn('div','','app-results-toolbar'),search=document.createElement('input'),status=document.createElement('select'),category=document.createElement('select');search.type='search';search.placeholder=tr('Buscar aplicación');search.setAttribute('aria-label',tr('Buscar aplicación'));search.value=appFilters.search;status.setAttribute('aria-label',tr('Estado'));category.setAttribute('aria-label',tr('Categoría'));function option(select,key,label){const o=tn('option',label);o.value=key;select.append(o);}option(status,'all','Todos los estados');for(const [key,label] of Object.entries(action==='compatibility-live'?{'active':'Uso de GPU confirmado','idle':'Sin actividad medida','access':'Acceso GPU, sin medición','running':'GPU no confirmada','not-observed':'No observada'}:healthLabels))option(status,key,label);option(category,'all','Todas las categorías');for(const key of [...new Set(apps.map(c=>c.Category).filter(Boolean))].sort())option(category,key,key);status.value=appFilters.state;if(!status.value){status.value='all';appFilters.state='all';}category.value=appFilters.category;if(!category.value){category.value='all';appFilters.category='all';}toolbar.append(search,status,category);root.append(toolbar);const list=tn('div','','app-result-list');root.append(list);
 function draw(){list.replaceChildren();const shown=apps.filter(c=>(appFilters.state==='all'||(action==='compatibility-live'?c.Observation:c.State)===appFilters.state)&&(appFilters.category==='all'||c.Category===appFilters.category)&&[c.Name,c.Category,c.Runtime].join(' ').toLowerCase().includes(appFilters.search.trim().toLowerCase()));for(const c of shown){const row=tn('details','','app-result'),summary=tn('summary','','app-result-summary'),name=tn('span','','app-result-name');name.append(tn('b',c.Name),tn('small',[tr(c.Category||'Otras aplicaciones'),c.Runtime==='JetBrains Toolbox'?c.Runtime:''].filter(Boolean).join(' · ')));const previous=action==='compatibility-live'?(c.Subchecks||[]).find(s=>s.Name==='Última prueba automática de esta sesión'):null;if(previous)name.append(tn('small',previous.State==='pass'?'Prueba automática: superada':previous.State==='fail'?'Prueba automática: requiere atención':'Prueba automática: sin validación funcional'));summary.append(appCategoryIcon(c),name,tn('span',c.Assessment||healthLabels[c.State]||'Sin comprobar','health-tag health-'+(c.Observation==='active'?'pass':c.State)),tn('span','›','app-result-arrow'));row.append(summary,appDetailBody(c));row.open=expandedApps.has(c.Name);row.addEventListener('toggle',()=>{if(row.open)expandedApps.add(c.Name);else expandedApps.delete(c.Name);});list.append(row);}if(!shown.length)list.append(tn('p','No hay aplicaciones que coincidan con los filtros.','muted'));}search.oninput=()=>{appFilters.search=search.value;draw();};status.onchange=()=>{appFilters.state=status.value;draw();};category.onchange=()=>{appFilters.category=category.value;draw();};draw();if(extra.length){const details=tn('details','','app-environments');details.append(tn('summary','Entornos y procesos observados'));for(const c of extra){const body=appDetailBody(c);body.prepend(tn('b',c.Name),tn('span',healthLabels[c.State]||'Informativo','health-tag health-'+c.State));details.append(body);}root.append(details);}}
function renderHealthDetails(r,active){const root=$('healthResults'),checks=active?(r.Health.Checks||[]):[],action=active?r.Health.Action:'',key=JSON.stringify([checks,active,action,language]);root.classList.toggle('hidden',!checks.length);if(key===healthDetailKey)return;healthDetailKey=key;root.replaceChildren();if(!checks.length)return;if(['compatibility','compatibility-live'].includes(action)){renderAppResults(root,checks,action);return;}root.append(healthCountLine(healthCounts(checks)));for(const c of checks){const row=tn('div','','health-row'),mark=tn('span',({pass:'✓',fail:'!',skip:'–',info:'i',na:'–'})[c.State]||'?', 'health-mark health-'+c.State),body=tn('div','');mark.setAttribute('aria-hidden','true');body.append(tn('b',c.Name),appDetailBody(c));row.append(mark,body,tn('span',healthLabels[c.State]||'Sin comprobar','health-tag health-'+c.State));root.append(row);}}
const operationMessages={
 'scan':['Información actualizada','Se actualizaron los datos del equipo. No se realizó una prueba de funcionamiento.'],
 'check-native-backup':['Copia APT comprobada','Se verificaron los archivos anteriores y una simulación de restauración. No se modificaron los controladores.'],
 'restore-native':['Paquetes anteriores restaurados','Se recuperaron las versiones guardadas. Reinicia y ejecuta las pruebas gráficas para comprobar su funcionamiento.'],
 'clean-native-backups':['Copias gestionadas revisadas','Se conserva el último punto de recuperación APT.'],
 'global-restore':['Controlador de la distribución seleccionado','Reinicia o vuelve a iniciar sesión. Después comprueba los gráficos.'],
 'global-graphics':['Activación gráfica completada','Reinicia y confirma el arranque de prueba antes de dar por terminada la actualización.'],
 'global-confirm':['Arranque de prueba confirmado','Se conservó la selección global de bibliotecas.'],
 'restore-media':['Copia multimedia restaurada','La copia local superó su comprobación de recuperación.'],
 'linglong-compute':['Render de prueba completado','Blender de Linglong superó la prueba oneAPI con Embree. No se verificaron todas las aplicaciones.'],
 'linglong-compute-remove':['Puente retirado','Se retiró la configuración de integración gestionada.'],
 'sync-runtimes':['Extensiones revisadas','Se completó la operación de actualización solicitada. No se ha probado cada aplicación.'],
 'telemetry-enable':['Mediciones habilitadas','Se completó la configuración del servicio de medición local.'],
 'telemetry-disable':['Mediciones deshabilitadas','Se completó la configuración del servicio de medición local.'],
 'integration-enable':['Solicitud de vigilancia procesada','Consulta el estado de vigilancia para confirmar si está activa.'],
 'integration-disable':['Vigilancia deshabilitada','Se completó la solicitud de desactivación.'],
 'open-installer':['Instalador abierto','No se han actualizado los controladores todavía.'],
 'open-display':['Configuración solicitada','La operación no modifica automáticamente la configuración de pantalla.'],
 'open-font':['Configuración solicitada','La operación no modifica automáticamente la configuración del sistema.'],
 'open-power':['Configuración solicitada','La operación no modifica automáticamente la configuración del sistema.'],
 'launch':['Aplicación iniciada','No se ha verificado su aceleración gráfica.']};
function renderResult(r){
 const action=r.LastAction||operationAction,h=r.Health||{},active=h.Action===action&&['health-all','graphics','compute','media','video','compatibility','compatibility-live','render-test'].includes(action), counts=healthCounts(countedHealthChecks(active?h.Checks:[],action)), icon=$('resultIcon');
 let type='neutral',title='Operación completada',caption='La operación terminó. No equivale a una prueba de funcionamiento.';
 if(r.Busy){type='running';title=r.Status||'Comprobación en curso';caption=h.ObservationRemaining>0?tr('Abre o utiliza la aplicación ahora. No se abrirá automáticamente.')+' · '+h.ObservationRemaining+' s':'Puedes consultar los resultados a medida que se completan.';}
 else if(active&&h.CheckedAt&&action==='compatibility-live'){title='Observación de GPU finalizada';type=counts.fail?'failure':'neutral';caption='Se midió el uso de GPU cuando hubo contadores accesibles. No se ha ejecutado una prueba automática de renderizado.';}
 else if(active&&h.CheckedAt){title=healthHeadline(counts);type=counts.fail?'failure':counts.pass&&!counts.skip&&!counts.info?'complete':'neutral';caption=counts.fail?'Hay funciones que no se pudieron verificar correctamente. Consulta cada resultado.':counts.pass&&(counts.skip||counts.info)?'Las pruebas ejecutadas no detectaron errores; las funciones pendientes aún no se han validado.':counts.pass?'Las funciones comprobadas superaron sus pruebas. Las no aplicables no afectan el resultado.':'No se ejecutaron pruebas funcionales aplicables.';}
 else if(r.Error){const cancelled=/cancelad|omitido/i.test(r.Error);type=cancelled?'neutral':'failure';title=cancelled?'Operación cancelada':'Requiere atención';caption=action==='check-native-backup'?'No se confirmó una copia restaurable. No se han cambiado los controladores.':'No se pudo completar la operación solicitada. Consulta los detalles técnicos si necesitas ayuda.';}
 else if(action==='check-updates'){title=updateSummary(r);caption='La consulta de versiones no es una prueba de funcionamiento ni de compatibilidad de instalación.';}
 else if(operationMessages[action]){[title,caption]=operationMessages[action];type=action==='check-native-backup'||action==='linglong-compute'?'complete':'neutral';}
 icon.className='result-icon '+type;icon.textContent=type==='running'?'':type==='failure'?'!':type==='complete'?'✓':'i';text('status',title);text('resultCaption',caption);renderHealthDetails(r,active);$('dismissResult').classList.toggle('hidden',!!r.Busy);const resultState=type+action;if(resultState!==lastResultState){lastResultState=resultState;requestAnimationFrame(()=>{if(operationAction)$('operation').scrollIntoView({block:'nearest'});});}
}
$('dismissResult').onclick=()=>{operationAction='';showOperation();};
init();
