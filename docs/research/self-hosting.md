# Autohospedaje: cómo funciona y a qué sistemas dar soporte

Ticket: [#67](https://github.com/joansgarcia/o11y/issues/67) (mapa [#1](https://github.com/joansgarcia/o11y/issues/1)).
Fecha de investigación: 2026-12-06.

**Convención.** El repo guarda sus investigaciones en `docs/research/*.md`, en español, con cabecera de ticket y fecha (ver `docs/research/storage-postgres-vs-sqlite.md`). Este archivo la sigue.

**Pregunta.** Qué sistemas de autohospedaje usan los Operators para un servicio como o11y (un proceso, SQLite en disco local), cuáles encajan y a cuáles dar soporte en v0.1. Prioridad: facilidad de despliegue y de funcionamiento.

**Fuentes.** Documentación oficial (Docker, GitHub, Caddy, nginx, SQLite, Litestream, Fly.io, Railway, Coolify, GoReleaser), archivos reales de los repos de Sentry, GlitchTip, Plausible, Uptime Kuma, Umami y PocketBase, y el código de este repo. Lo que no pude confirmar en una fuente primaria está marcado **[no verificado]**.

**Hallazgo previo importante.** Gran parte de lo que "habría que construir" ya existe en el repo (sección 5.1). Falta menos de lo que parece: publicar el primer release, hacer pública la imagen, y decidir qué receta de HTTPS se documenta.

**Decisión (2026-12-06).** Se adopta la **opción B** (4.2): Docker Compose + Caddy en un VPS, con las recomendaciones de la sección 5 (dos recetas de Compose, `compose.yaml` y `Caddyfile` versionados, healthcheck, guía ampliada). Otras opciones quedan para más adelante. Pendientes: un ADR para `compose.yaml` y healthcheck (contradice parcialmente #16), y el primer tag, que espera a que el mapa [#1](https://github.com/joansgarcia/o11y/issues/1) complete la versión 0.1.0.

**Actualización (2026-12-09).** Se implementó la opción (a) de 5.4: subcomando `o11y healthcheck` y `HEALTHCHECK` en el `Dockerfile` (ver [ADR 0007](../adr/0007-compose-caddy-self-hosting.md)). Las menciones de "la imagen no declara `HEALTHCHECK`" en las secciones 2, 5.1 y 6 describen el estado a fecha de la investigación.

**Actualización (2026-12-09, #105).** `deploy/compose.yaml`, `deploy/caddy/compose.yaml` y `deploy/caddy/Caddyfile` están versionados y se adjuntan a cada release. La subred fija de 6.3 funciona con el código de o11y: `deploy/smoke_test.sh`, en CI, comprueba a través de Caddy (con `localhost` y la CA interna de Caddy) que la cookie de sesión sale con `Secure` y que el SSE llega sin buffer. Sigue pendiente la prueba con un certificado real en un VPS limpio.

---

## 1. Modelo mental para principiantes

### 1.1 Por qué NO es "clonar el repo y actualizar desde main"

Esa idea funciona para *desarrollar*, no para *operar*. Clonar `main` obliga al Operator a tener Go, Node y pnpm, a compilar la UI y el binario, y a seguir una rama que cambia sin avisos (el README de o11y dice que el protocolo y el formato de datos "may change without notice" hasta el primer release estable — `README.md`). Lo que se instala en producción es un **artefacto ya construido** (una imagen), identificado por una **versión fija**.

Los proyectos grandes tampoco hacen "seguir main":

- Sentry self-hosted sí usa `git clone`, pero **sobre un tag de release**, y luego ejecuta `./install.sh` y `docker compose up --wait`; el repo es un instalador de la configuración, no el código de Sentry — [develop.sentry.dev/self-hosted](https://develop.sentry.dev/self-hosted/). Su README describe la rama de desarrollo como "packaged up for low-volume deployments and proofs-of-concept" — [README de getsentry/self-hosted](https://raw.githubusercontent.com/getsentry/self-hosted/master/README.md).
- Plausible CE también clona, con `git clone -b v3.0.1 --single-branch` (un tag, no `main`) — [README de plausible/community-edition en v3.0.1](https://raw.githubusercontent.com/plausible/community-edition/v3.0.1/README.md). Su `compose.yml` usa la imagen `ghcr.io/plausible/community-edition:v3.2.2` — [compose.yml](https://github.com/plausible/community-edition/blob/main/compose.yml) (leído vía `gh api`).
- Uptime Kuma, GlitchTip, Umami y PocketBase se instalan con una imagen o un binario, sin clonar nada (sección 3).

o11y ya está diseñado así: `README.md` dice "self-hosted with Docker Compose, from the image `ghcr.io/joansgarcia/o11y`".

### 1.2 Conceptos

| Concepto | Qué es | Analogía con lo que ya sabes |
|---|---|---|
| **Imagen** | Plantilla de solo lectura con el programa y lo que necesita para correr. Se construye una vez y se versiona (`0.1.3`). | El resultado de tu `docker build` local. |
| **Contenedor** | Una imagen en ejecución. Si lo borras, se pierde lo que escribió dentro, salvo lo que esté en un volumen. | El `docker run` que ya haces. |
| **Volumen** | Almacenamiento gestionado por Docker que "exists independently of any container": al borrar el contenedor, el volumen sigue. No se borra solo; `docker volume prune` borra los no usados — [docs.docker.com/engine/storage/volumes](https://docs.docker.com/engine/storage/volumes/). | Donde viven `ingest.db` y `data.db`. |
| **Registry** | Servidor que guarda imágenes para descargarlas desde cualquier máquina. Docker Hub es uno; **ghcr.io** es el de GitHub — [docs de GitHub Container registry](https://docs.github.com/en/packages/working-with-your-packages-and-containers/working-with-the-container-registry) (la página no devolvió contenido útil al leerla; lo que sigue de ghcr viene de la página de visibilidad y de `.goreleaser.yaml`). | El "App Store" de imágenes. |
| **VPS** | Un servidor Linux virtual alquilado (Hetzner, DigitalOcean...) con IP pública, donde corre Docker. | Tu máquina local, pero encendida siempre y visible desde internet. |
| **Compose** | Un archivo `compose.yaml` que describe contenedores, puertos y volúmenes; `docker compose up -d` los crea. | `docker run` con todas las opciones guardadas en un archivo. |

Flujo real: **tú** publicas una imagen en el registry (automático con GitHub Actions al crear un tag) → **el Operator** en su VPS ejecuta `docker compose pull && docker compose up -d` → Docker descarga la imagen nueva y recrea el contenedor; los datos siguen en el volumen. El mismo ciclo está en la guía de GlitchTip: `docker compose pull`, luego `docker compose stop` y `docker compose up -d`; las migraciones corren solas — [glitchtip.com/documentation/install](https://glitchtip.com/documentation/install). Y en `docs/deploy.md` de o11y, sección Upgrade.

### 1.3 Reverse proxy: qué hace y si nginx cuenta

Un **reverse proxy** es un servidor que recibe las conexiones desde internet y las reenvía al servicio interno. En o11y sirve sobre todo para **HTTPS**: o11y "has no built-in TLS" (`docs/deploy.md`), y las Ingest Keys viajarían en texto plano si se publicara el puerto directamente.

**Sí, nginx cuenta**: es un reverse proxy. Lo que cambia entre nginx, Caddy y Traefik es el esfuerzo:

| | Certificados HTTPS | Fuente |
|---|---|---|
| **Caddy** | Automático: obtiene y renueva certificados de Let's Encrypt (con ZeroSSL de respaldo) y redirige HTTP a HTTPS sin configuración extra. Requiere DNS apuntando al servidor, puertos 80 y 443 abiertos, y un directorio de datos persistente y escribible. | [caddyserver.com/docs/automatic-https](https://caddyserver.com/docs/automatic-https) |
| **nginx** | Es un proxy; los certificados no vienen incluidos. **[no verificado]**: la herramienta habitual es certbot, no consulté su doc. | [nginx.org proxy module](https://nginx.org/en/docs/http/ngx_http_proxy_module.html) solo cubre el proxy |
| **Traefik** | Puede automatizar Let's Encrypt, pero la página consultada ([doc.traefik.io/traefik/https/acme](https://doc.traefik.io/traefik/https/acme/)) solo devolvió una redirección. **[no verificado]** su configuración mínima. | — |

Para un principiante, Caddy es la opción con menos piezas móviles: un `Caddyfile` de dos líneas basta (ejemplo en 4.2).

---

## 2. Qué restricciones impone o11y (hechos del repo)

- **Un solo proceso por volumen, disco local.** SQLite en WAL, `flock` sobre `.lock`, un segundo contenedor sobre el mismo volumen sale con error. Prohibido NFS/SMB/EFS — `docs/deploy.md`, `docs/adr/0001-sqlite-single-process.md`. SQLite lo respalda: "WAL does not work over a network filesystem" — [sqlite.org/wal.html](https://www.sqlite.org/wal.html). Uptime Kuma advierte lo mismo para sus locks POSIX — [wiki de Uptime Kuma](https://github.com/louislam/uptime-kuma/wiki/%F0%9F%94%A7-How-to-Install).
- **Sin escalado horizontal.** Esto descarta de entrada Kubernetes con réplicas, y obliga a que las plataformas de despliegue manejen "una instancia con volumen".
- **Puerto 8090**, imagen `ghcr.io/joansgarcia/o11y` sobre `gcr.io/distroless/static-debian12:nonroot`, uid 65532, datos en `/data`, comando por defecto `serve --http=0.0.0.0:8090 --dir=/data` — `Dockerfile`.
- **Configuración**: solo flags y variables `O11Y_*`; sin archivo de configuración — `docs/deploy.md`.
- **Migraciones al arrancar**, con snapshot `pre-migrate-*` previo; se niega a arrancar si el esquema es más nuevo que el binario — `docs/deploy.md`.
- **Health**: `GET /api/health` → 200/503 — `apis/router.go:42`, `docs/deploy.md`. La imagen **no declara `HEALTHCHECK`**, porque distroless no tiene shell ni `curl` — `docs/deploy.md`.
- **SSE** (`GET /api/realtime`): el servidor ya envía `X-Accel-Buffering: no` y `Cache-Control: no-cache` — `apis/api_realtime.go`. nginx respeta esa cabecera por defecto ("buffering ... can also be enabled or disabled by passing yes or no in the X-Accel-Buffering response header") — [nginx.org](https://nginx.org/en/docs/http/ngx_http_proxy_module.html). Caddy fuerza el vaciado inmediato de respuestas `text/event-stream` — [caddyserver.com reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy). Conclusión: **no hace falta configuración especial de buffering** con nginx ni Caddy (nginx: salvo que el Operator haya puesto `proxy_ignore_headers X-Accel-Buffering`).
- **`ingest_key` en query string.** El spec permite que el SDK envíe la key como `?ingest_key=` cuando no puede poner cabeceras (`docs/raw/spec.md`, línea 26). El log de acceso propio de o11y solo registra `r.URL.Path`, no la query (`apis/router.go:142`). El riesgo está en el **log de acceso del reverse proxy**: Caddy no registra accesos por defecto (hay que añadir `log`) y permite borrar parámetros con `format filter { request>uri query { delete ingest_key } }` — [caddyserver.com log](https://caddyserver.com/docs/caddyfile/directives/log). El spec dice que una Ingest Key no es secreta (se incluye en la app del cliente), así que el riesgo es bajo, pero el issue pide que la receta no la deje en logs.
- **`--trusted-proxies`**: o11y solo confía en `X-Forwarded-For`/`X-Forwarded-Proto` de los CIDR listados (`docs/deploy.md`). Caddy, por defecto, ignora esas cabeceras entrantes "to prevent spoofing" y escribe las suyas — [caddyserver.com reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).

---

## 3. Cómo lo hacen proyectos similares

| Proyecto | Forma de instalar | Persistencia | HTTPS | Actualizar | Fuente |
|---|---|---|---|---|---|
| **Uptime Kuma** (Node + SQLite, el más parecido) | `docker run -d --restart=unless-stopped -p 3001:3001 -v <volumen>:/app/data louislam/uptime-kuma:2`, o un `compose.yaml` de un servicio. | Volumen en `/app/data`; avisa de no usar NFS. | No incluido; proxy opcional, necesita cabeceras `Upgrade` y `Connection` por WebSocket. | Cambiar tag/`pull` **[no verificado]** (no lo leí en la wiki). | [wiki de instalación](https://github.com/louislam/uptime-kuma/wiki/%F0%9F%94%A7-How-to-Install), [compose.yaml](https://github.com/louislam/uptime-kuma/blob/master/compose.yaml) (vía `gh api`) |
| **PocketBase** (Go + SQLite, el más parecido en stack) | Binario único subido al servidor, con systemd (`Restart=always`) y Caddy delante. **No hay imagen oficial**: la doc da un Dockerfile de ejemplo. | Montar volumen en `/pb/pb_data`. | Caddy con `reverse_proxy 127.0.0.1:8090`. | Reemplazar el binario. | [pocketbase.io/docs/going-to-production](https://pocketbase.io/docs/going-to-production/) |
| **GlitchTip** | Docker Compose recomendado para un solo servidor (copiar `compose.sample.yml`, editar variables), Helm, o PaaS (Railway, PikaPods, Elestio...). Necesita PostgreSQL y Valkey. | Volumen `uploads` + Postgres. | Recomiendan nginx u otro proxy con SSL delante. | `docker compose pull`, `stop`, `up -d`; migraciones automáticas. | [glitchtip.com/documentation/install](https://glitchtip.com/documentation/install) |
| **Plausible CE** | `git clone` de un tag + `.env` + Compose. Servicios: Postgres, ClickHouse, la app. | Volúmenes `db-data`, `event-data`, `plausible-data`. | Let's Encrypt integrado en la app si se mapean 80/443 con `HTTP_PORT`/`HTTPS_PORT`; o proxy externo. | Cambiar el tag en el compose; la instrucción exacta está en su wiki **[no verificado]**. | [README v3.0.1](https://raw.githubusercontent.com/plausible/community-edition/v3.0.1/README.md), [compose.yml](https://github.com/plausible/community-edition/blob/main/compose.yml) |
| **Umami** | `docker-compose.yml` con `ghcr.io/umami-software/umami:latest` + Postgres; healthcheck HTTP `/api/heartbeat` con `curl`; `restart: always`. | Volumen para Postgres. | No incluido **[no verificado]**. | `latest` (sin versión fija). | [docker-compose.yml](https://raw.githubusercontent.com/umami-software/umami/master/docker-compose.yml) |
| **Sentry self-hosted** | Clonar un tag, `./install.sh`, `docker compose up --wait`. Mínimo 4 CPU, 16 GB RAM + 16 GB swap, 20 GB de disco. Más de 15 servicios. | Volúmenes de Docker. | Recomiendan un reverse proxy dedicado que termine TLS, con health check a `/_health/`. | Ver su página de releases **[no verificado]**. | [develop.sentry.dev/self-hosted](https://develop.sentry.dev/self-hosted/) |

Patrones comunes:

1. **Las apps con SQLite (Uptime Kuma, PocketBase) se despliegan con un solo contenedor/binario y un volumen**; eso es lo que o11y ya es. Las que necesitan varias bases (Sentry, Plausible, GlitchTip) tienen instaladores más complejos: o11y no tiene ese problema, es su ventaja.
2. **HTTPS casi nunca viene dentro de la app**; se delega a un proxy (Caddy en PocketBase). Plausible es la excepción.
3. **Los compose reales usan tags de versión** (Plausible `v3.2.2`, Uptime Kuma `:2`), salvo Umami con `latest`. o11y ya publica `X.Y.Z`, `X.Y` y `latest`.
4. **Ninguno promete "clonar y seguir main"**.

---

## 4. Opciones de despliegue, de más fácil a más difícil

### 4.1 Opción A: un solo contenedor + volumen (sin HTTPS)

```sh
docker run -d --name o11y --restart unless-stopped \
  -p 127.0.0.1:8090:8090 -v o11y_data:/data \
  ghcr.io/joansgarcia/o11y:0.1
```

Es la forma de Uptime Kuma. Para acceder desde internet falta HTTPS.

- Pros: un comando, nada más que aprender. Sirve para **probar en local** (lo que el dueño ya sabe hacer) y para detrás de una VPN o túnel.
- Contras: sin HTTPS no es apto para internet. Las Ingest Keys viajarían en claro (`docs/deploy.md`).

### 4.2 Opción B: Docker Compose + Caddy en un VPS (recomendada)

Dos contenedores: o11y y Caddy. Caddy abre los puertos 80 y 443, obtiene el certificado solo y reenvía an o11y por la red interna de Compose.

Esbozo (**no probado**; ilustra el diseño, no es una receta validada):

```yaml
services:
  o11y:
    image: ghcr.io/joansgarcia/o11y:0.1
    restart: unless-stopped
    stop_grace_period: 30s
    environment:
      O11Y_LOG_FORMAT: json
      O11Y_TRUSTED_PROXIES: 172.30.0.0/24
    volumes: [o11y_data:/data]
    networks: [web]
  caddy:
    image: caddy:2
    restart: unless-stopped
    ports: ["80:80", "443:443", "443:443/udp"]
    volumes: [./Caddyfile:/etc/caddy/Caddyfile:ro, caddy_data:/data]
    networks: [web]
networks:
  web:
    ipam: { config: [{ subnet: 172.30.0.0/24 }] }
volumes:
  o11y_data: { name: o11y_data }
  caddy_data:
```

```
o11y.example.com {
	reverse_proxy o11y:8090
}
```

- Hechos de Caddy: persistir `/data` es obligatorio ("The data directory must not be treated as a cache"), puertos 80/443 TCP y 443 UDP para HTTP/3 — [hub.docker.com/_/caddy](https://hub.docker.com/_/caddy). La renovación es automática — [caddyserver.com/docs/automatic-https](https://caddyserver.com/docs/automatic-https).
- Detalle de diseño que hay que resolver (inferencia mía): `--trusted-proxies` pide un CIDR; en Compose la IP de Caddy cambia salvo que se fije la subred, de ahí el bloque `ipam`. **[no verificado]** que esto funcione tal cual con el código de o11y; hay que probarlo.
- El Operator necesita: un VPS con Docker, un dominio con registro A/AAAA hacia la IP, y puertos 80/443 abiertos en el firewall.
- Pros: HTTPS automático, una sola carpeta con dos archivos, cumple lo que ya exige `docs/deploy.md`, y es la forma que PocketBase recomienda (Caddy delante).
- Contras: el Operator debe tener dominio y entender DNS básico; hay que mantener esta receta.

### 4.3 Opción C: Compose + nginx (o Traefik)

Igual que B, pero el Operator trae su proxy. nginx funciona (el SSE ya lleva `X-Accel-Buffering: no`), pero los certificados requieren una herramienta adicional **[no verificado]**. Conviene **no** mantener una receta propia: basta con documentar los requisitos del proxy (HTTPS, `X-Forwarded-*`, sin quitar `X-Accel-Buffering`, sin registrar `ingest_key`).

### 4.4 Opción D: PaaS (Fly.io, Railway) y paneles autohospedados (Coolify)

Todas funcionan con "una imagen + un volumen", y resuelven HTTPS por ti, pero cada una tiene restricciones con SQLite:

- **Railway**: un volumen por servicio, "Replicas can't be used with volumes", y redesplegar "causes a brief outage, even with a healthcheck configured"; tiene backups manuales y automáticos — [docs.railway.com/volumes/reference](https://docs.railway.com/volumes/reference).
- **Fly.io**: el volumen es un trozo de NVMe del mismo servidor, se une a una sola Machine, "does not replicate data between volumes"; snapshots diarios con 5 días de retención por defecto, que "shouldn't be your primary backup" — [docs.fly.io/volumes/overview](https://docs.fly.io/volumes/overview).
- **Coolify** (panel autohospedado): se conecta por SSH a tus servidores, gestiona proxy, TLS, despliegue de imágenes y volúmenes; la fuente dice que el Operator sigue siendo responsable de su estrategia de backup — [coolify.io/docs/get-started/introduction](https://coolify.io/docs/get-started/introduction). Requisitos de hardware: no listados en esa página **[no verificado]**.
- Pros: menos pasos manuales, HTTPS incluido.
- Contras: cada plataforma tiene su propio formato y comportamiento (cuotas, precios, planes de volumen), cada receta es un compromiso de mantenimiento, y no pude verificar los precios. Para v0.1, mejor dejarlas como "funciona si la plataforma ofrece una imagen + un volumen local + una sola réplica", sin recetas oficiales.

### 4.5 Opciones descartadas

- **Binario + systemd**: es lo que hace PocketBase, pero ya se retiró de la guía de o11y (issue #67) y obliga a gestionar usuarios, permisos y actualizaciones a mano. Para un principiante es más difícil que Compose.
- **Kubernetes/Helm**: no encaja con "un proceso por volumen"; `docs/deploy.md` y el issue #16 ya lo excluyen.
- **Litestream**: replica la WAL a almacenamiento tipo S3 de forma asíncrona y toma el control del checkpointing — [litestream.io/how-it-works](https://litestream.io/how-it-works/). No es objeto de v0.1: o11y ya tiene `o11y backup`, y con **dos** archivos (`ingest.db` y `data.db`) y un proceso que hace sus propios checkpoints, la interacción **[no verificado]**; no encontré en su documentación una garantía sobre convivir con otro proceso que gestione el WAL.

### 4.6 Actualización automática: Watchtower

Watchtower es lo que mucha gente recomienda para "actualizar solo", pero el repositorio `containrrr/watchtower` está **archivado** (último push 2025-12-17, verificado con `gh api repos/containrrr/watchtower`), así que no conviene recomendarlo. Además monta el socket de Docker (`/var/run/docker.sock`) en el contenedor, lo que da control total del host — [containrrr.dev/watchtower](https://containrrr.dev/watchtower/). Con migraciones de esquema que **no se pueden deshacer** (`docs/deploy.md`: solo hacia delante), una actualización automática también es peligrosa. Recomendación: actualización **manual** (`docker compose pull && docker compose up -d`) con tag `0.1`, que recibe parches pero no cambios de minor.

---

## 5. Recomendación para o11y

### 5.1 Estado actual del repo (lo que ya existe)

| Pieza | Estado | Fuente |
|---|---|---|
| `Dockerfile` (distroless, nonroot, `/data`, puerto 8090) | Existe | `Dockerfile` |
| Imagen multi-arch (amd64, arm64) con tags `X.Y.Z`, `X.Y`, `latest`, y etiquetas OCI | Configurado | `.goreleaser.yaml` (`dockers_v2`) |
| Workflow de publicación al empujar un tag `vX.Y.Z`: construye UI, binario, prueba `GET /`, login en ghcr.io con `GITHUB_TOKEN`, GoReleaser | Existe | `.github/workflows/release.yml` |
| Migraciones al arrancar, snapshot previo, rechazo de downgrade | Implementado | `docs/deploy.md` |
| Health endpoint | Implementado | `apis/router.go:42` |
| Guía con Compose, backup/restore, upgrade, rollback | Existe | `docs/deploy.md` |
| Archivo `compose.yaml` descargable | **No**: solo está inline en la guía | `ls` del repo |
| Tag/release publicado | **No hay ningún tag** (`git tag` vacío; `gh release list` sin resultados) | repo |
| Receta de HTTPS (Caddy/nginx) | **No** | `docs/deploy.md` |
| `HEALTHCHECK` en la imagen / Compose | **No** (decisión consciente por distroless) | `docs/deploy.md` |

Aclaración: `dockers_v2` de GoReleaser es "provisional" (el nombre; reemplazará a `dockers` en v3, sin fecha) — [goreleaser.com/customization/dockers_v2](https://goreleaser.com/customization/dockers_v2/). Es un riesgo de mantenimiento menor, no un bloqueo.

### 5.2 Qué soportar en v0.1

1. **Soportado oficialmente**: Docker Compose, con **dos recetas**: *o11y solo* (opción A/B sin proxy, para pruebas locales y detrás de un proxy propio) y *o11y + Caddy* (opción B, la vía "en internet con dominio").
2. **Documentado como requisitos, sin receta oficial**: cualquier otro proxy (nginx, Traefik) y cualquier plataforma que dé "una imagen + un volumen local + 1 réplica" (Fly, Railway, Coolify). Se listan las condiciones que o11y exige.
3. **No soportado**: NFS/EFS, varias réplicas, Kubernetes, binario con systemd, Litestream, actualización automática con Watchtower.
4. **Binarios sueltos**: el release ya los publica (`archives` en `.goreleaser.yaml`). Mantenerlos cuesta poco (GoReleaser ya los genera), pero **solo la imagen** es la ruta soportada; los binarios sirven a quien quiera construir su propio empaquetado. Decisión del dueño (pregunta abierta 6.4).

### 5.3 Pasos mínimos para el Operator (objetivo de la guía)

1. Alquilar un VPS Linux (amd64 o arm64) e instalar Docker.
2. Apuntar un dominio (registro A) a la IP del VPS; abrir puertos 80 y 443.
3. Crear una carpeta con `compose.yaml` y `Caddyfile` (descargados de los assets del release).
4. `docker compose up -d`; abrir `https://dominio/bootstrap?token=...` (se ve en `docker compose logs o11y`) para crear el primer Admin.
5. Actualizar: cambiar el tag, `docker compose pull && docker compose up -d`; antes, `docker compose exec o11y /o11y backup --dir=/data`.

### 5.4 Qué habría que construir (en orden de prioridad)

1. **Publicar el primer tag** (`v0.1.0-rc.1` como prueba) y comprobar de punta a punta en un VPS **limpio** que `docker compose up -d` funciona. El flujo nunca se ha ejecutado de verdad (no hay tags).
2. **Hacer pública la imagen en ghcr.io.** Un paquete nuevo es **privado** por defecto, y "once you make a package public, you cannot make it private again" — [GitHub: visibilidad de paquetes](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility). Un `docker pull` anónimo falla hasta hacerlo. Es un paso manual en la web de GitHub, una sola vez, y debe quedar en la lista de verificación del release. Tampoco encontré en las fuentes que el primer push pueda hacerse público automáticamente; **[no verificado]**.
3. **`compose.yaml` + `Caddyfile` versionados** (por ejemplo en `deploy/`) y adjuntos al release, con el `Caddyfile` que oculta `ingest_key` en logs (opcional pues Caddy no registra accesos por defecto) y con la subred fija para `--trusted-proxies`. Validar con un test de humo en CI (levantar el Compose, `curl /api/health`).
4. **Healthcheck.** Compose puede declarar un `healthcheck` por servicio, pero el comando corre dentro del contenedor (**[no verificado]** en la doc leída: las páginas de referencia de Docker devolvieron solo fragmentos), y la imagen no tiene shell ni curl. Opciones: (a) subcomando `o11y healthcheck` que haga `GET /api/health` en localhost y salga 0/1, e imagen con `HEALTHCHECK`/Compose usándolo; (b) dejarlo sin healthcheck y que Caddy/orquestador sondeen. (a) es lo más amigable (`docker ps` mostraría `healthy`) y cuesta poco código. Umami y Plausible declaran healthchecks en sus compose.
5. **Guía de usuario** (`docs/deploy.md`): añadir la sección de Caddy y los "requisitos de proxy" (HTTPS, `X-Forwarded-*`, SSE sin buffering, no registrar `ingest_key`), y una sección "Probar en local" con la opción A. Escribirla para alguien que nunca ha usado un VPS (qué es DNS, firewall).
6. **Pruebas de la receta con HTTPS real** en un VPS barato, incluida la cookie `Secure` tras `--trusted-proxies` y el SSE a través de Caddy.
7. **Backup externo**: la guía ya describe `o11y backup`; falta un ejemplo de cron que copie el `.db` fuera del VPS. No es Litestream ni nada nuevo en el binario.

### 5.5 Resumen en una frase

Para el Operator, "self-host" = *un VPS + un dominio + dos archivos + `docker compose up -d`*; para el dueño, "publicar" = *crear un tag; GitHub Actions construye la imagen y la sube a ghcr.io*; y no se clona `main`.

---

## 6. Riesgos y preguntas abiertas

1. **Nunca se ha publicado una imagen.** No hay tags, así que `release.yml` y `dockers_v2` no se han ejercitado en producción. Hay que hacer un release candidato antes de afirmar que la guía funciona. (`git tag` vacío.)
2. **Visibilidad de ghcr.io**: es privada por defecto, hay que hacerla pública y el cambio es irreversible (ver 5.4.2).
3. **Subred fija de Docker y `--trusted-proxies`**: mi propuesta de `ipam` no está probada. Alternativa: confiar en un rango más amplio (red `web` con subred privada) o documentar que, sin esto, la IP del cliente y `Secure` fallan. Hay que probarlo.
4. **¿Binarios sueltos sí o no?** Hoy se publican. Decidir si se documentan.
5. **`HEALTHCHECK`**: ¿añadir un subcomando `o11y healthcheck`? Contradice parcialmente la decisión del issue #16 ("sin `HEALTHCHECK`... los orquestadores sondean `GET /api/health`"), pero Compose no es un orquestador que sondee solo.
6. **Capacidad en 2 vCPU / 4 GB**: la medición real sigue pendiente (`docs/deploy.md`). Para la guía, recomendar un VPS mínimo solo después de medir.
7. **Costes y precios de VPS/PaaS**: no los verifiqué y cambian; la guía no debería citar precios.
8. **Redespliegue con interrupción**: Railway avisa de breve corte al redesplegar con volumen; con Compose, `up -d` también recrea el contenedor (el SDK debe reintentar; ver `docs/research/sdk-js-fail-safe.md`). **[no verificado]** el efecto en el SDK.
9. **Backups fuera del VPS**: un disco único sin replicación (Fly lo dice expresamente para sus volúmenes) significa pérdida de datos si el disco falla. La guía debe insistir en copiar `o11y backup` fuera de la máquina.
10. **Mantenimiento**: cada receta (Compose+Caddy, y luego Fly/Railway/Coolify) es algo que probar en cada release. Con un mantenedor, recomendar solo las dos recetas de Compose.
11. **No verificado en general**: configuración mínima de Traefik, cómo obtener certificados con nginx, instrucciones de upgrade de Plausible/Uptime Kuma/Sentry, semántica exacta de `healthcheck` en Compose, y compatibilidad de Litestream con la arquitectura de dos archivos.
