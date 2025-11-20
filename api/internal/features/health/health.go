package controller

import (
	"github.com/go-fuego/fuego"

	"app/internal/types"
)

func HealthCheck(fuego.ContextNoBody) (types.Response, error) {
	return types.Response{
		Status:  "success",
		Message: "Server is up and running",
		Data:    nil,
	}, nil
}
