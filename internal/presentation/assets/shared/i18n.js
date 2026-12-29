'use strict';
const translations = new Map([
    ["Estado y actualizaciones", "Status and updates"],
    ["Comprueba tu equipo o actualiza los controladores. El instalador se encarga de la integración compatible.", "Check your system or update drivers. The installer handles supported integration."],
    ["Arranque de prueba", "Trial boot"],
    ["Revisar arranque de prueba", "Review trial boot"],
    ["Si el escritorio y tus aplicaciones funcionan, confirma este arranque.", "If your desktop and applications work, confirm this boot."],
    ["Reinicia una vez para probar el nuevo controlador. El anterior se conserva para recuperación.", "Restart once to test the new driver. The previous driver is retained for recovery."],
    ["Confirma que el escritorio funciona para conservar el nuevo controlador.", "Confirm that the desktop works to keep the new driver."],
    ["Reinicia una vez para probar el nuevo controlador.", "Restart once to test the new driver."],
    ["Opciones avanzadas", "Advanced options"],
    ["Diagnóstico, recuperación y ajustes opcionales.", "Diagnostics, recovery and optional settings."],
    ["Consulta local de VRAM; no se envían datos.", "Local VRAM measurement; no data is sent."],
    ["Recuperación y activación manual para casos excepcionales.", "Recovery and manual activation for exceptional cases."],
    ["Agregar perfil +", "Add profile +"],
    ["Buscar juegos/aplicaciones", "Search games/applications"],
    ["Encontrar un perfil", "Find a profile"],
    ["Todos los perfiles", "All profiles"],
    ["Alfabéticamente", "Alphabetically"],
    ["Alfabéticamente inverso", "Reverse alphabetical"],
    ["Guardar perfil", "Save profile"],
    ["Eliminar perfil", "Delete profile"],
    ["Entrega de fotogramas", "Frame delivery"],
    ["Sincronización de fotograma", "Frame synchronization"],
    ["Elección de aplicación", "Application choice"],
    ["VSync activado", "VSync on"],
    ["Rango de cuantificación", "Quantization range"],
    ["Profundidad de color", "Color depth"],
    ["Formato de color", "Color format"],
    ["Ahorro de energía", "Power saving"],
    ["Información de pantalla", "Display information"],
    ["Vista previa en tiempo real", "Real-time preview"],
    ["Perfil de vídeo", "Video profile"],
    ["Predeterminado", "Default"],
    ["Aclarar", "Brighten"],
    ["Oscurecer", "Darken"],
    ["Personalizado", "Custom"],
    ["Previsualización local.", "Local preview."],
    ["Analizar equipo", "Scan system"],
    ["Gráficos 3D", "3D graphics"],
    ["Comprobar VA-API", "Check VA-API"],
    ["Prueba de vídeo real", "Video encode/decode test"],
    ["Cerrar resultado", "Close result"],
    ["Prueba en curso", "Test running"],
    ["Prueba no completada. Consulta los detalles.", "Test did not complete. See details."],
    ["Operación finalizada. Revisa los detalles si necesitas más información.", "Operation finished. See details for more information."],
    ["VRAM física (especificación)", "Physical VRAM (specification)"],
    ["VRAM usada (estimación)", "Used VRAM (estimate)"],
    ["VRAM disponible (estimación)", "Available VRAM (estimate)"],
    ["Xe-Cores (especificación)", "Xe-cores (specification)"],
    ["Vulkan Loader (paquete)", "Vulkan Loader (package)"],
    ["No verificado", "Not verified"],
    ["Gestionado por el sistema", "Managed by the system"],
    ["Conector", "Connector"],
    ["Resolución", "Resolution"],
    ["Interna", "Internal"],
    ["Externa", "External"],
    ["No detectada mediante XRandR", "Not detected through XRandR"],

    ["Sin comprobación de versiones", "Versions not checked"],
    ["Hay versiones más recientes", "Newer versions found"],
    ["Índices locales consultados", "Local package indices checked"],
    ["Comprobación parcial", "Partial check"],
    ["Publicaciones consultadas", "Upstream releases checked"],
    ["APT: índices locales; no garantiza compatibilidad. Las versiones publicadas externamente no son versiones aprobadas para instalar.", "APT: local indices; compatibility is not guaranteed. Upstream releases are not approved installation targets."],
    ["Última consulta", "Last check"],
    ["Última consulta local", "Last local check"],
    ["Última consulta en línea", "Last online check"],
    ["Instalado (APT / local)", "Installed (APT / local)"],
    ["Candidato APT", "APT candidate"],
    ["Referencia validada", "Validated reference"],
    ["Publicado por el proyecto", "Upstream release"],
    [" · Nueva versión en índices", " · New version in indices"],
    [" · Requiere validación", " · Requires validation"],
    ["Requiere validación", "Requires validation"],
    ["Versiones de controladores", "Driver versions"],
    ["Comprobar versiones publicadas", "Check upstream releases"],
    ["Graphics Software (verificar acceso)", "Graphics Software (verify launcher)"],
    ["Mostrar avisos cuando se detecten nuevas versiones.", "Show notifications when newer versions are found."],
    ["Bienvenido/a a", "Welcome to"],
    ["Opciones de actualización", "Update options"],
    ["El instalador comprueba versiones, compatibilidad y permisos antes de aplicar cambios.", "The installer checks versions, compatibility and permissions before applying changes."],
    ["Abrir instalador", "Open installer"],
    ["Preferencias", "Preferences"],
    ["Asistencia", "Support"],
    ["Acerca de", "About"],
    ["Procesador", "Processor"],
    ["Información detallada", "Detailed information"],
    ["Batería y energía", "Battery and power"],
    ["Restablecer", "Reset"],
    ["Restablecer configuración", "Reset settings"],
    ["Diagnóstico", "Diagnostics"],
    ["Volver a analizar", "Scan again"],
    ["No se envían diagnósticos automáticamente.", "Diagnostic reports are not sent automatically."],
    ["Código propio: Apache-2.0. Componentes principales: Intel, Mesa y Vulkan. Los demás proyectos y sus contribuciones se detallan en los avisos y el inventario de dependencias.", "Original code: Apache-2.0. Main components: Intel, Mesa and Vulkan. Other projects and contributions are detailed in the notices and dependency inventory."],
    ["Inventario local comprobado", "Local inventory checked"],
    ["Última comprobación local", "Last local check"],
    ["Información de hardware", "Hardware information"],
    ["Información de software", "Software information"],
    ["Nodo DRM", "DRM node"],
    ["Controlador del kernel", "Kernel driver"],
    ["Interconexión PCIe (nodo)", "PCIe link (node)"],
    ["Sensores", "Sensors"],
    ["Hilos", "Threads"],
    ["Nombre del producto", "Product name"],
    ["Núcleos detectados", "Detected cores"],
    ["Caché informada por CPU", "CPU-reported cache"],
    ["RAM visible para Linux", "RAM visible to Linux"],
    ["¿Restablecer el idioma y el tema?", "Reset language and theme?"],

    ['Este no es el instalador oficial de Intel. Es una edición comunitaria para componentes gráficos Intel, Mesa y Vulkan. Revisa los riesgos y las licencias antes de continuar.', 'This is not the official Intel installer. It is a community edition for Intel, Mesa and Vulkan graphics components. Review the risks and licenses before continuing.'],
    ['He leído las condiciones, conozco los riesgos y deseo continuar voluntariamente.', 'I have read the conditions, understand the risks and voluntarily wish to continue.'],
    ["Salir", "Exit"], ["Instalación finalizada con incidencias", "Installation finished with issues"], ["Solicitar autorización", "Request authorization"], ["Deepin Solid: se conserva la protección del sistema.", "Deepin Solid: system protection is retained."], ["Autenticación administrativa completada. Las operaciones privilegiadas requieren su propia autorización.", "Administrator authentication complete. Privileged operations require separate authorization."], ["Autenticación cancelada o no disponible. Puedes continuar con operaciones locales.", "Authentication cancelled or unavailable. You can continue with local operations."], ["Autorización administrativa no disponible. Puedes continuar con operaciones locales.", "Administrator authorization is unavailable. You can continue with local operations."], ["Omitido: instalación anterior conservada", "Skipped: previous installation retained"],
    ['Idioma', 'Language'], ['Automático', 'Automatic'],
    ['01 · Preinstalación', '01 · Pre-installation'], ['02 · Configuración', '02 · Setup'],
    ['03 · Instalación', '03 · Installation'], ['04 · Finalización', '04 · Finish'],
    ['Comprobando tu equipo', 'Checking your computer'], ['Tu equipo', 'Your computer'],
    ['El análisis identifica el sistema, las GPU y posibles conflictos antes de modificar controladores.', 'The scan identifies your system, graphics devices and possible conflicts before changing drivers.'],
    ['Detectando distribución…', 'Detecting Linux distribution…'], ['Compatibilidad', 'Compatibility'],
    ['La compatibilidad de la actualización se comprobará automáticamente en el siguiente paso.', 'Update compatibility will be checked automatically in the next step.'],
    ['Términos y condiciones', 'Terms and conditions'],
    ['Este asistente es independiente de Intel. Se distribuye bajo Apache-2.0, sin garantías, en la medida permitida por la ley. Los controladores y dependencias de terceros conservan sus propias licencias. El asistente puede modificar componentes seleccionados y requerir reinicio; guarda tu trabajo. No sustituye el soporte del fabricante y no elimina tus derechos legales. No se recopila telemetría.', 'This assistant is independent of Intel. It is distributed under Apache-2.0, without warranties to the extent permitted by law. Third-party drivers and dependencies retain their own licenses. The assistant may modify selected components and require a restart; save your work. It does not replace manufacturer support or waive your legal rights. No telemetry is collected.'],
    ['He leído y acepto continuar con estas condiciones.', 'I have read these terms and agree to proceed.'],
    ['Detalles del equipo', 'Computer details'], ['Configurar la instalación', 'Configure installation'],
    ['Selecciona lo que quieres instalar. Comprobaremos automáticamente si los cambios son compatibles.', 'Choose the components to install. We will automatically check compatibility.'],
    ['Componente', 'Component'], ['Instalado', 'Installed'], ['Versión disponible / referencia', 'Available / reference version'],
    ['Graphics Driver (Mesa / Vulkan)', 'Graphics Driver (Mesa / Vulkan)'], ['Intel Compute Runtime', 'Intel Compute Runtime'], ['Intel Media Driver', 'Intel Media Driver'],
    ['Realizar instalación limpia local', 'Perform a local clean installation'],
    ['Reinstala los controladores locales seleccionados y conserva una copia de recuperación. Mesa solo se comprueba para actualización; su reinstalación todavía no está disponible.', 'Reinstalls selected local drivers and keeps a recovery copy. Mesa is checked for updates only; system graphics reinstallation is not available yet.'], ['Licencia completa: /usr/share/doc/intel-graphics-assistant/LICENSE', 'Full license: /usr/share/doc/intel-graphics-assistant/LICENSE'],
    ['Opciones avanzadas', 'Advanced options'], ['Origen de los controladores gráficos', 'Graphics driver source'],
    ['Usar las fuentes habituales de mi sistema', 'Use my system repositories'],
    ['Buscar gráficos más recientes de Deepin (pruebas)', 'Check for newer Deepin graphics drivers (testing)'],
    ['La alternativa de Deepin puede ofrecer controladores más nuevos, pero está en pruebas. Solo se consulta si la eliges; no modifica la configuración del sistema.', 'The Deepin alternative may offer newer drivers, but is a testing repository. It is only queried if selected; system settings are not changed.'],
    ['Comprobación de compatibilidad', 'Compatibility check'], ['Comprobando la selección…', 'Checking selected components…'],
    ['Alternativas para continuar:', 'Options to continue:'], ['Buscar gráficos más recientes', 'Check for newer graphics drivers'],
    ['Conservar mis gráficos y continuar', 'Keep my current graphics and continue'], ['Omitir los componentes bloqueados', 'Skip blocked components'],
    ['Consultar qué se tendría que retirar', 'Review packages that would need removal'], ['Detalles técnicos de los cambios', 'Technical details'],
    ['Instalando componentes', 'Installing components'], ['Preparando…', 'Preparing…'],
    ['No cierres el programa durante una operación. Las confirmaciones se solicitan antes de los cambios.', 'Keep the assistant open during an operation. Confirmation is requested before changes.'],
    ['Mostrar detalles', 'Show details'], ['Instalación finalizada', 'Installation finished'], ['Instalación detenida', 'Installation stopped'],
    ['Puedes finalizar sin reiniciar. Si decides reiniciar, guarda tu trabajo primero.', 'You can finish without restarting. Save your work before restarting.'],
    ['Detalles de la operación', 'Operation details'], ['Cancelar', 'Cancel'], ['Atrás', 'Back'], ['Repetir análisis', 'Check again'],
    ['Continuar', 'Continue'], ['Instalar', 'Install'], ['Reiniciar ahora', 'Restart now'], ['Finalizar', 'Finish'], ['Confirmar operación', 'Confirm operation'],
    ['Algunos componentes requieren permisos administrativos. Esta versión todavía no puede instalarlos. Puedes omitirlos y continuar.', 'Some components require administrator permissions. This preview cannot install them yet. You can skip them and continue.'],
    ['Todo listo. Puedes instalar los componentes seleccionados.', 'Ready. You can install the selected components.'],
    ['No se ha aprobado ningún cambio.', 'No changes approved.'], ['Descripción no disponible', 'Description unavailable'],
    ['Equipo reconocido para la instalación de controladores locales.', 'Computer recognized for local driver installation.'],
    ['Diagnóstico disponible. La instalación de controladores aún no está habilitada para este equipo.', 'Diagnostics available. Driver installation is not enabled for this computer yet.'],
    ['Analizando dispositivos…', 'Checking devices…'], ['No se detectaron problemas de acceso a las GPU.', 'No graphics device access problems detected.'],
    ['No detectado', 'Not detected'], ['No instalado', 'Not installed'], ['Por comprobar', 'Not checked'],
    ['Revisa el estado de cada componente. Si instalaste Graphics Software, puedes abrirlo desde el menú de aplicaciones.', 'Review the status of each component. If installed, Graphics Software is available from your application menu.'],
    ['Preparando análisis', 'Preparing scan'], ['Trabajando…', 'Working…'], ['Operación finalizada', 'Operation finished'],
    ['Pendiente', 'Pending'], ['Completado (consulta los detalles)', 'Completed (see details)'], ['Sin cambios: controlador conservado', 'Unchanged: driver retained'],
    ['Selecciona al menos un componente', 'Select at least one component'],
    ['Debes aceptar los términos antes de instalar.', 'Accept the terms before installing.'],
    ['La fuente principal no ofrece una versión de gráficos validada para tu equipo. Puedes buscar una alternativa de Deepin o conservar el controlador actual.', 'Your main repositories do not provide a validated graphics version for this computer. Check the Deepin alternative or keep your current driver.'],
    ['La actualización gráfica no tiene una versión común para las bibliotecas de 32 y 64 bits. Conserva la instalación actual o revisa las alternativas.', 'The graphics update has no matching version for 32-bit and 64-bit libraries. Keep your current installation or review alternatives.'],
    ['Simulación de una posible retirada de bibliotecas gráficas de 32 bits. No demuestra que la actualización posterior sea viable. No se eliminará nada desde esta versión.', 'Preview of possible removal of 32-bit graphics libraries. This does not establish whether the subsequent update is viable. This preview will not remove anything.'],
    ['Guarda tu trabajo. ¿Reiniciar ahora?', 'Save your work. Restart now?'],
    ['No se pudo consultar el estado.', 'Unable to read operation status.'], ['No se detectaron dispositivos gráficos Intel accesibles.', 'No accessible Intel graphics devices found.']
]);
const languagePacks = {
  "pt": {
    "Idioma": "Idioma",
    "Automático": "Automático",
    "01 · Preinstalación": "01 · Pré-instalação",
    "02 · Configuración": "02 · Configuração",
    "03 · Instalación": "03 · Instalação",
    "04 · Finalización": "04 · Conclusão",
    "Tu equipo": "O seu computador",
    "Compatibilidad": "Compatibilidade",
    "Configurar la instalación": "Configurar a instalação",
    "Instalando componentes": "A instalar componentes",
    "Instalación finalizada": "Instalação concluída",
    "Instalación finalizada con incidencias": "Instalação concluída com problemas",
    "Cancelar": "Cancelar",
    "Atrás": "Voltar",
    "Continuar": "Continuar",
    "Instalar": "Instalar",
    "Salir": "Sair",
    "Reiniciar ahora": "Reiniciar agora",
    "Términos y condiciones": "Termos e condições",
    "Repetir análisis": "Verificar novamente"
  },
  "fr": {
    "Idioma": "Langue",
    "Automático": "Automatique",
    "01 · Preinstalación": "01 · Préinstallation",
    "02 · Configuración": "02 · Configuration",
    "03 · Instalación": "03 · Installation",
    "04 · Finalización": "04 · Terminer",
    "Tu equipo": "Votre ordinateur",
    "Compatibilidad": "Compatibilité",
    "Configurar la instalación": "Configurer l’installation",
    "Instalando componentes": "Installation des composants",
    "Instalación finalizada": "Installation terminée",
    "Instalación finalizada con incidencias": "Installation terminée avec des problèmes",
    "Cancelar": "Annuler",
    "Atrás": "Retour",
    "Continuar": "Continuer",
    "Instalar": "Installer",
    "Salir": "Quitter",
    "Reiniciar ahora": "Redémarrer maintenant",
    "Términos y condiciones": "Conditions d’utilisation",
    "Repetir análisis": "Vérifier à nouveau"
  },
  "it": {
    "Idioma": "Lingua",
    "Automático": "Automatico",
    "01 · Preinstalación": "01 · Preinstallazione",
    "02 · Configuración": "02 · Configurazione",
    "03 · Instalación": "03 · Installazione",
    "04 · Finalización": "04 · Fine",
    "Tu equipo": "Il tuo computer",
    "Compatibilidad": "Compatibilità",
    "Configurar la instalación": "Configura l’installazione",
    "Instalando componentes": "Installazione dei componenti",
    "Instalación finalizada": "Installazione completata",
    "Instalación finalizada con incidencias": "Installazione completata con problemi",
    "Cancelar": "Annulla",
    "Atrás": "Indietro",
    "Continuar": "Continua",
    "Instalar": "Installa",
    "Salir": "Esci",
    "Reiniciar ahora": "Riavvia ora",
    "Términos y condiciones": "Termini e condizioni",
    "Repetir análisis": "Verifica di nuovo"
  },
  "ro": {
    "Idioma": "Limbă",
    "Automático": "Automat",
    "01 · Preinstalación": "01 · Preinstalare",
    "02 · Configuración": "02 · Configurare",
    "03 · Instalación": "03 · Instalare",
    "04 · Finalización": "04 · Finalizare",
    "Tu equipo": "Calculatorul tău",
    "Compatibilidad": "Compatibilitate",
    "Configurar la instalación": "Configurează instalarea",
    "Instalando componentes": "Instalare componente",
    "Instalación finalizada": "Instalare finalizată",
    "Instalación finalizada con incidencias": "Instalare finalizată cu probleme",
    "Cancelar": "Anulează",
    "Atrás": "Înapoi",
    "Continuar": "Continuă",
    "Instalar": "Instalează",
    "Salir": "Ieșire",
    "Reiniciar ahora": "Repornește acum",
    "Términos y condiciones": "Termeni și condiții",
    "Repetir análisis": "Verifică din nou"
  },
  "ca": {
    "Idioma": "Idioma",
    "Automático": "Automàtic",
    "01 · Preinstalación": "01 · Preinstal·lació",
    "02 · Configuración": "02 · Configuració",
    "03 · Instalación": "03 · Instal·lació",
    "04 · Finalización": "04 · Finalització",
    "Tu equipo": "El teu ordinador",
    "Compatibilidad": "Compatibilitat",
    "Configurar la instalación": "Configura la instal·lació",
    "Instalando componentes": "Instal·lant components",
    "Instalación finalizada": "Instal·lació finalitzada",
    "Instalación finalizada con incidencias": "Instal·lació finalitzada amb incidències",
    "Cancelar": "Cancel·la",
    "Atrás": "Enrere",
    "Continuar": "Continua",
    "Instalar": "Instal·la",
    "Salir": "Surt",
    "Reiniciar ahora": "Reinicia ara",
    "Términos y condiciones": "Termes i condicions",
    "Repetir análisis": "Torna a comprovar"
  },
  "gl": {
    "Idioma": "Idioma",
    "Automático": "Automático",
    "01 · Preinstalación": "01 · Preinstalación",
    "02 · Configuración": "02 · Configuración",
    "03 · Instalación": "03 · Instalación",
    "04 · Finalización": "04 · Finalización",
    "Tu equipo": "O teu ordenador",
    "Compatibilidad": "Compatibilidade",
    "Configurar la instalación": "Configurar a instalación",
    "Instalando componentes": "Instalando compoñentes",
    "Instalación finalizada": "Instalación rematada",
    "Instalación finalizada con incidencias": "Instalación rematada con incidencias",
    "Cancelar": "Cancelar",
    "Atrás": "Atrás",
    "Continuar": "Continuar",
    "Instalar": "Instalar",
    "Salir": "Saír",
    "Reiniciar ahora": "Reiniciar agora",
    "Términos y condiciones": "Termos e condicións",
    "Repetir análisis": "Comprobar de novo"
  },
  "de": {
    "Idioma": "Sprache",
    "Automático": "Automatisch",
    "01 · Preinstalación": "01 · Vorinstallation",
    "02 · Configuración": "02 · Einrichtung",
    "03 · Instalación": "03 · Installation",
    "04 · Finalización": "04 · Abschluss",
    "Tu equipo": "Ihr Computer",
    "Compatibilidad": "Kompatibilität",
    "Configurar la instalación": "Installation konfigurieren",
    "Instalando componentes": "Komponenten werden installiert",
    "Instalación finalizada": "Installation abgeschlossen",
    "Instalación finalizada con incidencias": "Installation mit Problemen abgeschlossen",
    "Cancelar": "Abbrechen",
    "Atrás": "Zurück",
    "Continuar": "Weiter",
    "Instalar": "Installieren",
    "Salir": "Beenden",
    "Reiniciar ahora": "Jetzt neu starten",
    "Términos y condiciones": "Nutzungsbedingungen",
    "Repetir análisis": "Erneut prüfen"
  },
  "nl": {
    "Idioma": "Taal",
    "Automático": "Automatisch",
    "01 · Preinstalación": "01 · Voorbereiding",
    "02 · Configuración": "02 · Configuratie",
    "03 · Instalación": "03 · Installatie",
    "04 · Finalización": "04 · Voltooien",
    "Tu equipo": "Uw computer",
    "Compatibilidad": "Compatibiliteit",
    "Configurar la instalación": "Installatie configureren",
    "Instalando componentes": "Onderdelen installeren",
    "Instalación finalizada": "Installatie voltooid",
    "Instalación finalizada con incidencias": "Installatie voltooid met problemen",
    "Cancelar": "Annuleren",
    "Atrás": "Terug",
    "Continuar": "Doorgaan",
    "Instalar": "Installeren",
    "Salir": "Afsluiten",
    "Reiniciar ahora": "Nu opnieuw opstarten",
    "Términos y condiciones": "Voorwaarden",
    "Repetir análisis": "Opnieuw controleren"
  },
  "ru": {
    "Idioma": "Язык",
    "Automático": "Автоматически",
    "01 · Preinstalación": "01 · Подготовка",
    "02 · Configuración": "02 · Настройка",
    "03 · Instalación": "03 · Установка",
    "04 · Finalización": "04 · Завершение",
    "Tu equipo": "Ваш компьютер",
    "Compatibilidad": "Совместимость",
    "Configurar la instalación": "Настройка установки",
    "Instalando componentes": "Установка компонентов",
    "Instalación finalizada": "Установка завершена",
    "Instalación finalizada con incidencias": "Установка завершена с проблемами",
    "Cancelar": "Отмена",
    "Atrás": "Назад",
    "Continuar": "Продолжить",
    "Instalar": "Установить",
    "Salir": "Выход",
    "Reiniciar ahora": "Перезагрузить сейчас",
    "Términos y condiciones": "Условия использования",
    "Repetir análisis": "Проверить снова"
  },
  "uk": {
    "Idioma": "Мова",
    "Automático": "Автоматично",
    "01 · Preinstalación": "01 · Підготовка",
    "02 · Configuración": "02 · Налаштування",
    "03 · Instalación": "03 · Встановлення",
    "04 · Finalización": "04 · Завершення",
    "Tu equipo": "Ваш комп’ютер",
    "Compatibilidad": "Сумісність",
    "Configurar la instalación": "Налаштувати встановлення",
    "Instalando componentes": "Встановлення компонентів",
    "Instalación finalizada": "Встановлення завершено",
    "Instalación finalizada con incidencias": "Встановлення завершено з проблемами",
    "Cancelar": "Скасувати",
    "Atrás": "Назад",
    "Continuar": "Продовжити",
    "Instalar": "Встановити",
    "Salir": "Вийти",
    "Reiniciar ahora": "Перезавантажити зараз",
    "Términos y condiciones": "Умови використання",
    "Repetir análisis": "Перевірити знову"
  },
  "pl": {
    "Idioma": "Język",
    "Automático": "Automatycznie",
    "01 · Preinstalación": "01 · Przygotowanie",
    "02 · Configuración": "02 · Konfiguracja",
    "03 · Instalación": "03 · Instalacja",
    "04 · Finalización": "04 · Zakończenie",
    "Tu equipo": "Twój komputer",
    "Compatibilidad": "Zgodność",
    "Configurar la instalación": "Konfiguracja instalacji",
    "Instalando componentes": "Instalowanie składników",
    "Instalación finalizada": "Instalacja zakończona",
    "Instalación finalizada con incidencias": "Instalacja zakończona z problemami",
    "Cancelar": "Anuluj",
    "Atrás": "Wstecz",
    "Continuar": "Kontynuuj",
    "Instalar": "Zainstaluj",
    "Salir": "Zakończ",
    "Reiniciar ahora": "Uruchom ponownie teraz",
    "Términos y condiciones": "Warunki użytkowania",
    "Repetir análisis": "Sprawdź ponownie"
  },
  "zh-Hans": {
    "Idioma": "语言",
    "Automático": "自动",
    "01 · Preinstalación": "01 · 安装前",
    "02 · Configuración": "02 · 设置",
    "03 · Instalación": "03 · 安装",
    "04 · Finalización": "04 · 完成",
    "Tu equipo": "你的电脑",
    "Compatibilidad": "兼容性",
    "Configurar la instalación": "配置安装",
    "Instalando componentes": "正在安装组件",
    "Instalación finalizada": "安装完成",
    "Instalación finalizada con incidencias": "安装完成，但存在问题",
    "Cancelar": "取消",
    "Atrás": "返回",
    "Continuar": "继续",
    "Instalar": "安装",
    "Salir": "退出",
    "Reiniciar ahora": "立即重启",
    "Términos y condiciones": "条款和条件",
    "Repetir análisis": "重新检查"
  },
  "zh-Hant": {
    "Idioma": "語言",
    "Automático": "自動",
    "01 · Preinstalación": "01 · 安裝前",
    "02 · Configuración": "02 · 設定",
    "03 · Instalación": "03 · 安裝",
    "04 · Finalización": "04 · 完成",
    "Tu equipo": "你的電腦",
    "Compatibilidad": "相容性",
    "Configurar la instalación": "設定安裝",
    "Instalando componentes": "正在安裝元件",
    "Instalación finalizada": "安裝完成",
    "Instalación finalizada con incidencias": "安裝完成，但有問題",
    "Cancelar": "取消",
    "Atrás": "返回",
    "Continuar": "繼續",
    "Instalar": "安裝",
    "Salir": "離開",
    "Reiniciar ahora": "立即重新啟動",
    "Términos y condiciones": "條款與條件",
    "Repetir análisis": "重新檢查"
  },
  "ja": {
    "Idioma": "言語",
    "Automático": "自動",
    "01 · Preinstalación": "01 · インストール前",
    "02 · Configuración": "02 · 設定",
    "03 · Instalación": "03 · インストール",
    "04 · Finalización": "04 · 完了",
    "Tu equipo": "お使いのコンピューター",
    "Compatibilidad": "互換性",
    "Configurar la instalación": "インストール設定",
    "Instalando componentes": "コンポーネントをインストール中",
    "Instalación finalizada": "インストール完了",
    "Instalación finalizada con incidencias": "問題のあるコンポーネントがあります",
    "Cancelar": "キャンセル",
    "Atrás": "戻る",
    "Continuar": "続行",
    "Instalar": "インストール",
    "Salir": "終了",
    "Reiniciar ahora": "今すぐ再起動",
    "Términos y condiciones": "利用規約",
    "Repetir análisis": "再確認"
  },
  "ko": {
    "Idioma": "언어",
    "Automático": "자동",
    "01 · Preinstalación": "01 · 설치 준비",
    "02 · Configuración": "02 · 설정",
    "03 · Instalación": "03 · 설치",
    "04 · Finalización": "04 · 완료",
    "Tu equipo": "내 컴퓨터",
    "Compatibilidad": "호환성",
    "Configurar la instalación": "설치 구성",
    "Instalando componentes": "구성 요소 설치 중",
    "Instalación finalizada": "설치 완료",
    "Instalación finalizada con incidencias": "문제가 있는 구성 요소가 있습니다",
    "Cancelar": "취소",
    "Atrás": "뒤로",
    "Continuar": "계속",
    "Instalar": "설치",
    "Salir": "종료",
    "Reiniciar ahora": "지금 다시 시작",
    "Términos y condiciones": "이용 약관",
    "Repetir análisis": "다시 확인"
  },
  "ar": {
    "Idioma": "اللغة",
    "Automático": "تلقائي",
    "01 · Preinstalación": "01 · قبل التثبيت",
    "02 · Configuración": "02 · الإعداد",
    "03 · Instalación": "03 · التثبيت",
    "04 · Finalización": "04 · الإنهاء",
    "Tu equipo": "جهاز الكمبيوتر",
    "Compatibilidad": "التوافق",
    "Configurar la instalación": "إعداد التثبيت",
    "Instalando componentes": "جارٍ تثبيت المكونات",
    "Instalación finalizada": "اكتمل التثبيت",
    "Instalación finalizada con incidencias": "اكتمل التثبيت مع مشكلات",
    "Cancelar": "إلغاء",
    "Atrás": "رجوع",
    "Continuar": "متابعة",
    "Instalar": "تثبيت",
    "Salir": "خروج",
    "Reiniciar ahora": "إعادة التشغيل الآن",
    "Términos y condiciones": "الشروط والأحكام",
    "Repetir análisis": "إعادة الفحص"
  },
  "hi": {
    "Idioma": "भाषा",
    "Automático": "स्वचालित",
    "01 · Preinstalación": "01 · पूर्व-स्थापना",
    "02 · Configuración": "02 · सेटअप",
    "03 · Instalación": "03 · स्थापना",
    "04 · Finalización": "04 · समाप्ति",
    "Tu equipo": "आपका कंप्यूटर",
    "Compatibilidad": "संगतता",
    "Configurar la instalación": "स्थापना कॉन्फ़िगर करें",
    "Instalando componentes": "घटक स्थापित हो रहे हैं",
    "Instalación finalizada": "स्थापना पूरी हुई",
    "Instalación finalizada con incidencias": "स्थापना समस्याओं के साथ पूरी हुई",
    "Cancelar": "रद्द करें",
    "Atrás": "पीछे",
    "Continuar": "जारी रखें",
    "Instalar": "स्थापित करें",
    "Salir": "बाहर निकलें",
    "Reiniciar ahora": "अभी पुनः आरंभ करें",
    "Términos y condiciones": "नियम और शर्तें",
    "Repetir análisis": "फिर से जाँचें"
  },
  "tr": {
    "Idioma": "Dil",
    "Automático": "Otomatik",
    "01 · Preinstalación": "01 · Kurulum öncesi",
    "02 · Configuración": "02 · Yapılandırma",
    "03 · Instalación": "03 · Kurulum",
    "04 · Finalización": "04 · Tamamlama",
    "Tu equipo": "Bilgisayarınız",
    "Compatibilidad": "Uyumluluk",
    "Configurar la instalación": "Kurulumu yapılandır",
    "Instalando componentes": "Bileşenler kuruluyor",
    "Instalación finalizada": "Kurulum tamamlandı",
    "Instalación finalizada con incidencias": "Kurulum sorunlarla tamamlandı",
    "Cancelar": "İptal",
    "Atrás": "Geri",
    "Continuar": "Devam",
    "Instalar": "Kur",
    "Salir": "Çıkış",
    "Reiniciar ahora": "Şimdi yeniden başlat",
    "Términos y condiciones": "Kullanım koşulları",
    "Repetir análisis": "Tekrar denetle"
  },
  "id": {
    "Idioma": "Bahasa",
    "Automático": "Otomatis",
    "01 · Preinstalación": "01 · Pra-instalasi",
    "02 · Configuración": "02 · Konfigurasi",
    "03 · Instalación": "03 · Instalasi",
    "04 · Finalización": "04 · Selesai",
    "Tu equipo": "Komputer Anda",
    "Compatibilidad": "Kompatibilitas",
    "Configurar la instalación": "Konfigurasi instalasi",
    "Instalando componentes": "Memasang komponen",
    "Instalación finalizada": "Instalasi selesai",
    "Instalación finalizada con incidencias": "Instalasi selesai dengan masalah",
    "Cancelar": "Batal",
    "Atrás": "Kembali",
    "Continuar": "Lanjutkan",
    "Instalar": "Instal",
    "Salir": "Keluar",
    "Reiniciar ahora": "Mulai ulang sekarang",
    "Términos y condiciones": "Syarat dan ketentuan",
    "Repetir análisis": "Periksa kembali"
  },
  "vi": {
    "Idioma": "Ngôn ngữ",
    "Automático": "Tự động",
    "01 · Preinstalación": "01 · Chuẩn bị",
    "02 · Configuración": "02 · Thiết lập",
    "03 · Instalación": "03 · Cài đặt",
    "04 · Finalización": "04 · Hoàn tất",
    "Tu equipo": "Máy tính của bạn",
    "Compatibilidad": "Khả năng tương thích",
    "Configurar la instalación": "Cấu hình cài đặt",
    "Instalando componentes": "Đang cài đặt thành phần",
    "Instalación finalizada": "Cài đặt hoàn tất",
    "Instalación finalizada con incidencias": "Cài đặt hoàn tất có sự cố",
    "Cancelar": "Hủy",
    "Atrás": "Quay lại",
    "Continuar": "Tiếp tục",
    "Instalar": "Cài đặt",
    "Salir": "Thoát",
    "Reiniciar ahora": "Khởi động lại ngay",
    "Términos y condiciones": "Điều khoản và điều kiện",
    "Repetir análisis": "Kiểm tra lại"
  },
  "qu": {
    "Idioma": "Simi",
    "Automático": "Kikinmanta",
    "Tu equipo": "Qam kaq kumputadur",
    "Instalación finalizada con incidencias": "Ama hina",
    "Cancelar": "Kutiy",
    "Atrás": "Qatiy",
    "Continuar": "Churay",
    "Instalar": "Lluqsiy",
    "Salir": "Kunan yapamanta qallariy"
  }
};

