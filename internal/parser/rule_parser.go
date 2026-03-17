package parser

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/BegaDeveloper/talk2sh/internal/domain"
	"github.com/BegaDeveloper/talk2sh/internal/project"
	"github.com/BegaDeveloper/talk2sh/internal/safety"
)

var quotedValuePattern = regexp.MustCompile(`["']([^"']+)["']`)
var namedFilePattern = regexp.MustCompile(`(?i)\b(?:add|create|make)\b\s+(?:a|an)?\s*(?:\.(\w+)\s+)?file\s+(?:named|called)\s+["']?([a-zA-Z0-9._-]+)["']?\b`)
var gitHistoryPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\bshow\s+me\s+all\s+commits\b`),
	regexp.MustCompile(`\bshow\s+all\s+commits\b`),
	regexp.MustCompile(`\blist\s+commits\b`),
	regexp.MustCompile(`\bshow\s+commits\b`),
	regexp.MustCompile(`\bcommit\s+history\b`),
	regexp.MustCompile(`\bshow\s+me\s+the\s+commit\s+history\b`),
	regexp.MustCompile(`\bshow\s+git\s+log\b`),
}
var gitWriteIntentPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\bcommit\s+these\s+changes\b`),
	regexp.MustCompile(`\bcommit\s+this\b`),
	regexp.MustCompile(`\bcommit\s+my\s+changes\b`),
	regexp.MustCompile(`\bcommit\s+current\s+changes\b`),
	regexp.MustCompile(`\bcommit\s+with\s+message\b`),
	regexp.MustCompile(`\bcreate\s+commit\b`),
	regexp.MustCompile(`\bmake\s+commit\b`),
}
var deleteFilePatterns = []*regexp.Regexp{
	regexp.MustCompile(`\bdelete\s+file\b`),
	regexp.MustCompile(`\bremove\s+file\b`),
}
var deleteDirectoryPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\bdelete\s+folder\b`),
	regexp.MustCompile(`\bdelete\s+directory\b`),
	regexp.MustCompile(`\bremove\s+folder\b`),
	regexp.MustCompile(`\bremove\s+directory\b`),
}
var deleteLogFilesPattern = regexp.MustCompile(`\b(delete|remove|clear\s+out)\s+(all\s+)?log\s+files?\b`)
var clearDownloadsPattern = regexp.MustCompile(`\b(clear\s+out|delete|remove)\s+(the\s+)?downloads?\s+folder\b`)
var clearNpmCachePattern = regexp.MustCompile(`\b(force\s+clean|clear|clean)\s+(the\s+)?npm\s+cache\b`)
var deleteNodeModulesPattern = regexp.MustCompile(`\b(delete|remove)\s+(the\s+)?node[_\s-]?modules\b`)
var createDirectoryPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\bcreate\s+folder\b`),
	regexp.MustCompile(`\bmake\s+folder\b`),
	regexp.MustCompile(`\bcreate\s+directory\b`),
}
var createFilePattern = regexp.MustCompile(`\bcreate\s+file\b`)
var navigationRules = []struct {
	patterns []*regexp.Regexp
	command  string
	reason   string
}{
	{
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\blist\s+files\b`),
			regexp.MustCompile(`\bshow\s+files\b`),
		},
		command: "ls -la",
		reason:  "Detected list files intent.",
	},
	{
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\bcurrent\s+directory\b`),
			regexp.MustCompile(`\bwhere\s+am\s+i\b`),
		},
		command: "pwd",
		reason:  "Detected print working directory intent.",
	},
	{
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\bgit\s+status\b`),
		},
		command: "git status",
		reason:  "Detected git status intent.",
	},
	{
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\bshow\s+branches\b`),
			regexp.MustCompile(`\blist\s+branches\b`),
		},
		command: "git branch -a",
		reason:  "Detected git branch listing intent.",
	},
}

type RuleParser struct{}

func NewRuleParser() *RuleParser {
	return &RuleParser{}
}

