# 📋 TK (Trueka) — Reglas del Asistente & Convenciones

## 🛠️ Stack Tecnológico
* **Backend:** Go 1.22+ (Fiber v2, HTTP Server nativo ultra-rápido, < 10MB RAM).
* **Persistencia:** Almacenamiento JSON transaccional thread-safe con `sync.RWMutex` (`data/products.json` y `data/config.json`).
* **Frontend:** Vanilla HTML5 semántico, CSS3 moderno (Variables CSS, temas Claro "Canvas" y Oscuro "Noir"), JavaScript ES6+ nativo sin frameworks externos ni build steps pesados.
* **Seguridad:** Fiber Helmet (Anti-XSS, Anti-Clickjacking, MIME sniffing protection), Global Rate Limiter, Limiter estricto para uploads y validación de Magic Bytes en subida de imágenes.
* **Puertos Locales:**
  * **Trueka Web Principal (Público):** `http://localhost:3005`
  * **Trueka Admin & CMS (Módulo Autónomo):** `http://localhost:3006` (también integrado bajo `http://localhost:3005/admin`)

---

## 📐 Convenciones de Código & Arquitectura
1. **Modularidad Go (`internal/`):**
   * Controladores HTTP y endpoints en `internal/handler/`
   * Servidor principal y middlewares en `internal/server/`
   * Módulo independiente de administración y CMS en `internal/admin/`
   * Modelos y schemas de datos en `internal/model/`
   * Capa de persistencia y concurrencia en `internal/store/`
2. **Higiene de Datos & Persistencia:**
   * Toda escritura a disco debe ser atómica y protegida por mutex (`sync.RWMutex`).
   * Las imágenes subidas por usuarios se validan por encabezado MIME (Magic Bytes) y se guardan con identificador aleatorio único en `web/static/uploads/`.
3. **Frontend UI/UX:**
   * Sin dependencias de npm ni node_modules para máxima ligereza y velocidad de carga instantánea.
   * Modos visuales duales (Claro / Oscuro) con persistencia en `localStorage`.
   * Integración directa con WhatsApp para cierre de tratos y negociación.

---

## 🚫 Restricciones Obligatorias (Anti-Entropía)
* ❌ **NO subas binarios compilados (`trueka`, `trueka-admin`, `*.exe`), ejecutables ni archivos temporales al repositorio.**
* ❌ **NO subas fotos subidas por usuarios en `web/static/uploads/` a git (mantener solo `.gitkeep`).**
* ❌ **NO agregues dependencias pesadas de bases de datos o frameworks de Node si Fiber + Vanilla JS satisfacen el requisito con < 10MB RAM.**
* ❌ **NO dejes secretos, tokens administrativos ni teléfonos de contacto hardcodeados en el código fuente.**
* ❌ **NO utilices rutas absolutas de Windows (ej. `C:\...`) en código o documentación.**

---

## 🔄 Protocolo de Sesión de Desarrollo
1. **Al iniciar:** Leer `.agent/STATE.md` para recuperar el hilo de trabajo.
2. **Antes de codificar:** Presentar un plan conciso de 2-3 pasos.
3. **Al finalizar:** Actualizar `.agent/STATE.md` con los avances y los siguientes pasos.
