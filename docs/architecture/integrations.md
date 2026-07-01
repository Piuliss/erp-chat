# Integraciones y conexiones de datos

erp-chat soporta tres perfiles de red para PostgreSQL y API keys M2M por tenant.

## Perfiles de conexión (`type` en data source)

| Tipo | Cuándo usar | Host típico |
|------|-------------|-------------|
| `direct` | PG en red Docker/VPN alcanzable desde el API | `lumi_db_dev`, `10.8.0.12` |
| `pooled` | Mismo driver que `direct`; el host es el pooler (PgBouncer, RDS Proxy) | `pgbouncer:6432` |
| `supabase_rest` | Solo lectura vía REST (futuro delegado) | URL REST |

Hoy `direct` y `pooled` usan el driver nativo `pgx`. La diferencia es operativa: documentá en `connector_config` el perfil de red:

```json
{
  "connection_profile": {
    "network": "docker",
    "notes": "Servicio en compose network erpchat_default"
  }
}
```

Valores de `network`: `docker`, `vpn`, `public` (no recomendado en producción).

## GUI (dashboard)

Ruta **Settings → Integraciones** (`/settings/integrations`):

1. **Conexión** — formulario PG, prueba de conectividad, guardar data source.
2. **Discovery** — sincronizar tablas/vistas desde PG.
3. **Mapeo** — editar nombre de negocio, descripción y columnas por entidad.

El wizard de setup (`/setup/connect`) reutiliza el mismo formulario de conexión.

## API keys

- Formato: `erp_{prefix}.{secret}`
- Headers: `X-API-Key` o `Authorization: Bearer erp_…`
- Legacy plataforma Lumi: `X-Lumi-Service-Key` (env `LUMI_SERVICE_KEY`)

### Auto-provisión Lumi

`POST /api/v1/integrations/lumi/bootstrap` devuelve `integration_api_key` (una sola vez) con scopes:

- `integration:token`
- `integration:events`

AdminEase guarda el valor en `TenantSettings.datalayer.datalayer_api_key`.

### Scopes M2M adicionales

| Scope | Uso |
|-------|-----|
| `datasource:read` / `datasource:write` | CRUD data sources vía `/integrations/data-sources` |
| `catalog:write` | Sync catálogo remoto |

## Mapeo de columnas

`PATCH /api/v1/catalog/entities/{id}` acepta:

```json
{
  "business_name": "Ventas",
  "description": "Cabecera de venta",
  "module": "sales",
  "columns": [
    {
      "name": "total",
      "data_type": "numeric",
      "business_name": "Total facturado",
      "description": "Importe con IVA",
      "include_in_queries": true
    }
  ],
  "synonyms": ["ticket", "factura"]
}
```

Las columnas con `include_in_queries: false` se **excluyen** del contexto NL en `BuildSchemaContext` y embeddings del catálogo.

## Conexión a AdminEase (dev-infra.sh)

Cuando Lumi corre con `./scripts/dev-infra.sh up -d`, Postgres vive en la red Docker externa **`infrastructure`** (infra-core-lumi). erp-chat tiene su propia DB (`product-db` / `erpchat`) para metadatos; Lumi PG es un **data source** analítico.

### Levantar erp-chat en la misma red

```bash
# 1) Lumi + infra-core
cd ../AdminEase && ./scripts/dev-infra.sh up -d

# 2) erp-chat unido a `infrastructure`
cd ../erp-chat && make up-lumi
# equivalente:
# docker compose -f docker-compose.yml -f docker-compose.lumi-dev.yml up -d --build
```

Servicios que se unen a `infrastructure`: **`api`**, **`worker`**, **`nl-engine`** (ejecutan queries contra el data source).

### Credenciales en Integraciones (GUI)

Valores alineados con `AdminEase/.env.dev`:

| Perfil | Host | Puerto | DB | Usuario |
|--------|------|--------|-----|---------|
| **pooled** (recomendado) | `pgbouncer` | `6432` | `adminease_prod` | `adminease_user` |
| **direct** | `postgres_central` | `5432` | `adminease_prod` | `adminease_user` |

Password: la misma que `DB_PASSWORD` en `.env.dev` de AdminEase.

Tipo conexión: `pooled` si usás PgBouncer; `direct` si apuntás a Postgres central.

Schemas típicos Lumi: `public`, schemas de tenant (`tenant1`, etc.), vistas analíticas si existen.

### Sin red compartida (alternativa)

Si no usás `docker-compose.lumi-dev.yml`, desde el contenedor api podés usar **`host.docker.internal:5432`** solo si Postgres Lumi expone puerto en el host (compose embebido `docker-compose.yml` de AdminEase, no dev-infra). Con **dev-infra**, Postgres central suele **no** estar publicado en el host → hace falta la red `infrastructure`.

### Compose embebido Lumi (legacy)

Red `lumi_network_dev`, servicio `lumi_db_dev` o `db`. Requiere un override distinto (`external: lumi_network_dev`). Preferir dev-infra + `make up-lumi`.

## Pooler (PgBouncer)

Para conexiones vía pooler:

1. Elegí **Tipo de conexión** → `pooled` o perfil de red **Pooler (PgBouncer)**.
2. Host = servicio PgBouncer (ej. `pgbouncer`), puerto **6432** (típico).
3. El driver sigue siendo `pgx`; el pooler gestiona conexiones al PG real.

Ejemplo docker-compose:

```yaml
pgbouncer:
  image: edoburu/pgbouncer
  environment:
    DATABASE_URL: postgres://readonly:secret@db:5432/erpchat
  ports:
    - "6432:6432"
```

Usuario recomendado: `GRANT SELECT` only (ver `read_only_hint` en el formulario).

## Aurora + pgvector

Runbook futuro para Aurora PostgreSQL con pgvector: [aws-samples/aurora-postgresql-pgvector](https://github.com/aws-samples/aurora-postgresql-pgvector). Ver también [`references.md`](references.md).

## Próximo paso (poolers delegados)

Cuando migren a PgBouncer/RDS Proxy:

1. Crear data source `type: "pooled"`.
2. Apuntar host/puerto al pooler (no al PG primario).
3. Mantener `schema_allowlist` acotado.
4. Opcional: TLS en `ssl_mode=require` para conexiones cross-VPN.

No se requiere cambio de API keys ni de la GUI de integraciones.
