package service

import (
	"app/internal/features/logger"
	"app/internal/features/organization/types"
	shared_types "app/internal/types"
)

// GetOrganizations fetches all organizations.
//
// It queries the storage layer to fetch all organizations.
// If the storage layer returns an error, it returns ErrFailedToGetOrganizations.
// If the storage layer succeeds in fetching the organizations, it returns the organizations.
func (o *OrganizationService) GetOrganizations() ([]shared_types.Organization, error) {
	o.logger.Log(logger.Info, "getting organizations", "")
	organizations, err := o.storage.GetOrganizations()

	if err != nil {
		o.logger.Log(logger.Error, types.ErrFailedToGetOrganizations.Error(), err.Error())
		return nil, types.ErrFailedToGetOrganizations
	}

	return organizations, nil
}
