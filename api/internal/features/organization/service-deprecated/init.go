package service_deprecated

import (
	"context"

	"app/internal/features/logger"
	"app/internal/features/organization/storage"

	cache "app/internal/cache"
	user_storage "app/internal/features/auth/storage"
	shared_storage "app/internal/storage"
)

type OrganizationService struct {
	store        *shared_storage.Store
	storage      storage.OrganizationRepository
	user_storage user_storage.UserStorage
	Ctx          context.Context
	logger       logger.Logger
	cache        *cache.Cache
}

func NewOrganizationService(store *shared_storage.Store, ctx context.Context, logger logger.Logger, organizationRepository storage.OrganizationRepository, cache *cache.Cache) *OrganizationService {
	return &OrganizationService{
		store:   store,
		storage: organizationRepository,
		logger:  logger,
		user_storage: user_storage.UserStorage{
			DB:  store.DB,
			Ctx: ctx,
		},
		cache: cache,
		Ctx:   ctx,
	}
}
