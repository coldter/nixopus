package service

import (
	"github.com/google/uuid"
	"github.com/raghavyuva/nixopus-api/internal/features/logger"
	"github.com/raghavyuva/nixopus-api/internal/features/organization/types"
)

func (o *OrganizationService) UpdateUserRole(request *types.UpdateUserRoleRequest) error {
	o.logger.Log(logger.Info, "updating user role", request.UserID)

	existingOrganization, err := o.storage.GetOrganization(request.OrganizationID)
	if err != nil || existingOrganization.ID == uuid.Nil {
		o.logger.Log(logger.Error, types.ErrOrganizationDoesNotExist.Error(), "")
		return types.ErrOrganizationDoesNotExist
	}

	existingUser, err := o.user_storage.FindUserByID(request.UserID)
	if err != nil || existingUser.ID == uuid.Nil {
		o.logger.Log(logger.Error, types.ErrUserDoesNotExist.Error(), "")
		return types.ErrUserDoesNotExist
	}

	existingUserInOrganization, err := o.storage.FindUserInOrganization(request.UserID, request.OrganizationID)
	if err != nil || existingUserInOrganization.ID == uuid.Nil {
		o.logger.Log(logger.Error, types.ErrUserNotInOrganization.Error(), "")
		return types.ErrUserNotInOrganization
	}

	// Role management is now handled by Zitadel.

	if err := o.cache.InvalidateOrgMembership(o.Ctx, request.UserID, request.OrganizationID); err != nil {
		o.logger.Log(logger.Error, "failed to invalidate organization membership cache", err.Error())
	}

	o.logger.Log(logger.Info, "user role updated successfully", request.UserID)
	return nil
}
