package oidc

import (
	"context"
	"log"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/raghavyuva/nixopus-api/internal/config"
)

type OIDC struct {
	Provider *oidc.Provider
	Verifier *oidc.IDTokenVerifier
}

func New() (*OIDC, error) {
	provider, err := oidc.NewProvider(context.Background(), config.AppConfig.OIDC.Domain)
	if err != nil {
		log.Fatalf("failed to create oidc provider: %v", err)
		return nil, err
	}

	oidcConfig := &oidc.Config{
		ClientID: config.AppConfig.OIDC.ClientID,
	}

	verifier := provider.Verifier(oidcConfig)

	return &OIDC{
		Provider: provider,
		Verifier: verifier,
	}, nil
}
