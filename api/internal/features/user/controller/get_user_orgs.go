package controller

import (
	"net/http"

	"github.com/go-fuego/fuego"
	"app/internal/features/logger"
	"app/internal/utils"

	shared_types "app/internal/types"
)

func (u *UserController) GetUserOrganizations(s fuego.ContextNoBody) (*shared_types.Response, error) {
	w, r := s.Response(), s.Request()
	u.logger.Log(logger.Info, "getting user organizations", "")

	user := utils.GetUser(w, r)
	if user == nil {
		return nil, fuego.HTTPError{
			Err:    nil,
			Status: http.StatusUnauthorized,
		}
	}

	organizations, err := u.service.GetUserOrganizations(user.ID.String())

	if err != nil {
		u.logger.Log(logger.Error, err.Error(), "")
		return nil, fuego.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
		}
	}

	return &shared_types.Response{
		Status:  "success",
		Message: "User organizations fetched successfully",
		Data:    organizations,
	}, nil
}
