package models

import (
	"time"

	"gorm.io/gorm"
	"oj.com/dto"
)

type TestCase struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ProblemID uint64         `gorm:"column:problem_id" json:"problem_id"`
	Input     string         `gorm:"column:input;type:text;" json:"input"`
	Output    string         `gorm:"column:output;type:text;" json:"output"`
	CreateAt  *time.Time     `gorm:"column:create_at" json:"create_at"` // *time.Time can be null
	UpdateAt  *time.Time     `gorm:"column:update_at" json:"update_at"`
	DeleteAt  gorm.DeletedAt `gorm:"column:delete_at" json:"delete_at"`
}

func (table *TestCase) TableName() string {
	return "test_case"
}

func GetTestcaseList(page int, size int, problemID uint64) ([]TestCase, int64, error) {
	testcaseList := make([]TestCase, 0)
	var testcaseNum int64
	tx := DB.Model(new(TestCase)).Where("problem_id = ?", problemID)
	err := tx.Count(&testcaseNum).Error
	if err != nil {
		return nil, -1, err
	}
	err = tx.Find(&testcaseList).Error
	if err != nil {
		return nil, -1, err
	}
	return testcaseList, testcaseNum, nil

}

func CreateTestCase(params dto.CreateTestcaseDTO) (TestCase, error) {
	testcase := TestCase{
		ProblemID: params.ProblemID,
		Input:     params.Input,
		Output:    params.Output,
	}
	err := DB.Model(new(TestCase)).Create(&testcase).Error
	return testcase, err
}

func UpdateTestCase(id uint64, params dto.UpdateTestcaseDTO) error {
	testcase := TestCase{
		ID:     id,
		Input:  params.Input,
		Output: params.Output,
	}
	err := DB.Model(new(TestCase)).Where("id=?", id).Save(&testcase).Error
	return err
}

func DelTestCase(id uint64) error {
	return DB.Where("id=?", id).Delete(new(TestCase)).Error
}

func GetTestCaseById(id uint64) (TestCase, error) {
	var testcase TestCase
	err := DB.Where("id=?", id).First(&testcase).Error
	return testcase, err
}