// Shared application vocabulary. Additional language packs are previews.
for (const [source, target] of Object.entries({
  "Edición comunitaria no oficial": "Unofficial community edition",
  "Edición comunitaria no oficial.": "Unofficial community edition.",
  "Se requiere autorización administrativa para instalar. Solicita autorización nuevamente.": "Administrator authorization is required to install. Request authorization again.",
  "Autorización administrativa concedida.": "Administrator authorization granted.",
  "Los términos están disponibles en español e inglés.": "The terms are available in Spanish and English.",
  "Inicio": "Home",
  "Perfiles": "Profiles",
  "Gráficos": "Graphics",
  "Pantalla": "Display",
  "Rendimiento": "Performance",
  "Vídeo": "Video",
  "Controladores": "Drivers",
  "Recuperación": "Recovery",
  "Configuración": "Settings",
  "Información": "About",
  "Buscar actualizaciones": "Check for updates",
  "Estado del equipo": "System status",
  "Sistema": "System",
  "Configuración por aplicación": "Application profiles",
  "Los ajustes afectan solo al programa que abras desde este panel.": "Settings apply only to the application launched from this panel.",
  "Perfil": "Profile",
  "Gráficos Mesa": "Mesa graphics",
  "Cómputo local": "Local compute",
  "Vídeo local": "Local video",
  "Automática": "Automatic",
  "Ruta del programa": "Application path",
  "Abrir aplicación": "Launch application",
  "Gráficos 3D": "3D graphics",
  "OpenGL, Vulkan y extensiones ray tracing.": "OpenGL, Vulkan and ray tracing extensions.",
  "Comprobar gráficos": "Check graphics",
  "Configuración del sistema": "System settings",
  "Utiliza la configuración de pantalla de tu escritorio.": "Use your desktop display settings.",
  "Cómputo": "Compute",
  "Comprueba las bibliotecas y la prueba Level Zero local si está disponible.": "Check the libraries and local Level Zero test if available.",
  "Comprobar Level Zero y OpenCL": "Check Level Zero and OpenCL",
  "Multimedia": "Media",
  "Inicialización VA-API de cada GPU Intel.": "VA-API initialization for each Intel GPU.",
  "Comprobar VA-API": "Check VA-API",
  "Vídeo real": "Video test",
  "Codificación y decodificación H.264, HEVC y AV1.": "H.264, HEVC and AV1 encoding and decoding.",
  "Ejecutar prueba": "Run test",
  "Actualizaciones": "Updates",
  "Consulta las versiones disponibles mediante el instalador.": "Check available versions through the installer.",
  "Restaurar copia": "Restore backup",
  "Apariencia": "Appearance",
  "Tema": "Theme",
  "Oscuro": "Dark",
  "Claro": "Light",
  "Idioma de la aplicación": "Application language",
  "Compatible con gráficos Intel. Sin afiliación, patrocinio ni respaldo de Intel.": "Compatible with Intel graphics. Not affiliated with, sponsored or endorsed by Intel.",
  "Avisos, términos y licencias: /usr/share/doc/intel-graphics-assistant/": "Notices, terms and licenses: /usr/share/doc/intel-graphics-assistant/",
  "No se recopila telemetría.": "No telemetry is collected.",
  "Sensores no disponibles": "Sensors unavailable",
  "No se detectaron nodos de GPU Intel.": "No Intel GPU nodes detected.",
  "No se pudo comunicar con el ejecutable local.": "Could not communicate with the local executable.",
  "No se pudieron guardar las preferencias.": "Could not save preferences."
})) translations.set(source,target);
Object.assign(languagePacks["pt"], {"Inicio": "Início", "Perfiles": "Perfis", "Gráficos": "Gráficos", "Pantalla": "Ecrã", "Rendimiento": "Desempenho", "Vídeo": "Vídeo", "Controladores": "Controladores", "Recuperación": "Recuperação", "Configuración": "Definições", "Información": "Informações", "Apariencia": "Aparência", "Tema": "Tema", "Oscuro": "Escuro", "Claro": "Claro", "Idioma de la aplicación": "Idioma da aplicação", "Buscar actualizaciones": "Procurar atualizações"});
Object.assign(languagePacks["fr"], {"Inicio": "Accueil", "Perfiles": "Profils", "Gráficos": "Graphiques", "Pantalla": "Affichage", "Rendimiento": "Performances", "Vídeo": "Vidéo", "Controladores": "Pilotes", "Recuperación": "Récupération", "Configuración": "Paramètres", "Información": "À propos", "Apariencia": "Apparence", "Tema": "Thème", "Oscuro": "Sombre", "Claro": "Clair", "Idioma de la aplicación": "Langue de l’application", "Buscar actualizaciones": "Rechercher des mises à jour"});
Object.assign(languagePacks["it"], {"Inicio": "Home", "Perfiles": "Profili", "Gráficos": "Grafica", "Pantalla": "Schermo", "Rendimiento": "Prestazioni", "Vídeo": "Video", "Controladores": "Driver", "Recuperación": "Ripristino", "Configuración": "Impostazioni", "Información": "Informazioni", "Apariencia": "Aspetto", "Tema": "Tema", "Oscuro": "Scuro", "Claro": "Chiaro", "Idioma de la aplicación": "Lingua dell’applicazione", "Buscar actualizaciones": "Verifica aggiornamenti"});
Object.assign(languagePacks["ro"], {"Inicio": "Acasă", "Perfiles": "Profiluri", "Gráficos": "Grafică", "Pantalla": "Afișaj", "Rendimiento": "Performanță", "Vídeo": "Video", "Controladores": "Drivere", "Recuperación": "Recuperare", "Configuración": "Setări", "Información": "Despre", "Apariencia": "Aspect", "Tema": "Temă", "Oscuro": "Întunecat", "Claro": "Luminos", "Idioma de la aplicación": "Limba aplicației", "Buscar actualizaciones": "Caută actualizări"});
Object.assign(languagePacks["ca"], {"Inicio": "Inici", "Perfiles": "Perfils", "Gráficos": "Gràfics", "Pantalla": "Pantalla", "Rendimiento": "Rendiment", "Vídeo": "Vídeo", "Controladores": "Controladors", "Recuperación": "Recuperació", "Configuración": "Configuració", "Información": "Informació", "Apariencia": "Aparença", "Tema": "Tema", "Oscuro": "Fosc", "Claro": "Clar", "Idioma de la aplicación": "Idioma de l’aplicació", "Buscar actualizaciones": "Cerca actualitzacions"});
Object.assign(languagePacks["gl"], {"Inicio": "Inicio", "Perfiles": "Perfís", "Gráficos": "Gráficos", "Pantalla": "Pantalla", "Rendimiento": "Rendemento", "Vídeo": "Vídeo", "Controladores": "Controladores", "Recuperación": "Recuperación", "Configuración": "Configuración", "Información": "Información", "Apariencia": "Aparencia", "Tema": "Tema", "Oscuro": "Escuro", "Claro": "Claro", "Idioma de la aplicación": "Idioma da aplicación", "Buscar actualizaciones": "Buscar actualizacións"});
Object.assign(languagePacks["de"], {"Inicio": "Start", "Perfiles": "Profile", "Gráficos": "Grafik", "Pantalla": "Anzeige", "Rendimiento": "Leistung", "Vídeo": "Video", "Controladores": "Treiber", "Recuperación": "Wiederherstellung", "Configuración": "Einstellungen", "Información": "Info", "Apariencia": "Darstellung", "Tema": "Design", "Oscuro": "Dunkel", "Claro": "Hell", "Idioma de la aplicación": "Anwendungssprache", "Buscar actualizaciones": "Nach Updates suchen"});
Object.assign(languagePacks["nl"], {"Inicio": "Start", "Perfiles": "Profielen", "Gráficos": "Grafische instellingen", "Pantalla": "Beeldscherm", "Rendimiento": "Prestaties", "Vídeo": "Video", "Controladores": "Stuurprogramma’s", "Recuperación": "Herstel", "Configuración": "Instellingen", "Información": "Over", "Apariencia": "Weergave", "Tema": "Thema", "Oscuro": "Donker", "Claro": "Licht", "Idioma de la aplicación": "Taal van de toepassing", "Buscar actualizaciones": "Controleren op updates"});
Object.assign(languagePacks["ru"], {"Inicio": "Главная", "Perfiles": "Профили", "Gráficos": "Графика", "Pantalla": "Дисплей", "Rendimiento": "Производительность", "Vídeo": "Видео", "Controladores": "Драйверы", "Recuperación": "Восстановление", "Configuración": "Настройки", "Información": "О программе", "Apariencia": "Внешний вид", "Tema": "Тема", "Oscuro": "Тёмная", "Claro": "Светлая", "Idioma de la aplicación": "Язык приложения", "Buscar actualizaciones": "Проверить обновления"});
Object.assign(languagePacks["uk"], {"Inicio": "Головна", "Perfiles": "Профілі", "Gráficos": "Графіка", "Pantalla": "Дисплей", "Rendimiento": "Продуктивність", "Vídeo": "Відео", "Controladores": "Драйвери", "Recuperación": "Відновлення", "Configuración": "Налаштування", "Información": "Про програму", "Apariencia": "Вигляд", "Tema": "Тема", "Oscuro": "Темна", "Claro": "Світла", "Idioma de la aplicación": "Мова програми", "Buscar actualizaciones": "Перевірити оновлення"});
Object.assign(languagePacks["pl"], {"Inicio": "Start", "Perfiles": "Profile", "Gráficos": "Grafika", "Pantalla": "Ekran", "Rendimiento": "Wydajność", "Vídeo": "Wideo", "Controladores": "Sterowniki", "Recuperación": "Odzyskiwanie", "Configuración": "Ustawienia", "Información": "Informacje", "Apariencia": "Wygląd", "Tema": "Motyw", "Oscuro": "Ciemny", "Claro": "Jasny", "Idioma de la aplicación": "Język aplikacji", "Buscar actualizaciones": "Sprawdź aktualizacje"});
Object.assign(languagePacks["zh-Hans"], {"Inicio": "主页", "Perfiles": "配置文件", "Gráficos": "图形", "Pantalla": "显示", "Rendimiento": "性能", "Vídeo": "视频", "Controladores": "驱动程序", "Recuperación": "恢复", "Configuración": "设置", "Información": "关于", "Apariencia": "外观", "Tema": "主题", "Oscuro": "深色", "Claro": "浅色", "Idioma de la aplicación": "应用语言", "Buscar actualizaciones": "检查更新"});
Object.assign(languagePacks["zh-Hant"], {"Inicio": "首頁", "Perfiles": "設定檔", "Gráficos": "圖形", "Pantalla": "顯示", "Rendimiento": "效能", "Vídeo": "影片", "Controladores": "驅動程式", "Recuperación": "復原", "Configuración": "設定", "Información": "關於", "Apariencia": "外觀", "Tema": "主題", "Oscuro": "深色", "Claro": "淺色", "Idioma de la aplicación": "應用程式語言", "Buscar actualizaciones": "檢查更新"});
Object.assign(languagePacks["ja"], {"Inicio": "ホーム", "Perfiles": "プロファイル", "Gráficos": "グラフィックス", "Pantalla": "ディスプレイ", "Rendimiento": "パフォーマンス", "Vídeo": "ビデオ", "Controladores": "ドライバー", "Recuperación": "復元", "Configuración": "設定", "Información": "情報", "Apariencia": "外観", "Tema": "テーマ", "Oscuro": "ダーク", "Claro": "ライト", "Idioma de la aplicación": "アプリの言語", "Buscar actualizaciones": "更新を確認"});
Object.assign(languagePacks["ko"], {"Inicio": "홈", "Perfiles": "프로필", "Gráficos": "그래픽", "Pantalla": "디스플레이", "Rendimiento": "성능", "Vídeo": "비디오", "Controladores": "드라이버", "Recuperación": "복구", "Configuración": "설정", "Información": "정보", "Apariencia": "모양", "Tema": "테마", "Oscuro": "어둡게", "Claro": "밝게", "Idioma de la aplicación": "앱 언어", "Buscar actualizaciones": "업데이트 확인"});
Object.assign(languagePacks["ar"], {"Inicio": "الرئيسية", "Perfiles": "ملفات التعريف", "Gráficos": "الرسومات", "Pantalla": "الشاشة", "Rendimiento": "الأداء", "Vídeo": "الفيديو", "Controladores": "برامج التشغيل", "Recuperación": "الاسترداد", "Configuración": "الإعدادات", "Información": "حول", "Apariencia": "المظهر", "Tema": "السمة", "Oscuro": "داكن", "Claro": "فاتح", "Idioma de la aplicación": "لغة التطبيق", "Buscar actualizaciones": "التحقق من التحديثات"});
Object.assign(languagePacks["hi"], {"Inicio": "होम", "Perfiles": "प्रोफ़ाइल", "Gráficos": "ग्राफ़िक्स", "Pantalla": "डिस्प्ले", "Rendimiento": "प्रदर्शन", "Vídeo": "वीडियो", "Controladores": "ड्राइवर", "Recuperación": "पुनर्प्राप्ति", "Configuración": "सेटिंग्स", "Información": "जानकारी", "Apariencia": "दिखावट", "Tema": "थीम", "Oscuro": "गहरा", "Claro": "हल्का", "Idioma de la aplicación": "ऐप की भाषा", "Buscar actualizaciones": "अपडेट जाँचें"});
Object.assign(languagePacks["tr"], {"Inicio": "Ana sayfa", "Perfiles": "Profiller", "Gráficos": "Grafikler", "Pantalla": "Ekran", "Rendimiento": "Performans", "Vídeo": "Video", "Controladores": "Sürücüler", "Recuperación": "Kurtarma", "Configuración": "Ayarlar", "Información": "Hakkında", "Apariencia": "Görünüm", "Tema": "Tema", "Oscuro": "Koyu", "Claro": "Açık", "Idioma de la aplicación": "Uygulama dili", "Buscar actualizaciones": "Güncellemeleri denetle"});
Object.assign(languagePacks["id"], {"Inicio": "Beranda", "Perfiles": "Profil", "Gráficos": "Grafis", "Pantalla": "Tampilan", "Rendimiento": "Performa", "Vídeo": "Video", "Controladores": "Driver", "Recuperación": "Pemulihan", "Configuración": "Pengaturan", "Información": "Tentang", "Apariencia": "Tampilan antarmuka", "Tema": "Tema", "Oscuro": "Gelap", "Claro": "Terang", "Idioma de la aplicación": "Bahasa aplikasi", "Buscar actualizaciones": "Periksa pembaruan"});
Object.assign(languagePacks["vi"], {"Inicio": "Trang chủ", "Perfiles": "Hồ sơ", "Gráficos": "Đồ họa", "Pantalla": "Màn hình", "Rendimiento": "Hiệu năng", "Vídeo": "Video", "Controladores": "Trình điều khiển", "Recuperación": "Khôi phục", "Configuración": "Cài đặt", "Información": "Giới thiệu", "Apariencia": "Giao diện", "Tema": "Chủ đề", "Oscuro": "Tối", "Claro": "Sáng", "Idioma de la aplicación": "Ngôn ngữ ứng dụng", "Buscar actualizaciones": "Kiểm tra cập nhật"});


