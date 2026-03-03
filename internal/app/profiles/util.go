package profiles

import "github.com/google/uuid"

func uuidFromString(id string) (uuid.UUID, error) {
	return uuid.Parse(id)
}

