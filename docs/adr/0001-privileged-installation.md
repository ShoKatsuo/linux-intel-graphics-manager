# ADR 0001: Aislar las mutaciones privilegiadas

Estado: aceptado para la alfa.

El DEB instala el asistente, no actualiza el sistema durante su posinstalación. La interfaz no ejecuta comandos privilegiados genéricos. Las operaciones APT reales y la recuperación de Mesa se bloquean hasta implementar un servicio Polkit con plan estructurado, revalidación y respaldo. Se prefiere una funcionalidad de diagnóstico verificable antes que una actualización de sistema insegura.
