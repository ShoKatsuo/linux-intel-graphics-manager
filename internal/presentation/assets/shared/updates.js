'use strict';
function driverUpdateRows(report) { return (report.Updates || {}).Components || []; }
function hasDriverUpdate(report) { return driverUpdateRows(report).some(row => row.RepositoryStatus === 'newer' || row.UpstreamStatus === 'newer'); }
function updateSummary(report) {
    const rows = driverUpdateRows(report);
    if (!rows.length) return 'Sin comprobación de versiones';
    if (rows.some(row=>row.RepositoryStatus==='newer')) return 'Hay candidatos en los repositorios';
    if (rows.some(row=>row.UpstreamStatus==='newer')) return 'Hay nuevas publicaciones oficiales; analiza su instalación';
    if (!report.Updates.Online) return 'Índices locales consultados';
    if (rows.some(row => row.UpstreamStatus === 'unavailable')) return 'Comprobación parcial';
    return 'Publicaciones consultadas';
}
function renderDriverUpdates(root, report) {
    const data = report.Updates || {};
    const key = JSON.stringify([data, language]);
    if (root.dataset.updateKey === key) return;
    root.dataset.updateKey = key;
    root.replaceChildren();
    const make = (tag, value) => { const n = document.createElement(tag); n.textContent = tr(value); return n; };
    const description = make('p', 'Versiones del sistema y publicaciones originales. Para gráficos y vídeo se busca la versión superior permitida por los índices APT; Mesa se instala como conjunto compatible. La compatibilidad y la recuperación se comprueban antes de instalar.');
    root.append(description);
    if (data.CheckedAt) root.append(make('p', tr('Última consulta local') + ': ' + new Date(data.CheckedAt).toLocaleString()));
    if (data.UpstreamCheckedAt) root.append(make('p', tr('Última consulta en línea') + ': ' + new Date(data.UpstreamCheckedAt).toLocaleString()));
    const wrap = document.createElement('div'); wrap.style.overflowX = 'auto';
    const table = document.createElement('table');
    const head = document.createElement('thead'), heading = document.createElement('tr');
    for (const name of ['Componente', 'Instalado (sistema / aislado)', 'Versión disponible en repositorios', 'Referencia validada', 'Publicado por el proyecto']) heading.append(make('th', name));
    head.append(heading); table.append(head);
    const body = document.createElement('tbody');
    for (const row of data.Components || []) {
        const line = document.createElement('tr');
        const values = [row.Name, [row.Installed ? 'Sistema: '+row.Installed : '', row.Local ? 'Local: '+row.Local : ''].filter(Boolean).join(' · ') || 'No detectado', row.Candidate || 'No disponible', row.Reference || '—', row.Upstream || (data.Online ? 'No disponible' : 'Por comprobar')];
        for (const value of values) line.append(make('td', value));
        if (row.RepositoryStatus === 'newer') line.children[2].append(make('small', ' · Nueva versión en índices'));
        if (row.UpstreamStatus === 'newer') {
            const compute = ['compute','igc','levelzero','gmm'].includes(row.ID);
            const message = row.RepositoryStatus === 'newer' ? ' · Candidato del sistema disponible' : compute ? ' · Analizar conjunto de cómputo oficial' : ' · Requiere un paquete compatible con la distribución';
            line.children[4].append(make('small', message));
        }
        if (row.Source) { line.children[4].title = row.Source; line.children[4].append(make('small', row.Source)); }
        body.append(line);
    }
    table.append(body); wrap.append(table); root.append(wrap);
}
