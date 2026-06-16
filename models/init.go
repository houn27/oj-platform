package models

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// export to services, will run when import DB
var DB = Init()

func Init() *gorm.DB {
	dsn := "root:{ur_password}@tcp(127.0.0.1:3306)/db_oj?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}
	return db
}
