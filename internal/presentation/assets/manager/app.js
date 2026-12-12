'use strict';
const $ = id => document.getElementById(id);
let busy = false, lastPrompt = '', ended = false, gpuKey = '';
const dlg = $('confirm');
function page(p) { document.querySelectorAll('.page').forEach(x => x.classList.toggle('hidden', x.id !== p)); document.querySelectorAll('nav button').forEach(x => x.classList.toggle('active', x.dataset.page === p)); }
document.querySelectorAll('[data-page]').forEach(b => b.onclick = () => page(b.dataset.page));
async function post(path, data) { let r = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data) }); if (!r.ok)
    throw Error(await r.text()); }
function req(action) { return { Action: action, Choice: $('choice').value, Mode: document.querySelector('input[name=mode]:checked').value, Mesa: $('mesa').checked, Compute: $('compute').checked, Media: $('media').checked, Profile: $('profile').value, App: $('app').value, GPU: $('gpu').value }; }
document.querySelectorAll('[data-action]').forEach(b => b.onclick = async () => { if (busy)
    return; try {
    await post('action', req(b.dataset.action));
    busy = true;
    await refresh();
}
catch (e) {
    $('status').textContent = e.message;
} });
function tn(tag, text, cls) { const x = document.createElement(tag); x.textContent = text; if (cls)
    x.className = cls; return x; }
function update(r) { busy = r.Busy; $('status').textContent = r.Status; $('progress').classList.toggle('busy', busy); $('log').textContent = r.Log || 'Sin actividad'; $('log').scrollTop = $('log').scrollHeight; if (r.Plan)
    $('plan').textContent = r.Plan; $('heading').textContent = r.Mode === 'manager' ? 'Estado del equipo' : 'Preparar tu equipo'; $('step').textContent = r.Mode === 'manager' ? 'Centro de administración' : 'Resumen del equipo'; let g = $('gpus'); g.replaceChildren(); for (let x of r.GPUs || []) {
    let d = tn('div', '', 'gpu');
    d.append(tn('b', x.Name), tn('div', x.PCI + ' · ' + x.Driver + ' · ' + x.Node, 'muted'), tn('small', x.Temperature || 'Sensores no disponibles', 'muted'));
    g.append(d);
} if (!g.children.length)
    g.textContent = 'No se detectaron nodos de GPU Intel.'; $('compat').textContent = r.Supported ? 'Perfil compatible: Deepin 25 / Arc B580' : 'Modo diagnóstico · instalación automática no habilitada'; $('compat').className = r.Supported ? 'good' : 'warning'; let cards = $('cards'); cards.replaceChildren(); for (let k of ['Mesa', 'Vulkan Loader', 'Compute local', 'Media local']) {
    let d = tn('div', '', 'card');
    d.append(tn('small', k), tn('strong', r.Packages[k] || 'No detectado'));
    cards.append(d);
} let w = $('warnings'); w.replaceChildren(); for (let s of r.Warnings || [])
    w.append(tn('p', s, 'warning')); if (!w.children.length)
    w.textContent = 'No se detectaron problemas de acceso a las GPU.'; let gs = r.GPUs || [], key = gs.map(x => x.PCI).join('|'); if (key !== gpuKey) {
    gpuKey = key;
    let select = $('gpu');
    select.replaceChildren(new Option('Automática', 'auto'));
    for (let x of gs)
        select.add(new Option(x.Name, x.PCI));
} document.querySelectorAll('[data-action]').forEach(b => b.disabled = busy || (['plan', 'install', 'restore-mesa', 'restore-compute', 'restore-media'].includes(b.dataset.action) && !r.Supported)); $('quit').disabled = busy; if (r.Prompt && r.Prompt !== lastPrompt) {
    lastPrompt = r.Prompt;
    $('prompt').textContent = r.Prompt;
    if (!dlg.open)
        dlg.showModal();
    $('yes').disabled = false;
    $('no').disabled = false;
}
else if (!r.Prompt) {
    if (dlg.open)
        dlg.close();
    lastPrompt = '';
} }
async function refresh() { if (ended)
    return; try {
    let r = await fetch('status?window=1');
    if (r.ok)
        update(await r.json());
}
catch (e) {
    $('status').textContent = 'No se pudo comunicar con el ejecutable local.';
} }
async function answer(yes) { $('yes').disabled = true; $('no').disabled = true; try {
    await post('answer', { Yes: yes });
    dlg.close();
}
catch (e) {
    $('prompt').textContent = e.message;
    $('yes').disabled = false;
    $('no').disabled = false;
} }
$('yes').onclick = () => answer(true);
$('no').onclick = () => answer(false);
dlg.oncancel = e => { e.preventDefault(); answer(false); };
$('quit').onclick = async () => { try {
    await post('quit', {});
    ended = true;
    document.body.replaceChildren(tn('main', 'Intel Graphics Manager se ha cerrado. Puedes cerrar esta ventana.'));
    window.close();
}
catch (e) {
    $('status').textContent = e.message;
} };
refresh();
setInterval(refresh, 900);

window.addEventListener('pagehide', event => {
    if (!ended && !event.persisted) fetch('window-closed', {method:'POST', headers:{'Content-Type':'application/json'}, body:'{}', keepalive:true}).catch(() => {});
});
