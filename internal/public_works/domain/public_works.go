package domain

import (
	"time"
)

type PublicWorks struct {
	Id           string
	Contract     string
	Name         string
	Jurisdiction string
	StartDate    *time.Time
	EndDate      *time.Time
	Location     Location
}

// TODO: move this to a separate file when we have more domain objects or are using them in more places
type Location struct {
	Street       string
	StreetNumber string
	Lat          string
	Lon          string
}