for (const [source, target] of Object.entries({
 'Comprobar actualizaciones':'Check for updates','Actualización disponible':'Update available','General':'General','Menú de bandeja del sistema':'System tray menu','Tema de color':'Color theme','Escala del texto':'Text scaling','Cambiar configuración del SO ↗':'Change OS settings ↗','Navegación':'Navigation','Personalización de menú':'Menu customization','Notificaciones':'Notifications','Mostrar notificaciones':'Show notifications','Restablecer todos los ajustes':'Reset all settings','Análisis':'Analytics','Telemetría':'Telemetry','Acerca de':'About','Información legal':'Legal information','Contrato de licencia de software':'Software license agreement','Licencias de software de terceros':'Third-party software licenses','Controladores y componentes gráficos':'Graphics drivers and components','Bibliotecas de terceros':'Third-party libraries','Ver licencia':'View license','Cerrar':'Close','Métricas':'Metrics','Restablecer métricas ↶':'Reset metrics ↶','Opciones de métricas →':'Metrics options →','Seleccionar métricas':'Select metrics','Superposición de métricas':'Metrics overlay','Proceso:':'Process:','FPS mostrados':'Displayed FPS','FPS mostrados (percentil 99)':'Displayed FPS (99th percentile)','Utilización de la GPU':'GPU utilization','Frecuencia de la GPU':'GPU frequency','Voltaje de la GPU':'GPU voltage','Potencia de la GPU':'GPU power','VRAM usada':'VRAM used','Uso de la CPU':'CPU utilization','Cálculo/renderizado':'Compute/rendering','Muestra actual':'Current sample','No hay notificaciones':'No notifications','Borrar notificaciones':'Clear notifications','Ordenar:':'Sort:','Más reciente':'Newest','Más antigua':'Oldest','Revisar':'Review','Eliminar':'Dismiss','Actualización del controlador disponible':'Driver update available','Tipo de gráficos':'Graphics type','Dedicados':'Dedicated','Integrados':'Integrated','Reloj de gráficos':'Graphics clock','Identificación del proveedor':'Vendor ID','ID del dispositivo':'Device ID','Revisión':'Revision','ID de subsistema':'Subsystem ID','ID de fabricante de subsistema':'Subsystem vendor ID','Memoria de vídeo utilizable':'Usable video memory','Versión de Graphics Software':'Graphics Software version','Versión de controlador de gráficos (Mesa)':'Graphics driver version (Mesa)','Versión de API D3D':'D3D API version','Versión del modelo de sombreador':'Shader model version','Versión de la API Vulkan':'Vulkan API version','Versión de la API OpenGL':'OpenGL API version','Versión de la API OpenCL':'OpenCL API version','No aplica en Linux nativo':'Not applicable to native Linux','Velocidad del procesador (base)':'Processor base frequency','Núcleos':'Cores','RAM del sistema (visible para Linux)':'System RAM (visible to Linux)','Velocidad de RAM del sistema':'System RAM speed','Tipo de RAM del sistema':'System RAM type','Configuración de energía del SO ↗':'OS power settings ↗','Inicio/Controladores':'Home/Drivers','¿Restablecer todas las preferencias?':'Reset all preferences?','Cargando…':'Loading…','No se encontraron avisos locales para este grupo.':'No local notices found for this group.','No se pudieron leer las licencias instaladas.':'Could not read installed licenses.','Mostrar avisos cuando se detecten actualizaciones en el catálogo local.':'Show notices when updates are detected in the local catalog.','Actualizaciones de software':'Software updates','Notificación':'Notification','Manual':'Manual','Modo de instalación':'Installation mode','Personalizado':'Custom','Fuentes de actualización':'Update sources','Se utilizan los repositorios configurados. No existe certificación WHQL para Linux.':'Configured repositories are used. WHQL certification does not apply to Linux.','El instalador solicita confirmación antes de modificar controladores.':'The installer requires confirmation before modifying drivers.','Mostrar u ocultar el icono de la bandeja mientras la aplicación está abierta (X11 compatible).':'Show or hide the tray icon while the app is open (compatible X11 desktops).','Seleccionar el tema de color de Graphics Software.':'Select the Graphics Software color theme.','Cambiar el tamaño de fuente en el escritorio.':'Change the desktop font size.','Personaliza lo que ves en el menú principal.':'Customize the main navigation.','Personaliza los avisos de Graphics Software.':'Customize Graphics Software notifications.','Restablece las preferencias de la aplicación a sus valores predeterminados.':'Restore default application preferences.','Desactivada. No se recopilan ni envían datos automáticamente.':'Disabled. No data is automatically collected or sent.','Consultar la licencia y las condiciones de uso de Graphics Software.':'Read the Graphics Software license and terms of use.','Consultar los avisos y las licencias originales de los componentes utilizados.':'Read the original component notices and licenses.','Las métricas sin sensor o proveedor disponible se muestran como no disponibles.':'Metrics without an available sensor or provider are shown as unavailable.','No se pudieron leer las métricas del sistema.':'Could not read system metrics.','Automático (sistema)':'Automatic (system)'})) translations.set(source,target);

