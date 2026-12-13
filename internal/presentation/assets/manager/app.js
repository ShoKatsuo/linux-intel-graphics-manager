'use strict';

const $ = id => document.getElementById(id);
const $$ = s => Array.from(document.querySelectorAll(s));

let busy = false;
let lastPrompt = '';
let ended = false;

const dlg = $('confirm');

const state = {
  route: 'home',
  settingsTab: 'system',
  report: null,
  metrics: [
    ['FPS mostrados', '0,0 FPS', 'Promedio'],
    ['FPS mostrados', '0,0 FPS', 'Percentil 99'],
    ['Utilización de la GPU', '4 %', 'Promedio'],
    ['Frecuencia de la GPU', '300 MHz', 'Promedio'],
    ['Voltaje de la GPU', '0,217 V', 'Promedio'],
    ['Potencia de la GPU', '3 W', 'Promedio'],
    ['VRAM usada', '0,9 GB', 'Promedio'],
    ['Uso de la CPU', '4 %', 'Promedio'],
    ['Cálculo/renderizado', '2 %', 'Promedio']
  ]
};

function page(p) {
  state.route = p;
  $$('.page').forEach(x => x.classList.toggle('hidden', x.id !== p));
  $$('.nav-item').forEach(x => x.classList.toggle('active', x.dataset.page === p));
}

function settingsTab(tab) {
  state.settingsTab = tab;
  $$('.settings-tab').forEach(x => x.classList.toggle('active', x.dataset.settingsTab === tab));
  $$('.settings-panel').forEach(x => x.classList.toggle('hidden', x.id !== 'settings-' + tab));
}

$$('[data-page]').forEach(b => {
  b.onclick = () => page(b.dataset.page);
});

$$('.settings-tab').forEach(b => {
  b.onclick = () => settingsTab(b.dataset.settingsTab);
});

$$('[data-toggle]').forEach(b => {
  b.onclick = () => {
    const box = $(b.dataset.toggle);
    box.classList.toggle('hidden');
    b.classList.toggle('open');
  };
});

$$('[data-modal]').forEach(b => {
  b.onclick = () => $(b.dataset.modal).showModal();
});

$$('[data-close]').forEach(b => {
  b.onclick = () => $(b.dataset.close).close();
});

$$('.modal').forEach(m => {
  m.addEventListener('cancel', e => e.preventDefault());
});

async function post(path, data) {
  const r = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data)
  });
  if (!r.ok) {
    throw Error(await r.text());
  }
}

function req(action) {
  return {
    Action: action,
    Choice: 'official',
    Mode: 'update',
    Mesa: false,
    Compute: false,
    Media: false,
    InstallManager: false,
    Profile: 'system',
    App: '',
    GPU: 'auto'
  };
}

$$('[data-action]').forEach(b => {
  b.onclick = async () => {
    const action = b.dataset.action;
    if (action === 'open-text-scale') {
      window.open('settings://personalization/font', '_blank');
      return;
    }
    if (busy) return;
    try {
      await post('action', req(action));
      busy = true;
      await refresh();
    } catch (e) {
      $('status').textContent = e.message;
    }
  };
});

function updateMetricGrid() {
  const grid = $('metricGrid');
  grid.replaceChildren();
  state.metrics.forEach(m => {
    const box = document.createElement('div');
    box.className = 'metric card';
    box.innerHTML =
      '<div class="metric-title">' + m[0] + '</div>' +
      '<div class="metric-value">' + m[1] + '</div>' +
      '<small>' + m[2] + '</small>' +
      '<div class="graph"></div>';
    grid.append(box);
  });
}

function kv(container, pairs) {
  container.replaceChildren();
  pairs.forEach(([k, v]) => {
    const row = document.createElement('div');
    row.className = 'kv-row';
    row.innerHTML = '<span>' + k + '</span><strong>' + v + '</strong>';
    container.append(row);
  });
}

