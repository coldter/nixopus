package internal

import (
	"log"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-fuego/fuego"
	"github.com/joho/godotenv"
	"app/internal/cache"
	"app/internal/config"
	audit "app/internal/features/audit/controller"
	auth "app/internal/features/auth/controller"
	authService "app/internal/features/auth/service"
	user_storage "app/internal/features/auth/storage"
	feature_flags_controller "app/internal/features/feature-flags/controller"
	feature_flags_service "app/internal/features/feature-flags/service"
	feature_flags_storage "app/internal/features/feature-flags/storage"
	health "app/internal/features/health"
	"app/internal/features/logger"
	"app/internal/features/notification"
	notificationController "app/internal/features/notification/controller"
	organization "app/internal/features/organization/controller"
	organization_service "app/internal/features/organization/service"
	organization_storage "app/internal/features/organization/storage"

	"app/internal/features/supertokens"
	user "app/internal/features/user/controller"
	"app/internal/middleware"
	"app/internal/realtime"
	"app/internal/storage"
	api "app/internal/version-manager"
)

type Router struct {
	app   *storage.App
	cache *cache.Cache
}

func NewRouter(app *storage.App) *Router {
	// Initialize cache
	cache, err := cache.NewCache(config.AppConfig.Redis.URL)
	if err != nil {
		log.Fatal("Error creating redis client", err)
	}
	return &Router{
		app:   app,
		cache: cache,
	}
}

