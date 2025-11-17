package api

import "github.com/gin-gonic/gin"

type Response struct {
	StatusCode int    `json:"statusCode"`
	Data       any    `json:"data"`
	Error      string `json:"error"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(
		status, Response{
			StatusCode: status,
			Data:       data,
			Error:      "",
		},
	)
}

func Error(c *gin.Context, status int, msg string) {
	c.JSON(status, Response{
		StatusCode: status,
		Data:       gin.H{},
		Error:      msg,
	})
}
