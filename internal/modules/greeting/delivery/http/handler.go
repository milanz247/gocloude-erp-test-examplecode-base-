package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-cloud-erp/internal/modules/greeting/domain"
)

// GreetingHandler handles HTTP requests for the greeting module.
type GreetingHandler struct {
	usecase domain.Usecase
}

// NewGreetingHandler constructs a handler with an injected usecase.
func NewGreetingHandler(uc domain.Usecase) *GreetingHandler {
	return &GreetingHandler{usecase: uc}
}

// GetGreeting godoc
// @Summary      Get a greeting message
// @Description  Returns a greeting message with a server timestamp
// @Tags         greeting
// @Produce      json
// @Success      200  {object}  domain.Greeting
// @Router       /greeting [get]
func (h *GreetingHandler) GetGreeting(c *gin.Context) {
	greeting, err := h.usecase.GetGreeting(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get greeting"})
		return
	}
	c.JSON(http.StatusOK, greeting)
}
