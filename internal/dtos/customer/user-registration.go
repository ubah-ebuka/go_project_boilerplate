package customer_dto

import "github.com/ubah-ebuka/go_project_boilerplate/internal/enums"

type UserRegistration struct {
	FirstName    string             `json:"first_name" form:"first_name" binding:"required,max=255"`
	LastName     string             `json:"last_name" form:"last_name" binding:"required,max=255"`
	Email        string             `json:"email" form:"email" binding:"required,email,max=255"`
	Phone        string             `json:"phone" form:"phone" binding:"required,max=255,regexp=^(?:\\+234|234|0)[0-9]{10}$"`
	Password     string             `json:"password" form:"password" binding:"required,min=6,regexp=^(?=.*[a-z])(?=.*[A-Z])(?=.*[\\W_]).+$"`
	Type         enums.UserType     `json:"-" form:"-" binding:"-"`
	Status       string             `json:"-" form:"-" binding:"-"`
	CurrencyCode enums.CurrencyCode `json:"-" form:"-" binding:"-"`
}
