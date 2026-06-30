# Arquitectura erp-chat (DataLayer)

Documento maestro de arquitectura y roadmap MVP.

## Estado

- **Fase actual:** Sprint 0 — repo inicializado
- **Próximo:** Fase 1 — docker-compose, API Go skeleton, Nuxt dashboard

## Contenido del plan

El plan detallado (11+ secciones) cubre:

1. Resumen del producto (dashboard + widget)
2. Casos de uso
3. Arquitectura (Go, Nuxt, GoTrue, pgvector)
4. Estrategia de acceso a datos (directo vs Supabase)
5. Multi-tenant
6. Widget embebible
7. Chat analítico híbrido (SQL + RAG)
8. Roadmap 5 fases
9. Estructura del monorepo
10. Primer sprint técnico
11. Riesgos
12. Integración Lumi ↔ DataLayer
13. Mapeo de contexto y conectores ERP
14. GUI Setup Hub
15. Repositorio y workspace Cursor

## Integración Lumi

AdminEase (Lumi) se conecta como primer ERP vía:

- Conector Django `datalayer`
- Vistas `lumi_analytics.*`
- Widget embebido con `erpContext`
- Auth bridge JWT → chat-token

Ver plan completo en el repositorio de documentación del equipo o en la conversación de arquitectura que originó este repo.

## Repositorio

- GitHub: https://github.com/Piuliss/erp-chat
- Local: `/Users/rbnetto/Projects/omayka.tech/erp-chat`
