package customer_request

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/ubah-ebuka/go_project_boilerplate/config"
	customer_dto "github.com/ubah-ebuka/go_project_boilerplate/internal/dtos/customer"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/enums"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/models"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/utils"
	"gorm.io/gorm"
)

type UserRegistrationRequest struct {
	request          customer_dto.UserRegistration
	validationStatus bool
}

func (urr *UserRegistrationRequest) IsValid() bool {
	return urr.validationStatus
}

func (urr *UserRegistrationRequest) GetRequestBody() customer_dto.UserRegistration {
	return urr.request
}

func (urr *UserRegistrationRequest) Validate(c *gin.Context) {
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

	if err := config.DB.Where("email=? AND type=customer", urr.request.Email).First(&user).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			utils.FailedResponse(c, "Error looking up email on registration", 0, enums.REQUEST_ERROR, nil)
			return
		}
	} else {
		utils.FailedResponse(c, "Email address already taken", 0, enums.REQUEST_ERROR, nil)
		return
	}

	if err := config.DB.Where("phone=? AND type=customer", urr.request.Phone).First(&user).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			utils.FailedResponse(c, "Error looking up phone on registration", 0, enums.REQUEST_ERROR, nil)
			return
		}
	} else {
		utils.FailedResponse(c, "Phone number already taken", 0, enums.REQUEST_ERROR, nil)
		return
	}

	urr.validationStatus = true
}
