package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID       uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	Name     string         `gorm:"column:name" json:"name"`
	ParentID uint64         `gorm:"column:parent_id" json:"parent_id"`
	CreateAt *time.Time     `gorm:"column:create_at" json:"create_at"` // *time.Time can be null
	UpdateAt *time.Time     `gorm:"column:update_at" json:"update_at"`
	DeleteAt gorm.DeletedAt `gorm:"column:delete_at" json:"delete_at"`
}

func (table *Category) TableName() string {
	return "category"
}

func GetCategoryList(page int, size int, keyword string) ([]Category, int64, error) {
	categoryList := make([]Category, 0)
	var categoryNum int64
	tx := DB.Model(new(Category)).Where("name like ? ", "%"+keyword+"%")

	// get category number
	err := tx.Count(&categoryNum).Error
	if err != nil {
		return nil, -1, err
	}

	// get all categories
	err = tx.Limit(size).Offset((page - 1) * size).Find(&categoryList).Error
	return categoryList, categoryNum, err
}

func GetCategoryByName(name string) (*Category, error) {
	var category Category
	if err := DB.Where("name = ?", name).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func CreateCategory(name string, parentID uint64) (*Category, error) {
	newCategory := Category{
		Name:     name,
		ParentID: parentID,
	}
	err := DB.Create(&newCategory).Error
	return &newCategory, err
}
