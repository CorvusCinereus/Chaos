package agent

import (
	"uuid"
)

type History struct {
	SessionID uuid.UUID `json:"session_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	WorkSpace string    `json:"workspace"`
}
