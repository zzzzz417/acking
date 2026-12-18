package httpx

import "github.com/gin-gonic/gin"

// ResponseJson builds the code, msg, and data fields of an HTTP response envelope.
// data may be nil. The caller remains responsible for writing the HTTP status and body.
func ResponseJson(code int, msg string, data any) gin.H {
	return gin.H{
		"code": code,
		"msg":  msg,
		"data": data,
	}
}
