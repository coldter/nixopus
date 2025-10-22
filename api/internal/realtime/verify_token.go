package realtime

import (
	"context"
	"fmt"
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/raghavyuva/nixopus-api/internal/config"
	user_storage "github.com/raghavyuva/nixopus-api/internal/features/auth/storage"
	"github.com/raghavyuva/nixopus-api/internal/types"
)

// verifyToken verifies the Zitadel session token and returns the user if the token is valid.
//
// Parameters:
//
//	tokenString - the Zitadel session token string to verify.
//
// Returns:
//   - the user if the token is valid.
//   - an error if the token is invalid.
func (s *SocketServer) verifyToken(tokenString string) (*types.User, error) {
	provider, err := oidc.NewProvider(context.Background(), config.AppConfig.Zitadel.Issuer)
	if err != nil {
		return nil, fmt.Errorf("failed to create oidc provider: %v", err)
	}

	verifier := provider.Verifier(&oidc.Config{ClientID: config.AppConfig.Zitadel.ClientID})

	idToken, err := verifier.Verify(context.Background(), tokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %v", err)
	}

	userStorage := user_storage.UserStorage{
		DB:  s.db,
		Ctx: s.ctx,
	}
	user, err := userStorage.FindUserByZitadelID(idToken.Subject)
	if err != nil {
		return nil, fmt.Errorf("user not found: %v", err)
	}

	return user, nil
}
