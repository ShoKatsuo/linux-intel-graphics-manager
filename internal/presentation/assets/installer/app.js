'use strict';
const $ = id => document.getElementById(id);
const controls = ['mesa', 'compute', 'media', 'manager', 'clean', 'choice'];
let stage = 0, busy = true, approved = false, lastPrompt = '', ended = false, report = {}, configured = false, restoredStage = false;
let epoch = 0, sending = false, reading = false, planPending = false, debounce;
function text(id, value) { $(id).textContent = value || ''; }
function show(id, visible) { $(id).classList.toggle('hidden', !visible); }
function req(Action) {
    return {Action, Choice: $('choice').value, Mode: $('clean').checked ? 'clean' : 'update', Mesa: $('mesa').checked, Compute: $('compute').checked, Media: $('media').checked, InstallManager: $('manager').checked};
}
async function post(path, data) {
    const response = await fetch(path, {method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify(data)});
    if (!response.ok) throw Error(await response.text());
}
function page(next) {
    stage = next;
    for (let i = 0; i < 4; i++) {
        show('p' + i, i === next);
        $('n' + i).className = i === next ? 'active' : i < next ? 'done' : '';
    }
    document.querySelector('article').scrollTop = 0;
    buttons();
}
function buttons() {
    show('back', stage === 1);
    show('analyze', stage === 1);
    show('next', stage === 0 || stage === 1);
    show('reboot', stage === 3 && !report.Error && report.Supported);
    text('next', stage === 0 ? 'Continuar' : 'Instalar');
    $('next').disabled = busy || (stage === 1 && !approved);
    for (const id of ['analyze', 'back', 'quit', 'reboot', 'tryHWE', 'keepMesa']) $(id).disabled = busy;
    text('quit', stage === 3 ? 'Finalizar' : 'Cancelar');
    for (const id of controls) $(id).disabled = busy || (!report.Supported && id !== 'manager');
}
function resetPlan() {
    approved = false;
    show('alternatives', false);
    text('notice', 'Comprobando la selección…');
    $('notice').className = 'muted';
    text('plan', '');
    buttons();
}
function schedulePlan() {
    clearTimeout(debounce);
    resetPlan();
    debounce = setTimeout(() => { if (stage === 1 && !busy) action('plan'); }, 220);
}
for (const id of controls) $(id).onchange = schedulePlan;
function list(id, values) {
    const element = $(id);
    element.replaceChildren();
    for (const value of values) {
        const item = document.createElement('div');
        item.textContent = value;
        element.append(item);
    }
}
function results(id, value) { list(id, Object.entries(value.Results || {}).map(([key, status]) => key + ' — ' + status)); }
function presentPlan(r) {
    approved = !r.Error && !r.SystemChangesRequired;
    const message = r.Error || (r.SystemChangesRequired ? 'Se necesitan cambios en los controladores o dependencias del sistema. Esta versión permite comprobarlos, pero aún no aplicarlos.' : 'Todo listo. Puedes instalar los componentes seleccionados.');
    text('notice', message);
    $('notice').className = approved ? 'good' : 'warn';
    text('plan', r.Plan || 'No se ha aprobado ningún cambio.');
    const keep = $('mesa').checked && !approved;
    const alternative = $('mesa').checked && r.AlternativeHWE && $('choice').value !== 'hwe';
    show('tryHWE', alternative);
    show('keepMesa', keep);
    show('alternatives', keep || alternative || Boolean(r.RemovalNote));
    show('removal', Boolean(r.RemovalNote));
    text('removalNote', r.RemovalNote);
    list('removalList', (r.RemovalPreview || []).map(x => x.Package + ' — ' + (x.Description || 'Descripción no disponible') + ' (' + x.Version + ')'));
}
function update(r) {
    busy = r.Busy;
    report = r;
    text('scanTitle', busy && r.LastAction === 'scan' ? 'Comprobando tu equipo' : 'Tu equipo');
    text('distro', r.Distro || 'Detectando distribución…');
    text('family', r.Family);
    list('gpus', (r.GPUs || []).map(g => g.Name + ' · ' + g.Driver + ' · ' + g.PCI));
    text('compat', r.Supported ? 'Equipo reconocido para la instalación de controladores locales.' : 'Diagnóstico disponible. La instalación de controladores aún no está habilitada para este equipo.');
    $('compat').className = r.Supported ? 'good' : 'warn';
    list('warnings', (r.Warnings || []).length ? r.Warnings : [busy && r.LastAction === 'scan' ? 'Analizando dispositivos…' : 'No se detectaron problemas de acceso a las GPU.']);
    const p = r.Packages || {};
    text('inventory', Object.entries(p).map(([key, value]) => key + ': ' + (value || 'No detectado')).join('\n'));
    text('oldmesa', p.Mesa || 'No detectado');
    text('candidate', r.GraphicsTarget || p['Mesa candidato APT'] || 'Por comprobar');
    text('oldcompute', p['Compute local'] || '—');
    text('oldmedia', p['Media local'] || '—');
    text('oldmanager', r.Installed ? 'Instalado' : 'No instalado');
    if (!restoredStage && r.LastAction === 'install') { restoredStage = true; if (!configured && stage === 0) page(2); }
    if (!configured && !busy) {
        configured = true;
        if (!r.Supported) for (const id of ['mesa', 'compute', 'media']) $(id).checked = false;
    }
    text('installstatus', r.Status);
    text('log', r.Log);
    $('log').scrollTop = $('log').scrollHeight;
    text('finalLog', r.Log);
    results('runningresults', r);
    if (planPending && !busy && r.LastAction === 'plan' && stage === 1) {
        planPending = false;
        presentPlan(r);
    }
    if (!busy && r.LastAction === 'install' && stage === 2) {
        text('finishTitle', r.Error ? 'Instalación detenida' : 'Instalación finalizada');
        text('finishText', r.Error || 'Revisa el estado de cada componente. Si instalaste Graphics Manager, puedes abrirlo desde el menú de aplicaciones.');
        results('results', r);
        page(3);
    }
    if (r.Prompt && r.Prompt !== lastPrompt) {
        lastPrompt = r.Prompt;
        text('prompt', r.Prompt);
        if (!$('dlg').open) $('dlg').showModal();
        $('yes').disabled = false;
        $('no').disabled = false;
    } else if (!r.Prompt) {
        lastPrompt = '';
        if ($('dlg').open) $('dlg').close();
    }
    buttons();
}
async function refresh() {
    if (ended || sending || reading) return;
    reading = true;
    const current = epoch;
    try {
        const response = await fetch('status?window=1', {cache: 'no-store'});
        if (!response.ok) throw Error('No se pudo consultar el estado.');
        const value = await response.json();
        if (current === epoch && !sending) update(value);
    } catch (error) {
        if (current === epoch && !ended) text('notice', error.message);
    } finally { reading = false; }
}
async function action(name) {
    if (busy || sending) return;
    clearTimeout(debounce);
    epoch++;
    sending = true;
    busy = true;
    if (name === 'plan') { planPending = true; resetPlan(); }
    buttons();
    try { await post('action', req(name)); }
    catch (error) {
        busy = false;
        planPending = false;
        text('notice', error.message);
        text('installstatus', error.message);
    } finally { sending = false; buttons(); await refresh(); }
}
$('next').onclick = () => {
    if (stage === 0) { page(1); schedulePlan(); }
    else if (approved) { page(2); action('install'); }
};
$('back').onclick = () => { clearTimeout(debounce); approved = false; page(0); };
$('analyze').onclick = () => action('plan');
$('tryHWE').onclick = () => { $('choice').value = 'hwe'; schedulePlan(); };
$('keepMesa').onclick = () => { $('mesa').checked = false; $('choice').value = 'official'; schedulePlan(); };
$('reboot').onclick = () => action('reboot');
$('quit').onclick = async () => {
    try { await post('quit', {}); ended = true; window.close(); }
    catch (error) { text('notice', error.message); }
};
async function answer(Yes) {
    $('yes').disabled = true;
    $('no').disabled = true;
    try { await post('answer', {Yes}); $('dlg').close(); }
    catch (error) { text('prompt', error.message); $('yes').disabled = false; $('no').disabled = false; }
}
$('yes').onclick = () => answer(true);
$('no').onclick = () => answer(false);
$('dlg').oncancel = event => { event.preventDefault(); answer(false); };
window.addEventListener('pagehide', event => {
    if (!ended && !event.persisted) fetch('window-closed', {method:'POST', headers:{'Content-Type':'application/json'}, body:'{}', keepalive:true}).catch(() => {});
});
page(0);
refresh();
setInterval(refresh, 800);
