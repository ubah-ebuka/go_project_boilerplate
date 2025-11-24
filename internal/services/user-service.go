package services

import (
	"strings"

	"github.com/ubah-ebuka/go_project_boilerplate/config"
	customer_dto "github.com/ubah-ebuka/go_project_boilerplate/internal/dtos/customer"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/enums"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/models"
	"github.com/ubah-ebuka/go_project_boilerplate/internal/utils"
	"gorm.io/gorm"
)

func CreateUser(userRegistrationDto customer_dto.UserRegistration) error {
	hashedPassword, err := utils.HashPassword(userRegistrationDto.Password)

	if err != nil {
		return err
	}

	user := models.User{
		FirstName:    strings.ToLower(userRegistrationDto.FirstName),
		LastName:     strings.ToLower(userRegistrationDto.LastName),
		Email:        userRegistrationDto.Email,
		Phone:        userRegistrationDto.Phone,
		Type:         userRegistrationDto.Type,
		CurrencyCode: userRegistrationDto.CurrencyCode,
		Password:     hashedPassword,
	}

	dbErr := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			config.Log.Error("Failed to create user using UserStruct", user)
			return err
		}

		var role models.Role

		if userRegistrationDto.Type == "admin" {
			if err := tx.Where("identifier=? AND type=?", enums.ADMIN_ROLE, userRegistrationDto.Type).First(&role).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Where("identifier=? AND type=?", enums.CUSTOMER_ROLE, userRegistrationDto.Type).First(&role).Error; err != nil {
				return err
			}
		}

		userRole := models.UserRole{
			UserId: user.Id,
			RoleId: role.Id,
		}

		if err := tx.Create(&userRole).Error; err != nil {
			config.Log.Error("Failed to create user using UserRoleStruct", userRole)
			return err
		}

		return nil
	})

	return dbErr
}
