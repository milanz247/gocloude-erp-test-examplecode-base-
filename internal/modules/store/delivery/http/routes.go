package http

import "github.com/gin-gonic/gin"

// MapStoreRoutes registers all store-related RESTful routes onto the given router group.
//
// Routes:
//
//	GET    /api/v1/stores        → list all stores
//	GET    /api/v1/stores/:id    → get store by ID
//	POST   /api/v1/stores        → create new store
//	PUT    /api/v1/stores/:id    → update store
//	DELETE /api/v1/stores/:id    → delete store
func MapStoreRoutes(api *gin.RouterGroup, h *StoreHandler) {
	stores := api.Group("/stores")
	{
		stores.GET("", h.GetAll)
		stores.GET("/:id", h.GetByID)
		stores.POST("", h.Create)
		stores.PUT("/:id", h.Update)
		stores.DELETE("/:id", h.Delete)
	}
}
