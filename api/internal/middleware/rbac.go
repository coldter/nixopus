package middleware

import (
	"context"
	"net/http"
	"strings"

	appStorage "github.com/raghavyuva/nixopus-api/internal/storage"
	"github.com/raghavyuva/nixopus-api/internal/types"
	"github.com/raghavyuva/nixopus-api/internal/utils"
	"github.com/zitadel/zitadel-go/v2/pkg/authentication"
	"github.com/zitadel/zitadel-go/v2/pkg/zitadel"
)

func RBACMiddleware(next http.Handler, _ *appStorage.App, resource string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requiredAction := getActionFromMethod(r.Method)
		requiredPermission := resource + ":" + requiredAction

		organizationID := r.Header.Get("X-Organization-Id")
		if organizationID == "" {
			utils.SendErrorResponse(w, "Organization ID is required", http.StatusBadRequest)
			return
		}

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
		claims, err := authentication.Introspect(ctx, zitadel.Default, token)
		if err != nil {
			utils.SendErrorResponse(w, "invalid token", http.StatusUnauthorized)
			return
		}

		roles := claims.GetRoles()
		if hasPermission(roles, organizationID, requiredPermission) {
			next.ServeHTTP(w, r)
		} else {
			utils.SendErrorResponse(w, "permission denied", http.StatusForbidden)
		}
	})
}

func hasPermission(roles map[string]interface{}, organizationID, requiredPermission string) bool {
	orgRoles, ok := roles[organizationID].(map[string]interface{})
	if !ok {
		return false
	}

	for _, role := range orgRoles {
		roleMap, ok := role.(map[string]interface{})
		if !ok {
			continue
		}
		roleName, ok := roleMap["role"].(string)
		if !ok {
			continue
		}

		permissions := getPermissionsForRole(roleName)
		for _, p := range permissions {
			if p == requiredPermission {
				return true
			}
		}
	}
	return false
}

func getPermissionsForRole(role string) []string {
	// This is a simplified mapping. In a real-world scenario, you would fetch this from a database or a config file.
	rolePermissions := map[string][]string{
		"admin": {
			"user:create", "user:read", "user:update", "user:delete",
			"organization:create", "organization:read", "organization:update", "organization:delete",
			"role:create", "role:read", "role:update", "role:delete",
			"permission:create", "permission:read", "permission:update", "permission:delete",
			"domain:create", "domain:read", "domain:update", "domain:delete",
			"github-connector:create", "github-connector:read", "github-connector:update", "github-connector:delete",
			"notification:create", "notification:read", "notification:update", "notification:delete",
			"file-manager:create", "file-manager:read", "file-manager:update", "file-manager:delete",
			"deploy:create", "deploy:read", "deploy:update", "deploy:delete",
			"container:create", "container:read", "container:update", "container:delete",
			"audit:create", "audit:read", "audit:update", "audit:delete",
			"terminal:create", "terminal:read", "terminal:update", "terminal:delete",
			"feature_flags:read", "feature_flags:update",
			"dashboard:read", "extension:read", "extension:create", "extension:update", "extension:delete",
		},
		"member": {
			"user:read", "user:update",
			"organization:read", "organization:update",
			"container:read",
			"audit:read",
			"domain:read",
			"notification:read",
			"file-manager:read",
			"deploy:read",
			"feature_flags:read",
			"dashboard:read",
			"extension:read",
		},
		"viewer": {
			"user:read", "organization:read", "container:read", "audit:read", "domain:read", "notification:read", "file-manager:read", "deploy:read", "feature_flags:read", "dashboard:read",
			"extension:read",
		},
	}
	return rolePermissions[role]
}

func getActionFromMethod(method string) string {
	switch method {
	case http.MethodGet:
		return "read"
	case http.MethodPost:
		return "create"
	case http.MethodPut, http.MethodPatch:
		return "update"
	case http.MethodDelete:
		return "delete"
	default:
		return "read"
	}
}
