package application

import (
	"context"

	"github.com/bcariaga/avisor/internal/public_works/domain"
)

type PublicWorksService struct {
	repository domain.PublicWorksRepository
}

func CreatePublicWorksService(repository domain.PublicWorksRepository) *PublicWorksService {
	return &PublicWorksService{
		repository: repository,
	}
}

func (s *PublicWorksService) FindByName(
	ctx context.Context,
	request domain.PaginatedQuery[domain.NameTerm]) (*PageDto[PublicWorksDto], error) {
	var publicWorksPage, repoError = s.repository.FindByNameContains(ctx, request)
	if repoError != nil {
		return nil, repoError
	}

	var dtos []*PublicWorksDto
	for _, pw := range publicWorksPage.Items {
		parsedEndDate := ""
		if pw.EndDate != nil {
			parsedEndDate = pw.EndDate.Format("2006-01-02")
		}
		parsedStartDate := ""
		if pw.StartDate != nil {
			parsedStartDate = pw.StartDate.Format("2006-01-02")
		}
		dtos = append(dtos, &PublicWorksDto{
			Name:         pw.Name,
			Jurisdiction: pw.Jurisdiction,
			StartDate:    parsedStartDate,
			EndDate:      parsedEndDate,
			Location: LocationDto{
				Street:       pw.Location.Street,
				StreetNumber: pw.Location.StreetNumber,
				Lat:          pw.Location.Lat,
				Lon:          pw.Location.Lon,
			},
		})
	}

	return &PageDto[PublicWorksDto]{
			Items:      dtos,
			PageNumber: publicWorksPage.PageNumber,
			PageSize:   publicWorksPage.PageSize,
			TotalItems: publicWorksPage.TotalItems,
			TotalPages: publicWorksPage.TotalPages,
		},
		nil
}

func (s *PublicWorksService) FindByGeo(
	ctx context.Context,
	request domain.PaginatedQuery[domain.GeoTerm]) (*PageDto[PublicWorksDto], error) {
	//TODO: unify parsing
	var publicWorksPage, repoError = s.repository.FindByGeo(ctx, request)
	if repoError != nil {
		return nil, repoError
	}

	var dtos []*PublicWorksDto
	for _, pw := range publicWorksPage.Items {
		parsedEndDate := ""
		if pw.EndDate != nil {
			parsedEndDate = pw.EndDate.Format("2006-01-02")
		}
		parsedStartDate := ""
		if pw.StartDate != nil {
			parsedStartDate = pw.StartDate.Format("2006-01-02")
		}
		dtos = append(dtos, &PublicWorksDto{
			Name:         pw.Name,
			Jurisdiction: pw.Jurisdiction,
			StartDate:    parsedStartDate,
			EndDate:      parsedEndDate,
			Location: LocationDto{
				Street:       pw.Location.Street,
				StreetNumber: pw.Location.StreetNumber,
				Lat:          pw.Location.Lat,
				Lon:          pw.Location.Lon,
			},
		})
	}

	return &PageDto[PublicWorksDto]{
			Items:      dtos,
			PageNumber: publicWorksPage.PageNumber,
			PageSize:   publicWorksPage.PageSize,
			TotalItems: publicWorksPage.TotalItems,
			TotalPages: publicWorksPage.TotalPages,
		},
		nil
}

type PublicWorksDto struct {
	Name         string      `json:"name"`
	Jurisdiction string      `json:"jurisdiction"`
	StartDate    string      `json:"start_date"`
	EndDate      string      `json:"end_date"`
	Location     LocationDto `json:"location"`
}
type LocationDto struct {
	Street       string `json:"street"`
	StreetNumber string `json:"street_number"`
	Lat          string `json:"lat"`
	Lon          string `json:"lon"`
}
type PageDto[T any] struct {
	Items      []*T
	PageNumber int
	PageSize   int
	TotalItems int
	TotalPages int
}
