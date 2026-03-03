package profiles

import "github.com/google/uuid"

type Role string

const (
	RoleClient Role = "client"
	RoleDobby  Role = "dobby"
)

type AvailabilityStatus string

const (
	AvailabilityAvailable AvailabilityStatus = "available"
	AvailabilityBusy      AvailabilityStatus = "busy"
	AvailabilityOff       AvailabilityStatus = "off"
)

type CreateClientProfileRequest struct {
	Phone string `json:"phone"`
	Name  string `json:"name"`
	Area  string `json:"area"`
}

type CreateDobbyProfileRequest struct {
	Name           string   `json:"name"`
	Nickname       string   `json:"nickname"`
	PhotoURL       string   `json:"photoUrl"`
	Area           string   `json:"area"`
	ServicesOffered []string `json:"servicesOffered"`
	PriceRange     string   `json:"priceRange"`
	WorkingDays    []string `json:"workingDays"`
}

type NearbyDobbiesRequest struct {
	Area string `json:"area"`
}

type ProfileResponse struct {
	ID             uuid.UUID         `json:"id"`
	UserID         uuid.UUID         `json:"userId"`
	Name           string            `json:"name"`
	Nickname       string            `json:"nickname,omitempty"`
	PhotoURL       string            `json:"photoUrl,omitempty"`
	Role           Role              `json:"role"`
	Area           string            `json:"area,omitempty"`
	ServicesOffered []string         `json:"servicesOffered,omitempty"`
	PriceRange     string            `json:"priceRange,omitempty"`
	WorkingDays    []string          `json:"workingDays,omitempty"`
	Availability   AvailabilityStatus `json:"availability,omitempty"`
	AvgRating      float32           `json:"avgRating,omitempty"`
	RatingCount    int               `json:"ratingCount,omitempty"`
}

type ProfileSummary struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"userId"`
	Name           string    `json:"name"`
	PhotoURL       string    `json:"photoUrl,omitempty"`
	Area           string    `json:"area"`
	ServicesOffered []string `json:"servicesOffered,omitempty"`
	PriceRange     string    `json:"priceRange,omitempty"`
	AvgRating      float32   `json:"avgRating,omitempty"`
	RatingCount    int       `json:"ratingCount,omitempty"`
	DistanceKm     float32   `json:"distanceKm,omitempty"`
}

