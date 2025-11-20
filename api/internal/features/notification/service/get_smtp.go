package service

import (
	"app/internal/features/logger"
	"app/internal/features/notification"
	shared_types "app/internal/types"
)

// GetSmtp returns the SMTP configuration associated with the given ID.
//
// It logs an info message to the logger before calling the same method on the storage layer.
func (s *NotificationService) GetSmtp(ID string, organizationID string) (*shared_types.SMTPConfigs, error) {
	s.logger.Log(logger.Info, "Getting SMTP configuration", "")

	smtp, err := s.storage.GetSmtp(ID)
	if err != nil {
		return nil, err
	}
	if smtp != nil {
		return smtp, nil
	}

	smtpConfigs, err := s.storage.GetOrganizationsSmtp(organizationID)
	if err != nil {
		return nil, err
	}

	if len(smtpConfigs) == 0 {
		return nil, notification.ErrSMTPConfigNotFound
	}

	return &smtpConfigs[0], nil
}
