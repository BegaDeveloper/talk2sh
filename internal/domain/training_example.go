package domain

type TrainingExample struct {
	Input   string   `json:"input"`
	Command string   `json:"command"`
	Risky   bool     `json:"risky"`
	Tags    []string `json:"tags"`
}