func (router *Router) Routes() {
	// Initialize SuperTokens authentication system
	supertokens.Init(router.app)
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	PORT := config.AppConfig.Server.Port

	docs := api.NewVersionDocumentation()
	if err := docs.Save("api/versions.json"); err != nil {
		log.Printf("Warning: Failed to save version documentation: %v", err)
	}

	l := logger.NewLogger()
	server := fuego.NewServer(
		fuego.WithGlobalMiddlewares(
			middleware.SupertokensCorsMiddleware,
			middleware.RecoveryMiddleware,
			middleware.CorsMiddleware,
			middleware.LoggingMiddleware,
			api.VersionMiddleware,
			api.MigrationMiddleware,
			// middleware.RateLimiter
		),
		fuego.WithSecurity(openapi3.SecuritySchemes{
			"bearerAuth": &openapi3.SecuritySchemeRef{
				Value: openapi3.NewSecurityScheme().
					WithType("http").
					WithScheme("bearer").
					WithBearerFormat("JWT").
					WithDescription("Enter your JWT token in the format: Bearer <token>"),
			},
		}),
		fuego.WithAddr(":"+PORT),
	)

	apiV1 := api.NewVersion(api.CurrentVersion)

	healthGroup := fuego.Group(server, apiV1.Path+"/health")
	router.BasicRoutes(healthGroup)

	notificationManager := notification.NewNotificationManager(router.app.Store.DB)
	notificationManager.Start()

	router.WebSocketServer(server)

	userStorage := &user_storage.UserStorage{DB: router.app.Store.DB, Ctx: router.app.Ctx}
	orgStorage := &organization_storage.OrganizationStore{DB: router.app.Store.DB, Ctx: router.app.Ctx}
	orgService := organization_service.NewOrganizationService(router.app.Store, router.app.Ctx, l, orgStorage, router.cache)
	authService := authService.NewAuthService(userStorage, l, orgService, router.app.Ctx)
	authController := auth.NewAuthController(router.app.Ctx, l, notificationManager, *authService)
	authGroup := fuego.Group(server, apiV1.Path+"/auth")
	router.AuthRoutes(authController, authGroup)

	// Auth middleware for development environment will be bypassed for swagger UI
	fuego.Use(server, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if config.AppConfig.App.Environment == "development" && strings.HasPrefix(r.URL.Path, "/swagger") {
				next.ServeHTTP(w, r)
				return
			}
			middleware.AuthMiddleware(next, router.app, router.cache).ServeHTTP(w, r)
		})
	})

	// Remove generic audit middleware - will be applied per route group with explicit resource types

	authProtectedGroup := fuego.Group(server, apiV1.Path+"/auth")
	router.AuthenticatedAuthRoutes(authProtectedGroup, authController)

	userController := user.NewUserController(router.app.Store, router.app.Ctx, l, router.cache)
	userGroup := fuego.Group(server, apiV1.Path+"/user")
	fuego.Use(userGroup, func(next http.Handler) http.Handler {
		return middleware.AuditMiddleware(next, router.app, l, "user")
	})
	router.UserRoutes(userGroup, userController)

	notifController := notificationController.NewNotificationController(router.app.Store, router.app.Ctx, l, notificationManager)
	notificationGroup := fuego.Group(server, apiV1.Path+"/notification")
	fuego.Use(notificationGroup, func(next http.Handler) http.Handler {
		return middleware.RBACMiddleware(next, router.app, "notification")
	})
	fuego.Use(notificationGroup, func(next http.Handler) http.Handler {
		return middleware.FeatureFlagMiddleware(next, router.app, "notifications", router.cache)
	})
	fuego.Use(notificationGroup, func(next http.Handler) http.Handler {
		return middleware.AuditMiddleware(next, router.app, l, "notification")
	})
	router.NotificationRoutes(notificationGroup, notifController)

	organizationController := organization.NewOrganizationsController(router.app.Store, router.app.Ctx, l, notificationManager, router.cache)
	organizationGroup := fuego.Group(server, apiV1.Path+"/organizations")
	fuego.Use(organizationGroup, func(next http.Handler) http.Handler {
		return middleware.RBACMiddleware(next, router.app, "organization")
	})
	fuego.Use(organizationGroup, func(next http.Handler) http.Handler {
		return middleware.AuditMiddleware(next, router.app, l, "organization")
	})
	router.OrganizationRoutes(organizationGroup, organizationController)

	auditController := audit.NewAuditController(router.app.Store.DB, router.app.Ctx, l)
	auditGroup := fuego.Group(server, apiV1.Path+"/audit")
	fuego.Use(auditGroup, func(next http.Handler) http.Handler {
		return middleware.RBACMiddleware(next, router.app, "audit")
	})
	fuego.Use(auditGroup, func(next http.Handler) http.Handler {
		return middleware.FeatureFlagMiddleware(next, router.app, "audit", router.cache)
	})
	router.AuditRoutes(auditGroup, auditController)

	featureFlagStorage := &feature_flags_storage.FeatureFlagStorage{DB: router.app.Store.DB, Ctx: router.app.Ctx}
	featureFlagService := feature_flags_service.NewFeatureFlagService(featureFlagStorage, l, router.app.Ctx)
	featureFlagController := feature_flags_controller.NewFeatureFlagController(featureFlagService, l, router.app.Ctx, router.cache)

	// We need to allow everyone to read feature flags
	featureFlagReadGroup := fuego.Group(server, apiV1.Path+"/feature-flags")
	featureFlagWriteGroup := fuego.Group(server, apiV1.Path+"/feature-flags")

	// Apply RBAC middleware only to write operations (update feature flags)
	fuego.Use(featureFlagWriteGroup, func(next http.Handler) http.Handler {
		return middleware.RBACMiddleware(next, router.app, "feature_flags")
	})

	router.FeatureFlagRoutes(featureFlagReadGroup, featureFlagWriteGroup, featureFlagController)

	log.Printf("Server starting on port %s", PORT)
	log.Printf("Swagger UI available at: http://localhost:%s/swagger/", PORT)
	server.Run()
}

func (s *Router) BasicRoutes(fs *fuego.Server) {
	fuego.Get(fs, "", health.HealthCheck)
	versionGroup := fuego.Group(fs, "/versions")
	fuego.Get(versionGroup, "", func(c fuego.ContextNoBody) (interface{}, error) {
		docs := api.NewVersionDocumentation()
		if err := docs.Load("api/versions.json"); err != nil {
			return nil, err
		}
		return docs, nil
	})
}

func (router *Router) WebSocketServer(f *fuego.Server) {
	wsServer, err := realtime.NewSocketServer(router.app.Store.DB, router.app.Ctx)
	if err != nil {
		log.Fatal(err)
	}
	wsHandler := func(c fuego.ContextNoBody) (interface{}, error) {
		log.Printf("WebSocket connection attempt from: %s", c.Request().RemoteAddr)

		wsServer.HandleHTTP(c.Response(), c.Request())
		return nil, nil
	}

	fuego.Get(f, "/ws", wsHandler)
}

