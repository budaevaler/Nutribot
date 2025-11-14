package handler

import (
	tb "gopkg.in/telebot.v3"
	"gorm.io/gorm"

	"nutribot/internal/model"
)

func RegisterHandlers(b *tb.Bot, db *gorm.DB) {
	registerStart(b, db)
	registerSurvey(b, db)
	registerDiary(b, db)
	registerExport(b, db)
}

func registerStart(b *tb.Bot, db *gorm.DB) {
	b.Handle("/start", func(c tb.Context) error {
		var client model.Client
		db.FirstOrCreate(&client, model.Client{
			TelegramID: c.Sender().ID,
			Name:       c.Sender().FirstName,
		})

		return c.Send("Привет! 👋 Я помогу тебе пройти опрос и вести дневник питания.\nОтправь /survey, чтобы начать опрос.")
	})
}
