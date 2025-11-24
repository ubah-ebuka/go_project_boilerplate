package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/enums"
)

type ApiResponseStatusType string

const (
	SuccessfulApiResponseType ApiResponseStatusType = "success"
	FailedApiResponseType     ApiResponseStatusType = "failed"
	ErrorApiResponseType      ApiResponseStatusType = "error"
)

type ApiResponseStruct struct {
	Status       ApiResponseStatusType
	ResponseCode enums.ResponseCode `json:"response_code"`
	Message      string
	Data         interface{}
	Errors       interface{}
}

func SuccessResponse(c *gin.Context, data interface{}, message string, statusCode int) {

	if statusCode == 0 {
		statusCode = http.StatusOK
	}

	if message == "" {
		message = "Request was successful"
	}

	c.JSON(statusCode, ApiResponseStruct{
		Status:       SuccessfulApiResponseType,
		ResponseCode: enums.SUCCESS,
		Message:      message,
		Data:         data,
		Errors:       nil,
	})
}

func FailedResponse(c *gin.Context, message string, statusCode int, responseCode enums.ResponseCode, errors interface{}) {

	if statusCode == 0 {
		statusCode = http.StatusBadRequest
	}

	if message == "" {
		message = "Request failed"
	}

	c.JSON(statusCode, ApiResponseStruct{
		Status:       FailedApiResponseType,
		ResponseCode: responseCode,
		Message:      message,
		Data:         nil,
		Errors:       errors,
	})
}

func ErrorResponse(c *gin.Context, message string, statusCode int, responseCode enums.ResponseCode) {

	if statusCode == 0 {
		statusCode = http.StatusInternalServerError
	}

	if message == "" {
		message = "Unknown error"
	}

	c.JSON(statusCode, ApiResponseStruct{
		Status:       ErrorApiResponseType,
		ResponseCode: responseCode,
		Message:      message,
		Data:         nil,
		Errors:       nil,
	})
}
