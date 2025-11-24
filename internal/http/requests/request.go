package requests

type RequestInterface interface {
	IsValid() bool
	GetRequestBody() any
	Validate()
}
