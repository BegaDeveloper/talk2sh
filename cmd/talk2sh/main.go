package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/BegaDeveloper/talk2sh/internal/app"
	"github.com/BegaDeveloper/talk2sh/internal/config"
	"github.com/BegaDeveloper/talk2sh/internal/version"
)

func main() {
	var oneShot string
	var autoYes bool
	var dryRun bool
	var trainDataOnly bool
	var generateModelfile string
	var showVersion bool

	flag.StringVar(&oneShot, "command", "", "Run one natural-language command and exit")
	flag.BoolVar(&autoYes, "yes", false, "Skip confirmation prompts for risky commands")
	flag.BoolVar(&dryRun, "dry-run", false, "Print generated shell command without executing it")
	flag.BoolVar(&trainDataOnly, "print-training-summary", false, "Print training dataset summary and exit")
	flag.StringVar(&generateModelfile, "generate-modelfile", "", "Generate an Ollama Modelfile at the provided path and exit")
	flag.BoolVar(&showVersion, "version", false, "Print version information and exit")
	flag.Parse()

	if showVersion {
		fmt.Println(version.String())
		return
	}

	// Allow short natural-language one-shot usage without flags:
	// talk2sh run this project
	if oneShot == "" && len(flag.Args()) > 0 {
		oneShot = strings.TrimSpace(strings.Join(flag.Args(), " "))
	}

	cfg := config.Load()
	cfg.AutoYes = autoYes
	cfg.DryRun = dryRun

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := app.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize talk2sh: %v\n", err)
		os.Exit(1)
	}

	if trainDataOnly {
		if err := application.PrintTrainingSummary(); err != nil {
			fmt.Fprintf(os.Stderr, "failed to print training summary: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if generateModelfile != "" {
		if err := application.GenerateOllamaModelfile(generateModelfile); err != nil {
			fmt.Fprintf(os.Stderr, "failed to generate modelfile: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Ollama Modelfile generated at %s\n", generateModelfile)
		return
	}

	if oneShot != "" {
		if err := application.HandleInput(ctx, oneShot); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := application.RunREPL(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
