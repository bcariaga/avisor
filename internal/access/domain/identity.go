package domain

import "time"

type AccessTier string

const (
	Limited  AccessTier = "Limited"
	Stricted AccessTier = "Stricted"
	Full     AccessTier = "Full"
)

type Identity struct {
	Key        string
	Hash       string
	Enabled    bool
	AccessTier AccessTier
	Acceses    *[]Access
}

type Access struct {
	IdentityKey string
	Attempt     time.Time
	Successful  bool
}
