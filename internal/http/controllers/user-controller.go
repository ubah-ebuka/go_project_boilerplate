package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ubah-ebuka/go_project_boilerplate/config"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/enums"
	customer_request "github.com/ubah-ebuka/go_project_boilerplate/internal/http/requests/customer"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/models"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/services"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/utils"
)

func RegisterUser(c *gin.Context) {
	var userRegistrationRequest customer_request.UserRegistrationRequest
	userRegistrationRequest.Validate(c)

	if !userRegistrationRequest.IsValid() {
		return
	}

	payload := userRegistrationRequest.GetRequestBody()
	payload.Type = enums.CUSTOMER
	payload.CurrencyCode = enums.NGN
	payload.Status = "active"

	err := services.CreateUser(payload)

	if err != nil {
		utils.FailedResponse(c, "Failed to create account", 0, enums.REQUEST_ERROR, nil)
		return
	}

	var user models.User

	if err := config.DB.Where("email=? AND type=customer", payload.Email).Preload("Roles").First(&user).Error; err != nil {
		utils.FailedResponse(c, "Failed to retrieve account", 0, enums.REQUEST_ERROR, nil)
		return
	}

	tokenString, err := utils.GenerateJwtToken(strconv.Itoa(int(user.Id)))

	if err != nil {
		utils.FailedResponse(c, "Failed to generate auth token", 0, enums.REQUEST_ERROR, nil)
		return
	}

	expirationTime := time.Now().Add(config.Env.JwtExpiration * time.Hour)
	c.SetCookie(
		"customer-token",
		tokenString,
		int(expirationTime.Unix()-time.Now().Unix()),
		"/",
		config.Env.AppDomain,
		(config.Env.AppMode != "local" && config.Env.AppMode != "staging"),
		true,
	)
	c.SetSameSite(http.SameSiteNoneMode)
	c.Set("auth_user", user)

	User(c)
}

func LoginUser(c *gin.Context) {}

func LogoutUser(c *gin.Context) {}

func User(c *gin.Context) {
	user := c.MustGet("auth_user").(models.User)
	user.AttachPermissions()

	utils.SuccessResponse(c, user, "", 0)
}

func PasswordReset(c *gin.Context) {}

func PasswordConfirmReset(c *gin.Context) {}

func SendEmailVerificationOtp(c *gin.Context) {}

func ConfirmEmailVerification(c *gin.Context) {}

func SendPhoneNumberOtp(c *gin.Context) {}

func ConfirmPhoneVerification(c *gin.Context) {}

func ChangePassword(c *gin.Context) {}
