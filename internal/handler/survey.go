package handler

import (
	"encoding/json"
	"os"

	tb "gopkg.in/telebot.v3"
	"gorm.io/gorm"

	"nutribot/internal/model"
)

var (
	questions []string
	userState = make(map[int64]int)
)

func registerSurvey(b *tb.Bot, db *gorm.DB) {
	data, err := os.ReadFile("data/questions.json")
	if err == nil {
		_ = json.Unmarshal(data, &questions)
	}
	if len(questions) == 0 {
		questions = []string{"Как вы себя чувствуете утром?"}
	}

	b.Handle("/survey", func(c tb.Context) error {
		userState[c.Sender().ID] = 0
		return c.Send(questions[0])
	})

	b.Handle(tb.OnText, func(c tb.Context) error {
		var client model.Client
		db.First(&client, "telegram_id = ?", c.Sender().ID)
		if client.ID == 0 {
			return c.Send("Сначала отправь /start")
		}

		if qIndex, ok := userState[c.Sender().ID]; ok {
			// Режим опроса
			db.Create(&model.SurveyAnswer{
				ClientID: client.ID,
				Question: questions[qIndex],
				Answer:   c.Text(),
			})

			qIndex++
			if qIndex < len(questions) {
				userState[c.Sender().ID] = qIndex
				return c.Send(questions[qIndex])
			}

			delete(userState, c.Sender().ID)
			return c.Send("Спасибо за ответы! 🎉 Теперь можешь отправлять фото или текст — я добавлю их в твой дневник питания.")
		}

		db.Create(&model.DiaryEntry{
			ClientID: client.ID,
			Type:     "text",
			Content:  c.Text(),
		})
		return c.Send("Запись добавлена 🥗")
	})
}
