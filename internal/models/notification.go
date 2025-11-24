package models

import "time"

type Notification struct {
	ModelStruct
	UserId    *uint `json:"user_id"`
	Recipient string
	Type      string
	Status    string
	Data      *string
	ReadAt    *time.Time `json:"read_at"`
	User      *User
}
