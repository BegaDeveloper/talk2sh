package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/BegaDeveloper/talk2sh/internal/config"
	"github.com/BegaDeveloper/talk2sh/internal/domain"
	"github.com/BegaDeveloper/talk2sh/internal/execution"
	"github.com/BegaDeveloper/talk2sh/internal/parser"
	"github.com/BegaDeveloper/talk2sh/internal/project"
	"github.com/BegaDeveloper/talk2sh/internal/safety"
	"github.com/BegaDeveloper/talk2sh/internal/version"
)

type Application struct {
	config        config.Config
	intentParser  parser.IntentParser
	ruleParser    parser.IntentParser
	executor      *execution.Executor
	trainingStore *parser.TrainingStore
}

type deterministicDomainRule struct {
	name    string
	pattern *regexp.Regexp
}

var deterministicDomainRules = []deterministicDomainRule{
	{name: "project core task", pattern: regexp.MustCompile(`\b(run|start|build|compile|test|install)\b.*\bproject\b`)},
	{name: "git domain", pattern: regexp.MustCompile(`\b(git|commit|branch|rebase|stash|push|pull|history|log)\b`)},
	{name: "node domain", pattern: regexp.MustCompile(`\b(node|npm|pnpm|yarn|angular|react|vue|next|nestjs|express)\b`)},
	{name: "dotnet domain", pattern: regexp.MustCompile(`\b(dotnet|nuget|entity\s+framework|ef)\b`)},
	{name: "filesystem domain", pattern: regexp.MustCompile(`\b(file|folder|directory|delete|remove|create|mkdir|touch|ls|pwd)\b`)},
}

func New(cfg config.Config) (*Application, error) {
	trainingStore, err := parser.NewTrainingStore(cfg.TrainingDataFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			trainingStore = parser.NewEmptyTrainingStore()
		} else {
			return nil, fmt.Errorf("load training data: %w", err)
		}
	}

	var commandCatalogStore *parser.TrainingStore
	if _, statError := os.Stat(cfg.CommandCatalogFile); statError == nil {
		catalogStore, catalogError := parser.NewTrainingStore(cfg.CommandCatalogFile)
		if catalogError != nil {
			if !errors.Is(catalogError, os.ErrNotExist) {
				return nil, fmt.Errorf("load command catalog: %w", catalogError)
			}
		} else {
			commandCatalogStore = catalogStore
		}
	}

	ruleParser := parser.NewRuleParser()
	parsers := []parser.IntentParser{
		ruleParser,
	}
	parsers = append(parsers, parser.NewOllamaParser(cfg.OllamaURL, cfg.OllamaModel, cfg.CommandTimeoutSecs, trainingStore, commandCatalogStore, cfg.MaxPromptExamples, cfg.MaxCatalogExamples))

	return &Application{
		config:        cfg,
		intentParser:  parser.NewChainParser(parsers...),
		ruleParser:    ruleParser,
		executor:      execution.NewExecutor(),
		trainingStore: trainingStore,
	}, nil
}

func (application *Application) PrintTrainingSummary() error {
	fmt.Printf("training examples loaded: %d\n", application.trainingStore.Count())
	fmt.Printf("training file: %s\n", application.config.TrainingDataFile)
	return nil
}

func (application *Application) RunREPL(ctx context.Context) error {
	fmt.Println(version.String())
	fmt.Println("Type your instruction in English (or type 'exit' to quit).")

	reader := bufio.NewReader(os.Stdin)
	for {
		select {
		case <-ctx.Done():
			fmt.Println()
			return nil
		default:
		}

		fmt.Print("talk2sh> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println()
				return nil
			}
			if errors.Is(err, os.ErrClosed) {
				return nil
			}
			return err
		}
		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}
		if input == "exit" || input == "quit" {
			return nil
		}

		if err := application.HandleInput(ctx, input); err != nil {
			fmt.Printf("error: %v\n", err)
		}
	}
}

func (application *Application) HandleInput(ctx context.Context, input string) error {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("read current directory: %w", err)
	}

	intent, err := application.parseIntent(ctx, input, workingDirectory)
	if err != nil {
		return fmt.Errorf("parse natural language intent: %w", err)
	}

	projectDecision := project.DetectTaskFromInput(input, workingDirectory)
	shouldApplyProjectOverride := strings.TrimSpace(intent.ShellCommand) == "" || !isExplicitEcosystemInput(input)
	if shouldApplyProjectOverride && projectDecision.Matched && strings.TrimSpace(projectDecision.Command) != "" {
		intent.ShellCommand = projectDecision.Command
		intent.Reason = "Project-aware command selected from repository type."
		intent.Source = domain.ParseSourceRules
		intent.Confidence = 0.99
		intent.Risky = safety.IsRiskyCommand(projectDecision.Command)
	} else if shouldApplyProjectOverride && projectDecision.Matched && strings.TrimSpace(projectDecision.Clarification) != "" {
		intent.ShellCommand = ""
		intent.Reason = projectDecision.Clarification
		intent.Source = domain.ParseSourceRules
		intent.Confidence = 0.99
		intent.Risky = false
	}

	if strings.TrimSpace(intent.ShellCommand) == "" {
		if strings.TrimSpace(intent.Reason) != "" {
			fmt.Println(intent.Reason)
		} else if application.config.StrictMode && isDeterministicDomainInput(input) {
			fmt.Println("I recognized this as a Node/.NET/Git/filesystem request, but could not match a safe rule. Rephrase with explicit target details.")
		} else {
			fmt.Println("I could not confidently map that to a shell command.")
		}
		return nil
	}

	intent.ShellCommand = application.rewriteFileCreateThenAddIfNeeded(input, intent.ShellCommand)

	fmt.Printf("Generated command: %s\n", intent.ShellCommand)
	if strings.TrimSpace(intent.Reason) != "" {
		fmt.Printf("Reason: %s\n", intent.Reason)
	}
	fmt.Printf("Source: %s | confidence: %.2f\n", intent.Source, intent.Confidence)

	isRisky := intent.Risky || safety.IsRiskyCommand(intent.ShellCommand)
	if application.config.DryRun {
		fmt.Println("Dry run enabled: command not executed.")
		return nil
	}

	if isRisky && !application.config.AutoYes {
		confirmed, promptError := askForConfirmation(fmt.Sprintf("Are you sure, you are going to delete this file or resource ? (y/n): "))
		if promptError != nil {
			return promptError
		}
		if !confirmed {
			fmt.Println("Command cancelled.")
			return nil
		}
	}

	executionContext, cancel := context.WithTimeout(ctx, time.Duration(application.config.CommandTimeoutSecs)*time.Second)
	defer cancel()

	result, err := application.executor.Execute(executionContext, intent.ShellCommand)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		fmt.Printf("command exited with code %d\n", result.ExitCode)
	}
	return nil
}

