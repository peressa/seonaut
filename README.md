# SEOnaut — fork de Río360 (sin login)

> Este fork le saca el login a SEOnaut porque corre detrás de **Cloudflare Access**, que ya autentica a cada persona del equipo.

**Qué hace:** toda petición entra como un único usuario fijo del equipo (`SEONAUT_FIXED_USER_EMAIL`, por defecto `equipo@rio360.com.ar`), que se crea solo si no existe, con una contraseña inutilizable (no es un hash bcrypt válido). `/signin`, `/signup`, `/signout`, `/account/password` y `/account/delete` redirigen a `/`.

**Dónde está el cambio** (aislado, para rebasar fácil sobre versiones nuevas):

- `internal/services/noauth.go` — archivo nuevo con toda la lógica.
- `internal/services/cookie_session.go` — una línea al inicio de `Auth`: `return s.noAuth(f)`.
- `internal/routes/app.go` — `http.ListenAndServe(..., services.NoAuthRedirects(http.DefaultServeMux))` en vez de `nil`.

**Variables opcionales:** `SEONAUT_FIXED_USER_EMAIL`, `SEONAUT_FIXED_USER_LANG` (por defecto `es`).

**Actualizar a una versión nueva de upstream:**

```sh
git remote add upstream https://github.com/stjudewashere/seonaut.git
git fetch upstream && git rebase upstream/main && git push --force-with-lease
```

**⚠️ Nunca expongas este fork sin un proxy que autentique:** cualquiera que llegue al puerto entra directo.

Base: upstream `a67387f` (imagen `ghcr.io/stjudewashere/seonaut:main-a67387f`).

## API JSON para Traso (`/api/v1`)

Lectura de proyectos y problemas, y lanzar rastreos. Código en `internal/routes/api.go` (tests en `api_test.go`), conectado con una línea en `internal/routes/app.go`. Usa los servicios que ya existen (`ProjectViewService`, `IssueService`, `CrawlerService`, `Translator`): no agrega SQL.

**Encendido:** variable `SEONAUT_API_KEY`. Sin ella, toda ruta `/api/v1/...` responde `404` como si no existiera. Con ella, cada pedido necesita `Authorization: Bearer <SEONAUT_API_KEY>`; si falta o no coincide → `401`. Delante sigue Cloudflare Access: desde un servidor hay que mandar además el service token (`CF-Access-Client-Id` y `CF-Access-Client-Secret`).

**Convenciones:** respuestas `application/json; charset=utf-8`, fechas RFC 3339 o `null`, listas vacías como `[]`. Los errores tienen la forma `{"error": "codigo", "mensaje": "texto"}`.

**Estados de rastreo** (`estado`): `sin_rastreos` (nunca se rastreó), `en_curso`, `terminado`. Mientras hay un rastreo en curso, los problemas vienen en cero y sin tipos: SEOnaut todavía no terminó de calcularlos.

**Gravedades:** SEOnaut tiene tres niveles. `critico` (Crítico) → `criticos`, `alto` (Alerta) → `altos`, `medio` (Advertencia) → `medios`. `bajos` siempre es `0`; queda para que el contrato tenga los cuatro niveles.

### `GET /api/v1/projects`

```json
{
  "proyectos": [
    {
      "id": 1,
      "url": "https://rio360.com.ar",
      "estado": "terminado",
      "ultimo_rastreo": "2026-12-04T22:58:30Z",
      "paginas_rastreadas": 84,
      "problemas": { "criticos": 12, "altos": 3, "medios": 1, "bajos": 0, "total": 16 }
    }
  ]
}
```

`ultimo_rastreo` es cuándo terminó el último rastreo completo (incluido el cálculo de problemas); `null` si está en curso o nunca se rastreó. Los `problemas` cuentan apariciones (una página con dos problemas suma dos).

### `POST /api/v1/projects`

Agrega una web con lo mismo que el formulario (sitemap prendido y el User-Agent de la configuración) y arranca su primer rastreo. Cuerpo: `{"url": "https://cliente.com"}`; se guarda solo el esquema y el dominio.

