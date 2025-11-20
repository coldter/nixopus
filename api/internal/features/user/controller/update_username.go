package controller

import (
	"net/http"

	"github.com/go-fuego/fuego"
	"app/internal/features/logger"
	"app/internal/features/user/types"
	"app/internal/utils"

	shared_types "app/internal/types"
)

func (u *UserController) UpdateUserName(s fuego.ContextWithBody[types.UpdateUserNameRequest]) (*shared_types.Response, error) {
	u.logger.Log(logger.Info, "updating user name", "")

	req, err := s.Body()
	if err != nil {
		return nil, fuego.HTTPError{
			Err:    err,
			Status: http.StatusBadRequest,
		}
	}

	w, r := s.Response(), s.Request()

	if !u.parseAndValidate(w, r, &req) {
		return nil, fuego.HTTPError{
			Err:    nil,
			Status: http.StatusBadRequest,
		}
	}

	user := utils.GetUser(w, r)
	if user == nil {
		return nil, fuego.HTTPError{
			Err:    nil,
			Status: http.StatusUnauthorized,
		}
	}

	err = u.service.UpdateUsername(user.ID.String(), &req)

	if err != nil {
		u.logger.Log(logger.Error, err.Error(), "")
		return nil, fuego.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
		}
	}

	u.cache.InvalidateUser(u.ctx, user.ID.String())

	return &shared_types.Response{
		Status:  "success",
		Message: "Username updated successfully",
		Data:    req.Name,
	}, nil
}
