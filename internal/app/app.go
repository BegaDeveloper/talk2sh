package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/your-org/talk2sh/internal/config"
	"github.com/your-org/talk2sh/internal/execution"
	"github.com/your-org/talk2sh/internal/parser"
	"github.com/your-org/talk2sh/internal/safety"
)

type Application struct {
	config        config.Config
	intentParser  parser.IntentParser
	executor      *execution.Executor
	trainingStore *parser.TrainingStore
}

func New(cfg config.Config) (*Application, error) {
	trainingStore, err := parser.NewTrainingStore(cfg.TrainingDataFile)
	if err != nil {
		return nil, fmt.Errorf("load training data: %w", err)
	}

	parsers := []parser.IntentParser{
		parser.NewRuleParser(),
	}
	if cfg.OllamaEnabled {
		parsers = append(parsers, parser.NewOllamaParser(cfg.OllamaURL, cfg.OllamaModel, cfg.CommandTimeoutSecs, trainingStore, cfg.MaxPromptExamples))
	}

	return &Application{
		config:        cfg,
		intentParser:  parser.NewChainParser(parsers...),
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
	fmt.Println("talk2sh - Natural English terminal")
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

	intent, err := application.intentParser.Parse(ctx, input, workingDirectory)
	if err != nil {
		return fmt.Errorf("parse natural language intent: %w", err)
	}
	if strings.TrimSpace(intent.ShellCommand) == "" {
		fmt.Println("I could not confidently map that to a shell command.")
		return nil
	}

	fmt.Printf("Generated command: %s\n", intent.ShellCommand)
	if strings.TrimSpace(intent.Reason) != "" {
		fmt.Printf("Reason: %s\n", intent.Reason)
	}
	fmt.Printf("Source: %s | confidence: %.2f\n", intent.Source, intent.Confidence)

	isRisky := intent.Risky || safety.IsRiskyCommand(intent.ShellCommand)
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

	if application.config.DryRun {
		fmt.Println("Dry run enabled: command not executed.")
		return nil
	}

	executionContext, cancel := context.WithTimeout(ctx, time.Duration(application.config.CommandTimeoutSecs)*time.Second)
	defer cancel()

	result, err := application.executor.Execute(executionContext, intent.ShellCommand)
	if err != nil {
		return err
	}

	if strings.TrimSpace(result.Stdout) != "" {
		fmt.Print(result.Stdout)
	}
	if strings.TrimSpace(result.Stderr) != "" {
		fmt.Fprint(os.Stderr, result.Stderr)
	}
	if result.ExitCode != 0 {
		fmt.Printf("command exited with code %d\n", result.ExitCode)
	}
	return nil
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