function applyReport(r) {
  state.report = r;
  busy = r.Busy;
  $('status').textContent = r.Status || 'Listo';
  $('progress').classList.toggle('busy', busy);
  $('log').textContent = r.Log || 'Sin actividad';
  $('log').scrollTop = $('log').scrollHeight;

  $('heroTime').textContent = 'Última comprobación: ' + new Date().toLocaleString();
  $('heroState').textContent = r.Error ? 'Revisión requerida' : 'Actualizado';

  const gpus = r.GPUs || [];
  const gpu = gpus[0] || {};

  $('gpuName').textContent = gpu.Name || 'Intel® Graphics';
  $('perfGpuName').textContent = gpu.Name || 'Intel® Graphics';
  $('gpuSub').textContent = (gpu.Node ? gpu.Node : 'No disponible') + '   |   ' + (gpu.Driver ? gpu.Driver : 'No disponible');

  const cards = $('homeCards');
  cards.replaceChildren();

  const gpuCard = document.createElement('button');
  gpuCard.className = 'card home-device';
  gpuCard.innerHTML =
    '<div class="device-head">' +
      '<div>' +
        '<div class="kicker">GPU</div>' +
        '<div class="device-title">' + $('gpuName').textContent + '</div>' +
        '<div class="device-sub">16 GB Compartido | Integrados</div>' +
      '</div>' +
      '<div class="logo-box purple">intel<br>GRAPHICS</div>' +
    '</div>' +
    '<div class="sub-card">' +
      '<span>Controlador</span>' +
      '<strong>' + (((r.Packages || {})['Mesa']) || 'No detectado') + '</strong>' +
      '<span class="success-dot"></span><span>Actualizado</span>' +
    '</div>';
  gpuCard.onclick = () => {
    page('settings');
    settingsTab('system');
    if ($('gpuHardware').classList.contains('hidden')) {
      document.querySelector('[data-toggle="gpuHardware"]').click();
    }
  };

  const cpuCard = document.createElement('button');
  cpuCard.className = 'card home-device';
  cpuCard.innerHTML =
    '<div class="device-head">' +
      '<div>' +
        '<div class="kicker">CPU</div>' +
        '<div class="device-title">' + $('cpuName').textContent + '</div>' +
        '<div class="device-sub">No disponible</div>' +
      '</div>' +
      '<div class="logo-box blue">intel<br>PROCESSOR</div>' +
    '</div>';
  cpuCard.onclick = () => {
    page('settings');
    settingsTab('system');
    if ($('cpuDetails').classList.contains('hidden')) {
      document.querySelector('[data-toggle="cpuDetails"]').click();
    }
  };

  cards.append(gpuCard, cpuCard);

  kv($('gpuHardwareData'), [
    ['Nombre del producto', gpu.Name || 'No disponible'],
    ['Tipo de gráficos', 'Integrados'],
    ['Xe-Cores', 'No disponible'],
    ['Reloj de gráficos', 'No disponible'],
    ['Identificación del proveedor', '8086'],
    ['ID del dispositivo', gpu.PCI || 'No disponible'],
    ['Revisión', 'No disponible'],
    ['ID de subsistema', 'No disponible'],
    ['ID de fabricante de subsistema', 'No disponible'],
    ['Memoria de vídeo utilizable', 'No disponible']
  ]);

  kv($('gpuSoftwareData'), [
    ['Versión de Intel® Graphics Software', 'Comunitaria'],
    ['Versión de controlador de gráficos', ((r.Packages || {})['Mesa']) || 'No detectado'],
    ['Versión de API D3D', 'No disponible en Linux'],
    ['Versión del modelo de sombreador', 'No disponible en Linux'],
    ['Versión de la API Vulkan®', ((r.Packages || {})['Vulkan Loader']) || 'No detectado'],
    ['Versión de la API de OpenGL®', 'No disponible'],
    ['Versión de la API de OpenCL™', ((r.Packages || {})['Compute local']) || 'No detectado']
  ]);

  const hc = navigator.hardwareConcurrency || 'No disponible';
  $('cpuName').textContent = 'Procesador del sistema';
  $('cpuSub').textContent = hc + ' hilos disponibles';

  kv($('cpuDetailsData'), [
    ['Nombre del producto', 'No disponible'],
    ['Velocidad del procesador', 'No disponible'],
    ['Núcleos', 'No disponible'],
    ['Hilos', String(hc)],
    ['RAM del sistema', 'No disponible'],
    ['Velocidad de RAM del sistema', 'No disponible'],
    ['Tipo de RAM del sistema', 'No disponible']
  ]);

  if (navigator.getBattery) {
    navigator.getBattery().then(b => {
      $('batteryState').textContent = b.charging ? 'Enchufado' : 'En batería';
      $('batteryPercent').textContent = Math.round(b.level * 100) + '%';
    }).catch(() => {});
  }

  if (r.Prompt && r.Prompt !== lastPrompt) {
    lastPrompt = r.Prompt;
    $('prompt').textContent = r.Prompt;
    if (!dlg.open) dlg.showModal();
    $('yes').disabled = false;
    $('no').disabled = false;
  } else if (!r.Prompt) {
    if (dlg.open) dlg.close();
    lastPrompt = '';
  }
}

async function refresh() {
  if (ended) return;
  try {
    const r = await fetch('status');
    if (r.ok) {
      applyReport(await r.json());
    }
  } catch (e) {
    $('status').textContent = 'No se pudo comunicar con el ejecutable local.';
  }
}

async function answer(yes) {
  $('yes').disabled = true;
  $('no').disabled = true;
  try {
    await post('answer', { Yes: yes });
    dlg.close();
  } catch (e) {
    $('prompt').textContent = e.message;
    $('yes').disabled = false;
    $('no').disabled = false;
  }
}

$('yes').onclick = () => answer(true);
$('no').onclick = () => answer(false);
dlg.oncancel = e => {
  e.preventDefault();
  answer(false);
};

$('quit').onclick = async () => {
  try {
    await post('quit', {});
    ended = true;
    document.body.innerHTML = '<main class="content" style="padding:32px">Intel Graphics Software se ha cerrado. Puedes cerrar esta ventana.</main>';
    window.close();
  } catch (e) {
    $('status').textContent = e.message;
  }
};

updateMetricGrid();
page('home');
settingsTab('system');
refresh();
setInterval(refresh, 900);