func (ruleParser *RuleParser) Parse(_ context.Context, input string, workingDirectory string) (domain.Intent, error) {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))
	if normalizedInput == "" {
		return domain.Intent{}, nil
	}

	intent := domain.Intent{
		OriginalInput: input,
		Source:        domain.ParseSourceRules,
		Confidence:    0.95,
	}

	if command, reason, matched := parseHighImpactRulePacks(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	projectDecision := project.DetectTaskFromInput(input, workingDirectory)
	if projectDecision.Matched && strings.TrimSpace(projectDecision.Command) != "" {
		intent.ShellCommand = projectDecision.Command
		intent.Reason = "Detected project task request and matched project type in current directory."
		intent.Risky = safety.IsRiskyCommand(projectDecision.Command)
		return intent, nil
	}
	if projectDecision.Matched && strings.TrimSpace(projectDecision.Clarification) != "" {
		intent.Reason = projectDecision.Clarification
		intent.Risky = false
		return intent, nil
	}

	if command, reason, matched := parseGitHistory(normalizedInput); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = false
		return intent, nil
	}

	if command, reason, matched := parseGitCommit(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	if command, reason, matched := parseGitBranchWorkflow(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	if command, reason, matched := parseExplicitEcosystemCommand(normalizedInput); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	if command, reason, matched := parseDeleteCommand(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = true
		return intent, nil
	}

	if command, reason, matched := parseSimpleFilesystemCommand(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	if command, reason, matched := parseNavigationCommand(normalizedInput); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = false
		return intent, nil
	}

	return domain.Intent{}, nil
}

func parseGitCommit(normalizedInput string, originalInput string) (string, string, bool) {
	if !regexp.MustCompile(`\bcommit\b`).MatchString(normalizedInput) {
		return "", "", false
	}
	// Require explicit write intent for commit actions.
	if !matchesAnyPattern(normalizedInput, gitWriteIntentPatterns) {
		return "", "", false
	}
	// Avoid false positives where user asks to view commit history.
	if matchesAnyPattern(normalizedInput, gitHistoryPatterns) || regexp.MustCompile(`\bhistory\b|\blog\b`).MatchString(normalizedInput) {
		return "", "", false
	}

	message := extractQuoted(originalInput)
	if strings.TrimSpace(message) == "" {
		message = parseCommitMessageFromInput(normalizedInput, originalInput)
	}
	if strings.TrimSpace(message) == "" && strings.Contains(normalizedInput, "write a message") {
		message = "initial commit"
	}
	if strings.TrimSpace(message) == "" {
		return "", "Please provide a commit message in quotes, for example: commit these changes with message \"initial commit\".", true
	}

	command := fmt.Sprintf(`git add -A && git commit -m %q`, message)
	return command, "Detected git commit intent and generated add+commit command.", true
}

func parseGitHistory(normalizedInput string) (string, string, bool) {
	if matchesAnyPattern(normalizedInput, gitHistoryPatterns) {
		return "git log --oneline --decorate --graph --all", "Detected git history intent.", true
	}
	return "", "", false
}

func matchesAnyPattern(value string, patterns []*regexp.Regexp) bool {
	for _, pattern := range patterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}

func parseDeleteCommand(normalizedInput string, originalInput string) (string, string, bool) {
	if deleteLogFilesPattern.MatchString(normalizedInput) {
		return "rm *.log", "Detected delete log files intent.", true
	}
	if clearDownloadsPattern.MatchString(normalizedInput) {
		return "rm -rf ~/Downloads/*", "Detected clear downloads folder intent.", true
	}
	if clearNpmCachePattern.MatchString(normalizedInput) {
		return "npm cache clean --force", "Detected npm cache cleanup intent.", true
	}
	if deleteNodeModulesPattern.MatchString(normalizedInput) {
		return "rm -rf node_modules", "Detected node_modules deletion intent.", true
	}

	if matchesAnyPattern(normalizedInput, deleteFilePatterns) {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "Please tell me which file to delete, for example: delete file \"notes.txt\".", true
		}
		return fmt.Sprintf("rm -f %s", formatPathArg(target)), "Detected file deletion intent.", true
	}
	if matchesAnyPattern(normalizedInput, deleteDirectoryPatterns) {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "Please tell me which directory to delete, for example: delete directory \"tmp\".", true
		}
		return fmt.Sprintf("rm -rf %s", formatPathArg(target)), "Detected directory deletion intent.", true
	}
	return "", "", false
}

