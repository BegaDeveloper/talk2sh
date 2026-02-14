package safety

import (
	"regexp"
	"strings"
)

var riskyCommandPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(^|\s)rm(\s|$)`),
	regexp.MustCompile(`(^|\s)rmdir(\s|$)`),
	regexp.MustCompile(`(^|\s)unlink(\s|$)`),
	regexp.MustCompile(`(^|\s)dd(\s|$)`),
	regexp.MustCompile(`mkfs`),
	regexp.MustCompile(`:\(\)\s*\{\s*:\|:&\s*\};:`),
}

func IsRiskyCommand(command string) bool {
	lowered := strings.ToLower(strings.TrimSpace(command))
	if lowered == "" {
		return false
	}
	for _, pattern := range riskyCommandPatterns {
		if pattern.MatchString(lowered) {
			return true
		}
	}
	return false
}
