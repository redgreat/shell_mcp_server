package utils

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Response 管理后台 REST API 统一响应结构。
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// PageData 统一分页数据结构。
type PageData struct {
	Data     interface{} `json:"data"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      http.StatusOK,
		Message:   "success",
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      http.StatusOK,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

func Error(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

func ErrorWithHTTPStatus(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Response{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

func BadRequest(c *gin.Context, message string) {
	ErrorWithHTTPStatus(c, http.StatusBadRequest, http.StatusBadRequest, message)
}

func Unauthorized(c *gin.Context, message string) {
	ErrorWithHTTPStatus(c, http.StatusUnauthorized, http.StatusUnauthorized, message)
}

func Forbidden(c *gin.Context, message string) {
	ErrorWithHTTPStatus(c, http.StatusForbidden, http.StatusForbidden, message)
}

func NotFound(c *gin.Context, message string) {
	ErrorWithHTTPStatus(c, http.StatusNotFound, http.StatusNotFound, message)
}

func InternalServerError(c *gin.Context, message string) {
	ErrorWithHTTPStatus(c, http.StatusInternalServerError, http.StatusInternalServerError, message)
}
