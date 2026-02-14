package parser

import (
	"context"

	"github.com/your-org/talk2sh/internal/domain"
)

type IntentParser interface {
	Parse(ctx context.Context, input string, workingDirectory string) (domain.Intent, error)
}
