package models

import (
	"time"

	"gorm.io/gorm"
)

type Submit struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint64         `gorm:"column:user_id" json:"user_id"`
	User      *User          `gorm:"foreignKey:id;references:user_id" json:"user"`
	ProblemID uint64         `gorm:"column:problem_id" json:"problem_id"`
	Problem   *Problem       `gorm:"foreignKey:id;references:problem_id" json:"problem"`
	Path      string         `gorm:"column:path;type:varchar(255);" json:"path"`
	Status    int            `gorm:"column:status;type:tinyint(1);" json:"status"`
	Runtime   int            `gorm:"column:runtime" json:"runtime"`
	Mem       int            `gorm:"column:mem" json:"mem"`
	CreateAt  *time.Time     `gorm:"column:create_at" json:"create_at"` // *time.Time can be null
	UpdateAt  *time.Time     `gorm:"column:update_at" json:"update_at"`
	DeleteAt  gorm.DeletedAt `gorm:"column:delete_at" json:"delete_at"`
}

func (table *Submit) TableName() string {
	return "submit"
}

func GetSubmitsByUser(page int, size int, user_id int, problem_id int, status int) ([]Submit, error) {
	submit_list := make([]Submit, 0)
	tx := DB.Model(new(Submit)).Preload("User").Preload("Problem", func(db *gorm.DB) *gorm.DB {
		return db.Omit("content")
	})
	if user_id != 0 {
		tx.Where("user_id =?", user_id)
	}
	if problem_id != 0 {
		tx.Where("problem_id =?", problem_id)
	}
	if status != 0 {
		tx.Where("status =?", status)
	}
	err := tx.Limit(size).Offset((page - 1) * size).Find(&submit_list).Error
	return submit_list, err
}
