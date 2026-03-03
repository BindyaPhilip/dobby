package jobs

import "github.com/google/uuid"

type ServiceType string

const (
	ServiceWash ServiceType = "wash"
	ServiceIron ServiceType = "iron"
	ServiceBoth ServiceType = "both"
)

type PickupType string

const (
	PickupClientDropoff PickupType = "drop_off"
	PickupDobbyPickup   PickupType = "pickup"
)

type CreateJobRequest struct {
	ClientID   uuid.UUID   `json:"clientId"`
	DobbyID    uuid.UUID   `json:"dobbyId"`
	Service    ServiceType `json:"service"`
	ClothesQty int         `json:"clothesQty"`
	PickupType PickupType  `json:"pickupType"`
	PreferredTime string   `json:"preferredTime"`
	Notes         string   `json:"notes"`
}

type JobResponse struct {
	ID         uuid.UUID   `json:"id"`
	ClientID   uuid.UUID   `json:"clientId,omitempty"`
	DobbyID    uuid.UUID   `json:"dobbyId,omitempty"`
	Status     Status      `json:"status"`
	Service    ServiceType `json:"service,omitempty"`
	ClothesQty int         `json:"clothesQty,omitempty"`
	PickupType PickupType  `json:"pickupType,omitempty"`
	PreferredTime string   `json:"preferredTime,omitempty"`
}