for (const [source,target] of Object.entries({"Motor más activo (sesión)": "Busiest engine (session)", "Cálculo/renderizado (sesión)": "Compute/rendering (session)", "Requiere medición de fotogramas": "Requires frame measurement", "Sin medición global disponible": "No global measurement available", "Estimación de clientes visibles": "Estimate from visible clients", "Calculada por energía": "Calculated from energy", "Las métricas de sesión son estimaciones de los clientes DRM visibles, no uso global. Los FPS requieren instrumentación de fotogramas de la aplicación.": "Session metrics are estimates from visible DRM clients, not global usage. FPS requires application frame instrumentation.", "La VRAM global de Xe necesita las mediciones ampliadas. Habilítalas en Configuración → Asistencia si están disponibles.": "Global Xe VRAM requires extended measurements. Enable them in Settings → Assistance if available."})) translations.set(source,target);

function systemLanguage(value) { return ['es','en',...Object.keys(languagePacks)].includes(value) ? value : 'en'; }
let language = systemLanguage('__LOCALE__');
const originals = new Map();
function tr(value) {
    if (language === 'es' || typeof value !== 'string') return value;
    if (languagePacks[language]?.[value]) return languagePacks[language][value];
    if (translations.has(value)) return translations.get(value);
    if (value.startsWith('No se puede acceder a ')) return value.replace('No se puede acceder a ', 'Unable to access ').replace('; comprueba los permisos del dispositivo gráfico.', '; check graphics device permissions.');
    if (value.startsWith('Descargando y verificando ')) return 'Downloading and verifying ' + value.slice('Descargando y verificando '.length);
    if (value.startsWith('Detenido: ')) return 'Stopped: ' + friendlyError(value.slice('Detenido: '.length));
    if (value.startsWith('Preparando: ')) return 'Preparing: ' + tr(value.slice(12));
    if (value.startsWith('Operación detenida · ')) return 'Operation stopped · ' + friendlyError(value.slice('Operación detenida · '.length));
    if (value.startsWith('Reinstalación limpia de ')) {
        const kind = value.includes('media') ? 'video' : 'compute';
        return 'Clean installation of local ' + kind + ' drivers. Close applications using this driver. A recovery copy will be kept. Continue?';
    }
    if (value.startsWith('Preparar ') && value.includes('local.')) {
        const kind = value.includes('media') ? 'video' : 'compute';
        return 'Prepare local ' + kind + ' drivers. System graphics libraries will not be replaced. Continue?';
    }
    return value.replace('Edición comunitaria no oficial', 'Unofficial community edition').replace('Para gráficos Intel ·', 'For Intel graphics ·').replace('Proyecto independiente', 'Independent project').replace(' · referencia local', ' · local reference').replace(' · aplicación independiente', ' · independent application').replace(' · validación anterior', ' · previously validated').replace(' · presente', ' · present').replace(' · pendiente de validar', ' · validation pending');
}
function translateStatic() {
    document.documentElement.lang = language;
    document.documentElement.dir = language === 'ar' ? 'rtl' : 'ltr';
    if (originals.size === 0) {
        const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
        while (walker.nextNode()) {
            const node = walker.currentNode;
            if (node.parentElement.closest('script,style,pre,.legal-copy,[aria-hidden=true]') || !node.textContent.trim()) continue;
            originals.set(node, node.textContent);
        }
    }
    for (const [node, value] of originals) if (node.isConnected) node.textContent = value.replace(value.trim(), tr(value.trim()));
    document.getElementById('translationNote').classList.toggle('hidden', ['es','en'].includes(language));
    const esTerms = document.getElementById('termsES');
    const enTerms = document.getElementById('termsEN');
    if (esTerms && enTerms) { esTerms.classList.toggle('hidden', language !== 'es'); enTerms.classList.toggle('hidden', language === 'es'); }
}
function setLanguage(value) {
    language = value === 'auto' ? systemLanguage('__LOCALE__') : systemLanguage(value);
    translateStatic();
}

