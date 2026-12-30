package agent

import "uuid"

type ModelConfig struct {
	BaseUrl string `json:"base_url"`
	ApiKey  string `json:"api_key"`
	Model   string `json:"model"`
}

type History struct {
	ID      uuid.UUID `json:"id"`
	Role    string    `json:"role"`
	Content string    `json:"content"`
}

type Session struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type AgentConfig struct {
	Permission string `json:"permission"`
	WorkSpace  string `json:"workspace"`
}