- `201` con el proyecto nuevo (mismo formato que en la lista).
- `200` con el que ya existe, si esa web ya estaba (con o sin `www.`): no se duplica.
- `400` si la dirección no empieza con `http://` o `https://`.

### `GET /api/v1/projects/{id}/issues`

Problemas del último rastreo terminado, agrupados por tipo: primero críticos, después altos y medios; dentro de cada gravedad, de más a menos páginas. No incluye los chequeos que pasaron.

```json
{
  "proyecto_id": 1,
  "url": "https://rio360.com.ar",
  "estado": "terminado",
  "rastreo_id": 10,
  "ultimo_rastreo": "2026-12-04T22:58:30Z",
  "problemas": { "criticos": 12, "altos": 3, "medios": 1, "bajos": 0, "total": 16 },
  "tipos": [
    {
      "codigo": "ERROR_EMPTY_TITLE",
      "nombre": "Páginas sin título",
      "descripcion": "Los títulos de las páginas ayudan a los motores de búsqueda…",
      "gravedad": "critico",
      "cantidad": 12,
      "ejemplos": ["https://rio360.com.ar/a", "https://rio360.com.ar/b"]
    }
  ]
}
```

`cantidad` es la cantidad de páginas afectadas. `ejemplos` trae hasta 10 URLs, en orden alfabético. `nombre` y `descripcion` salen de `translations/translation.es.yaml`; si falta la traducción, `nombre` es el código y `descripcion` queda `""`. `codigo` es estable: usalo para no duplicar tareas. Para ver todas las URLs: `https://seonaut.rio360.com.ar/issues/view?pid={id}&eid={codigo}`.

### `GET /api/v1/projects/{id}/crawl`

```json
{
  "proyecto_id": 1,
  "estado": "terminado",
  "rastreo_id": 10,
  "inicio": "2026-12-04T22:51:00Z",
  "fin": "2026-12-04T22:58:30Z",
  "paginas_rastreadas": 84
}
```

Sin rastreos: `rastreo_id`, `inicio` y `fin` en `null`. En curso: `fin` en `null`; `paginas_rastreadas` puede no estar al día hasta que termina.

### `POST /api/v1/projects/{id}/crawl`

Lanza un rastreo, igual que `/crawl/start?pid={id}`. Sin cuerpo. Responde `202` con el estado (misma forma que el `GET`, con `estado: "en_curso"`). Al terminar, el rastreo anterior se borra, como en la interfaz.

| Código | `error` | Cuándo |
|---|---|---|
| `202` | — | Rastreo iniciado |
| `404` | `proyecto_no_encontrado` | El id no existe |
| `409` | `rastreo_en_curso` | Ya hay uno en curso |
| `409` | `no_se_pudo_iniciar` | El rastreador lo rechazó (por ejemplo, otro lo lanzó recién) |
| `422` | `requiere_basic_auth` | El proyecto usa BasicAuth: se lanza desde la interfaz |

### Ejemplo

```sh
curl -s https://seonaut.rio360.com.ar/api/v1/projects \
  -H "CF-Access-Client-Id: $CF_ID" -H "CF-Access-Client-Secret: $CF_SECRET" \
  -H "Authorization: Bearer $SEONAUT_API_KEY"
```

---

