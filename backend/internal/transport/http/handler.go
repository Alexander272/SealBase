package http

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/Alexander272/SealBase/backend/internal/config"
	"github.com/Alexander272/SealBase/backend/internal/models/response"
	"github.com/Alexander272/SealBase/backend/internal/services"
	"github.com/Alexander272/SealBase/backend/internal/transport/http/handlers"
	"github.com/Alexander272/SealBase/backend/internal/transport/http/middleware"
	"github.com/Alexander272/SealBase/backend/pkg/auth"
	"github.com/Alexander272/SealBase/backend/pkg/error_bot"
	"github.com/Alexander272/SealBase/backend/pkg/limiter"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	keycloak *auth.KeycloakClient
	services *services.Services
}

func NewHandler(keycloak *auth.KeycloakClient, services *services.Services) *Handler {
	return &Handler{
		keycloak: keycloak,
		services: services,
	}
}

func (h *Handler) Init(conf *config.Config) *gin.Engine {
	router := gin.Default()

	router.Use(
		limiter.Limit(conf.Limiter.RPS, conf.Limiter.Burst, conf.Limiter.TTL),
		gin.CustomRecovery(h.ErrorHandler),
	)

	router.GET("/api/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	h.initAPI(router, conf)

	return router
}

func (h *Handler) ErrorHandler(c *gin.Context, origErr any) {
	err := fmt.Errorf("unexpected error: %v", origErr)
	error_bot.Send(c, err.Error(), gin.H{"PANIC": true, "Stack trace": string(debug.Stack())})

	response.NewErrorResponse(c, http.StatusInternalServerError, err.Error(), "Произошла непредвиденная ошибка: "+err.Error())
}

func (h *Handler) initAPI(router *gin.Engine, conf *config.Config) {
	middleware := middleware.NewMiddleware(h.services, conf.Auth, h.keycloak)
	handlerV1 := handlers.NewHandler(&handlers.Deps{Services: h.services, Conf: conf, Middleware: middleware})

	api := router.Group("/api")
	handlerV1.Init(api)
}