function friendlyError(value) {
    if (language === 'es' || !value) return value;
    return translations.get(value) || 'The operation could not be completed. See technical details.';
}

translations.set('Versión disponible en repositorios','Version available in repositories');
translations.set('Versiones del sistema y publicaciones originales. Para gráficos y vídeo se busca la versión superior permitida por los índices APT; Mesa se instala como conjunto compatible. La compatibilidad y la recuperación se comprueban antes de instalar.','System versions and upstream releases. Graphics and media use the newest permitted APT index version; Mesa is installed as a compatible set. Compatibility and recovery are checked before installation.');

for (const [source, target] of Object.entries({
 'Volver a configuración':'Back to configuration', 'Si decides reiniciar, guarda tu trabajo primero.':'Save your work before restarting.', 'Completado':'Completed', 'Operación realizada.':'Operation completed.', 'Sin cambios':'Unchanged', 'No hay un candidato superior compatible.':'No newer compatible candidate.', 'Actualización pendiente':'Update pending', 'Hay una versión nueva, pero todavía no está disponible para una instalación compatible.':'A newer release exists but is not yet available for a compatible installation.', 'Omitido':'Skipped', 'Se canceló la operación de este componente.':'This component operation was cancelled.', 'Requiere atención':'Needs attention', 'No se pudo completar la operación. Consulta los detalles antes de volver a intentarlo.':'The operation could not be completed. Review the details before retrying.', 'Esperando su turno.':'Waiting for its turn.', 'Autorización necesaria':'Authorization required', 'No se inició la instalación. Vuelve a configuración y solicita autorización nuevamente.':'Installation did not start. Return to configuration and request authorization again.', 'Revisa el resultado de la instalación':'Review installation results', 'Algunas operaciones no pudieron completarse. Consulta el estado de cada componente y los detalles técnicos si necesitas ayuda.':'Some operations could not be completed. Review each component and the technical details if you need help.', 'Instalación finalizada con componentes pendientes':'Installation finished with pending components', 'Los componentes completados están indicados abajo. Las actualizaciones pendientes no se han instalado.':'Completed components are listed below. Pending updates were not installed.', 'No hay cambios disponibles':'No changes available', 'No se encontraron actualizaciones compatibles para los componentes seleccionados.':'No compatible updates were found for the selected components.', 'Revisa el resultado de cada componente.':'Review the result of each component.', 'Esperando tu confirmación…':'Waiting for confirmation…', 'Comprobando o preparando componentes…':'Checking or preparing components…', 'No se inició la instalación':'Installation did not start', 'Vuelve a configuración y comprueba la autorización.':'Return to configuration and check authorization.'
})) translations.set(source,target);

