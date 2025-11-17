package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"
	"user-svc/internal/domain"
	"user-svc/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const CtxKeyReqID = "req_id"

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.New().String()
		c.Set(CtxKeyReqID, id)
		c.Writer.Header().Set("X-Request-ID", id)
		c.Next()
	}
}

func Logger(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		fmt.Printf("%s %s %d\n", method, path, status)
		reqID, _ := c.Get(CtxKeyReqID)
		l.Info("http_request",
			"method", c.Request.Method,
			"path", c.FullPath(),
			"status", status,
			"duration_ms", latency.Milliseconds(),
			"request_id", reqID,
			"ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
		)
	}
}

func Recover(fileLogger *slog.Logger, errRepo repository.ApiErrorLogRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				reqIDVal, _ := c.Get(CtxKeyReqID)
				reqID, _ := reqIDVal.(string)
				stack := string(debug.Stack())
				fileLogger.Error("panic",
					"err", rec,
					"stack", string(debug.Stack()),
					"request_id", reqID,
				)
				_ = errRepo.Create(c.Request.Context(), domain.ApiErrorLog{
					Route:      c.FullPath(),
					Method:     c.Request.Method,
					StatusCode: http.StatusInternalServerError,
					Message:    fmt.Sprintf("%v", rec),
					Stack:      stack,
					RequestID:  reqID,
				})
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			}
		}()
		c.Next()
	}
}
