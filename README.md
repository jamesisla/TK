# 🔄 TK (Trueka) — Plataforma de Intercambio & Trueque con CMS y Módulo de Administración

**Trueka** es una plataforma colaborativa y minimalista de trueque e intercambio de artículos de segunda mano y colección, diseñada con una arquitectura monolítica en **Go (Fiber)** de consumo ultra-bajo (< 10MB RAM) y un frontend en **Vanilla HTML5/CSS3/JS** nativo con modos Claro ("Canvas") y Oscuro ("Noir").

Incluye un **Módulo Independiente de Administración y CMS** para editar contenidos fijos en caliente, moderar anuncios, evaluar propuestas de intercambio y supervisar métricas de salud del sistema.

---

## 🛠️ Stack Tecnológico

* **Lenguaje & Servidor:** Go 1.22+ con Fiber v2 (Alto rendimiento, latencia < 2ms, < 10MB RAM).
* **Persistencia:** Almacenamiento JSON transaccional thread-safe con `sync.RWMutex` (`data/products.json` y `data/config.json`).
* **Frontend:** Vanilla HTML5 semántico + CSS3 moderno (Variables CSS, Flexbox/Grid) + JavaScript ES6+ nativo (0 KB dependencias externas).
* **Seguridad:** Fiber Helmet (Anti-XSS, Anti-Clickjacking, NoSniff), Global Rate Limiter y validación estricta de Magic Bytes en uploads.
* **Integraciones:** Cierre directo de acuerdos vía WhatsApp con mensaje preformateado.

---

## 🏛️ Arquitectura del Repositorio

```text
TK/
├── .agent/                      # Memoria de trabajo del agente de IA
│   ├── RULES.md                 # Convenciones y restricciones técnicas
│   ├── STATE.md                 # Estado vivo del proyecto y próximos pasos
│   └── ARCHITECTURE.md          # Arquitectura del sistema y endpoints
├── cmd/
│   ├── app/                     # Servidor de la aplicación pública Trueka (:3005)
│   │   └── main.go
│   └── admin/                   # Módulo independiente de administración y CMS (:3006)
│       └── main.go
├── data/
│   ├── config.json              # Mensajes fijos editables del sitio (CMS)
│   └── products.json            # Persistencia de artículos y propuestas de trueque
├── docs/                        # Documentación técnica extendida
│   ├── DEPLOY_OCI.md            # Guía de despliegue en Oracle Cloud / Ubuntu
│   ├── MANUAL_DE_OPERACION.md   # Manual de uso y operación del sistema
│   └── MANUAL_MONITOREO.md      # Guía de monitoreo y telemetría
├── internal/
│   ├── admin/                   # Servidor y API del módulo de administración
│   ├── handler/                 # Controladores REST (Productos, Subidas, Configuración)
│   ├── model/                   # Modelos de dominio (Product, TradeProposal, SiteConfig)
│   ├── server/                  # Servidor web principal y middlewares
│   └── store/                   # Persistencia en disco y concurrencia segura
├── scripts/
│   ├── dev.sh                   # Iniciar entorno local en 1 comando (App + Admin)
│   ├── build.sh                 # Compilar binarios nativos Go optimizados
│   ├── deploy.sh                # Script de despliegue en servidor / OCI
│   ├── stop.sh                  # Detener servicios y liberar puertos
│   ├── systemd/                 # Unidades de servicio Linux (trueka.service, trueka-admin.service)
│   └── windows/                 # Scripts auxiliares para Windows (.bat)
├── web/
│   ├── admin/                   # Panel de Control & CMS Web (HTML/CSS/JS)
│   └── static/                  # Frontend público de Trueka (HTML/CSS/JS/Assets)
├── .gitignore                   # Exclusiones universales
├── deploy.sh                    # Enlace de despliegue rápido
├── go.mod                       # Módulo Go (github.com/jamesisla/TK)
├── go.sum                       # Checksums de dependencias
└── README.md                    # Este archivo
```

---

## 🚀 Inicio Rápido en Desarrollo Local

### 1. Iniciar Todos los Servicios en 1 Comando (Recomendado)

```bash
bash scripts/dev.sh
```

Levanta en simultáneo:
* 🌐 **Trueka Público:** [http://localhost:3005](http://localhost:3005)
* 🛠️ **Trueka Admin & CMS:** [http://localhost:3006](http://localhost:3006)
* 📌 **Admin Integrado en la App Principal:** [http://localhost:3005/admin](http://localhost:3005/admin)

---

### 2. Iniciar Servicios por Separado

**App Pública (Puerto 3005):**
```bash
PORT=3005 go run ./cmd/app
```

**Módulo Autónomo de Administración (Puerto 3006):**
```bash
PORT=3006 go run ./cmd/admin
```

---

### 3. Compilar Binarios Nativos Autónomos

```bash
bash scripts/build.sh
```

Genera binarios nativos optimizados sin dependencias CGO (`./trueka` y `./trueka-admin`).

---

### 4. Detener Servicios

```bash
bash scripts/stop.sh
```

---

## 🔑 Credenciales y Control del Módulo Admin

* **Clave Secreta por Defecto:** `trueka-admin-2026` (configurable mediante variable de entorno `ADMIN_SECRET`).
* **Estado y Telemetría en Tiempo Real:**
  ```bash
  curl http://localhost:3006/api/admin/status
  ```
* **Detener el módulo Admin vía API:**
  ```bash
  curl -X POST -H "X-Admin-Token: trueka-admin-2026" http://localhost:3006/api/admin/stop
  ```

---

## 📝 Gestor de Mensajes Fijos (CMS)

Desde el panel de administración ([http://localhost:3006](http://localhost:3006)) en la pestaña **"Mensajes Fijos (CMS)"** podrás editar en tiempo real:
1. **Cintillo Superior de Anuncio:** Texto, etiqueta (tag) y visibilidad.
2. **Encabezado y Marca:** Subtítulo de marca y placeholder del buscador.
3. **Sección Central (Hero):** Título principal H1 y subtítulo.
4. **Pasos Explicativos 1, 2 y 3:** Flujo del proceso de intercambio.
5. **Pie de Página (Footer):** Lema y leyenda de copyright.

> Todos los cambios se guardan atómicamente en `data/config.json` y se reflejan de inmediato sin reiniciar el servidor.

---

## 📚 Documentación Técnica Detallada

* 📖 [**Manual de Operación:**](file:///home/ma/Projects/TK/docs/MANUAL_DE_OPERACION.md) Guía completa de uso de la plataforma, publicación de artículos, propuestas de trueque y panel de administración.
* 📡 [**Manual de Monitoreo:**](file:///home/ma/Projects/TK/docs/MANUAL_MONITOREO.md) Comandos de health check, verificación de servicios systemd y monitoreo de recursos.
* ☁️ [**Guía de Despliegue OCI / Ubuntu:**](file:///home/ma/Projects/TK/docs/DEPLOY_OCI.md) Configuración paso a paso en Oracle Cloud Infrastructure, systemd, SSL y reverse proxy.
* 📋 [**Reglas del Asistente:**](file:///home/ma/Projects/TK/.agent/RULES.md) Guía anti-entropía y convenciones técnicas.
* 📍 [**Estado Operativo:**](file:///home/ma/Projects/TK/.agent/STATE.md) Sprint actual y backlog.
