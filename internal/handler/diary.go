package handler

import (
	tb "gopkg.in/telebot.v3"
	"gorm.io/gorm"

	"nutribot/internal/model"
)

func registerDiary(b *tb.Bot, db *gorm.DB) {
	b.Handle(tb.OnPhoto, func(c tb.Context) error {
		var client model.Client
		db.First(&client, "telegram_id = ?", c.Sender().ID)
		if client.ID == 0 {
			return c.Send("Сначала отправь /start")
		}

		fileID := c.Message().Photo.FileID
		db.Create(&model.DiaryEntry{
			ClientID: client.ID,
			Type:     "photo",
			Content:  fileID,
		})
		return c.Send("Фото добавлено в дневник 📷")
	})
}
