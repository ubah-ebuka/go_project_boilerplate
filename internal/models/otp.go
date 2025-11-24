package models

import (
	"time"

	"github.com/ubah-ebuka/go_project_boilerplate/internal/enums"
)

type Otp struct {
	ModelStruct
	UserId     uint `json:"user_id"`
	Recipient  string
	Channel    string
	ActionType enums.OtpActionType `json:"action_type"`
	Token      string              `json:"-"`
	Attempts   int8
	IsRead     bool       `json:"is_read"`
	ExpiresAt  *time.Time `json:"expires_at"`
	User       User
}