for (const [source, target] of Object.entries({
 'Sesión de preparación autorizada. Los cambios del sistema requieren autorización propia.':'Preparation session authorized. System changes require separate authorization.', 'Solicita autorización para continuar.':'Request authorization to continue.', 'La selección requiere revisión. Consulta los detalles técnicos o cambia los componentes seleccionados.':'Review the selection. See technical details or change the selected components.', 'No se pudo verificar el archivo del controlador. La instalación de este componente se detuvo antes de aplicarlo.':'The driver archive could not be verified. This component was stopped before installation.', 'Los cambios propuestos no superaron las comprobaciones de compatibilidad. No se autorizó ese plan.':'The proposed changes did not pass compatibility checks. That plan was not authorized.', 'No se pudo confirmar el funcionamiento o la versión del controlador. Revisa los detalles antes de reiniciar.':'Driver functionality or version could not be confirmed. Review the details before restarting.', 'No se pudo reiniciar. Puedes cerrar el instalador y reiniciar desde el sistema.':'Could not restart. Close the installer and restart from the system.', 'No se pudo iniciar la operación. Comprueba la autorización o repite el análisis.':'Could not start the operation. Check authorization or run the analysis again.', 'No se pudo iniciar la operación.':'Could not start the operation.'
})) translations.set(source,target);

for(const [source,target] of Object.entries({
'Finalizar':'Finish','Reinicio recomendado':'Reboot recommended','Ocultar detalles':'Hide details','Versión instalada':'Installed version','Reinicio necesario':'Restart required','Hay una operación de mantenimiento pendiente.':'A maintenance operation is pending.',
'No se confirmó el mantenimiento anterior. Se utilizará primero la instalación normal del sistema.':'Previous maintenance could not be confirmed. Normal system installation will be attempted first.',
'Todo listo para continuar. La protección de Deepin se restaurará al finalizar.':'Ready to continue. Deepin protection will be restored when finished.',
'Sesión administrativa activa hasta cerrar el instalador.':'Administrative session active until the installer closes.',
'Se requiere autorización administrativa para continuar.':'Administrator authorization is required to continue.',
'No se confirmó la restauración de la protección. Vuelve a abrir el instalador para reintentar.':'Protection restoration could not be confirmed. Reopen the installer to retry.',
'Reinicia el equipo y vuelve a abrir el instalador para continuar.':'Restart your computer and reopen the installer to continue.',
'Se conservaron los controladores. Continúa tras reiniciar.':'Drivers were preserved. Continue after restarting.',
'Componente aún no procesado.':'Component not yet processed.',
'No se encontró la herramienta de mantenimiento de Deepin. Revisa la protección en Configuración del sistema.':'Deepin maintenance tool not found. Check protection in system settings.',
'Reinicia el equipo y vuelve a abrir el instalador para continuar. No se han instalado controladores en este paso.':'Restart and reopen the installer to continue. No drivers were installed in this step.',
'No se confirmó el desbloqueo. Puedes volver a solicitarlo o restaurar la protección.':'Unlock was not confirmed. Retry or restore protection.',
'Mantenimiento activo. Al terminar se solicitará restaurar la protección de Deepin.':'Maintenance active. Protection restoration will be requested when installation finishes.',
'Reinicia para restaurar la protección. Abre el instalador después para verificar las versiones.':'Restart to restore protection. Open the installer afterward to verify versions.',
'No se confirmó la restauración de la protección. Vuelve a solicitarla antes de finalizar.':'Protection restoration not confirmed. Request it again before finishing.',
'Protección activa. Se detectaron cambios en las versiones después del reinicio; revisa los controladores.':'Protection active. Versions changed after restarting; review drivers.',
'Protección activa. Las versiones registradas se conservan después del reinicio.':'Protection active. Recorded versions remain after restarting.',
'No se pudo comprobar el estado de protección. No se modificarán los controladores.':'Protection status could not be checked. Drivers will not be modified.',
'No se pudo completar la solicitud de mantenimiento. Consulta los detalles de la operación.':'Maintenance request failed. See operation details.',
'El controlador de vídeo instalado no pudo inicializarse correctamente.':'The installed video driver failed to initialize.'
})) translations.set(source,target);

translations.set('Algunos componentes requieren atención.','Some components need attention.');
translations.set('Algunos componentes quedaron pendientes.','Some components remain pending.');

