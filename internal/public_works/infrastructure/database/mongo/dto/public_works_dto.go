package dto

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bcariaga/avisor/internal/public_works/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PublicWorksDto struct {
	ID           primitive.ObjectID     `bson:"_id,omitempty"`
	Name         string                 `bson:"name"`
	Jurisdiction string                 `bson:"jurisdiction"`
	StartDate    *primitive.DateTime    `bson:"start_date"`
	EndDate      *primitive.DateTime    `bson:"end_date"`
	Location     PublicWorksLocationDto `bson:"location"`
}
type GeoJSONPoint struct {
	Type        string     `bson:"type"`
	Coordinates [2]float64 `bson:"coordinates"`
}

type PublicWorksLocationDto struct {
	Street       string        `bson:"street"`
	StreetNumber string        `bson:"street_number"`
	Geo          *GeoJSONPoint `bson:"geo",omitempty`
}

func (dto *PublicWorksDto) ToDomain() *domain.PublicWorks {
	location := domain.Location{
		Street:       dto.Location.Street,
		StreetNumber: dto.Location.StreetNumber,
	}
	if dto.Location.Geo != nil {
		location.Lat = fmt.Sprintf("%f", dto.Location.Geo.Coordinates[1])
		location.Lon = fmt.Sprintf("%f", dto.Location.Geo.Coordinates[0])
	}
	return &domain.PublicWorks{
		Id:           dto.ID.Hex(),
		Name:         dto.Name,
		Jurisdiction: dto.Jurisdiction,
		StartDate:    parseBsonTimestampToTime(dto.StartDate),
		EndDate:      parseBsonTimestampToTime(dto.EndDate),
		Location:     location,
	}
}
func CreateFromDomain(pw *domain.PublicWorks) *PublicWorksDto {
	parsedId := primitive.NewObjectID()
	if pw.Id != "" {
		objectIdparsed, err := primitive.ObjectIDFromHex(pw.Id)
		if err != nil {
			parsedId = objectIdparsed
		}
	}
	var geo *GeoJSONPoint
	parsedLon := parseStringToFloat64(pw.Location.Lon)
	parsedLat := parseStringToFloat64(pw.Location.Lat)
	if parsedLat != nil && parsedLon != nil {

		geo = &GeoJSONPoint{
			Type:        "Point",
			Coordinates: [2]float64{*parsedLon, *parsedLat},
		}
	}
	dto := PublicWorksDto{
		ID:           parsedId,
		Name:         pw.Name,
		Jurisdiction: pw.Jurisdiction,
		StartDate:    parseTimeToBsonTimestamp(pw.StartDate),
		EndDate:      parseTimeToBsonTimestamp(pw.EndDate),
		Location: PublicWorksLocationDto{
			Street:       pw.Location.Street,
			StreetNumber: pw.Location.StreetNumber,
			Geo:          geo,
		},
	}

	if pw.Location.Lat == "" {

	}

	return &dto
}

func parseStringToFloat64(s string) *float64 {
	//-34,57874
	normalized := strings.TrimSpace(s)
	normalized = strings.ReplaceAll(normalized, ",", ".")
	parsed, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return nil
	}
	return &parsed
}

func parseBsonTimestampToTime(bsonDateTime *primitive.DateTime) *time.Time {
	if bsonDateTime == nil {
		return nil
	}
	t := bsonDateTime.Time()
	return &t
}
func parseTimeToBsonTimestamp(t *time.Time) *primitive.DateTime {
	if t == nil {
		return nil
	}
	primitiveDateTime := primitive.NewDateTimeFromTime(*t)
	return &primitiveDateTime
}
