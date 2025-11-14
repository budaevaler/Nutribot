package handler

import (
	"fmt"
	"os"
	"strconv"
	"time"

	tb "gopkg.in/telebot.v3"
	"gorm.io/gorm"

	"nutribot/internal/model"
	"nutribot/internal/util"
)

func registerExport(b *tb.Bot, db *gorm.DB) {
	b.Handle("/export", func(c tb.Context) error {
		adminID, _ := strconv.ParseInt(os.Getenv("NUTRITIONIST_ID"), 10, 64)
		if c.Sender().ID != adminID {
			return c.Send("Нет доступа ❌")
		}

		var clients []model.Client
		db.Find(&clients)

		menu := &tb.ReplyMarkup{}

		var rows []tb.Row

		for _, cl := range clients {
			btnInfo := menu.Data(cl.Name, strconv.FormatUint(uint64(cl.ID), 10))

			r := menu.Row(btnInfo)
			rows = append(rows, r)

			b.Handle(&btnInfo, func(c tb.Context) error {
				_ = os.MkdirAll("data/export", 0755)
				path := fmt.Sprintf("data/export/export_%d.csv", time.Now().Unix())

				if err := util.ExportAllToCSV(db, cl.ID, path); err != nil {
					return c.Send("Ошибка экспорта: " + err.Error())
				}

				file := &tb.Document{File: tb.FromDisk(path), Caption: "Экспорт данных 📊"}
				return c.Send(file)
			})
		}

		menu.Inline(rows...)

		return c.Send("Выбери клиента", menu)
	})
}
