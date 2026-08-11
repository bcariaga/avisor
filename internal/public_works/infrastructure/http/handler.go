package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/bcariaga/avisor/internal/public_works/application"
	"github.com/bcariaga/avisor/internal/public_works/domain"
	"github.com/bcariaga/avisor/internal/public_works/infrastructure/modules"
	"github.com/go-chi/chi/v5"
)

func PublicWorksRouter() http.Handler {
	r := chi.NewRouter()
	r.Get("/", handleGetPublicWorks)
	return r
}

func handleGetPublicWorks(w http.ResponseWriter, r *http.Request) {
	module := modules.GetModule() //TODO: move cross handlers
	term := r.URL.Query().Get("term")
	lat := r.URL.Query().Get("lat")
	long := r.URL.Query().Get("lon")
	radius := r.URL.Query().Get("radius")
	if radius == "" {
		radius = "1000" //meters
	}
	isGeoRequest := lat != "" && long != ""
	pageFromQuery := r.URL.Query().Get("page")
	if pageFromQuery == "" {
		pageFromQuery = "1"
	}
	page, _ := strconv.Atoi(pageFromQuery)
	sizeFromQuery := r.URL.Query().Get("pageSize")
	if sizeFromQuery == "" {
		sizeFromQuery = "20"
	}
	size, _ := strconv.Atoi(sizeFromQuery)
	sort := r.URL.Query().Get("sortBy")
	if sort == "" {
		sort = "name"
	}
	sortOrder := r.URL.Query().Get("sort")
	if sortOrder == "" {
		sortOrder = "desc"
	}

	geoParams := domain.PaginatedQuery[domain.GeoTerm]{
		Request: domain.GeoTerm{
			Lat:    lat,
			Lon:    long,
			Radius: radius,
		},
		PageNumber: page,
		PageSize:   size,
		SortKey:    sort,
		Desc:       strings.ToLower(sortOrder) == "desc",
	}
	searchTermParams := domain.PaginatedQuery[domain.NameTerm]{
		Request: domain.NameTerm{
			Name: term,
		},
		PageNumber: page,
		PageSize:   size,
		SortKey:    sort,
		Desc:       strings.ToLower(sortOrder) == "desc",
	}
	service := module.Service
	var publicWorks *application.PageDto[application.PublicWorksDto]
	if isGeoRequest {
		publicWorksByGeo, err := service.FindByGeo(r.Context(), geoParams)
		if err != nil {
			http.Error(w, "Error fetching public works by Geo", http.StatusInternalServerError)
			fmt.Println("[ERROR]", err)
			return
		}
		publicWorks = publicWorksByGeo
	} else {
		publicWorksName, err := service.FindByName(r.Context(), searchTermParams)
		if err != nil {
			http.Error(w, "Error fetching public works by Name", http.StatusInternalServerError)
			fmt.Println("[ERROR]", err)
			return
		}
		publicWorks = publicWorksName

	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(publicWorks); err != nil {
		http.Error(w, "Error encoding response", http.StatusInternalServerError)
		return
	}

}
