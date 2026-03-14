# API Códigos Postales México

REST API en Go con los 157,813 asentamientos del catálogo oficial del Servicio Postal Mexicano (SEPOMEX).
Carga todo en memoria al arrancar — respuestas en < 5 ms.

## Inicio rápido

```bash
# 1. Descarga y extrae el catálogo de SEPOMEX (CPdescargaxml.zip)
unzip CPdescargaxml.zip

# 2. Corre el servidor (apunta al XML con DATA_PATH)
DATA_PATH=CPdescarga.xml go run .

# O compila primero
go build -o apizipcodes .
DATA_PATH=CPdescarga.xml ./apizipcodes
```

### Variables de entorno

| Variable    | Default            | Descripción                                     |
|-------------|--------------------|-------------------------------------------------|
| `DATA_PATH` | `CPdescarga.xml`   | Ruta al `.xml` **o** al `.zip` con el catálogo  |
| `PORT`      | `8080`             | Puerto del servidor                             |
| `HOST`      | `0.0.0.0`          | Dirección de escucha                            |

---

## Endpoints

### `GET /health`
Estado del servidor y total de registros cargados.

```json
{ "status": "ok", "total_registros": 157813, "cargado_en": "2026-03-14T11:46:43-06:00" }
```

---

### `GET /v1/stats`
Estadísticas completas del dataset.

```json
{
  "data": {
    "total_registros": 157813,
    "total_estados": 32,
    "total_municipios": 2478,
    "total_ciudades": 658,
    "cargado_en": "...",
    "ruta_archivo": "CPdescarga.xml"
  }
}
```

---

### `GET /v1/zip/{codigo}`
Todos los asentamientos de un código postal.

```bash
curl localhost:8080/v1/zip/06600
```

---

### `GET /v1/states`
Lista de los 32 estados, ordenada alfabéticamente.

---

### `GET /v1/municipalities?estado={estado}`
Municipios de un estado.

```bash
curl "localhost:8080/v1/municipalities?estado=Jalisco"
```

---

### `GET /v1/cities?estado={estado}`
Ciudades de un estado.

---

### `GET /v1/state/{estado}?limit=20&offset=0`
Todos los asentamientos de un estado (paginado).

```bash
curl "localhost:8080/v1/state/Sonora?limit=50&offset=100"
```

---

### `GET /v1/municipality?estado={estado}&municipio={municipio}&limit=20&offset=0`
Asentamientos de un municipio específico.

```bash
curl "localhost:8080/v1/municipality?estado=Jalisco&municipio=Guadalajara"
```

---

### `GET /v1/city?estado={estado}&ciudad={ciudad}&limit=20&offset=0`
Asentamientos de una ciudad.

---

### `GET /v1/search`
Búsqueda libre con filtros combinables.

| Parámetro   | Descripción                                    |
|-------------|------------------------------------------------|
| `q`         | Texto libre (asentamiento, ciudad, municipio o CP) |
| `estado`    | Filtrar por estado (parcial, sin acentos OK)   |
| `municipio` | Filtrar por municipio                          |
| `tipo`      | Tipo de asentamiento (`Colonia`, `Fraccionamiento`, etc.) |
| `zona`      | `Urbano` o `Rural`                             |
| `limit`     | Máx. resultados (default 20, máx. 200)         |
| `offset`    | Paginación                                     |

```bash
curl "localhost:8080/v1/search?q=Polanco&estado=Ciudad+de+M%C3%A9xico"
curl "localhost:8080/v1/search?tipo=Fraccionamiento&zona=Rural&limit=5"
```

---

### `POST /v1/admin/reload`
Recarga el catálogo desde un archivo nuevo **sin reiniciar el servidor**.
Acepta `.xml` o `.zip`. Si no envías body, recarga desde la ruta actual.

```bash
# Recarga desde una nueva extracción
curl -X POST localhost:8080/v1/admin/reload \
  -H "Content-Type: application/json" \
  -d '{"ruta": "/descargas/CPdescarga.xml"}'

# Recarga desde la ruta actual
curl -X POST localhost:8080/v1/admin/reload
```

---

## Actualizar el catálogo

1. Descarga el nuevo ZIP de SEPOMEX.
2. Extrae el `.xml` donde quieras.
3. Llama al endpoint de reload — sin tiempo de inactividad:

```bash
curl -X POST http://tu-servidor/v1/admin/reload \
  -d '{"ruta": "/ruta/nueva/CPdescarga.xml"}'
```

---

## Estructura del proyecto

```
apizipcodes/
├── main.go                    # Entry point, router, graceful shutdown
├── go.mod / go.sum
├── internal/
│   ├── config/config.go       # Variables de entorno
│   ├── models/zipcode.go      # Tipos XML y Settlement
│   ├── store/store.go         # Índices en memoria + reload
│   └── handler/handler.go     # Handlers HTTP
└── CPdescarga.xml             # Catálogo (no incluido en el repo)
```

## Formato de respuesta

**Éxito:**
```json
{
  "data": [...],
  "meta": { "total": 433, "limit": 20, "offset": 0 }
}
```

**Error:**
```json
{
  "error": { "code": "NOT_FOUND", "message": "Código postal no encontrado" }
}
```