// Health and recovery summaries (other language packs retain the English fallback).
for (const [source,target] of Object.entries({
 'Exportación verificada':'Export verified','Dependencias analizadas':'Dependencies inspected','Entorno analizado':'Environment inspected','En ejecución':'Running','Acceso GPU observado':'GPU access observed','Actividad GPU observada':'GPU activity observed','No se encontró un ejecutable ELF directo para inspeccionar sin abrir la aplicación.':'No direct ELF executable was found for inspection without opening the app.','Se inspeccionó el ejecutable sin iniciarlo. Las dependencias declaradas no prueban que la GPU esté activa.':'The executable was inspected without launching it. Declared dependencies do not prove GPU activity.','Ejecutable inspeccionado. No declara dependencias gráficas directas; puede cargarlas dinámicamente.':'Executable inspected. No direct graphics dependencies declared; they may be loaded dynamically.','Se inspeccionaron las dependencias del ejecutable. La aceleración GPU sigue sin comprobar.':'Executable dependencies inspected. GPU acceleration remains unverified.','Se observó la aplicación durante su ejecución; consulta la evidencia disponible.':'The application was observed while running; review available evidence.','No se obtuvo una imagen de prueba verificable.':'No verifiable test image was obtained.','La exportación produjo píxeles diferentes de los esperados.':'The export produced unexpected pixels.','La aplicación exportó y verificó una imagen vectorial. Esta prueba no demuestra aceleración GPU.':'The application exported and verified a vector image. This does not prove GPU acceleration.','Cierra el editor para realizar una exportación aislada.':'Close the editor to perform an isolated export.','Observar aplicaciones':'Observe applications','Utiliza tus aplicaciones durante 12 segundos':'Use your apps for 12 seconds','Utiliza las aplicaciones durante los próximos 12 segundos.':'Use your apps during the next 12 seconds.','No se observó esta aplicación durante el muestreo.':'This app was not observed during sampling.','Dependencias gráficas del ejecutable':'Executable graphics dependencies','Exportación de gráficos vectoriales':'Vector graphics export','Exportación vectorial verificada; aceleración GPU sin comprobar.':'Vector export verified; GPU acceleration not checked.','Salud gráfica':'Graphics health','Comprueba cómo funcionan los gráficos de tu equipo, sin cambiar los controladores.':'Check how your graphics work without changing drivers.','Sin pruebas en esta sesión':'No tests in this session','Ejecuta una comprobación para conocer el estado real.':'Run a check to learn the actual state.','Comprobar gráficos':'Check graphics','La comprobación completa puede incluir renderizado y vídeo. No es un diagnóstico de todo el PC.':'The full check may include rendering and video. It is not a whole-PC diagnosis.','Actualizar información del equipo':'Refresh system information','Pruebas individuales':'Individual tests','Comprueba solo la función que te interesa.':'Check only the feature you need.','Cómputo GPU':'GPU compute','Capacidades multimedia':'Media capabilities','Perfiles VA-API':'VA-API profiles','Vídeo por hardware':'Hardware video','Codificar y decodificar muestras':'Encode and decode samples','Entornos aislados y aplicaciones compatibles':'Sandboxed environments and supported applications','Recuperación de paquetes':'Package recovery','Se guardan los paquetes anteriores de las actualizaciones gestionadas por APT, cuando están disponibles. No es una copia completa del sistema.':'Previous packages from managed APT updates are saved when available. This is not a full system backup.','Verificar copia disponible':'Verify recovery copy','Restaurar paquetes anteriores':'Restore previous packages','Volver a los gráficos de la distribución':'Use distribution graphics again','Volver al controlador de la distribución retira la selección global del asistente; no recupera una imagen del sistema ni versiones de paquetes.':'Returning to distribution graphics removes the assistant’s global selection; it does not restore a system image or package versions.','Detalles técnicos':'Technical details','Sin validación funcional':'No functional validation','Pruebas superadas':'Tests passed','Comprobación parcial':'Partial check','Sin comprobar':'Not checked','Informativo':'Informational','No aplica':'Not applicable','Comprobación gráfica completa':'Full graphics check','Última prueba individual':'Last individual test','Duración total':'Total duration','Comprobación en curso':'Check in progress','Puedes consultar los resultados a medida que se completan.':'Results appear as checks finish.','Hay funciones que no se pudieron verificar correctamente. Consulta cada resultado.':'Some features could not be verified successfully. Review each result.','Las pruebas disponibles se muestran abajo; otras funciones no se comprobaron.':'Available results are shown below; other features were not checked.','Las funciones comprobadas superaron sus pruebas. Las no aplicables no afectan el resultado.':'Checked features passed. Non-applicable checks do not affect the result.','Operación cancelada':'Operation cancelled','Copia APT comprobada':'APT recovery copy verified','Se verificaron los archivos anteriores y una simulación de restauración. No se modificaron los controladores.':'Previous archives and a restore simulation were verified. Drivers were not changed.','No se confirmó una copia restaurable. No se han cambiado los controladores.':'No restorable copy could be confirmed. Drivers were not changed.','No se pudo completar la operación solicitada. Consulta los detalles técnicos si necesitas ayuda.':'The requested operation could not be completed. See technical details if needed.','La GPU puede crear un contexto OpenGL acelerado.':'The GPU can create an accelerated OpenGL context.','No se confirmó OpenGL acelerado en esta GPU.':'Accelerated OpenGL was not confirmed on this GPU.','Se pudo inicializar EGL con aceleración Intel.':'EGL initialized with Intel acceleration.','No se confirmó un contexto EGL acelerado por Intel.':'An Intel-accelerated EGL context was not confirmed.','Esta plataforma gráfica no está activa en la sesión.':'This graphics platform is not active in the session.','Vulkan reconoce la GPU. No es una prueba de rendimiento 3D.':'Vulkan recognizes the GPU. This is not a 3D performance test.','Vulkan no enumeró esta GPU Intel.':'Vulkan did not enumerate this Intel GPU.','La API enumera GPU Intel. No se ejecutó un kernel de cómputo.':'The API enumerates Intel GPUs. No compute kernel was run.','No se detectó una GPU Intel mediante esta API.':'No Intel GPU was detected through this API.','Falta una herramienta de diagnóstico. No se ha comprobado esta función.':'A diagnostic tool is missing. This feature was not checked.','El controlador anuncia codificación y decodificación H.264, HEVC y AV1.':'The driver advertises H.264, HEVC and AV1 encoding and decoding.','No se confirmaron todos los perfiles de vídeo esperados.':'Not all expected video profiles were confirmed.','Se generó un vídeo de prueba mediante VA-API.':'A sample video was encoded using VA-API.','El vídeo de prueba se decodificó mediante VA-API.':'The sample video was decoded using VA-API.','No se pudo codificar el vídeo de prueba con la GPU.':'The sample video could not be encoded on the GPU.','No se pudo decodificar el vídeo de prueba con la GPU.':'The sample video could not be decoded on the GPU.','No se generó el vídeo de prueba necesario.':'The required sample video was not generated.','Entorno detectado. No se comprobó la aceleración de todas sus aplicaciones.':'Environment detected. Acceleration was not tested for all its apps.','Blender renderizó con la Arc B580 y Embree activado.':'Blender rendered using Arc B580 with Embree enabled.','Blender no completó el render de prueba con ray tracing.':'Blender did not finish the ray tracing test render.','Blender de Linglong no está instalado.':'Linglong Blender is not installed.','No se detectaron entornos Linglong, Flatpak ni Snap.':'No Linglong, Flatpak or Snap environments were detected.'
})) translations.set(source,target);

// Application inventory and functional probes are deliberately separate from GPU health.
for (const [source,target] of Object.entries({
 'La comprobación gráfica no requiere aplicaciones externas. Incluye pruebas de vídeo; no es un diagnóstico de todo el PC.':'The graphics check does not require external applications. It includes video checks; it is not a whole-PC diagnosis.',
 'Detectar y comprobar aplicaciones instaladas':'Discover and check installed applications',
 'Compatibilidad de aplicaciones':'Application compatibility',
 'No se ejecutaron pruebas funcionales aplicables.':'No applicable functional tests were run.',
 'Entorno consultado. Se buscan aplicaciones gráficas conocidas.':'Environment queried. Looking for known graphics applications.',
 'No se encontraron aplicaciones gráficas conocidas en los entornos consultados.':'No known graphics applications were found in the queried environments.',
 'Aplicación detectada. Todavía no dispone de una prueba gráfica automatizada.':'Application detected. An automated graphics test is not available yet.',
 'Se detectó la aplicación, pero su formato de instalación todavía no tiene una prueba compatible.':'Application detected, but its installation format does not yet have a compatible test.',
 'Cierra la aplicación para realizar su prueba sin interferir con tu trabajo.':'Close the application to test it without interfering with your work.',
 'No se pudo comprobar si la aplicación está abierta.':'Could not determine whether the application is running.',
 'No se pudo confirmar que la aplicación aislada esté cerrada.':'Could not confirm that the sandboxed application is closed.',
 'La aplicación no completó el render de prueba con oneAPI y ray tracing.':'The application did not finish the oneAPI and ray tracing test render.',
 'La aplicación completó un render usando exclusivamente la GPU Intel y ray tracing.':'The application completed a render exclusively on the Intel GPU with ray tracing.',
 'La aplicación no completó la codificación de vídeo por hardware con las bibliotecas del sistema.':'The application did not complete hardware video encoding using the system libraries.',
 'La aplicación codificó todos los fotogramas mediante la GPU con las bibliotecas del sistema.':'The application encoded all frames on the GPU using the system libraries.',
 'Acceso GPU observado':'Observed GPU access',
 'Un proceso de esta aplicación tiene abierto un dispositivo DRM. No identifica el formato de instalación ni demuestra un render correcto.':'An application process has a DRM device open. This does not identify its packaging format or prove a successful render.',
 'No hay una GPU Intel accesible para esta prueba.':'No accessible Intel GPU is available for this test.',
 'No se detectaron GPU Intel.':'No Intel GPUs were detected.',
 'No se pudo inicializar el controlador multimedia del sistema.':'The system media driver could not be initialized.',
 'El controlador multimedia nativo anuncia perfiles de decodificación.':'The native media driver reports decoding profiles.',
 'No se pudo inicializar el perfil multimedia local.':'The local media profile could not be initialized.',
 'El perfil multimedia local anuncia perfiles de decodificación; no sustituye el resultado nativo.':'The local media profile reports decoding profiles; this does not replace the native result.',
 'El controlador no anuncia codificación para este códec.':'The driver does not advertise encoding for this codec.',
 'El controlador no anuncia decodificación para este códec.':'The driver does not advertise decoding for this codec.',
 'Volver al vídeo de la distribución':'Use distribution media libraries',
 'Reparar integración de renderizado compatible':'Repair supported rendering integration',
 'La instalación automática aún no está validada para esta combinación de distribución, hardware y controlador del kernel. Puedes utilizar los diagnósticos.':'Automatic installation is not yet validated for this combination of distribution, hardware and kernel driver. Diagnostics remain available.',
 'Esta prueba de render está validada únicamente para Arc B580.':'This rendering test is validated only for Arc B580.',
 'Esta prueba de vídeo está validada únicamente para Arc B580.':'This video test is validated only for Arc B580.',
 'No se pudo consultar el entorno de aplicaciones.':'Could not query the application environment.'
})) translations.set(source,target);

translations.set('Procesos con acceso GPU','Processes with GPU access');
translations.set('Estos procesos de tu sesión tienen abierto un dispositivo DRM. No demuestra actividad de renderizado ni identifica el formato de instalación.','These processes in your session have a DRM device open. This does not demonstrate rendering activity or identify the packaging format.');

for (const [source,target] of Object.entries({
 'Entorno consultado. Se combinará con los lanzadores de escritorio.':'Environment queried. Results will be combined with desktop entries.',
 'No se encontraron candidatos gráficos en los entornos y lanzadores consultados.':'No graphics candidates were found in the queried environments and desktop entries.',
 'Aplicación candidata a usar la GPU. No hay una prueba funcional automatizada para ella.':'Potential GPU-using application. No automated functional test is available for it.',
 'FFmpeg no dispone del codificador H.264 VA-API.':'FFmpeg does not provide the H.264 VA-API encoder.',
 'No se pudo acceder al dispositivo o a sus bibliotecas por permisos.':'Permission denied accessing the device or its libraries.',
 'No se pudo inicializar el controlador de vídeo VA-API.':'The VA-API video driver could not be initialized.',
 'No se pudo cargar una dependencia necesaria para la prueba de vídeo.':'A dependency required for the video test could not be loaded.',
 'No se completó la codificación H.264 por hardware. Consulta los detalles técnicos.':'Hardware H.264 encoding did not complete. See technical details.',
 'La aplicación codificó todos los fotogramas mediante la GPU.':'The application encoded all frames using the GPU.',
 'La codificación funciona con el perfil local, pero no con las bibliotecas del sistema. La integración multimedia nativa requiere atención.':'Encoding works with the local profile, but not with system libraries. Native media integration needs attention.',
 'Perfil local':'Local profile'
})) translations.set(source,target);

translations.set('Bibliotecas del sistema','System libraries');
translations.set('Perfil multimedia local','Local multimedia profile');

