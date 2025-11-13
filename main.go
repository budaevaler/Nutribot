package main

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	tb "gopkg.in/telebot.v3"

	"nutribot/internal/db"
	"nutribot/internal/handler"
)

func main() {
	_ = godotenv.Load()

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "data/nutribot.db"
	}

	database := db.InitDB(dbPath)

	bot, err := tb.NewBot(tb.Settings{
		Token:  os.Getenv("TELEGRAM_TOKEN"),
		Poller: &tb.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		log.Fatal(err)
	}

	handler.RegisterHandlers(bot, database)

	log.Println("🤖 NutriBot запущен...")
	bot.Start()
}
