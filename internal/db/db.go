package db

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"nutribot/internal/model"
)

func InitDB(path string) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	err = db.AutoMigrate(&model.Client{}, &model.SurveyAnswer{}, &model.DiaryEntry{})
	if err != nil {
		log.Fatal("Ошибка миграции БД:", err)
	}

	return db
}