func parseGitBranchWorkflow(normalizedInput string, originalInput string) (string, string, bool) {
	if regexp.MustCompile(`\b(switch|checkout)\b.*\bnew\s+branch\b`).MatchString(normalizedInput) ||
		regexp.MustCompile(`\bnew\s+branch\s+(called|named)\b`).MatchString(normalizedInput) {
		branchName := extractBranchName(originalInput)
		if branchName == "" {
			return "", "Please provide a branch name, for example: switch to a new branch called feature-login.", true
		}
		return fmt.Sprintf("git checkout -b %s", branchName), "Detected git create/switch branch intent.", true
	}
	if regexp.MustCompile(`\bpush\s+(the\s+)?current\s+branch\b`).MatchString(normalizedInput) {
		if regexp.MustCompile(`\borigin\s+\S+`).MatchString(normalizedInput) {
			parts := strings.Fields(normalizedInput)
			for index := 0; index < len(parts)-1; index++ {
				if parts[index] == "origin" {
					return fmt.Sprintf("git push origin %s", parts[index+1]), "Detected git push current branch to origin target.", true
				}
			}
		}
		return "git push origin $(git rev-parse --abbrev-ref HEAD)", "Detected git push current branch intent.", true
	}
	if regexp.MustCompile(`\bdiscard\b.*\blocal\s+changes\b`).MatchString(normalizedInput) {
		return "git reset --hard HEAD", "Detected discard local changes intent.", true
	}
	return "", "", false
}

func parseExplicitEcosystemCommand(normalizedInput string) (string, string, bool) {
	if regexp.MustCompile(`\bbuild\s+the\s+dotnet\s+solution\b`).MatchString(normalizedInput) {
		return "dotnet build", "Detected explicit dotnet build intent.", true
	}
	if regexp.MustCompile(`\brun\s+the\s+dotnet\s+project\b`).MatchString(normalizedInput) {
		return "dotnet run", "Detected explicit dotnet run intent.", true
	}
	if regexp.MustCompile(`\bexecute\s+all\s+unit\s+tests\b`).MatchString(normalizedInput) {
		return "dotnet test", "Detected explicit unit test execution intent.", true
	}
	return "", "", false
}

func parseHighImpactRulePacks(normalizedInput string, originalInput string) (string, string, bool) {
	if command, reason, matched := parseGitAdvancedCommand(normalizedInput, originalInput); matched {
		return command, reason, true
	}
	if command, reason, matched := parseNodeCommonCommand(normalizedInput); matched {
		return command, reason, true
	}
	if command, reason, matched := parseDotnetCommonCommand(normalizedInput); matched {
		return command, reason, true
	}
	return "", "", false
}

