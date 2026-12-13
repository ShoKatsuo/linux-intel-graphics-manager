'use strict';
const $ = id => document.getElementById(id);
const controls = ['mesa', 'compute', 'media', 'manager', 'clean', 'choice'];
let stage = 0, busy = true, approved = false, lastPrompt = '', ended = false, report = {}, configured = false, restoredStage = false;
let epoch = 0, sending = false, reading = false, planPending = false, updatesPending = false, debounce;
function text(id, value) { $(id).textContent = tr(value || ''); }
function show(id, visible) { $(id).classList.toggle('hidden', !visible); }
function req(Action) {
    return {Action, Choice: $('choice').value, Mode: $('clean').checked ? 'clean' : 'update', Mesa: $('mesa').checked, Compute: $('compute').checked, Media: $('media').checked, InstallManager: $('manager').checked, AcceptTerms: $('terms').checked};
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
    show('reboot', stage === 3);
    show('retryAuth', (stage === 0 || stage === 1) && !report.AdminAuthorized && !busy);
    text('next', stage === 0 ? 'Continuar' : 'Instalar');
    $('next').disabled = busy || !report.AdminAuthorized || ! $('terms').checked || (stage === 1 && !approved);
    for (const id of ['analyze', 'back', 'quit', 'reboot', 'tryHWE', 'keepMesa', 'skipBlocked']) $(id).disabled = busy;
    $('analyze').disabled = busy || !report.AdminAuthorized;
    $('checkVersions').disabled = busy || !report.AdminAuthorized;
    $('refreshIndices').disabled = busy || !report.AdminAuthorized;
    text('quit', stage === 3 ? 'Salir' : 'Cancelar');
    for (const id of controls) $(id).disabled = busy || (!report.Supported && id !== 'manager');
    $('clean').disabled=true; $('clean').checked=false;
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
    debounce = setTimeout(() => { if (stage === 1 && !busy && report.AdminAuthorized) action('plan'); }, 220);
}
for (const id of controls) $(id).onchange = schedulePlan;
function list(id, values) {
    const element = $(id);
    element.replaceChildren();
    for (const value of values) {
        const item = document.createElement('div');
        item.textContent = tr(value);
        element.append(item);
    }
}
function results(id, value) { list(id, Object.entries(value.Results || {}).map(([key, status]) => tr(key) + ' — ' + tr(status))); }
function presentPlan(r) {
    approved = r.AdminAuthorized && !r.Error && !r.SystemChangesRequired;
    const message = friendlyError(r.Error) || (r.SystemChangesRequired ? 'Algunos componentes requieren permisos administrativos. Esta versión todavía no puede instalarlos. Puedes omitirlos y continuar.' : 'Todo listo. Puedes instalar los componentes seleccionados.');
    text('notice', message);
    $('notice').className = approved ? 'good' : 'warn';
    text('plan', [r.Plan, r.Error].filter(Boolean).join('\n') || 'No se ha aprobado ningún cambio.');
    const keep = $('mesa').checked && r.MesaBlocked;
    const skip = Boolean(r.MesaBlocked || r.ComputeBlocked || r.MediaBlocked);
    const alternative = $('mesa').checked && r.AlternativeHWE && $('choice').value !== 'hwe';
    show('tryHWE', alternative);
    show('keepMesa', keep);
    show('skipBlocked', skip);
    show('alternatives', skip || alternative || Boolean(r.RemovalNote));
    show('removal', Boolean(r.RemovalNote));
    text('removalNote', r.RemovalNote);
    list('removalList', (r.RemovalPreview || []).map(x => x.Package + ' — ' + (x.Description || 'Descripción no disponible') + ' (' + x.Version + ')'));
}
function update(r) {
    const justAuthorized = !report.AdminAuthorized && r.AdminAuthorized;
    busy = r.Busy;
    report = r;
    if (!busy && justAuthorized && stage === 1) schedulePlan();
    text('scanTitle', busy && r.LastAction === 'scan' ? 'Comprobando tu equipo' : 'Tu equipo');
    text('distro', r.Distro || 'Detectando distribución…');
    text('family', r.Family);
    text('adminStatus', r.AdminStatus);
    text('protectionStatus', r.ProtectionStatus);
    list('gpus', (r.GPUs || []).map(g => g.Name + ' · ' + g.Driver + ' · ' + g.PCI));
    text('compat', r.Supported ? 'Equipo reconocido para la instalación de controladores.' : 'Diagnóstico disponible. La instalación de controladores aún no está habilitada para este equipo.');
    $('compat').className = r.Supported ? 'good' : 'warn';
    list('warnings', (r.Warnings || []).length ? r.Warnings : [busy && r.LastAction === 'scan' ? 'Analizando dispositivos…' : 'No se detectaron problemas de acceso a las GPU.']);
    const p = r.Packages || {};
    text('inventory', Object.entries(p).map(([key, value]) => key + ': ' + (value || 'No detectado')).join('\n'));
    text('oldmesa', p.Mesa || 'No detectado');
    text('candidate', r.GraphicsTarget || p['Mesa candidato APT'] || 'Por comprobar');
    text('oldcompute', p['Compute sistema'] || 'No instalado en el sistema');
    text('oldmedia', p['Media sistema'] || 'No instalado');
    text('oldmanager', r.Installed ? (r.PackageVersion || 'Instalado') : 'No instalado');
    for (const [id,target] of [['compute','computeTarget'],['media','mediaTarget']]) {
        const row=driverUpdateRows(r).find(item=>item.ID===id);
        text(target,row ? [row.Candidate?row.Candidate+' · '+tr('Candidato del sistema'):'',row.Upstream?'↑ '+row.Upstream+' · '+tr('Publicado por el proyecto'):''].filter(Boolean).join(' / '):'Por comprobar');
    }
    renderDriverUpdates($('driverUpdates'),r);
    if (updatesPending && !busy && ['check-updates','refresh-indices'].includes(r.LastAction) && stage===1) {updatesPending=false;schedulePlan();}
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
        text('finishTitle', r.Error ? 'Instalación finalizada con incidencias' : 'Instalación finalizada');
        text('finishText', friendlyError(r.Error) || 'Revisa el estado de cada componente. Si instalaste Graphics Software, puedes abrirlo desde el menú de aplicaciones.');
        results('results', r);
        page(3);
    }
    if (stage === 3 && !busy && r.LastAction === 'reboot' && r.Error) text('finishText', friendlyError(r.Error));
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
    if (busy || sending || (['plan','install'].includes(name) && !report.AdminAuthorized)) return;
    clearTimeout(debounce);
    epoch++;
    sending = true;
    busy = true;
    if (name === 'plan') { planPending = true; resetPlan(); }
    if (['check-updates','refresh-indices'].includes(name)) {updatesPending=true;resetPlan();}
    buttons();
    try { await post('action', req(name)); }
    catch (error) {
        busy = false;
        planPending = false;
        updatesPending = false;
        text('notice', error.message);
        text('installstatus', error.message);
        if (stage === 3) text('finishText', error.message);
        if (name === 'install' && stage === 2) { text('finishTitle', 'Instalación finalizada con incidencias'); text('finishText', error.message); page(3); }
    } finally { sending = false; buttons(); await refresh(); }
}
$('next').onclick = () => {
    if (!report.AdminAuthorized || busy || !$('terms').checked) return;
    if (stage === 0) { page(1); action('check-updates'); }
    else if (approved) { page(2); action('install'); }
};
$('back').onclick = () => { clearTimeout(debounce); approved = false; page(0); };
$('analyze').onclick = () => action('plan');
$('checkVersions').onclick = () => action('check-updates');
$('refreshIndices').onclick = () => action('refresh-indices');
$('tryHWE').onclick = () => { $('choice').value = 'hwe'; schedulePlan(); };
$('terms').onchange = buttons;
$('skipBlocked').onclick = () => {
    for (const [key, id] of [['MesaBlocked','mesa'],['ComputeBlocked','compute'],['MediaBlocked','media']]) if (report[key]) $(id).checked = false;
    schedulePlan();
};
$('keepMesa').onclick = () => { $('mesa').checked = false; $('choice').value = 'official'; schedulePlan(); };
$('retryAuth').onclick = () => action('authorize');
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
translateStatic();
$('language').onchange = () => {
    setLanguage($('language').value);
    if ('Busy' in report) { lastPrompt = ''; update(report); }
    if (stage === 1 && !busy) schedulePlan();
};
page(0);
refresh();
setInterval(refresh, 800);
