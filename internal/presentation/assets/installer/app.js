'use strict';
const $ = x => document.getElementById(x);
let stage = 0, busy = true, approved = false, last = '', ended = false, report = {}, configured = false;
function text(id, v) { $(id).textContent = v || ''; }
function show(id, v) { $(id).classList.toggle('hidden', !v); }
function req(Action) { return { Action, Choice: $('choice').value, Mode: $('clean').checked ? 'clean' : 'update', Mesa: $('mesa').checked, Compute: $('compute').checked, Media: $('media').checked, InstallManager: $('manager').checked }; }
async function post(p, d) { let r = await fetch(p, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(d) }); if (!r.ok)
    throw Error(await r.text()); }
function page(p) { stage = p; for (let i = 0; i < 4; i++) {
    show('p' + i, i === p);
    $('n' + i).className = i === p ? 'active' : i < p ? 'done' : '';
} buttons(); }
function buttons() { show('back', stage === 1); show('analyze', stage === 1); show('next', stage === 0 || stage === 1); show('reboot', stage === 3 && !report.Error && report.Supported); $('next').textContent = stage === 0 ? 'Continuar' : 'Instalar'; $('next').disabled = busy || (stage === 1 && !approved); $('analyze').disabled = busy; $('back').disabled = busy; $('quit').disabled = busy; $('quit').textContent = stage === 3 ? 'Finalizar' : 'Cancelar'; $('reboot').disabled = busy; for (let id of ['mesa', 'compute', 'media', 'manager', 'clean', 'choice'])
    $(id).disabled = busy || (!report.Supported && id !== 'manager'); }
function invalidate() { approved = false; text('notice', 'Pulsa Analizar selección antes de instalar.'); text('plan', ''); buttons(); }
for (let id of ['mesa', 'compute', 'media', 'manager', 'clean', 'choice'])
    $(id).onchange = invalidate;
function list(id, values) { const e = $(id); e.replaceChildren(); for (const v of values) {
    let d = document.createElement('div');
    d.textContent = v;
    e.append(d);
} }
function results(id, r) { list(id, Object.entries(r.Results || {}).map(([k, v]) => k + ' — ' + v)); }
function update(r) {
    let was = busy;
    busy = r.Busy;
    report = r;
    text('distro', r.Distro || 'Detectando distribución…');
    text('family', r.Family);
    list('gpus', (r.GPUs || []).map(g => g.Name + ' · ' + g.Driver + ' · ' + g.PCI));
    text('compat', r.Supported ? 'Perfil de análisis y controladores locales: Deepin 25 / Arc B580' : 'Diagnóstico disponible; instalación de controladores todavía no habilitada para este perfil.');
    $('compat').className = r.Supported ? 'good' : 'warn';
    list('warnings', (r.Warnings || []).length ? r.Warnings : ['No se detectaron aplicaciones o bibliotecas gráficas de 32 bits en la consulta.']);
    let p = r.Packages || {};
    text('inventory', Object.entries(p).map(([k, v]) => k + ': ' + (v || 'No detectado')).join('\n'));
    text('oldmesa', p.Mesa || 'No detectado');
    text('candidate', 'Candidato APT: ' + (p['Mesa candidato APT'] || '—'));
    text('oldcompute', p['Compute local'] || '—');
    text('oldmedia', p['Media local'] || '—');
    text('oldmanager', r.Installed ? 'Presente' : 'No instalado');
    if (!configured && !busy) {
        configured = true;
        if (!r.Supported)
            for (let id of ['mesa', 'compute', 'media'])
                $(id).checked = false;
    }
    text('installstatus', r.Status);
    text('log', r.Log);
    $('log').scrollTop = $('log').scrollHeight;
    text('finalLog', r.Log);
    results('runningresults', r);
    if (was && !busy && r.LastAction === 'plan' && stage === 1) {
        approved = !r.Error && !r.SystemChangesRequired;
        text('notice', r.Error || (r.SystemChangesRequired ? 'El plan requiere cambios del sistema. En esta versión están bloqueados; puedes desmarcar los componentes afectados y volver a analizar.' : 'Análisis previo completado. Revisa el plan y continúa si estás de acuerdo.'));
        text('plan', r.Plan || 'Sin cambios detectados.');
    }
    if (!busy && r.LastAction === 'install' && stage === 2) {
        text('finishTitle', r.Error ? 'Instalación detenida' : 'Instalación finalizada');
        text('finishText', r.Error || 'Revisa el estado de cada componente. Graphics Manager se abre desde el menú de aplicaciones si fue instalado.');
        results('results', r);
        page(3);
    }
    if (r.Prompt && r.Prompt !== last) {
        last = r.Prompt;
        text('prompt', r.Prompt);
        $('dlg').showModal();
        $('yes').disabled = false;
        $('no').disabled = false;
    }
    else if (!r.Prompt) {
        last = '';
        if ($('dlg').open)
            $('dlg').close();
    }
    buttons();
}
async function refresh() { if (ended)
    return; try {
    let r = await fetch('status');
    if (r.ok)
        update(await r.json());
}
catch (e) {
    text('notice', e.message);
} }
async function action(a) { try {
    busy = true;
    buttons();
    await post('action', req(a));
    await refresh();
}
catch (e) {
    busy = false;
    text('notice', e.message);
    text('installstatus', e.message);
    buttons();
} }
$('next').onclick = () => { if (stage === 0) {
    page(1);
    invalidate();
}
else if (approved) {
    page(2);
    action('install');
} };
$('back').onclick = () => page(0);
$('analyze').onclick = () => { approved = false; action('plan'); };
$('reboot').onclick = () => action('reboot');
$('quit').onclick = async () => { try {
    await post('quit', {});
    ended = true;
    document.body.textContent = 'Asistente cerrado. Puedes cerrar esta ventana.';
    window.close();
}
catch (e) {
    text('notice', e.message);
} };
async function answer(Yes) { $('yes').disabled = true; $('no').disabled = true; try {
    await post('answer', { Yes });
    $('dlg').close();
}
catch (e) {
    text('prompt', e.message);
} }
$('yes').onclick = () => answer(true);
$('no').onclick = () => answer(false);
$('dlg').oncancel = e => { e.preventDefault(); answer(false); };
page(0);
refresh();
setInterval(refresh, 800);
