package domain

type ParseSource string

const (
	ParseSourceRules  ParseSource = "rules"
	ParseSourceOllama ParseSource = "ollama"
)

type Intent struct {
	OriginalInput string
	ShellCommand  string
	Reason        string
	Risky         bool
	Confidence    float64
	Source        ParseSource
}
