package db

import (
	sqlite "github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"nutribot/internal/model"
)

func InitDB(path string) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		panic("Ошибка подключения к БД: " + err.Error())
	}

	if err := db.AutoMigrate(&model.Client{}, &model.SurveyAnswer{}, &model.DiaryEntry{}); err != nil {
		panic("Ошибка миграции БД: " + err.Error())
	}

	return db
}
