package enums

type ResponseCode int

const (
	EMAIL_NOT_VERIFIED  ResponseCode = 4001
	PHONE_NOT_VERIFIED  ResponseCode = 4002
	TWOFA_NOT_SETUP     ResponseCode = 4003
	VALIDATION_ERROR    ResponseCode = 4222
	NOT_AUTHENTICATED   ResponseCode = 4010
	NOT_AUTHORIZED      ResponseCode = 4030
	RESOURCE_NOT_FOUND  ResponseCode = 4040
	REQUEST_ERROR       ResponseCode = 4000
	SERVER_ERROR        ResponseCode = 4001
	SUCCESS             ResponseCode = 2000
	CSRF_TOKEN_MISMATCH ResponseCode = 4190
)
