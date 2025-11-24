package customer_request

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/ubah-ebuka/go_project_boilerplate/config"
	customer_dto "github.com/ubah-ebuka/go_project_boilerplate/internal/dtos/customer"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/enums"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/models"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/utils"
)

type UserLoginRequest struct {
	request          customer_dto.UserLogin
	validationStatus bool
}

func (urr *UserLoginRequest) IsValid() bool {
	return urr.validationStatus
}

func (urr *UserLoginRequest) GetRequestBody() customer_dto.UserLogin {
	return urr.request
}

func (urr *UserLoginRequest) Validate(c *gin.Context) {
	urr.validationStatus = false

	if err := c.ShouldBind(&urr.request); err != nil {
		if ve, ok := err.(validator.ValidationErrors); ok {
			fe := utils.FormatValidationErrors(ve)
			utils.FailedResponse(c, "", 0, enums.REQUEST_ERROR, fe)
			return
		}

		utils.FailedResponse(c, "Invalid request format", 0, enums.REQUEST_ERROR, nil)
		return
	}

	var user models.User

	if err := config.DB.Where("email=? AND type=customer AND status=active", urr.request.Email).First(&user).Error; err != nil {
		utils.FailedResponse(c, "This email address does not exist or is not active", 0, enums.REQUEST_ERROR, nil)
		return
	}

	urr.validationStatus = true
}
