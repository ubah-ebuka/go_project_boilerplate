package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/http/controllers"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/http/middlewares"
)

const (
	WebApiRegisterRoute            = "/register"
	WebApiLoginRoute               = "/login"
	WebApiLogoutRoute              = "/logout"
	WebApiUserRoute                = "/user"
	WebApiPasswordReset            = "/reset"
	WebApiPasswordConfirmReset     = "/verify"
	WebApiSendEmailVerificationOtp = "/send-verification"
	WebApiConfirmEmailVerification = "/verify"
	WebApiSendPhoneVerificationOtp = "/send-verification"
	WebApiConfirmPhoneVerification = "/verify"
	WebApiChangePassword           = "/password/change"
)

func WebApi(router *gin.Engine) {
	webApi := router.Group("/web-api/v1")
	{
		webApiAuth := webApi.Group("/auth")
		{
			webApiAuth.POST(WebApiRegisterRoute, controllers.RegisterUser)
			webApiAuth.POST(WebApiLoginRoute, controllers.LoginUser)

			webApiAuthProtected := webApiAuth.Group("")
			webApiAuthProtected.Use(middlewares.Auth, middlewares.CustomerAuth)
			{
				webApiAuthProtected.GET(WebApiLogoutRoute, controllers.LogoutUser)

				webApiEmailAndPhoneProtected := webApiAuthProtected.Group("")
				webApiAuthProtected.Use(middlewares.EmailVerificationGuard, middlewares.PhoneVerificationGuard)
				{
					webApiEmailAndPhoneProtected.GET(WebApiUserRoute, controllers.User)
				}
			}
		}

		webApiPassword := webApi.Group("/password")
		{
			webApiPassword.POST(WebApiPasswordReset, controllers.PasswordReset)
			webApiPassword.POST(WebApiPasswordConfirmReset, controllers.PasswordConfirmReset)
		}

		webApiEmailAndPhoneAuthProtected := webApi.Group("")
		webApiEmailAndPhoneAuthProtected.Use(middlewares.Auth, middlewares.CustomerAuth)
		{
			webApiEmail := webApiEmailAndPhoneAuthProtected.Group("/email")
			{
				webApiEmail.POST(WebApiSendEmailVerificationOtp, controllers.SendEmailVerificationOtp)
				webApiEmail.POST(WebApiConfirmEmailVerification, controllers.ConfirmEmailVerification)
			}

			webApiPhone := webApiEmailAndPhoneAuthProtected.Group("/phone")
			{
				webApiPhone.POST(WebApiSendPhoneVerificationOtp, controllers.SendPhoneNumberOtp)
				webApiPhone.POST(WebApiConfirmPhoneVerification, controllers.ConfirmPhoneVerification)
			}
		}

		webApiProtected := webApi.Group("")
		webApiProtected.Use(middlewares.Auth, middlewares.CustomerAuth, middlewares.EmailVerificationGuard, middlewares.PhoneVerificationGuard)
		{
			webApiProtected.POST(WebApiChangePassword, controllers.ChangePassword)
		}
	}
}