func parseGitAdvancedCommand(normalizedInput string, originalInput string) (string, string, bool) {
	if regexp.MustCompile(`\binitialize\s+(a\s+)?new\s+git\s+repository\b`).MatchString(normalizedInput) {
		return "git init", "Detected git init intent.", true
	}
	if regexp.MustCompile(`\bclone\b.*\bsubmodules\b`).MatchString(normalizedInput) {
		return "git clone --recurse-submodules [url]", "Detected git clone with submodules intent.", true
	}
	if regexp.MustCompile(`\bremove\b.*\bfrom\s+git\b.*\bkeep\b.*\blocal`).MatchString(normalizedInput) {
		return "git rm --cached file.txt", "Detected git rm --cached intent.", true
	}
	if regexp.MustCompile(`\bshow\b.*\bwho\s+changed\s+each\s+line\b`).MatchString(normalizedInput) {
		return "git blame file.txt", "Detected git blame intent.", true
	}
	if regexp.MustCompile(`\bcreate\b.*\btag\b.*\bversion\b`).MatchString(normalizedInput) {
		return "git tag -a v1.0.0 -m 'Version 1.0.0'", "Detected git annotated tag creation intent.", true
	}
	if regexp.MustCompile(`\bpush\s+tags\b`).MatchString(normalizedInput) {
		return "git push origin --tags", "Detected push git tags intent.", true
	}
	if regexp.MustCompile(`\bprune\b.*\bremote\s+branches?\b`).MatchString(normalizedInput) {
		return "git fetch -p", "Detected prune remote branches intent.", true
	}
	if regexp.MustCompile(`\bcombine\b.*\blast\s+3\s+commits?\b`).MatchString(normalizedInput) {
		return "git rebase -i HEAD~3", "Detected interactive squash/rebase intent.", true
	}
	if regexp.MustCompile(`\bsearch\b.*\bstring\b.*\bgit\s+commit\s+history\b`).MatchString(normalizedInput) {
		return "git log -S 'search_term'", "Detected git log search intent.", true
	}
	if regexp.MustCompile(`\bshow\s+current\s+git\s+config\b`).MatchString(normalizedInput) {
		return "git config --list", "Detected git config list intent.", true
	}
	if regexp.MustCompile(`\blist\b.*\bstashed\s+changes\b`).MatchString(normalizedInput) {
		return "git stash list", "Detected git stash list intent.", true
	}
	if regexp.MustCompile(`\bclear\s+all\s+stashes\b`).MatchString(normalizedInput) {
		return "git stash clear", "Detected git stash clear intent.", true
	}
	if regexp.MustCompile(`\btemporary\s+ignore\s+file\s+changes\b`).MatchString(normalizedInput) {
		return "git update-index --assume-unchanged [file]", "Detected git assume-unchanged intent.", true
	}
	if regexp.MustCompile(`\bshow\s+only\s+the\s+merge\s+commits\b`).MatchString(normalizedInput) {
		return "git log --merges", "Detected merge commits log intent.", true
	}
	if regexp.MustCompile(`\bbranch\s+is\s+merged\s+into\s+main\b`).MatchString(normalizedInput) {
		return "git branch --merged main", "Detected branch merged-check intent.", true
	}
	if regexp.MustCompile(`\bglobal\s+git\s+ignore\b`).MatchString(normalizedInput) {
		return "git config --global core.excludesfile ~/.gitignore_global", "Detected global gitignore configuration intent.", true
	}
	if regexp.MustCompile(`\bword\s+by\s+word\b`).MatchString(normalizedInput) {
		return "git diff --word-diff", "Detected word diff intent.", true
	}
	if regexp.MustCompile(`\btotal\s+number\s+of\s+commits\b`).MatchString(normalizedInput) {
		return "git rev-list --count --all", "Detected total commits count intent.", true
	}
	if regexp.MustCompile(`\bcommit\s+history\b.*\bspecific\s+author\b`).MatchString(normalizedInput) {
		return "git log --author='[name]'", "Detected git log author filter intent.", true
	}
	if regexp.MustCompile(`\bcheckout\s+a\s+remote\s+branch\b`).MatchString(normalizedInput) {
		return "git checkout -t origin/[branch]", "Detected checkout remote branch intent.", true
	}
	if regexp.MustCompile(`\brename\s+a\s+git\s+remote\b`).MatchString(normalizedInput) {
		return "git remote rename origin upstream", "Detected git remote rename intent.", true
	}
	if regexp.MustCompile(`\blist\s+all\s+files\s+tracked\s+by\s+git\b`).MatchString(normalizedInput) {
		return "git ls-files", "Detected git tracked files listing intent.", true
	}
	if regexp.MustCompile(`\bgit\s+diff\s+of\s+staged\s+files\b`).MatchString(normalizedInput) {
		return "git diff --staged", "Detected git staged diff intent.", true
	}
	if regexp.MustCompile(`\bdelete\s+a\s+remote\s+tag\b`).MatchString(normalizedInput) {
		return "git push --delete origin v1.0.0", "Detected delete remote tag intent.", true
	}
	if regexp.MustCompile(`\bbranch\s+contains\s+a\s+commit\b`).MatchString(normalizedInput) {
		return "git branch --contains [hash]", "Detected git branch contains commit intent.", true
	}
	if regexp.MustCompile(`\bcommit\s+message\s+and\s+diff\s+of\s+a\s+hash\b`).MatchString(normalizedInput) {
		return "git show [hash]", "Detected git show by hash intent.", true
	}
	if regexp.MustCompile(`\boverwrite\s+local\s+files\s+on\s+pull\b`).MatchString(normalizedInput) {
		return "git fetch --all && git reset --hard origin/main", "Detected force overwrite from remote intent.", true
	}
	if regexp.MustCompile(`\bclone\s+this\s+repository\b`).MatchString(normalizedInput) {
		return "git clone [https://url.com]", "Detected generic git clone intent.", true
	}
	if regexp.MustCompile(`\bmerge\s+the\s+main\s+branch\s+into\s+mine\b`).MatchString(normalizedInput) {
		return "git merge main", "Detected git merge main intent.", true
	}
	if regexp.MustCompile(`\bpush\s+the\s+current\s+branch\s+to\s+origin\b`).MatchString(normalizedInput) {
		return "git push origin $(git rev-parse --abbrev-ref HEAD)", "Detected push current branch to origin intent.", true
	}
	if regexp.MustCompile(`\bsave\s+my\s+current\s+changes\b.*\bwithout\s+committing\b`).MatchString(normalizedInput) {
		return `git stash push -m "wip"`, "Detected git stash with message intent.", true
	}
	if regexp.MustCompile(`\bdiscard\s+all\s+local\s+changes\s+permanently\b`).MatchString(normalizedInput) {
		return "git reset --hard HEAD", "Detected destructive git reset intent.", true
	}
	_ = originalInput
	return "", "", false
}