func (router *Router) AuthRoutes(authController *auth.AuthController, s *fuego.Server) {
	fuego.Get(s, "/is-admin-registered", authController.IsAdminRegistered)
}

func (router *Router) AuthenticatedAuthRoutes(s *fuego.Server, authController *auth.AuthController) {
	fuego.Post(s, "/logout", authController.Logout)
	fuego.Post(s, "/send-verification-email", authController.SendVerificationEmail)
	fuego.Get(s, "/verify-email", authController.VerifyEmail)
	fuego.Post(s, "/create-user", authController.CreateUser)
	fuego.Post(s, "/setup-2fa", authController.SetupTwoFactor)
	fuego.Post(s, "/verify-2fa", authController.VerifyTwoFactor)
	fuego.Post(s, "/disable-2fa", authController.DisableTwoFactor)
	fuego.Post(s, "/2fa-login", authController.TwoFactorLogin)
}

func (router *Router) UserRoutes(s *fuego.Server, userController *user.UserController) {
	fuego.Get(s, "", userController.GetUserDetails)
	fuego.Patch(s, "/name", userController.UpdateUserName)
	fuego.Get(s, "/organizations", userController.GetUserOrganizations)
	fuego.Get(s, "/settings", userController.GetSettings)
	fuego.Patch(s, "/settings/font", userController.UpdateFont)
	fuego.Patch(s, "/settings/theme", userController.UpdateTheme)
	fuego.Patch(s, "/settings/language", userController.UpdateLanguage)
	fuego.Patch(s, "/settings/auto-update", userController.UpdateAutoUpdate)
	fuego.Patch(s, "/avatar", userController.UpdateAvatar)
}

func (router *Router) NotificationRoutes(s *fuego.Server, notificationController *notificationController.NotificationController) {
	smtpGroup := fuego.Group(s, "/smtp")
	fuego.Post(smtpGroup, "", notificationController.AddSmtp)
	fuego.Get(smtpGroup, "", notificationController.GetSmtp)
	fuego.Put(smtpGroup, "", notificationController.UpdateSmtp)
	fuego.Delete(smtpGroup, "", notificationController.DeleteSmtp)

	preferenceGroup := fuego.Group(s, "/preferences")
	fuego.Post(preferenceGroup, "", notificationController.UpdatePreference)
	fuego.Get(preferenceGroup, "", notificationController.GetPreferences)

	webhookGroup := fuego.Group(s, "/webhook")
	fuego.Post(webhookGroup, "", notificationController.CreateWebhookConfig)
	fuego.Get(webhookGroup, "/{type}", notificationController.GetWebhookConfig)
	fuego.Put(webhookGroup, "", notificationController.UpdateWebhookConfig)
	fuego.Delete(webhookGroup, "", notificationController.DeleteWebhookConfig)
}

func (router *Router) AuditRoutes(s *fuego.Server, auditController *audit.AuditController) {
	fuego.Get(s, "/logs", auditController.GetRecentAuditLogs)
}

func (router *Router) FeatureFlagRoutes(readGroup *fuego.Server, writeGroup *fuego.Server, featureFlagController *feature_flags_controller.FeatureFlagController) {
	fuego.Get(readGroup, "", featureFlagController.GetFeatureFlags)
	fuego.Put(writeGroup, "", featureFlagController.UpdateFeatureFlag)
	fuego.Get(readGroup, "/check", featureFlagController.IsFeatureEnabled)
}

func (router *Router) OrganizationRoutes(f *fuego.Server, organizationController *organization.OrganizationsController) {
	fuego.Get(f, "/users", organizationController.GetOrganizationUsers)
	fuego.Post(f, "/remove-user", organizationController.RemoveUserFromOrganization)
	fuego.Post(f, "/update-user-role", organizationController.UpdateUserRole)
	fuego.Put(f, "", organizationController.UpdateOrganization)
	fuego.Post(f, "", organizationController.CreateOrganization)
	fuego.Delete(f, "", organizationController.DeleteOrganization)
	fuego.Get(f, "", organizationController.GetOrganization)
	fuego.Get(f, "/all", organizationController.GetOrganizations)
	fuego.Post(f, "/invite/send", organizationController.SendInvite)
	fuego.Post(f, "/invite/resend", organizationController.ResendInvite)
}
