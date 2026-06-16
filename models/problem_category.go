package models

import (
	"time"

	"gorm.io/gorm"
)

type ProblemCategory struct {
	ID         uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ProblemID  uint64         `gorm:"column:problem_id" json:"problem_id"`
	CategoryID uint64         `gorm:"column:category_id" json:"category_id"`
	Category   *Category      `gorm:"foreignKey:id;references:category_id" json:"category"`
	CreateAt   *time.Time     `gorm:"column:create_at" json:"create_at"` // *time.Time can be null
	UpdateAt   *time.Time     `gorm:"column:update_at" json:"update_at"`
	DeleteAt   gorm.DeletedAt `gorm:"column:delete_at" json:"delete_at"`
}

func (table *ProblemCategory) TableName() string {
	return "problem_category"
}