func parseNodeCommonCommand(normalizedInput string) (string, string, bool) {
	if regexp.MustCompile(`\bcreate\s+a\s+new\s+react\s+app\b`).MatchString(normalizedInput) {
		return "npx create-react-app my-app", "Detected create react app intent.", true
	}
	if regexp.MustCompile(`\bstart\s+react\s+development\s+server\b`).MatchString(normalizedInput) {
		return "npm start", "Detected react dev server start intent.", true
	}
	if regexp.MustCompile(`\bbuild\s+react\s+app\s+for\s+production\b`).MatchString(normalizedInput) {
		return "npm run build", "Detected react production build intent.", true
	}
	if regexp.MustCompile(`\btest\s+react\s+components\b`).MatchString(normalizedInput) {
		return "npm test", "Detected react tests intent.", true
	}
	if regexp.MustCompile(`\binstall\s+react\s+router\b`).MatchString(normalizedInput) {
		return "npm install react-router-dom", "Detected react-router installation intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+new\s+angular\s+project\b`).MatchString(normalizedInput) {
		return "ng new my-project", "Detected angular project creation intent.", true
	}
	if regexp.MustCompile(`\bserve\s+angular\s+app\s+locally\b`).MatchString(normalizedInput) {
		return "ng serve", "Detected angular serve intent.", true
	}
	if regexp.MustCompile(`\bgenerate\s+angular\s+component\b`).MatchString(normalizedInput) {
		return "ng generate component my-comp", "Detected angular component generation intent.", true
	}
	if regexp.MustCompile(`\bgenerate\s+angular\s+service\b`).MatchString(normalizedInput) {
		return "ng generate service my-service", "Detected angular service generation intent.", true
	}
	if regexp.MustCompile(`\bbuild\s+angular\s+app\s+for\s+prod\b`).MatchString(normalizedInput) {
		return "ng build --prod", "Detected angular production build intent.", true
	}
	if regexp.MustCompile(`\brun\s+angular\s+unit\s+tests\b`).MatchString(normalizedInput) {
		return "ng test", "Detected angular unit tests intent.", true
	}
	if regexp.MustCompile(`\brun\s+angular\s+end\s+to\s+end\s+tests\b`).MatchString(normalizedInput) {
		return "ng e2e", "Detected angular e2e tests intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+new\s+nextjs\s+app\b`).MatchString(normalizedInput) {
		return "npx create-next-app@latest", "Detected nextjs app creation intent.", true
	}
	if regexp.MustCompile(`\brun\s+nextjs\s+dev\s+server\b`).MatchString(normalizedInput) {
		return "npm run dev", "Detected nextjs dev server intent.", true
	}
	if regexp.MustCompile(`\bbuild\s+nextjs\s+for\s+production\b`).MatchString(normalizedInput) {
		return "npm run build", "Detected nextjs build intent.", true
	}
	if regexp.MustCompile(`\bstart\s+nextjs\s+production\s+server\b`).MatchString(normalizedInput) {
		return "npm run start", "Detected nextjs start intent.", true
	}
	if regexp.MustCompile(`\bexport\s+nextjs\s+as\s+static\s+html\b`).MatchString(normalizedInput) {
		return "next export", "Detected nextjs static export intent.", true
	}
	if regexp.MustCompile(`\binstall\s+next\s+auth\b`).MatchString(normalizedInput) {
		return "npm install next-auth", "Detected next-auth installation intent.", true
	}
	if regexp.MustCompile(`\binitialize\s+express\s+app\b`).MatchString(normalizedInput) {
		return "npx express-generator", "Detected express app initialization intent.", true
	}
	if regexp.MustCompile(`\bstart\s+express\s+app\s+with\s+nodemon\b`).MatchString(normalizedInput) {
		return "nodemon app.js", "Detected express nodemon run intent.", true
	}
	if regexp.MustCompile(`\binstall\s+body\s+parser\s+for\s+express\b`).MatchString(normalizedInput) {
		return "npm install body-parser", "Detected body-parser installation intent.", true
	}
	if regexp.MustCompile(`\binstall\s+cors\s+middleware\b`).MatchString(normalizedInput) {
		return "npm install cors", "Detected cors installation intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+nestjs\s+project\b`).MatchString(normalizedInput) {
		return "nest new project-name", "Detected nest project creation intent.", true
	}
	if regexp.MustCompile(`\bstart\s+nestjs\s+in\s+dev\s+mode\b`).MatchString(normalizedInput) {
		return "npm run start:dev", "Detected nest dev start intent.", true
	}
	if regexp.MustCompile(`\bgenerate\s+nestjs\s+controller\b`).MatchString(normalizedInput) {
		return "nest generate controller cats", "Detected nest controller generation intent.", true
	}
	if regexp.MustCompile(`\bgenerate\s+nestjs\s+module\b`).MatchString(normalizedInput) {
		return "nest generate module cats", "Detected nest module generation intent.", true
	}
	if regexp.MustCompile(`\brun\s+nestjs\s+production\s+build\b`).MatchString(normalizedInput) {
		return "npm run build", "Detected nest build intent.", true
	}
	if regexp.MustCompile(`\brun\s+nestjs\s+unit\s+tests\b`).MatchString(normalizedInput) {
		return "npm run test", "Detected nest unit tests intent.", true
	}
	if regexp.MustCompile(`\brun\s+nestjs\s+e2e\s+tests\b`).MatchString(normalizedInput) {
		return "npm run test:e2e", "Detected nest e2e tests intent.", true
	}
	if regexp.MustCompile(`\blist\s+npm\s+packages?\s+globally\b`).MatchString(normalizedInput) {
		return "npm list -g --depth=0", "Detected list global npm packages intent.", true
	}
	if regexp.MustCompile(`\bcheck\s+for\s+npm\s+security\s+vulnerabilities\b`).MatchString(normalizedInput) {
		return "npm audit fix", "Detected npm audit fix intent.", true
	}
	if regexp.MustCompile(`\brun\s+custom\s+npm\s+script\b`).MatchString(normalizedInput) {
		return "npm run [script-name]", "Detected custom npm script run intent.", true
	}
	if regexp.MustCompile(`\binstall\s+node\s+types\s+for\s+typescript\b`).MatchString(normalizedInput) {
		return "npm install @types/node --save-dev", "Detected @types/node installation intent.", true
	}
	if regexp.MustCompile(`\bupdate\s+all\s+npm\s+packages\b`).MatchString(normalizedInput) {
		return "npm update", "Detected npm update intent.", true
	}
	if regexp.MustCompile(`\binitialize\s+npm\s+in\s+a\s+folder\b`).MatchString(normalizedInput) {
		return "npm init -y", "Detected npm init intent.", true
	}
	if regexp.MustCompile(`\binstall\s+nestjs\s+cli\s+globally\b`).MatchString(normalizedInput) {
		return "npm install -g @nestjs/cli", "Detected global nest cli installation intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+a\s+nextjs\s+page\b`).MatchString(normalizedInput) {
		return "touch pages/about.js", "Detected nextjs page creation intent.", true
	}
	if regexp.MustCompile(`\brun\s+express\s+app\s+with\s+custom\s+port\b`).MatchString(normalizedInput) {
		return "PORT=3000 node app.js", "Detected express custom port run intent.", true
	}
	if regexp.MustCompile(`\bbuild\s+angular\s+with\s+base\s+href\b`).MatchString(normalizedInput) {
		return "ng build --base-href /my-app/", "Detected angular base-href build intent.", true
	}
	if regexp.MustCompile(`\bremove\s+all\s+node_modules\s+recursively\b`).MatchString(normalizedInput) {
		return "find . -name 'node_modules' -type d -prune -exec rm -rf '{}' +", "Detected recursive node_modules cleanup intent.", true
	}
	if regexp.MustCompile(`\bcheck\s+node\.?js\s+engine\s+version\b`).MatchString(normalizedInput) {
		return "node -e 'console.log(process.version)'", "Detected node engine version check intent.", true
	}
	if regexp.MustCompile(`\bnpm\s+link\b.*\blocally\b`).MatchString(normalizedInput) {
		return "npm link", "Detected npm link intent.", true
	}
	return "", "", false
}

