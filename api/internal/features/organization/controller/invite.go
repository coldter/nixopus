package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-fuego/fuego"
	"github.com/raghavyuva/nixopus-api/internal/features/logger"
	"github.com/raghavyuva/nixopus-api/internal/features/organization/types"

	shared_types "github.com/raghavyuva/nixopus-api/internal/types"
)

func (c *OrganizationsController) customizeInviteLink(inviteLink string, orgID string, email string, role string) string {
	if strings.Contains(inviteLink, "/auth/verify") {
		parts := strings.Split(inviteLink, "/auth/verify")
		if len(parts) == 2 {
			queryAndHash := parts[1]
			if strings.HasPrefix(queryAndHash, "?") {
				queryAndHash = "&" + queryAndHash[1:]
			}
			customInviteLink := fmt.Sprintf("%s/auth/organization-invite?org_id=%s&email=%s&role=%s%s",
				parts[0], orgID, email, role, queryAndHash)
			c.logger.Log(logger.Info, "Customized invite link for organization",
				fmt.Sprintf("Custom InviteLink: %s", customInviteLink))
			return customInviteLink
		}
	}
	return inviteLink
}

func (c *OrganizationsController) SendInvite(f fuego.ContextWithBody[types.InviteSendRequest]) (*shared_types.Response, error) {
	return nil, fuego.HTTPError{
		Err:    errors.New("not implemented"),
		Status: http.StatusNotImplemented,
	}
}

func (c *OrganizationsController) ResendInvite(f fuego.ContextWithBody[types.InviteResendRequest]) (*shared_types.Response, error) {
	return nil, fuego.HTTPError{
		Err:    errors.New("not implemented"),
		Status: http.StatusNotImplemented,
	}
}