for(const [source,target] of Object.entries({
 'Animaciones':'Animations','Transiciones suaves. Se respeta la preferencia de movimiento reducido del sistema.':'Smooth transitions. The system reduced-motion preference is respected.', 'Buscar aplicación':'Search applications','Todos los estados':'All statuses','Todas las categorías':'All categories','Categoría':'Category','Navegación':'Browsing','Multimedia':'Multimedia','Juegos':'Games','Desarrollo':'Development','Ofimática':'Office','Otras aplicaciones':'Other applications','No hay aplicaciones que coincidan con los filtros.':'No applications match the filters.','Entornos y procesos observados':'Environments and observed processes',
 'No se pudo ejecutar la prueba aislada del navegador.':'The isolated browser check could not run.','El navegador no devolvió un resultado verificable.':'The browser did not return a verifiable result.','El navegador no completó la prueba de dibujo WebGL 2.':'The browser did not complete the WebGL 2 drawing test.','La prueba WebGL 2 dibujó mediante un renderizador por software.':'The WebGL 2 test used a software renderer.','El dibujo WebGL 2 funciona, pero no se confirmó aceleración Intel.':'WebGL 2 drawing works, but Intel acceleration was not confirmed.','El navegador dibujó y verificó píxeles WebGL 2 con un renderizador Intel.':'The browser drew and verified WebGL 2 pixels with an Intel renderer.','Este formato del navegador todavía no tiene una prueba aislada compatible.':'This browser installation format does not yet have a compatible isolated test.','No se pudo preparar un perfil temporal de prueba.':'Could not prepare a temporary test profile.','Este formato del reproductor todavía no tiene una prueba aislada compatible.':'This player installation format does not yet have a compatible isolated test.','No se pudo preparar una muestra temporal.':'Could not prepare a temporary sample.','No se pudo generar la muestra H.264 de prueba.':'Could not generate the H.264 test sample.','No se pudo completar la prueba aislada del reproductor.':'The isolated player test could not complete.','El reproductor completó la muestra con decodificación por hardware VA-API.':'The player completed the sample with VA-API hardware decoding.','No se confirmó la decodificación por hardware de la muestra en el reproductor.':'Hardware decoding of the sample in the player was not confirmed.'
}))translations.set(source,target);

translations.set("Se observó acceso a la GPU por esta aplicación. No se comprobó el renderizado.","GPU access was observed for this application. Rendering was not tested.");

for(const [source,target] of Object.entries({
'Sin errores en las pruebas realizadas':'No errors in completed checks',
'Las pruebas ejecutadas no detectaron errores; las funciones pendientes aún no se han validado.':'Completed checks found no errors; pending features have not been validated.',
'aplicaciones con resultado funcional':'applications with a functional result',
'Las aplicaciones pendientes no se consideran defectuosas.':'Unchecked applications are not considered faulty.',
'La prueba sin ventana no confirmó aceleración; el navegador de escritorio sigue sin comprobar.':'The headless test did not confirm acceleration; the desktop browser remains unverified.',
'Actividad GPU observada':'Observed GPU activity',
'Se observó actividad real en motores GPU durante el muestreo. No es una prueba de rendimiento ni de renderizado.':'GPU engine activity was observed during sampling. This is not a performance or rendering test.',
'WebGPU no está disponible o no devolvió un resultado verificable en esta sesión de prueba.':'WebGPU is unavailable or did not return verifiable evidence in this test session.',
'WebGPU seleccionó un adaptador de respaldo; no se confirmó aceleración Intel.':'WebGPU selected a fallback adapter; Intel acceleration was not confirmed.',
'El resultado del cálculo WebGPU no coincide con los valores esperados.':'The WebGPU compute result did not match the expected values.',
'WebGPU ejecutó un cálculo y verificó sus cuatro valores con un adaptador Intel.':'WebGPU executed a compute task and verified all four values using an Intel adapter.',
'WebGPU completó el cálculo, pero no se confirmó que el adaptador sea Intel.':'WebGPU completed the computation, but an Intel adapter could not be confirmed.',
'WebGL 2 funciona, pero WebGPU produjo un resultado incorrecto.':'WebGL 2 works, but WebGPU returned an incorrect result.'
}))translations.set(source,target);

for (const [source,target] of Object.entries({
  "Observación de GPU en curso": "GPU observation in progress",
  "Observación de GPU finalizada": "GPU observation completed",
  "Utiliza tus aplicaciones durante 30 segundos": "Use your apps for 30 seconds",
  "Abre o utiliza la aplicación ahora. No se abrirá automáticamente.": "Open or use the application now. It will not open automatically.",
  "Comprobar durante el uso": "Check during use",
  "Observar esta aplicación (30 s)": "Observe this application (30 s)",
  "Uso de GPU confirmado": "GPU activity confirmed",
  "Sin actividad medida": "No activity measured",
  "Acceso GPU, sin medición": "GPU access, no measurement",
  "GPU no confirmada": "GPU use not confirmed",
  "No observada": "Not observed",
  "aplicaciones con actividad GPU medida": "applications with measured GPU activity",
  "La observación no repite las pruebas automáticas. Los resultados anteriores se muestran por separado en los detalles.": "Observation does not repeat automatic tests. Previous results are shown separately in the details.",
  "Se midió el uso de GPU cuando hubo contadores accesibles. No se ha ejecutado una prueba automática de renderizado.": "GPU usage was measured where counters were accessible. No automatic rendering test was run.",
  "No se identificó un proceso de esta aplicación durante la observación. Ábrela y realiza una operación gráfica.": "No process for this app was identified during observation. Open it and perform a graphics operation.",
  "La aplicación estaba en ejecución, pero no se pudo confirmar acceso directo a la GPU. No demuestra un fallo ni renderizado por software.": "The app was running, but direct GPU access could not be confirmed. This does not prove failure or software rendering.",
  "Se confirmó acceso a la GPU, pero no se obtuvieron dos lecturas comparables de sus contadores.": "GPU access was confirmed, but two comparable counter readings were unavailable.",
  "Los contadores comparables no aumentaron durante la observación. Puede estar inactiva o utilizar otra ruta gráfica.": "Comparable counters did not increase during observation. The app may be idle or use another graphics path.",
  "Se midió actividad de motores GPU atribuida a esta aplicación. No certifica la corrección visual ni todas sus funciones.": "GPU engine activity attributable to this app was measured. It does not certify visual correctness or all functions.",
  "Última prueba automática de esta sesión": "Last automatic test in this session",
  "Abre el IDE y utiliza el editor o una vista previa. Para virtualización, observa Android Emulator por separado.": "Open the IDE and use the editor or a preview. For virtualization, observe Android Emulator separately.",
  "Inicia un dispositivo virtual desde el IDE y utiliza una aplicación con animaciones o gráficos 3D.": "Start a virtual device from the IDE and use an application with animations or 3D graphics.",
  "Utiliza una sesión remota autorizada y desplaza su contenido o reproduce una animación.": "Use an authorized remote session and scroll its content or play an animation.",
  "Abre una presentación de prueba y reproduce las diapositivas con transiciones.": "Open a test presentation and play slides with transitions.",
  "Abre un dibujo de prueba, desplaza el lienzo y cambia el zoom. El trazado vectorial puede utilizar la CPU.": "Open a test drawing, pan and zoom the canvas. Vector tracing may use the CPU.",
  "Desplaza un documento o utiliza una vista previa gráfica.": "Scroll a document or use a graphical preview.",
  "Utiliza una página con contenido gráfico o vídeo.": "Use a page with graphics or video.",
  "Reproduce un vídeo de prueba si la aplicación admite vídeo.": "Play a test video if the application supports video.",
  "Entra en una escena jugable y mueve la cámara o los elementos del juego.": "Enter a playable scene and move the camera or game objects.",
  "Abre un dibujo de prueba y utiliza el lienzo o el renderizado.": "Open a test drawing and use the canvas or rendering.",
  "Abre la aplicación y utiliza la función gráfica que deseas comprobar.": "Open the application and use the graphics feature you want to check."
})) translations.set(source,target);
for (const [source,target] of Object.entries({
  "Prueba de rendimiento 3D": "3D performance test",
  "Dibuja y verifica 120 fotogramas OpenGL fuera de pantalla en la GPU seleccionada. Mide tiempo medio y P95; no mide los FPS de tus juegos.": "Draw and verify 120 offscreen OpenGL frames on the selected GPU. Measure mean and P95 draw times, not game FPS.",
  "Probar GPU seleccionada": "Test selected GPU",
  "Prueba automática: superada": "Automatic test: passed",
  "Prueba automática: requiere atención": "Automatic test: needs attention",
  "Prueba automática: sin validación funcional": "Automatic test: no functional validation",
  "Pruebas automáticas superadas en esta sesión": "Automatic tests passed in this session",
  "La prueba de dibujo no terminó correctamente. Consulta los detalles técnicos.": "The draw test did not finish correctly. See technical details.",
  "El resultado no es inequívoco.": "The result is ambiguous.",
  "No se pudo crear un contexto de prueba compatible en esta GPU.": "A compatible test context could not be created on this GPU.",
  "No se recibió una medición verificable de la GPU.": "No verifiable GPU measurement was received.",
  "La prueba utilizó renderizado por software.": "The test used software rendering.",
  "No se obtuvo una medición temporal válida.": "No valid timing measurement was obtained.",
  "La GPU dibujó y verificó 120 fotogramas fuera de pantalla. No es una medición de FPS de videojuegos ni de fotogramas presentados.": "The GPU drew and verified 120 offscreen frames. This does not measure game FPS or presented frames.",
  "No hay acceso al dispositivo gráfico seleccionado.": "The selected graphics device is inaccessible.",
  "No se encontró la GPU Intel seleccionada.": "The selected Intel GPU was not found.",
  "Level Zero · Transferencia de memoria": "Level Zero · Memory transfer",
  "La prueba de memoria no terminó; no se puede validar el resultado.": "The memory test did not finish; the result cannot be validated.",
  "Se comprobaron dos patrones completos de 16 MiB tras copiar a memoria del dispositivo y devolverlos al host.": "Two complete 16 MiB patterns were verified after copying to device memory and back to the host.",
  "No se pudo preparar la prueba de memoria.": "The memory test could not be prepared.",
  "La transferencia no terminó o los datos recuperados no coincidieron.": "The transfer did not finish or the returned data did not match.",
  "No se obtuvo una prueba verificable de memoria.": "No verifiable memory test result was obtained.",
  "Una o más pruebas de transferencia de memoria fallaron.": "One or more memory transfer tests failed.",
  "Las GPU enumeradas devolvieron correctamente los patrones de memoria de prueba. No es una comprobación de toda la VRAM ni de kernels Level Zero.": "The enumerated GPUs returned the test memory patterns correctly. This does not test all VRAM or Level Zero kernels.",
  "Algunas GPU superaron la prueba de memoria; otras no pudieron verificarse.": "Some GPUs passed the memory test; others could not be verified."
})) translations.set(source,target);

translations.set("Versión objetivo", "Target version");
translations.set("Licencia completa: /usr/share/doc/intel-graphics-installer/LICENSE", "Full license: /usr/share/doc/intel-graphics-installer/LICENSE");

for (const [source,target] of Object.entries({
  "Instalación incompleta": "Installation incomplete",
  "Instalación pendiente": "Installation pending",
  "Graphics Software actualizado": "Graphics Software updated",
  "Cierra y vuelve a abrir Graphics Software. No necesitas reiniciar.": "Close and reopen Graphics Software. No restart is required.",
  "Preparando: Graphics Software · verificando el paquete incluido.": "Preparing: Graphics Software · verifying the bundled package."
})) translations.set(source,target);

translations.set("Hay una solicitud anterior de mantenimiento pendiente. Solo afecta a las operaciones de controladores; Graphics Software se puede actualizar sin reiniciar.", "A previous maintenance request is pending. It only affects driver operations; Graphics Software can be updated without restarting.");
translations.set("Hay una restauración de protección pendiente. Es independiente de la actualización de Graphics Software.", "Protection restoration is pending. This is independent of the Graphics Software update.");