func parseDotnetCommonCommand(normalizedInput string) (string, string, bool) {
	if regexp.MustCompile(`\bcreate\s+new\s+dotnet\s+web\s+api\b`).MatchString(normalizedInput) {
		return "dotnet new webapi -n MyApi", "Detected dotnet webapi creation intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+new\s+dotnet\s+console\s+app\b`).MatchString(normalizedInput) {
		return "dotnet new console -n MyApp", "Detected dotnet console creation intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+new\s+dotnet\s+mvc\s+app\b`).MatchString(normalizedInput) {
		return "dotnet new mvc -n MyMvc", "Detected dotnet mvc creation intent.", true
	}
	if regexp.MustCompile(`\brun\s+dotnet\s+application\b`).MatchString(normalizedInput) {
		return "dotnet run", "Detected dotnet run intent.", true
	}
	if regexp.MustCompile(`\bbuild\s+dotnet\s+project\b`).MatchString(normalizedInput) {
		return "dotnet build", "Detected dotnet build intent.", true
	}
	if regexp.MustCompile(`\brestore\s+dotnet\s+packages\b`).MatchString(normalizedInput) {
		return "dotnet restore", "Detected dotnet restore intent.", true
	}
	if regexp.MustCompile(`\bpublish\s+dotnet\s+app\s+for\s+release\b`).MatchString(normalizedInput) {
		return "dotnet publish -c Release", "Detected dotnet publish release intent.", true
	}
	if regexp.MustCompile(`\brun\s+dotnet\s+tests\b`).MatchString(normalizedInput) {
		return "dotnet test", "Detected dotnet test intent.", true
	}
	if regexp.MustCompile(`\badd\s+nuget\s+package\b`).MatchString(normalizedInput) {
		return "dotnet add package Newtonsoft.Json", "Detected dotnet add package intent.", true
	}
	if regexp.MustCompile(`\bremove\s+nuget\s+package\b`).MatchString(normalizedInput) {
		return "dotnet remove package Newtonsoft.Json", "Detected dotnet remove package intent.", true
	}
	if regexp.MustCompile(`\blist\s+dotnet\s+installed\s+sdks\b`).MatchString(normalizedInput) {
		return "dotnet --list-sdks", "Detected dotnet SDK listing intent.", true
	}
	if regexp.MustCompile(`\blist\s+dotnet\s+installed\s+runtimes\b`).MatchString(normalizedInput) {
		return "dotnet --list-runtimes", "Detected dotnet runtimes listing intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+dotnet\s+solution\s+file\b`).MatchString(normalizedInput) {
		return "dotnet new sln", "Detected dotnet solution file creation intent.", true
	}
	if regexp.MustCompile(`\badd\s+project\s+to\s+dotnet\s+solution\b`).MatchString(normalizedInput) {
		return "dotnet sln add MyApp.csproj", "Detected add project to solution intent.", true
	}
	if regexp.MustCompile(`\bclean\s+dotnet\s+build\s+artifacts\b`).MatchString(normalizedInput) {
		return "dotnet clean", "Detected dotnet clean intent.", true
	}
	if regexp.MustCompile(`\binstall\s+dotnet\s+ef\s+tool\s+globally\b`).MatchString(normalizedInput) {
		return "dotnet tool install --global dotnet-ef", "Detected global dotnet ef tool installation intent.", true
	}
	if regexp.MustCompile(`\badd\s+entity\s+framework\s+migration\b`).MatchString(normalizedInput) {
		return "dotnet ef migrations add InitialCreate", "Detected dotnet ef migration add intent.", true
	}
	if regexp.MustCompile(`\bupdate\s+database\s+with\s+ef\b`).MatchString(normalizedInput) {
		return "dotnet ef database update", "Detected dotnet ef database update intent.", true
	}
	if regexp.MustCompile(`\bgenerate\s+ef\s+dbcontext\s+from\s+database\b`).MatchString(normalizedInput) {
		return "dotnet ef dbcontext scaffold [conn] Microsoft.EntityFrameworkCore.SqlServer", "Detected dotnet ef scaffold intent.", true
	}
	if regexp.MustCompile(`\bwatch\s+dotnet\s+project\s+for\s+changes\b`).MatchString(normalizedInput) {
		return "dotnet watch run", "Detected dotnet watch run intent.", true
	}
	if regexp.MustCompile(`\bcreate\s+dotnet\s+class\s+library\b`).MatchString(normalizedInput) {
		return "dotnet new classlib", "Detected dotnet class library creation intent.", true
	}
	if regexp.MustCompile(`\badd\s+project\s+reference\s+in\s+dotnet\b`).MatchString(normalizedInput) {
		return "dotnet add reference ../Lib/Lib.csproj", "Detected dotnet project reference add intent.", true
	}
	if regexp.MustCompile(`\bcheck\s+for\s+dotnet\s+tool\s+updates\b`).MatchString(normalizedInput) {
		return "dotnet tool update --global [tool]", "Detected dotnet tool update intent.", true
	}
	if regexp.MustCompile(`\bdotnet\s+list\s+package\s+references\b`).MatchString(normalizedInput) {
		return "dotnet list package", "Detected dotnet package references listing intent.", true
	}
	if regexp.MustCompile(`\bdotnet\s+create\s+xunit\s+test\s+project\b`).MatchString(normalizedInput) {
		return "dotnet new xunit -n MyTests", "Detected dotnet xunit project creation intent.", true
	}
	if regexp.MustCompile(`\binstall\s+dotnet\s+lambda\s+tools\b`).MatchString(normalizedInput) {
		return "dotnet tool install -g Amazon.Lambda.Tools", "Detected dotnet lambda tools installation intent.", true
	}
	if regexp.MustCompile(`\bshow\s+dotnet\s+help\s+for\s+a\s+command\b`).MatchString(normalizedInput) {
		return "dotnet [command] --help", "Detected dotnet help intent.", true
	}
	if regexp.MustCompile(`\bdotnet\s+build\s+only\s+for\s+specific\s+architecture\b`).MatchString(normalizedInput) {
		return "dotnet build -r win-x64", "Detected dotnet build with runtime architecture intent.", true
	}
	return "", "", false
}

