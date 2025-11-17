package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"user-svc/internal/domain"
	"user-svc/internal/http/api"
	"user-svc/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(a *service.AuthService) *AuthHandler {
	return &AuthHandler{
		auth: a,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var in service.RegisterDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		api.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	in.Role = domain.RoleUser
	u, tok, err := h.auth.Register(c.Request.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBadPassword):
			api.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrEmailTaken):
			api.Error(c, http.StatusConflict, err.Error())
		default:
			api.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	resp := gin.H{
		"user": gin.H{
			"id":         u.ID,
			"email":      u.Email,
			"full_name":  u.FullName,
			"created_at": u.CreatedAt,
			"role":       u.Role,
		},
		"token": tok,
	}
	api.Success(c, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var in service.LoginDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		api.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	u, tok, err := h.auth.Login(c.Request.Context(), in)
	if err != nil {
		if errors.Is(err, service.ErrBadCreds) {
			api.Error(c, http.StatusUnauthorized, "invalid email or password")
		} else {
			api.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	maxAge := int(time.Until(tok.RefreshTokenExpiry).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	c.SetCookie(
		"refresh_toke",
		tok.RefreshToken,
		maxAge,
		"/api/v1/auth",
		"",
		false,
		true,
	)
	resp := gin.H{
		"user": gin.H{
			"id":         u.ID,
			"email":      u.Email,
			"full_name":  u.FullName,
			"role":       u.Role,
			"created_at": u.CreatedAt,
		},
		"access_token":      tok.AccessToken,
		"access_expires_at": tok.AccessTokenExpiry,
	}
	api.Success(c, http.StatusOK, resp)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		api.Error(c, http.StatusUnauthorized, "missing refresh token")
		return
	}
	u, tok, err := h.auth.Refresh(c.Request.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			api.Error(c, http.StatusUnauthorized, "invalid refresh token")
		} else {
			api.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	maxAge := int(time.Until(tok.RefreshTokenExpiry).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	c.SetCookie(
		"refresh_token",
		tok.RefreshToken,
		maxAge,
		"/api/v1/auth",
		"",
		false,
		true,
	)
	resp := gin.H{
		"user": gin.H{
			"id":         u.ID,
			"email":      u.Email,
			"full_name":  u.FullName,
			"created_at": u.CreatedAt,
			"role":       u.Role,
		},
		"access_token":      tok.AccessToken,
		"access_expires_at": tok.AccessTokenExpiry,
	}
	api.Success(c, http.StatusOK, resp)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	hdr := c.GetHeader("Authorization")
	if !strings.HasPrefix(hdr, "Bearer ") {
		api.Error(c, http.StatusUnauthorized, "missing bearer token")
		return
	}
	accessToken := strings.TrimPrefix(hdr, "Bearer ")
	if err := h.auth.Logout(c.Request.Context(), accessToken); err != nil {
		api.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}
	c.SetCookie(
		"refresh_token",
		"",
		0,
		"api.v1/auth",
		"",
		false,
		true,
	)
	api.Success(c, http.StatusOK, gin.H{
		"message": "logged out",
	})
}

func (h *AuthHandler) AdminCreateUser(c *gin.Context) {
	var in service.RegisterDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		api.Error(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if in.Role != domain.RoleAdmin && in.Role != domain.RoleUser {
		in.Role = domain.RoleUser
	}
	user, err := h.auth.AdminCreateUser(c.Request.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBadPassword):
			api.Error(c, http.StatusBadRequest, err.Error())
		case errors.Is(err, service.ErrEmailTaken), errors.Is(err, service.ErrUserTaken):
			api.Error(c, http.StatusConflict, err.Error())
		default:
			api.Error(c, http.StatusInternalServerError, "internal server error")
		}
		return
	}
	api.Success(c, http.StatusCreated, user)
}
