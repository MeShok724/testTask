package model

import (
	"time"
)

type Subscription struct {
	Id          uint       `json:"id" gorm:"primaryKey;autoIncrement"`
	ServiceName string     `json:"service_name" gorm:"type:varchar(100);not null"`
	Price       int        `json:"price" gorm:"not null"`
	UserId      string     `json:"user_id" gorm:"type:uuid;not null"`
	StartDate   time.Time  `json:"start_date" gorm:"not null"`
	EndDate     *time.Time `json:"end_date,omitempty"`
}