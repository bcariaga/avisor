package main

import (
	"context"
	"encoding/csv"
	"log"
	"os"
	"time"

	"github.com/bcariaga/avisor/internal/public_works/domain"
	"github.com/bcariaga/avisor/internal/public_works/infrastructure/database/mongo"
	"github.com/cloudresty/go-env"
)

func main() {
	filePath := "./data/public_works.csv"
	publicWorks := parseCSV(filePath)
	updatePublicWorks(publicWorks)
}

func parseCSV(filePath string) []*domain.PublicWorks {
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ';'

	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal("Error reading CSV: ", err)
	}
	publicWorks := make([]*domain.PublicWorks, 0, len(records))
	for idx, row := range records {
		if idx == 0 {
			continue // Skip header row
		}
		//TODO: try/catch for parsing errors and not missing the rest of the data
		parsed := &domain.PublicWorks{
			Name:         row[0],
			Jurisdiction: row[1],
			Contract:     row[3],
			StartDate:    parseDate(row[8]),
			EndDate:      parseDate(row[9]),
			Location: domain.Location{
				Street:       row[12],
				StreetNumber: row[13],
				Lat:          row[14],
				Lon:          row[15],
			},
		}
		publicWorks = append(publicWorks, parsed)
	}
	return publicWorks
}

func updatePublicWorks(publicWorks []*domain.PublicWorks) {
	context, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	env.Load(".env")
	repository := mongo.CreateMongoRepository(
		env.Get("MONGO_CONN", "localhost"),
		env.Get("MONGO_DB_NAME", "avisor"),
		env.Get("MONGO_COLLECTION_NAME", "public_works"),
	)
	publicWorksToInsert := make([]*domain.PublicWorks, 0, len(publicWorks))
	for _, pw := range publicWorks {
		exists, err := repository.ExistsByContract(context, pw.Contract)
		if err != nil {
			log.Fatal("Error checking if public work exists: ", err)
		}
		if exists {
			log.Printf("Public work with contract %s already exists. Skipping.", pw.Contract)
			continue
		}
		publicWorksToInsert = append(publicWorksToInsert, pw)
		//TODO: update?
	}
	err := repository.BulkStore(context, publicWorksToInsert)

	if err != nil {
		log.Fatal("Error inserting public works: ", err)
	}
}

func parseDate(dateStr string) *time.Time {
	layout := "2006-01-02"
	parsedDate, err := time.Parse(layout, dateStr)
	if err != nil {
		log.Printf("Error parsing date: %v", err)
		return nil
	}
	return &parsedDate
}
