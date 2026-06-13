package http

import "github.com/gin-gonic/gin"

// MapGreetingRoutes registers all greeting-related routes onto the given router group.
func MapGreetingRoutes(api *gin.RouterGroup, h *GreetingHandler) {
	api.GET("/greeting", h.GetGreeting)
}
