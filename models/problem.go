package models

import (
	"time"

	"gorm.io/gorm"
)

type Problem struct {
	ID              uint64             `gorm:"primaryKey;autoIncrement" json:"id"`
	ProblemCategory []*ProblemCategory `gorm:"foreignKey:problem_id;references:id" json:"problem_category"` //foreignKey: in subtable; references: primary key in the main table
	TestCase        []*TestCase        `gorm:"foreignKey:problem_id;references:id" json:"test_case"`
	Title           string             `gorm:"column:title" json:"title"`
	Content         string             `gorm:"column:content;type:text;" json:"content"`
	SubmitNum       int                `gorm:"column:submit_num" json:"submit_num"`
	PassNum         int                `gorm:"column:pass_num" json:"pass_mem"`
	MaxRuntime      int                `gorm:"column:max_runtime" json:"max_runtime"`
	MaxMem          int                `gorm:"column:max_mem" json:"max_mem"`
	CreateAt        *time.Time         `gorm:"column:create_at" json:"create_at"` // *time.Time can be null
	UpdateAt        *time.Time         `gorm:"column:update_at" json:"update_at"`
	DeleteAt        gorm.DeletedAt     `gorm:"column:delete_at" json:"delete_at"`
}

func (table *Problem) TableName() string {
	return "problem"
}

func GetProblemList(page int, size int, category_id int, keyword string) ([]Problem, int64, error) {
	problemList := make([]Problem, 0)
	var problemNum int64
	tx := DB.Model(new(Problem)).Preload("ProblemCategory").Preload("ProblemCategory.Category").
		Where("title like ? OR content like ?", "%"+keyword+"%", "%"+keyword+"%")

	if category_id != 0 {
		tx = tx.Joins("JOIN problem_category ON problem_category.problem_id=problem.id").Where("problem_category.category_id = ?", category_id)
	}

	err := tx.Count(&problemNum).Error
	if err != nil {
		return nil, -1, err
	}
	err = tx.Limit(size).Offset((page - 1) * size).Find(&problemList).Error

	return problemList, problemNum, err
}

func GetProblemById(id uint64) (Problem, error) {
	var problem Problem
	err := DB.Model(new(Problem)).Preload("ProblemCategory").Preload("ProblemCategory.Category").
		Where("id=?", id).First(&problem).Error
	return problem, err
}

func GetProblemTestById(id string) (Problem, error) {
	var problem Problem
	err := DB.Model(new(Problem)).Preload("TestCase").Where("id=?", id).First(&problem).Error
	return problem, err
}