# SEOnaut
[![Go Report Card](https://goreportcard.com/badge/github.com/stjudewashere/seonaut)](https://goreportcard.com/report/github.com/stjudewashere/seonaut) [![GitHub](https://img.shields.io/github/license/StJudeWasHere/seonaut)](LICENSE) [![GitHub Workflow Status](https://img.shields.io/github/actions/workflow/status/StJudeWasHere/seonaut/test.yml)](https://github.com/StJudeWasHere/seonaut/actions/workflows/test.yml)

SEOnaut is an open-source SEO auditing tool designed to analyze websites for issues that may impact search engine rankings. It performs a comprehensive site scan and generates a report detailing any identified issues, organized by severity and potential impact on SEO.

SEOnaut categorizes issues into three levels of severity: critical, high, and low. The tool can detect various SEO-related problems, such as broken links (to avoid 404 errors), redirect issues (temporary, permanent, or loops), missing or duplicate meta tags, incorrectly ordered headings, and more.

A hosted version of SEOnaut is available at [seonaut.org](https://seonaut.org).

![seonaut](https://github.com/user-attachments/assets/6184b418-bd54-4456-9266-fcfd4ce5726d)

## Technology

SEOnaut is a web-based application built with the Go programming language and a MySQL database for data storage. The frontend is designed for simplicity, using custom CSS and minimal vanilla JavaScript. Apache ECharts is used to provide an interactive dashboard experience.

While it is possible to configure a custom database and compile SEOnaut manually, using the provided Docker files is recommended. These files simplify the setup process and eliminate the need for manual configuration, allowing for quicker and easier deployment.

### Quick Start Guide

#### Using docker compose

Using docker is the recommended way of running SEOnaut. As you need to provide a database, you can use `docker compose` to do so creating a `docker-compose.yml` file like this:

```yml
services:
  db:
    image: mysql:8.4
    container_name: "SEOnaut-db"
    environment:
      - MYSQL_ROOT_PASSWORD=root
      - MYSQL_DATABASE=seonaut
      - MYSQL_USER=seonaut
      - MYSQL_PASSWORD=seonaut
    networks:
      - seonaut_network

  app:
    image: ghcr.io/stjudewashere/seonaut:latest
    container_name: "SEOnaut-app"
    ports:
      - "${SEONAUT_PORT:-9000}:9000"
    depends_on:
      - db
    command: sh -c "/bin/wait && /app/seonaut"
    environment:
      - WAIT_HOSTS=db:3306
      - WAIT_TIMEOUT=300
      - WAIT_SLEEP_INTERVAL=30
      - WAIT_HOST_CONNECT_TIMEOUT=30
      # Seonaut config overrides
      # - SEONAUT_SERVER_HOST=${SEONAUT_SERVER_HOST:-0.0.0.0}
      # - SEONAUT_SERVER_PORT=${SEONAUT_INTERNAL_PORT:-9000}
      # - SEONAUT_SERVER_URL=${SEONAUT_SERVER_URL:-http://localhost:${SEONAUT_PORT:-9000}}
      # - SEONAUT_DATABASE_SERVER=${SEONAUT_DB_SERVER:-db}
      # - SEONAUT_DATABASE_PORT=${SEONAUT_DB_PORT:-3306}
      # - SEONAUT_DATABASE_USER=${SEONAUT_DB_USER:-seonaut}
      # - SEONAUT_DATABASE_PASSWORD=${SEONAUT_DB_PASSWORD:-seonaut}
      # - SEONAUT_DATABASE_DATABASE=${SEONAUT_DB_NAME:-seonaut}
    networks:
      - seonaut_network

networks:
  seonaut_network:
    driver: bridge
```

This uses the default settings, which you can overwrite using environment variables if needed.

#### Using docker from source code

To run SEOnaut from source code, follow these steps to run it using Docker:

1. **Install Docker**  
   Ensure Docker is installed on your system. You can download and install Docker from the [official website](https://www.docker.com/).

2. **Clone the Repository**  
   Clone the SEOnaut repository:

   `git clone https://github.com/stjudewashere/seonaut.git`

3. **Navigate to the Project Directory**  
   Change into the project directory:

   `cd seonaut`

4. **Build and Run Docker Containers**  
   Run the following command to build and start the Docker containers:

   `docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build`

5. **Access the Application**  
   Once the containers are running, open your browser and visit:

   `http://localhost:9000`

   SEOnaut is set up to run on port 9000 using unencrypted HTTP by default. For added security, it is recommended to configure HTTPS using a reverse proxy. This will ensure encrypted communication between the client and the server.

For more detailed installation and configuration instructions, refer to the [INSTALL.md](docs/INSTALL.md) file.

## Contributing

Please see [CONTRIBUTING](docs/CONTRIBUTING.md) for details.

## License

SEOnaut is open-source under the MIT license. See [License File](LICENSE) for more information.
