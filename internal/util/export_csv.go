package util

import (
	"encoding/csv"
	"os"
	"strconv"

	"gorm.io/gorm"

	"nutribot/internal/model"
)

func ExportAllToCSV(db *gorm.DB, clientId uint, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	w := csv.NewWriter(file)
	defer w.Flush()

	w.Write([]string{"Type", "ClientID", "Question/Type", "Answer/Content", "CreatedAt"})

	var answers []model.SurveyAnswer
	db.Where(&model.SurveyAnswer{ClientID: clientId}).Find(&answers)
	for _, a := range answers {
		_ = w.Write([]string{
			"survey",
			strconv.Itoa(int(a.ClientID)),
			a.Question,
			a.Answer,
			a.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	var diary []model.DiaryEntry
	db.Where(&model.DiaryEntry{ClientID: clientId}).Find(&diary)
	for _, d := range diary {
		_ = w.Write([]string{
			"diary",
			strconv.Itoa(int(d.ClientID)),
			d.Type,
			d.Content,
			d.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	return nil
}
