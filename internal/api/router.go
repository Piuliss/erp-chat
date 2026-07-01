package api

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/Piuliss/erp-chat/internal/api/handlers"
	"github.com/Piuliss/erp-chat/internal/auth"
	"github.com/Piuliss/erp-chat/internal/config"
	"github.com/Piuliss/erp-chat/internal/observability"
)

func NewRouter(cfg config.Config, deps *handlers.Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(observability.MetricsMiddleware)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3001", "http://127.0.0.1:3000", "http://127.0.0.1:3001"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-API-Key", "X-Lumi-Service-Key", "X-Tenant-ID", "X-Dev-Tenant-ID", "X-Dev-Role", "X-Dev-Email", "Origin"},
		AllowCredentials: true,
	}))

	r.Get("/health", handlers.Health)
	r.Get("/api/v1/health", handlers.Health)
	r.Get("/widget/v1/loader.js", handlers.ServeWidgetLoader)
	r.Get("/widget/v1/chart/{id}.js", handlers.ServeChartEmbed)
	r.Get("/api/v1/widget/config", deps.WidgetConfig)
	r.Get("/api/v1/saved-charts/{id}/embed", deps.SavedChartEmbed)
	observability.MountPrometheus(r)

	r.Route("/api/v1", func(v1 chi.Router) {
		v1.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), "jwt_secret", cfg.JWTSecret)
			ctx = context.WithValue(ctx, "jwt_issuer", cfg.JWTIssuer)
			deps.Login(w, r.WithContext(ctx))
		})

		v1.Post("/widget/bootstrap", deps.WidgetBootstrap)

		v1.Group(func(m2m chi.Router) {
			m2m.Use(deps.IntegrationMiddleware())
			m2m.Post("/integrations/lumi/token", deps.LumiToken)
			m2m.Post("/integrations/lumi/bootstrap", deps.LumiBootstrap)
			m2m.Post("/integrations/lumi/events", deps.LumiEvents)
			m2m.Get("/integrations/data-sources", deps.IntegrationListDataSources)
			m2m.Post("/integrations/data-sources", deps.IntegrationCreateDataSource)
			m2m.Post("/integrations/data-sources/{id}/test", deps.IntegrationTestDataSource)
			m2m.Post("/integrations/data-sources/{id}/catalog/sync", deps.IntegrationSyncCatalog)
		})

		v1.Group(func(protected chi.Router) {
			protected.Use(auth.Middleware(cfg.JWTSecret, cfg.JWTIssuer, cfg.DevAuthBypass))
			protected.Get("/me", deps.Me)
			protected.Get("/tenants", deps.ListTenants)
			protected.Post("/tenants", deps.CreateTenant)
			protected.Get("/setup/status", deps.SetupStatus)
			protected.Patch("/setup/status", deps.SetupUpdate)
			protected.Post("/setup/complete", deps.SetupComplete)
			protected.Post("/data-sources/test", deps.TestConnectionInline)
			protected.Get("/data-sources", deps.ListDataSources)
			protected.Post("/data-sources", deps.CreateDataSource)
			protected.Patch("/data-sources/{id}", deps.UpdateDataSource)
			protected.Post("/data-sources/{id}/test", deps.TestDataSource)
			protected.Post("/data-sources/{id}/catalog/sync", deps.SyncCatalog)
			protected.Get("/catalog/entities", deps.ListCatalogEntities)
			protected.Get("/catalog/entities/{id}", deps.GetCatalogEntity)
			protected.Patch("/catalog/entities/{id}", deps.UpdateCatalogEntity)
			protected.Post("/catalog/approve-batch", deps.ApproveCatalogBatch)
			protected.Get("/catalog/metrics", deps.ListMetrics)
			protected.Post("/catalog/metrics/seed", deps.SeedMetrics)
			protected.Get("/setup/golden-test/questions", deps.GoldenTestQuestions)
			protected.Post("/setup/golden-test/rate", deps.GoldenTestRate)
			protected.Get("/setup/golden-test/score", deps.GoldenTestScore)
			protected.Post("/chat/sessions", deps.CreateChatSession)
			protected.Get("/chat/sessions/{id}/messages", deps.ListChatMessages)
			protected.Post("/chat/sessions/{id}/messages", deps.SendChatMessage)
			protected.Post("/documents", deps.CreateDocument)
			protected.Post("/documents/upload", deps.UploadDocumentCSV)
			protected.Post("/documents/reindex-all", deps.ReindexAllDocuments)
			protected.Get("/documents", deps.ListDocuments)
			protected.Get("/audit/queries", deps.ListAuditQueries)
			protected.Get("/setup/context-mapping", deps.ContextMappingStatus)
			protected.Get("/saved-charts", deps.ListSavedCharts)
			protected.Post("/saved-charts", deps.CreateSavedChart)
			protected.Get("/saved-charts/{id}", deps.GetSavedChart)
			protected.Delete("/saved-charts/{id}", deps.DeleteSavedChart)
			protected.Get("/integration-api-keys", deps.ListIntegrationAPIKeys)
			protected.Post("/integration-api-keys", deps.CreateIntegrationAPIKey)
			protected.Post("/integration-api-keys/{id}/revoke", deps.RevokeIntegrationAPIKey)
		})
	})

	return r
}
