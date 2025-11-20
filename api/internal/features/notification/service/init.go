package service

import (
	"context"

	"app/internal/features/logger"
	"app/internal/features/notification/storage"
	shared_storage "app/internal/storage"
)

type NotificationService struct {
	storage storage.NotificationRepository
	Ctx     context.Context
	store   *shared_storage.Store
	logger  logger.Logger
}

func NewNotificationService(store *shared_storage.Store, ctx context.Context, logger logger.Logger, notificationRepository storage.NotificationRepository) *NotificationService {
	return &NotificationService{
		storage: notificationRepository,
		store:   store,
		Ctx:     ctx,
		logger:  logger,
	}
}
