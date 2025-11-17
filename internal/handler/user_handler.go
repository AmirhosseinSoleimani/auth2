package handler

import (
	"net/http"
	"user-svc/internal/domain"
	"user-svc/internal/http/api"
	"user-svc/internal/http/middleware"
	"user-svc/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) Create(c *gin.Context) {
	var in domain.CreateUserDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		api.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	u, err := h.service.Create(c.Request.Context(), in)
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusCreated, u)
}

func (h *UserHandler) Get(c *gin.Context) {
	id := c.Param("id")
	u, err := h.service.Get(c.Request.Context(), id)
	if err == domain.ErrNotFound {
		api.Error(c, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusOK, u)
}

func (h *UserHandler) List(c *gin.Context) {
	users, err := h.service.List(c.Request.Context())
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusOK, users)
}

func (h *UserHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var in domain.UpdateDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		api.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	updated, err := h.service.Update(c.Request.Context(), id, in)
	if err == domain.ErrNotFound {
		api.Error(c, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusOK, updated)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(c.Request.Context(), id); err == domain.ErrNotFound {
		api.Error(c, http.StatusNotFound, "not found")
		return
	} else if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusOK, gin.H{"message": "user deleted"})
}

func (h *UserHandler) Profile(c *gin.Context) {
	v, ok := c.Get(middleware.CtxKeyUserID)
	if !ok {
		api.Error(c, http.StatusInternalServerError, "user id not found in context")
		return
	}
	userId := v.(string)

	user, err := h.service.Get(c.Request.Context(), userId)
	if err == domain.ErrNotFound {
		api.Error(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusOK, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	v, ok := c.Get(middleware.CtxKeyUserID)
	if !ok {
		api.Error(c, http.StatusInternalServerError, "user id not found context")
		return
	}
	userID, _ := v.(string)
	var in domain.UpdateDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		api.Error(c, http.StatusBadRequest, "invalid request bodt")
		return
	}
	user, err := h.service.Update(c.Request.Context(), userID, in)
	if err == domain.ErrNotFound {
		api.Error(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusOK, user)
}

func (h *UserHandler) DeleteProfile(c *gin.Context) {
	v, ok := c.Get(middleware.CtxKeyUserID)
	if !ok {
		api.Error(c, http.StatusInternalServerError, "user id not found in context")
		return
	}
	userId, _ := v.(string)
	err := h.service.Delete(c.Request.Context(), userId)
	if err == domain.ErrNotFound {
		api.Error(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	api.Success(c, http.StatusOK, gin.H{"message": "user deleted"})
}
