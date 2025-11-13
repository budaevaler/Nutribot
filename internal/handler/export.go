package handler

import (
	"fmt"
	"os"
	"strconv"
	"time"

	tb "gopkg.in/telebot.v3"
	"gorm.io/gorm"

	"nutribot/internal/util"
)

func registerExport(b *tb.Bot, db *gorm.DB) {
	b.Handle("/export", func(c tb.Context) error {
		adminID, _ := strconv.ParseInt(os.Getenv("NUTRITIONIST_ID"), 10, 64)
		if c.Sender().ID != adminID {
			return c.Send("Нет доступа ❌")
		}

		_ = os.MkdirAll("data/export", 0755)
		path := fmt.Sprintf("data/export/export_%d.csv", time.Now().Unix())

		if err := util.ExportAllToCSV(db, path); err != nil {
			return c.Send("Ошибка экспорта: " + err.Error())
		}

		file := &tb.Document{File: tb.FromDisk(path), Caption: "Экспорт данных 📊"}
		return c.Send(file)
	})
}