func parseSimpleFilesystemCommand(normalizedInput string, originalInput string) (string, string, bool) {
	if command, matched := parseCreateNamedFile(originalInput); matched {
		return command, "Detected create file intent from named-file phrasing.", true
	}

	if matchesAnyPattern(normalizedInput, createDirectoryPatterns) {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "Please provide the directory name, for example: create folder \"docs\".", true
		}
		return fmt.Sprintf("mkdir -p %s", formatPathArg(target)), "Detected create directory intent.", true
	}
	if createFilePattern.MatchString(normalizedInput) {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "Please provide the file name, for example: create file \"notes.md\".", true
		}
		return fmt.Sprintf("touch %s", formatPathArg(target)), "Detected create file intent.", true
	}
	return "", "", false
}

func parseCreateNamedFile(originalInput string) (string, bool) {
	matches := namedFilePattern.FindStringSubmatch(strings.TrimSpace(originalInput))
	if len(matches) < 3 {
		return "", false
	}

	extension := strings.TrimSpace(matches[1])
	fileName := strings.TrimSpace(matches[2])
	if fileName == "" {
		return "", false
	}

	if extension != "" && !strings.Contains(fileName, ".") {
		fileName = fileName + "." + extension
	}

	return fmt.Sprintf("touch %s", formatPathArg(fileName)), true
}