func (application *Application) parseIntent(ctx context.Context, input string, workingDirectory string) (domain.Intent, error) {
	if application.config.StrictMode && isDeterministicDomainInput(input) {
		ruleIntent, err := application.ruleParser.Parse(ctx, input, workingDirectory)
		if err != nil {
			return domain.Intent{}, err
		}
		if strings.TrimSpace(ruleIntent.ShellCommand) != "" {
			return ruleIntent, nil
		}

		// Strict mode keeps rules first, but allows AI fallback for phrasing/typo variations.
		aiIntent, aiErr := application.intentParser.Parse(ctx, input, workingDirectory)
		if aiErr != nil {
			return ruleIntent, nil
		}
		if strings.TrimSpace(aiIntent.ShellCommand) != "" {
			return aiIntent, nil
		}
		return ruleIntent, nil
	}
	return application.intentParser.Parse(ctx, input, workingDirectory)
}

func isDeterministicDomainInput(input string) bool {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))
	if normalizedInput == "" {
		return false
	}
	for _, rule := range deterministicDomainRules {
		if rule.pattern.MatchString(normalizedInput) {
			return true
		}
	}
	return false
}

func isExplicitEcosystemInput(input string) bool {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))
	if normalizedInput == "" {
		return false
	}
	return regexp.MustCompile(`\b(dotnet|nuget|entity\s+framework|ef|angular|react|nextjs|next\.?js|nestjs|nest|express|npm|pnpm|yarn)\b`).MatchString(normalizedInput)
}

func (application *Application) rewriteFileCreateThenAddIfNeeded(input string, shellCommand string) string {
	trimmedCommand := strings.TrimSpace(shellCommand)
	if !strings.HasPrefix(trimmedCommand, "git add ") {
		return shellCommand
	}

	targetPath := strings.TrimSpace(strings.TrimPrefix(trimmedCommand, "git add "))
	if strings.Contains(targetPath, " ") {
		return shellCommand
	}
	targetPath = strings.Trim(targetPath, `"'`)
	if targetPath == "" {
		return shellCommand
	}
	if _, err := os.Stat(targetPath); err == nil {
		return shellCommand
	}

	normalizedInput := strings.ToLower(strings.TrimSpace(input))
	if strings.Contains(normalizedInput, "create") || strings.Contains(normalizedInput, "add a") || strings.Contains(normalizedInput, "add an") {
		return fmt.Sprintf("touch %q && %s", targetPath, trimmedCommand)
	}
	return shellCommand
}

func (application *Application) GenerateOllamaModelfile(outputPath string) error {
	matches := application.trainingStore.TopMatches("run project commit delete file git status install dependencies", 64)
	builder := strings.Builder{}
	builder.WriteString("FROM ")
	builder.WriteString(application.config.OllamaModel)
	builder.WriteString("\n\n")
	builder.WriteString("SYSTEM You convert natural language terminal requests to one zsh command. Return strict JSON with keys: command, reason, confidence, risky.\n\n")
	builder.WriteString("# Few-shot examples loaded from training data\n")

	for _, example := range matches {
		builder.WriteString("MESSAGE user ")
		builder.WriteString(strconvQuote(example.Input))
		builder.WriteString("\n")
		builder.WriteString("MESSAGE assistant ")
		builder.WriteString(strconvQuote(fmt.Sprintf(`{"command":%q,"reason":"training example match","confidence":0.99,"risky":%t}`, example.Command, example.Risky)))
		builder.WriteString("\n")
	}

	parentDirectory := filepath.Dir(outputPath)
	if parentDirectory != "." {
		if err := os.MkdirAll(parentDirectory, 0o755); err != nil {
			return fmt.Errorf("create modelfile directory: %w", err)
		}
	}
	if err := os.WriteFile(outputPath, []byte(builder.String()), 0o644); err != nil {
		return fmt.Errorf("write modelfile: %w", err)
	}
	return nil
}

func strconvQuote(value string) string {
	return fmt.Sprintf("%q", value)
}

func askForConfirmation(prompt string) (bool, error) {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return false, fmt.Errorf("read confirmation: %w", err)
	}
	normalized := strings.ToLower(strings.TrimSpace(response))
	return normalized == "y" || normalized == "yes", nil
}
