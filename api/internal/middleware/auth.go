package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/raghavyuva/nixopus-api/internal/cache"
	"github.com/raghavyuva/nixopus-api/internal/features/auth/service"
	user_storage "github.com/raghavyuva/nixopus-api/internal/features/auth/storage"
	"github.com/raghavyuva/nixopus-api/internal/features/oidc"
	"github.com/raghavyuva/nixopus-api/internal/storage"
	"github.com/raghavyuva/nixopus-api/internal/types"
	"github.com/raghavyuva/nixopus-api/internal/utils"
)

func AuthMiddleware(next http.Handler, app *storage.App, cache *cache.Cache, authService *service.AuthService, oidcProvider *oidc.OIDC) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.SendErrorResponse(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			utils.SendErrorResponse(w, "invalid authorization header", http.StatusUnauthorized)
			return
		}
		token := parts[1]

		ctx := r.Context()
		idToken, err := oidcProvider.Verifier.Verify(ctx, token)
		if err != nil {
			utils.SendErrorResponse(w, "invalid token", http.StatusUnauthorized)
			return
		}

		var claims struct {
			Email    string `json:"email"`
			Username string `json:"preferred_username"`
		}
		if err := idToken.Claims(&claims); err != nil {
			utils.SendErrorResponse(w, "failed to parse claims", http.StatusInternalServerError)
			return
		}

		userID := idToken.Subject
		email := claims.Email
		username := claims.Username

		user, err := authService.CreateOrUpdateUserFromToken(userID, email, username)
		if err != nil {
			utils.SendErrorResponse(w, "failed to provision user", http.StatusInternalServerError)
			return
		}

		ctx = context.WithValue(ctx, types.UserContextKey, user)

		if !isAuthEndpoint(r.URL.Path) {
			organizationID := r.Header.Get("X-Organization-Id")
			if organizationID == "" {
				utils.SendErrorResponse(w, "No organization ID provided", http.StatusBadRequest)
				return
			}

			var belongsToOrg bool
			if cache != nil {
				if cached, err := cache.GetOrgMembership(ctx, user.ID.String(), organizationID); err == nil {
					belongsToOrg = cached
				}
			}

			if !belongsToOrg {
				userStorage := user_storage.UserStorage{DB: app.Store.DB, Ctx: ctx}
				belongsToOrg, err = userStorage.UserBelongsToOrganization(user.ID.String(), organizationID)
				if err != nil {
					utils.SendErrorResponse(w, "Error verifying organization membership", http.StatusInternalServerError)
					return
				}

				if !belongsToOrg {
					utils.SendErrorResponse(w, "User does not belong to the specified organization", http.StatusForbidden)
					return
				}

				if cache != nil {
					cache.SetOrgMembership(ctx, user.ID.String(), organizationID, belongsToOrg)
				}
			}

			ctx = context.WithValue(ctx, types.OrganizationIDKey, organizationID)
		}

		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

func isAuthEndpoint(path string) bool {
	authPaths := []string{
		"/api/v1/auth/login",
		"/api/v1/auth/2fa-login",
		"/api/v1/auth/verify-2fa",
		"/api/v1/auth/refresh-token",
		"/api/v1/auth/logout",
		"/api/v1/auth/setup-2fa",
		"/api/v1/auth/disable-2fa",
		"/api/v1/auth/verify-email",
		"/api/v1/auth/send-verification-email",
		"/api/v1/auth/reset-password",
		"/api/v1/auth/request-password-reset",
		"/api/v1/user",
		"/api/v1/user/",
		"/api/v1/user/organizations",
		"/api/v1/user/name",
	}

	for _, authPath := range authPaths {
		if path == authPath || strings.HasPrefix(path, authPath+"/") {
			return true
		}
	}
	return false
}
