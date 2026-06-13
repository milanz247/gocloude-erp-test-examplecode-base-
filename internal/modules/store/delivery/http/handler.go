package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-cloud-erp/internal/modules/store/domain"
	"go-cloud-erp/internal/modules/store/usecase"
)

// StoreHandler handles all HTTP requests for the store module.
type StoreHandler struct {
	uc domain.Usecase
}

// NewStoreHandler constructs a handler with an injected usecase (DI).
func NewStoreHandler(uc domain.Usecase) *StoreHandler {
	return &StoreHandler{uc: uc}
}

// GetAll godoc
// @Summary      List all stores
// @Tags         stores
// @Produce      json
// @Success      200  {array}   domain.Store
// @Router       /stores [get]
func (h *StoreHandler) GetAll(c *gin.Context) {
	stores, err := h.uc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stores, "total": len(stores)})
}

// GetByID godoc
// @Summary      Get a store by ID
// @Tags         stores
// @Produce      json
// @Param        id   path      int  true  "Store ID"
// @Success      200  {object}  domain.Store
// @Failure      404  {object}  map[string]string
// @Router       /stores/{id} [get]
func (h *StoreHandler) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	s, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrStoreNotFound) {
			c.JSON(http.StatusNotFound, errorResponse(err))
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	c.JSON(http.StatusOK, s)
}

// Create godoc
// @Summary      Create a new store
// @Tags         stores
// @Accept       json
// @Produce      json
// @Param        body  body      domain.CreateStoreRequest  true  "Store data"
// @Success      201   {object}  domain.Store
// @Failure      400   {object}  map[string]string
// @Failure      409   {object}  map[string]string
// @Router       /stores [post]
func (h *StoreHandler) Create(c *gin.Context) {
	var req domain.CreateStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	created, err := h.uc.Create(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrStoreCodeAlreadyExists) {
			c.JSON(http.StatusConflict, errorResponse(err))
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	c.JSON(http.StatusCreated, created)
}

// Update godoc
// @Summary      Update an existing store
// @Tags         stores
// @Accept       json
// @Produce      json
// @Param        id    path      int                        true  "Store ID"
// @Param        body  body      domain.UpdateStoreRequest  true  "Store data"
// @Success      200   {object}  domain.Store
// @Failure      400   {object}  map[string]string
// @Failure      404   {object}  map[string]string
// @Failure      409   {object}  map[string]string
// @Router       /stores/{id} [put]
func (h *StoreHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	var req domain.UpdateStoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	updated, err := h.uc.Update(c.Request.Context(), id, req)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrStoreNotFound):
			c.JSON(http.StatusNotFound, errorResponse(err))
		case errors.Is(err, usecase.ErrStoreCodeAlreadyExists):
			c.JSON(http.StatusConflict, errorResponse(err))
		default:
			c.JSON(http.StatusInternalServerError, errorResponse(err))
		}
		return
	}
	c.JSON(http.StatusOK, updated)
}

// Delete godoc
// @Summary      Delete a store
// @Tags         stores
// @Param        id   path  int  true  "Store ID"
// @Success      204
// @Failure      404  {object}  map[string]string
// @Router       /stores/{id} [delete]
func (h *StoreHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, usecase.ErrStoreNotFound) {
			c.JSON(http.StatusNotFound, errorResponse(err))
			return
		}
		c.JSON(http.StatusInternalServerError, errorResponse(err))
		return
	}
	c.Status(http.StatusNoContent)
}

// ── Helpers ────────────────────────────────────────────────────────────────

func parseID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id: must be a positive integer")
	}
	return id, nil
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}
