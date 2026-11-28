package httpx

import "github.com/gin-gonic/gin"

func ResponseJson(code int, msg string, data any) gin.H {
	return gin.H{
		"code": code,
		"msg":  msg,
		"data": data,
	}
}
