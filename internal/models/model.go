package models

import "time"

type ModelStruct struct {
	Id        uint
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
