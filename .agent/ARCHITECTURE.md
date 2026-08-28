# 🏛️ TK (Trueka) — Arquitectura y Topología

## 🌐 Visión General
**Trueka** es una plataforma colaborativa y minimalista de comercio e intercambio de artículos de segunda mano y colección (*trueque moderno*). Su propósito es facilitar el intercambio directo entre personas sin intermediarios ni comisiones, promoviendo la economía circular y la reutilización de objetos.

El sistema está concebido con un enfoque monolítico nativo en **Go (Fiber)** de consumo ultra-bajo (< 10MB RAM) y frontend en **Vanilla HTML5/CSS/JS** sin dependencias externas ni compiladores pesados de Node.js.

---

## 📂 Mapa del Repositorio
```
TK/
├── .agent/                      # Memoria de trabajo del agente de IA
│   ├── RULES.md                 # Convenciones y restricciones técnicas
│   ├── STATE.md                 # Estado vivo del proyecto y próximos pasos
│   └── ARCHITECTURE.md          # Arquitectura del sistema y endpoints
├── cmd/
│   ├── app/                     # Punto de entrada de la app pública (Puerto 3005)
│   │   └── main.go
│   └── admin/                   # Punto de entrada del módulo admin autónomo (Puerto 3006)
│       └── main.go
├── data/
│   ├── config.json              # CMS dinámico: textos y copys fijos del sitio
│   └── products.json            # Persistencia de artículos y propuestas
├── docs/                        # Documentación técnica extendida
│   ├── DEPLOY_OCI.md            # Guía de despliegue en Oracle Cloud / Ubuntu
│   ├── MANUAL_DE_OPERACION.md   # Manual de uso y operación del sistema
│   └── MANUAL_MONITOREO.md      # Guía de monitoreo y telemetría
├── internal/
│   ├── admin/                   # Módulo y API de administración/CMS
│   │   └── server.go
│   ├── handler/                 # Controladores HTTP REST
│   │   ├── config.go            # Endpoints del CMS
│   │   └── product.go           # Endpoints de productos, subidas y propuestas
│   ├── model/                   # Estructuras y entidades de dominio
│   │   ├── config.go            # Modelos SiteConfig
│   │   └── product.go           # Modelos Product, TradeProposal, Cart
│   ├── server/                  # Configuración del servidor Fiber principal
│   │   └── server.go
│   └── store/                   # Persistencia transaccional thread-safe (sync.RWMutex)
│       ├── config_store.go      # Store de configuración CMS
│       └── store.go             # Store de productos y catálogo
├── scripts/
│   ├── dev.sh                   # Iniciar entorno local en 1 comando (App + Admin)
│   ├── build.sh                 # Compilar binarios nativos optimizados
│   ├── deploy.sh                # Script de despliegue en servidor / OCI
│   ├── stop.sh                  # Detener servicios y liberar puertos
│   ├── systemd/                 # Unidades de servicio para Linux / systemd
│   │   ├── trueka.service
│   │   └── trueka-admin.service
│   └── windows/                 # Scripts auxiliares para Windows (.bat)
│       ├── start-app.bat
│       ├── start-admin.bat
│       ├── start-all.bat
│       └── stop-admin.bat
├── web/
│   ├── admin/                   # Panel de Administración & CMS Web
│   │   ├── admin.js
│   │   ├── index.html
│   │   └── style.css
│   └── static/                  # Frontend público de Trueka
│       ├── app.js
│       ├── favicon.svg
│       ├── index.html
│       ├── style.css
│       ├── images/              # Assets e imágenes base de catálogo
│       └── uploads/             # Directorio de fotos subidas por usuarios (.gitkeep)
├── .gitignore                   # Exclusiones universales
├── go.mod                       # Módulo Go (github.com/jamesisla/TK)
├── go.sum                       # Checksums de dependencias
└── README.md                    # Presentación humana y guía de uso
```

---

## 🗄️ Entidades Clave de Dominio

### 1. `Product`
* Identificador único (`trk-xxxxxx`), título, categoría, estado/condición (`score 1-10`), época, descripción, imagen.
* Estado de disponibilidad (`disponible`, `en_negociacion`, `trueke_completado`).
* Preferencias de trueque (`LookingFor`, `LookingForNote`).
* Historial de propuestas recibidas (`TradeProposals`).

### 2. `TradeProposal`
* ID de propuesta, artículo destino, artículo ofrecido (opcionalmente creado en catálogo), proponente, teléfono, mensaje, estado (`pendiente`, `aceptada`, `rechazada`).

### 3. `SiteConfig` (CMS)
* Textos del cintillo superior (anuncios), títulos y subtítulos del Hero, pasos explicativos (1, 2, 3) y textos del pie de página con actualización en caliente.

---

## 🔗 Endpoints Clave

### API Pública (`/api/`)
* `GET /api/health` — Verificación de salud y versión.
* `GET /api/config` — Obtener textos fijos dinámicos del CMS.
* `GET /api/products` — Listado y búsqueda con filtros avanzados (categoría, wishlist, condición, estado, orden).
* `GET /api/products/:id` — Detalle de artículo.
* `POST /api/products` — Publicar un nuevo artículo para trueque.
* `POST /api/upload` — Subida de imágenes a disco con validación de magic bytes.
* `POST /api/products/:id/propose` — Enviar propuesta de trueque vinculada.
* `POST /api/trade/whatsapp` — Generar enlace formateado para WhatsApp.

### API de Administración & CMS (`/api/admin/`)
* `POST /api/admin/auth/verify` — Validación de credenciales de administrador.
* `GET /api/admin/status` — Métricas de telemetría (RAM, goroutines, uptime, estadísticas).
* `GET /api/admin/config` — Obtener configuración actual.
* `PUT /api/admin/config` — Actualizar mensajes fijos del sitio (CMS).
* `POST /api/admin/config/reset` — Restaurar configuración predeterminada.
* `GET /api/admin/products` — Listado completo de artículos y propuestas.
* `PUT /api/admin/products/:id/status` — Modificar estado de artículo.
* `DELETE /api/admin/products/:id` — Eliminar artículo.
* `GET /api/admin/proposals` — Historial consolidado de todas las propuestas de la plataforma.
