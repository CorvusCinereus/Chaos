package agent

import "uuid"

type Session struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
