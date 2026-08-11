package mongo

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/bcariaga/avisor/internal/public_works/domain"
	"github.com/bcariaga/avisor/internal/public_works/infrastructure/database/mongo/dto"
	"github.com/cloudresty/go-env"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoRepository struct {
	connString     string
	dbName         string
	collectionName string
}

func CreateMongoRepository(connString, dbName, collectionName string) *MongoRepository {
	return &MongoRepository{
		connString:     connString,
		dbName:         dbName,
		collectionName: collectionName,
	}
}

func (this *MongoRepository) FindByNameContains(ctx context.Context, findTerms domain.PaginatedQuery[domain.NameTerm]) (domain.Page[domain.PublicWorks], error) {
	findOptions, pageNumber, pageSize := parsePaginationOption(findTerms)
	emptyPage := domain.Page[domain.PublicWorks]{
		Items:      make([]*domain.PublicWorks, 0),
		PageNumber: pageNumber,
		PageSize:   pageSize,
		TotalItems: 0,
		TotalPages: 0,
	}

	client, err := getMongoClient()
	if err != nil {
		return emptyPage, err
	}
	defer disconnectMongo(ctx, client)

	clientDatabase := client.Database(this.dbName)
	collection := clientDatabase.Collection(this.collectionName)
	filter := buildPublicWorksNameFilter(findTerms.Request.Name)
	totalItems, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return emptyPage, err
	}

	publicWorksCurr, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return emptyPage, err
	}
	publicWorksList := make(
		[]*domain.PublicWorks,
		0,
		pageSize,
	)
	defer publicWorksCurr.Close(ctx)
	for publicWorksCurr.Next(ctx) {
		var publicWorks dto.PublicWorksDto
		if err := publicWorksCurr.Decode(&publicWorks); err != nil {
			return emptyPage, err
		}
		publicWorksList = append(publicWorksList, publicWorks.ToDomain())
	}
	if err := publicWorksCurr.Err(); err != nil {
		return emptyPage, err
	}

	totalPages := calculateTotalPages(
		totalItems,
		int64(pageSize),
	)

	return domain.Page[domain.PublicWorks]{
		Items:      publicWorksList,
		PageNumber: pageNumber,
		PageSize:   pageSize,
		TotalItems: int(totalItems),
		TotalPages: int(totalPages),
	}, nil

}
func (this *MongoRepository) FindByGeo(ctx context.Context, geoTerms domain.PaginatedQuery[domain.GeoTerm]) (domain.Page[domain.PublicWorks], error) {

	findOptions, pageNumber, pageSize := parsePaginationOption(geoTerms)
	emptyPage := domain.Page[domain.PublicWorks]{
		Items:      make([]*domain.PublicWorks, 0),
		PageNumber: pageNumber,
		PageSize:   pageSize,
		TotalItems: 0,
		TotalPages: 0,
	}

	client, err := getMongoClient()
	if err != nil {
		return emptyPage, err
	}
	defer disconnectMongo(ctx, client)

	clientDatabase := client.Database(this.dbName)
	collection := clientDatabase.Collection(this.collectionName)
	filter, err := buildPublicWorksGeoFilter(geoTerms.Request.Lat, geoTerms.Request.Lon, geoTerms.Request.Radius)
	if err != nil {
		return emptyPage, fmt.Errorf("Error parsing request %w", err)
	}
	totalItems, err := collection.CountDocuments(ctx, bson.D{}) //Count all documents because canot use count with $near filter
	if err != nil {
		return emptyPage, fmt.Errorf("Error counting items %w", err)
	}
	publicWorksCurr, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return emptyPage, err
	}
	publicWorksList := make(
		[]*domain.PublicWorks,
		0,
		pageSize,
	)
	defer publicWorksCurr.Close(ctx)
	for publicWorksCurr.Next(ctx) {
		var publicWorks dto.PublicWorksDto
		if err := publicWorksCurr.Decode(&publicWorks); err != nil {
			return emptyPage, err
		}
		publicWorksList = append(publicWorksList, publicWorks.ToDomain())
	}
	if err := publicWorksCurr.Err(); err != nil {
		return emptyPage, err
	}

	totalPages := calculateTotalPages(
		totalItems,
		int64(pageSize),
	)

	return domain.Page[domain.PublicWorks]{
		Items:      publicWorksList,
		PageNumber: pageNumber,
		PageSize:   pageSize,
		TotalItems: int(totalItems),
		TotalPages: int(totalPages),
	}, nil
}
func (this *MongoRepository) Store(ctx context.Context, pw domain.PublicWorks) error {
	return nil
}
func (this *MongoRepository) ExistsByContract(ctx context.Context, contract string) (bool, error) {
	client, err := getMongoClient()
	if err != nil {
		return false, err
	}
	defer disconnectMongo(ctx, client)
	clientDatabase := client.Database(this.dbName)
	collection := clientDatabase.Collection(this.collectionName)
	count, err := collection.CountDocuments(ctx, bson.D{
		{
			Key:   "contract",
			Value: contract,
		},
	})
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
func (this *MongoRepository) BulkStore(ctx context.Context, pws []*domain.PublicWorks) error {
	if len(pws) == 0 {
		log.Println("No public works to insert. Skipping BulkStore.")
		return nil
	}
	client, err := getMongoClient()
	if err != nil {
		return err
	}
	defer disconnectMongo(ctx, client)
	clientDatabase := client.Database(this.dbName)
	collection := clientDatabase.Collection(this.collectionName)
	dtos := make([]dto.PublicWorksDto, 0, len(pws))
	for _, pw := range pws {
		dto := dto.CreateFromDomain(pw)

		dtos = append(dtos, *dto)
	}

	_, err = collection.InsertMany(ctx, dtos)
	if err != nil {
		return err
	}

	return nil
}

func getMongoClient() (*mongo.Client, error) {
	mongoConnString := env.Get("MONGO_CONN", "localhost")
	return mongo.Connect(options.Client().ApplyURI(mongoConnString))
}
func disconnectMongo(ctx context.Context, client *mongo.Client) {
	if err := client.Disconnect(ctx); err != nil {
		panic(err)
	}
}

func buildPublicWorksNameFilter(name string) bson.D {
	name = strings.TrimSpace(name)

	if name == "" {
		return bson.D{}
	}

	return bson.D{
		{
			Key: "name",
			Value: bson.D{
				{
					Key:   "$regex",
					Value: regexp.QuoteMeta(name),
				},
				{
					Key:   "$options",
					Value: "i",
				},
			},
		},
	}
}

func buildPublicWorksGeoFilter(lat string, lon string, radius string) (bson.D, error) {
	parsedLat, err := parseStringToFloat64(lat)
	if err != nil {
		return nil, fmt.Errorf("Error parsing lat %w", err)
	}
	parsedLon, err := parseStringToFloat64(lon)
	if err != nil {
		return nil, fmt.Errorf("Error parsing lon %w", err)
	}
	parsedRadius, err := parseStringToFloat64(radius)
	if err != nil {
		return nil, fmt.Errorf("Error parsing radius %w", err)
	}
	point := bson.D{{Key: "type", Value: "Point"}, {Key: "coordinates", Value: []float64{parsedLon, parsedLat}}}
	return bson.D{
		{Key: "location.geo", Value: bson.D{
			{Key: "$near", Value: bson.D{
				{Key: "$geometry", Value: point},
				{Key: "$maxDistance", Value: parsedRadius},
			}},
		}},
	}, nil
}
func parseStringToFloat64(s string) (float64, error) {
	//-34,57874
	//TOOD: DRY
	normalized := strings.TrimSpace(s)
	normalized = strings.ReplaceAll(normalized, ",", ".")
	parsed, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}
func calculateTotalPages(
	totalItems int64,
	pageSize int64,
) int64 {
	if totalItems == 0 || pageSize == 0 {
		return 0
	}

	return (totalItems + pageSize - 1) / pageSize
}

func parsePaginationOption[T any](query domain.PaginatedQuery[T]) (fo *options.FindOptionsBuilder, number int, size int) {
	pageNumber := max(query.PageNumber, 1)
	pageSize := query.PageSize
	if pageSize < 1 {
		pageSize = 20 //TODO: check min and max
	}
	if pageSize > 100 {
		pageSize = 100
	}

	skip := int64((pageNumber - 1) * pageSize)
	limit := int64(pageSize)
	sortDirection := 1

	if query.Desc {
		sortDirection = -1
	}
	findOptions := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{
			{Key: query.SortKey,
				Value: sortDirection},
		})
	return findOptions, pageNumber, pageSize
}
