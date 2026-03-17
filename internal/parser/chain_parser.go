package parser

import (
	"context"
	"strings"

	"github.com/BegaDeveloper/talk2sh/internal/domain"
)

type ChainParser struct {
	parsers []IntentParser
}

func NewChainParser(parsers ...IntentParser) *ChainParser {
	return &ChainParser{parsers: parsers}
}

func (chainParser *ChainParser) Parse(ctx context.Context, input string, workingDirectory string) (domain.Intent, error) {
	for _, currentParser := range chainParser.parsers {
		intent, err := currentParser.Parse(ctx, input, workingDirectory)
		if err != nil {
			return domain.Intent{}, err
		}
		if strings.TrimSpace(intent.ShellCommand) != "" {
			return intent, nil
		}
	}
	return domain.Intent{}, nil
}
