package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// SuccessResponse 成功响应体：code=0 时 data 为有效载荷
type SuccessResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// ErrorResponse 错误响应体：code!=0 时不应解析 data
type ErrorResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// Success 200 + 业务成功
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, SuccessResponse{
		Code: CodeSuccess,
		Msg:  GetMessage(CodeSuccess),
		Data: data,
	})
}

// SuccessWithMessage 200 + 自定义成功消息
func SuccessWithMessage(c *gin.Context, msg string, data interface{}) {
	c.JSON(http.StatusOK, SuccessResponse{
		Code: CodeSuccess,
		Msg:  msg,
		Data: data,
	})
}

// Created 201 + 创建成功
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, SuccessResponse{
		Code: CodeSuccess,
		Msg:  GetMessage(CodeSuccess),
		Data: data,
	})
}

// NoContent 200 + 无 data 返回
func NoContent(c *gin.Context) {
	c.JSON(http.StatusOK, SuccessResponse{
		Code: CodeSuccess,
		Msg:  GetMessage(CodeSuccess),
	})
}

// Error 指定 HTTP 状态码 + 自定义错误消息
func Error(c *gin.Context, httpStatus int, code int, msg string) {
	c.JSON(httpStatus, ErrorResponse{
		Code: code,
		Msg:  msg,
	})
}

// ErrorWithCode 使用预定义业务状态码 + 默认消息返回错误
func ErrorWithCode(c *gin.Context, httpStatus int, code int) {
	c.JSON(httpStatus, ErrorResponse{
		Code: code,
		Msg:  GetMessage(code),
	})
}
