package models

type UserActivityAttempt struct {
	ModelStruct
	UserId        uint   `json:"user_id"`
	ActivityType  string `json:"activiy_type"`
	Attempts      int8
	MaxAttempts   int8
	PenaltyAction *string `json:"penalty_action"`
	User          User    `gorm:"foreignKey:UserId"`
}
