package modules

import (
	"github.com/bcariaga/avisor/internal/public_works/application"
	"github.com/bcariaga/avisor/internal/public_works/domain"
	"github.com/bcariaga/avisor/internal/public_works/infrastructure/database/mongo"
	"github.com/cloudresty/go-env"
)

type Module struct {
	repository domain.PublicWorksRepository
	Service    *application.PublicWorksService
}

func GetModule() *Module {
	env.Load(".env")
	repository := mongo.CreateMongoRepository(
		env.Get("MONGO_CONN", "localhost"),
		env.Get("MONGO_DB_NAME", "avisor"),
		env.Get("MONGO_COLLECTION_NAME", "public_works"),
	)
	return &Module{
		repository: repository,
		Service:    application.CreatePublicWorksService(repository),
	}
}
