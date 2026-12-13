'use strict';
const $ = id => document.getElementById(id);
const dlg = $('confirm');
let busy = false, sending = false, reading = false, ended = false;
let lastPrompt = '', gpuKey = '', hardwareKey = '', currentPage = 'home', report = {}, operationPage = '', operationAction = '';
function page(value) {
    currentPage = value;
    document.querySelectorAll('.page').forEach(x => x.classList.toggle('hidden', x.id !== value));
    document.querySelectorAll('nav button').forEach(x => x.classList.toggle('active', x.dataset.page === value));
    document.querySelector('main').scrollTop = 0;
    document.querySelector('.update-link').classList.toggle('hidden', value !== 'home');
    showOperation();
}
function showOperation() {
    $('operation').classList.toggle('hidden', !operationAction || (!busy && operationPage !== currentPage));
}
function text(id, value) { $(id).textContent = tr(value || ''); }
function tn(tag, value, cls) { const node = document.createElement(tag); node.textContent = tr(value); if (cls) node.className = cls; return node; }
async function post(path, data) {
    const response = await fetch(path, {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(data)});
    if (!response.ok) throw Error(await response.text());
}
function req(action) { return {Action:action, Profile:$('profile').value, App:$('app').value, GPU:$('gpu').value}; }
function buttons() {
    document.querySelectorAll('[data-action]').forEach(b => b.disabled = busy || sending || (b.dataset.action.startsWith('restore-') && !report.Supported));
}
async function action(name) {
    if (busy || sending) return;
    operationPage = currentPage;
    operationAction = name;
    sending = true;
    busy = true;
    text('status', 'Trabajando…');
    text('log', '');
    buttons(); showOperation();
    try { await post('action',req(name)); }
    catch (error) { busy = false; text('status', error.message); }
    finally { sending = false; buttons(); await refresh(); }
}
function settingsTab(value) {
    for (const name of ['system','preferences','assistance']) $('settings-'+name).classList.toggle('hidden', name !== value);
    document.querySelectorAll('[data-settings]').forEach(b => b.classList.toggle('active', b.dataset.settings === value));
}
function openSystem(target) {
    page('settings'); settingsTab('system');
    if (target) target.scrollIntoView({block:'nearest'});
}
function detailRows(root, pairs) {
    root.replaceChildren();
    for (const [label,value] of pairs) {
        const row=tn('div','','info-row'); row.append(tn('span',label,'muted'),tn('span',String(value || 'No disponible'))); root.append(row);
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
    const key=JSON.stringify([gs,system,packages,r.ScannedAt,language]);
    if (key === hardwareKey) return;
    hardwareKey=key;
    text('checkState',r.ScannedAt ? 'Inventario local comprobado' : 'Analizando…');
    $('checkTime').textContent=r.ScannedAt ? tr('Última comprobación local')+': '+new Date(r.ScannedAt).toLocaleString(language==='qu'?'es':language) : '';
    const g=$('gpus'), gpuDetails=$('systemGPU'); g.replaceChildren(); gpuDetails.replaceChildren();
    for (const gpu of gs) {
        const card=tn('div','','card'); card.append(tn('h2',gpu.Name));
        card.append(detailsBlock('Información de hardware', [['PCI',gpu.PCI],['Nodo DRM',gpu.Node],['Controlador del kernel',gpu.Driver],['Interconexión PCIe (nodo)',gpu.Link],['Sensores',gpu.Temperature]]));
        card.append(detailsBlock('Información de software', [['Mesa',packages.Mesa],['Vulkan Loader',packages['Vulkan Loader']],['Intel Compute Runtime',packages['Compute local']],['Intel Media Driver',packages['Media local']]]));
        gpuDetails.append(card);
        const row=deviceRow('GPU',gpu.Name,[gpu.Driver,gpu.PCI].filter(Boolean).join(' · ')); row.onclick=()=>openSystem(card); g.append(row);
    }
    if (!gs.length) g.textContent=tr('No se detectaron nodos de GPU Intel.');
    $('cpuHome').replaceChildren(tn('b',system.CPU || 'Procesador'),tn('small',system.Threads ? system.Threads+' '+tr('Hilos') : 'No disponible'));
    detailRows($('systemCPU'),[['Nombre del producto',system.CPU],['Núcleos detectados',system.Cores],['Hilos',system.Threads],['Caché informada por CPU',system.Cache],['RAM visible para Linux',system.Memory]]);
    const batteries=$('batteries'); batteries.replaceChildren();
    for (const battery of system.Batteries || []) {
        const entry=tn('div','','info-row'); entry.append(tn('span',battery.Name+' · '+battery.Status),tn('strong',battery.Percent+'%')); batteries.append(entry);
    }
    $('batteryCard').classList.toggle('hidden',!batteries.children.length);
    const cards=$('cards'); cards.replaceChildren();
    const labels={'Mesa':'Graphics Driver (Mesa / Vulkan)','Vulkan Loader':'Vulkan Loader','Compute local':'Intel Compute Runtime','Media local':'Intel Media Driver'};
    for (const [key,label] of Object.entries(labels)) {
        const card=tn('div','','card');card.append(tn('small',label),tn('strong',packages[key] || 'No detectado')); cards.append(card);
    }
}
function update(r) {
    report = r; busy = r.Busy;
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
    buttons(); showOperation();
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
$('cpuJump').onclick=()=>openSystem($('systemCPU').parentElement);
settingsTab('system');
function navLabels() { document.querySelectorAll('nav button .nav-label').forEach(label=>{label.parentElement.title=label.textContent;label.parentElement.setAttribute('aria-label',label.textContent);}); }
document.querySelectorAll('[data-action]').forEach(b=>b.onclick=()=>action(b.dataset.action));
const themeQuery = window.matchMedia('(prefers-color-scheme: light)');
function applyTheme() { document.documentElement.dataset.theme = $('theme').value === 'auto' ? (themeQuery.matches?'light':'dark') : $('theme').value; }
if (themeQuery.addEventListener) themeQuery.addEventListener('change', applyTheme);
let saveChain = Promise.resolve();
function saveSettings() {
    const value = {language:$('language').value,theme:$('theme').value};
    saveChain = saveChain.then(()=>post('preferences',value)).then(()=>{$('settingsError').classList.add('hidden');}).catch(()=>{text('settingsError','No se pudieron guardar las preferencias.');$('settingsError').classList.remove('hidden');});
}
$('resetPrefs').onclick=()=>{if(!window.confirm(tr('¿Restablecer el idioma y el tema?')))return;$('language').value='auto';$('theme').value='auto';setLanguage('auto');navLabels();applyTheme();if ('Busy' in report)update(report);saveSettings();};
$('theme').onchange = ()=>{applyTheme();saveSettings();};
$('language').onchange = ()=>{setLanguage($('language').value); navLabels(); if ('Busy' in report) {lastPrompt='';update(report);} saveSettings();};
async function init() {
    translateStatic();
    $('theme').disabled=true; $('language').disabled=true;
    try {
        const response=await fetch('preferences',{cache:'no-store'});
        if (!response.ok) throw Error('preferences');
        const prefs=await response.json(); $('language').value=prefs.language; $('theme').value=prefs.theme;
    } catch (error) { $('language').value='auto'; $('theme').value='auto'; }
    setLanguage($('language').value); navLabels(); applyTheme(); $('theme').disabled=false; $('language').disabled=false;
    await refresh(); setInterval(refresh,900);
}
window.addEventListener('pagehide',event=>{ended=true;if(!event.persisted)fetch('window-closed',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}',keepalive:true}).catch(()=>{});});
init();
