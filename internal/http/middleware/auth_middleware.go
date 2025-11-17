package middleware

import (
	"net/http"
	"strings"
	"time"
	"user-svc/internal/config"
	"user-svc/internal/http/api"
	"user-svc/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const CtxKeyUserID = "user_id"
const CtxKeyRole = "role"

func Authz(cfg config.Config, revokedRepo repository.RevokedTokenRepository) gin.HandlerFunc {
	secret := []byte(cfg.Auth.JWTSecret)
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"statusCode": http.StatusUnauthorized,
				"data":       gin.H{},
				"error":      "missing bearer token",
			})
			return
		}
		tok := strings.TrimPrefix(h, "Bearer ")
		t, err := jwt.Parse(tok, func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret, nil
		})
		if err != nil || !t.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"statusCode": http.StatusUnauthorized,
				"data":       gin.H{},
				"error":      "invalid token",
			})
			return
		}
		claims, ok := t.Claims.(jwt.MapClaims)
		if !ok {
			api.Error(c, http.StatusUnauthorized, "invalid token claims")
			c.Abort()
			return
		}
		if typ, ok := claims["typ"].(string); ok && typ != "access" {
			api.Error(c, http.StatusUnauthorized, "invalid token type")
			c.Abort()
			return
		}
		if expfloat, ok := claims["exp"].(float64); ok {
			exp := time.Unix(int64(expfloat), 0)
			if time.Now().After(exp) {
				api.Error(c, http.StatusUnauthorized, "token expired")
				c.Abort()
				return
			}
		}
		if jti, ok := claims["jti"].(string); ok && jti != "" {
			revoked, err := revokedRepo.IsRevoked(c.Request.Context(), jti)
			if err != nil {
				api.Error(c, http.StatusInternalServerError, "internal server error")
				c.Abort()
				return
			}
			if revoked {
				api.Error(c, http.StatusUnauthorized, "token revoked")
				c.Abort()
				return
			}
		}
		if sub, ok := claims["sub"].(string); ok {
			c.Set(CtxKeyUserID, sub)
		}
		if role, ok := claims["role"].(string); ok {
			c.Set(CtxKeyRole, role)
		}

		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		v, ok := ctx.Get(CtxKeyRole)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"statusCode": http.StatusUnauthorized,
				"data":       gin.H{},
				"error":      "unauthorized",
			})
			return
		}
		role, _ := v.(string)
		if role != "admin" {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"statusCode": http.StatusForbidden,
				"data":       gin.H{},
				"error":      "forbidden",
			})
			return
		}
		ctx.Next()
	}
}
