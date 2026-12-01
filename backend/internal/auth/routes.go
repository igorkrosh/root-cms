package auth

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"root-cms/internal/shared/oapi"
)

// Register mounts the auth endpoints with the session middleware.
func Register(router *gin.Engine, svc *Service, logger *slog.Logger) {
	strict := oapi.NewStrictHandlerWithOptions(
		NewHandler(svc),
		nil,
		oapi.StrictGinServerOptions{
			RequestErrorHandlerFunc: func(c *gin.Context, err error) {
				c.AbortWithStatusJSON(http.StatusBadRequest, oapi.Error{
					Code:    "invalid_request",
					Message: err.Error(),
				})
			},
			HandlerErrorFunc: func(c *gin.Context, err error) {
				logger.Error("auth request failed", "error", err, "path", c.Request.URL.Path)
				c.AbortWithStatusJSON(http.StatusInternalServerError, oapi.Error{
					Code:    "internal",
					Message: "internal error",
				})
			},
			ResponseErrorHandlerFunc: func(c *gin.Context, err error) {
				logger.Error("auth response failed", "error", err, "path", c.Request.URL.Path)
				c.AbortWithStatusJSON(http.StatusInternalServerError, oapi.Error{
					Code:    "internal",
					Message: "internal error",
				})
			},
		},
	)

	group := router.Group("", svc.Middleware())

	oapi.RegisterHandlers(group, strict)
}