func parseNavigationCommand(normalizedInput string) (string, string, bool) {
	for _, rule := range navigationRules {
		if matchesAnyPattern(normalizedInput, rule.patterns) {
			return rule.command, rule.reason, true
		}
	}
	if regexp.MustCompile(`\bfind\s+todo\s+comments?\b`).MatchString(normalizedInput) {
		return `rg "TODO" .`, "Detected TODO search intent.", true
	}
	if regexp.MustCompile(`\bshow\s+open\s+ports?\b`).MatchString(normalizedInput) {
		return "lsof -i -P | grep LISTEN", "Detected open ports intent.", true
	}
	if regexp.MustCompile(`\b(tree\s+structure|show\s+.*tree|give\s+me\s+the\s+tree\s+structure)\b`).MatchString(normalizedInput) {
		return "find . -maxdepth 3 -print", "Detected tree structure intent with portable command.", true
	}
	return "", "", false
}

func parseCommitMessageFromInput(normalizedInput string, originalInput string) string {
	index := strings.Index(normalizedInput, "with message")
	if index == -1 {
		return ""
	}
	originalLower := strings.ToLower(originalInput)
	if len(originalLower) <= index+len("with message") {
		return ""
	}
	message := strings.TrimSpace(originalInput[index+len("with message"):])
	message = strings.Trim(message, `"'`)
	if message == "" {
		return ""
	}
	return message
}

func extractQuoted(value string) string {
	matches := quotedValuePattern.FindStringSubmatch(value)
	if len(matches) >= 2 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

func extractLastWord(value string) string {
	parts := strings.Fields(strings.TrimSpace(value))
	if len(parts) == 0 {
		return ""
	}
	return strings.Trim(parts[len(parts)-1], `"'`)
}

func extractBranchName(value string) string {
	pattern := regexp.MustCompile(`(?i)\b(?:called|named)\s+([a-zA-Z0-9._/-]+)\b`)
	matches := pattern.FindStringSubmatch(strings.TrimSpace(value))
	if len(matches) >= 2 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

func formatPathArg(value string) string {
	if strings.ContainsAny(value, " \t") {
		return fmt.Sprintf("%q", value)
	}
	return value
}
