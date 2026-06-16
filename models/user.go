package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	GithubID  uint64         `gorm:"column:github_id;type:varchar(20)" json:"github_id"`
	GithubURL string         `gorm:"column:github_url;type:varchar(255)" json:"github_url"`
	Isadmin   int            `gorm:"column:is_admin;type:tinyint(1);" json:"is_admin"`
	Name      string         `gorm:"column:name;type:varchar(64);" json:"name"`
	Password  string         `gorm:"column:password;type:varchar(64);" json:"password"`
	Phone     string         `gorm:"column:phone;type:varchar(20);" json:"phone"`
	Email     string         `gorm:"column:email;type:varchar(128);" json:"email"`
	Avatar    string         `gorm:"column:avatar;type:varchar(255);" json:"avatar"`
	SubmitNum int            `gorm:"column:submit_num;" json:"submit_num"`
	PassNum   string         `gorm:"column:pass_num;" json:"pass_num"`
	CreateAt  *time.Time     `gorm:"column:create_at" json:"create_at"` // *time.Time can be null
	UpdateAt  *time.Time     `gorm:"column:update_at" json:"update_at"`
	DeleteAt  gorm.DeletedAt `gorm:"column:delete_at" json:"delete_at"`
}

func (table *User) TableName() string {
	return "user"
}

func GetUserById(id string) (*User, error) {
	var user User
	err := DB.Model(new(User)).Omit("password").Where("id=?", id).First(&user).Error
	if err != nil {
		// cannot find user
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		// other error
		return nil, err
	}
	return &user, nil
}

func CreateUser(user *User) (*User, error) {
	if err := DB.Create(user).Error; err != nil {
		return nil, nil
	}
	return user, nil
}

func GetUserRankList(page int, size int) ([]User, int64, error) {
	user_list := make([]User, 0)
	var count int64
	tx := DB.Model(user_list).Count(&count).Order("pass_num DESC,submit_num ASC")

	err := tx.Limit(size).Offset((page - 1) * size).Find(&user_list).Error
	return user_list, count, err
}
