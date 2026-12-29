'use strict';
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const elements = new Map();
function element(id) {
    if (!elements.has(id)) {
        const classes = new Set();
        elements.set(id, {checked:false, disabled:false, textContent:'', classList:{toggle(k,v){if(v)classes.add(k);else classes.delete(k);},contains(k){return classes.has(k);}}});
    }
    return elements.get(id);
}
const source = fs.readFileSync('internal/presentation/assets/installer/app.js','utf8');
// Exclude browser initialization only; exercise the actual navigation and summary logic.
const end = source.indexOf('window.addEventListener(');
assert.ok(end > 0);
vm.runInNewContext(source.slice(0,end)+`
    for (const phase of ['restart-open','restart-close','unknown','protected','writable']) {
        report = {AdminAuthorized:true,Maintenance:{Phase:phase}};
        busy=false; approved=true; $('terms').checked=true; $('manager').checked=true;
        $('mesa').checked=false; $('compute').checked=false; $('media').checked=false;
        stage=0; buttons(); assert.equal($('next').disabled,false,phase);
        stage=1; buttons(); assert.equal($('next').disabled,false,phase);
        assert.equal($('analyze').disabled,false,phase);
        $('mesa').checked=true; buttons();
        assert.equal($('next').disabled,['restart-open','restart-close','unknown'].includes(phase),phase);
        $('mesa').checked=false;
        stage=3; report.Results={'Graphics Software':'Completado (consulta los detalles)'};
        buttons(); assert.equal($('reboot').classList.contains('hidden'),true,phase);
        assert.equal(finishSummary(report)[0],'Graphics Software actualizado');
        assert.equal(driverMaintenanceRequested(report),false);
        report.Results={'Graphics Software':'Detenido: package lock held'};report.Error='package lock held';
        buttons(); assert.equal($('reboot').classList.contains('hidden'),true,phase);
        assert.equal(finishSummary(report)[0],'Instalación incompleta');
        assert.equal($('reviewFinish').classList.contains('hidden'),false);
        delete report.Error;
        report.Results={'Intel Media Driver':'Conservado: reinicio necesario para continuar'};
        assert.equal(driverMaintenanceRequested(report),true);
        buttons(); assert.equal($('reboot').classList.contains('hidden'),!pendingMaintenance(phase),phase);
    }
`,{document:{getElementById:element},tr:v=>v,assert});
console.log('Installer maintenance navigation and result checks passed.');
