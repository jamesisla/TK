# 📍 TK (Trueka) — Estado Operativo & Continuidad

* **Proyecto:** TK (Trueka — Plataforma de Intercambio & Trueque con CMS y Módulo Admin)
* **Versión Actual:** `v1.3.0`
* **Repositorio:** `https://github.com/jamesisla/TK.git`
* **Rama:** `main`
* **Última Actualización:** 2026-08-28

---

## 🎯 Estado Actual (Sprint Activo)
* **Completado:**
  * ✅ Monolito de ultra-bajo consumo en Go con Fiber v2 (< 10MB RAM).
  * ✅ Frontend público interactivo (filtros, categorías, búsqueda con normalización de acentos, modal de trueke, dual theme Claro/Oscuro).
  * ✅ Módulo independiente y autónomo de Administración y CMS (gestión de artículos, moderación de propuestas, métricas de runtime, edición en vivo de textos fijos en `data/config.json`).
  * ✅ Validación estricta de seguridad: HTTP Helmet headers, Magic Bytes en upload de imágenes, Rate Limiter global y específico.
  * ✅ Sistema de negociación directa e integración con WhatsApp para cierre de acuerdos.
  * ✅ Estandarización completa de scripts de desarrollo, build y despliegue para Linux y OCI.
  * ✅ Estandarización de módulos de Go bajo `github.com/jamesisla/TK`.

---

## 📋 Próximos Pasos (Backlog Inmediato)
1. [ ] Crear repositorio remoto en GitHub (`gh repo create jamesisla/TK --public`).
2. [ ] Ejecutar primer push al repositorio remoto (`git push -u origin main`).
3. [ ] Agregar soporte opcional de notificaciones por webhook (Discord/Telegram) cuando se envíe una nueva propuesta de trueque.

---

## ⚠️ Bloqueos / Notas Técnicas
* Ninguno. El proyecto compila limpiamente y está listo para producción.
