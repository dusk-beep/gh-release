package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	// "time"

	tea "charm.land/bubbletea/v2"

	"gh-release/internal/cache"
	"gh-release/internal/config"
	"gh-release/internal/provider"
	forgejoprovider "gh-release/internal/provider/forgejo"
	githubprovider "gh-release/internal/provider/github"
	gitlabprovider "gh-release/internal/provider/gitlab"
	"gh-release/internal/repository"
	"gh-release/internal/service"
	"gh-release/internal/ui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "add":
			return runAdd(ctx, args[1:])

		case "help", "--help", "-h":
			printUsage()
			return nil
		}
	}

	// loc, _ := time.LoadLocation("Asia/Kolkata")
	// now := time.Now().In(loc)

	// deadline := time.Date(now.Year(), now.Month(), now.Day(), 21, 30, 0, 0, loc)
	//
	// if now.Before(deadline) {
	//      return nil
	// }

	flags := flag.NewFlagSet("gh-release", flag.ContinueOnError)
	flags.SetOutput(os.Stdout)
	flags.Usage = printUsage

	configPath := flags.String(
		"config",
		config.DefaultPath(),
		"configuration file",
	)

	if err := flags.Parse(args); err != nil {
		return err
	}

	remaining := flags.Args()

	if len(remaining) > 0 {
		switch remaining[0] {
		case "add":
			return runAddWithConfig(ctx, *configPath, remaining[1:])

		case "help", "--help", "-h":
			printUsage()
			return nil

		default:
			return fmt.Errorf("unknown command %q", remaining[0])
		}
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}

	registry := provider.NewRegistry()

	githubProvider, err := githubprovider.New(cfg.GitHub.Token)
	if err != nil {
		return fmt.Errorf("initialize github provider: %w", err)
	}

	registry.Register(githubProvider)
	registry.Register(gitlabprovider.New(cfg.GitLab.Token))
	registry.Register(forgejoprovider.New(cfg.Forgejo.Token))

	svc := service.New(registry, cfg.Concurrency)

	// Load the cache before building the UI: it seeds the table so the
	// app renders instantly and keeps showing data when fetches fail.
	c := cache.Load(cache.DefaultPath())

	m := ui.New(svc, cfg.Models(), c, cfg.DownloadDir)

	if _, err := tea.NewProgram(m).Run(); err != nil {
		return err
	}

	return nil
}

func runAdd(ctx context.Context, args []string) error {
	return runAddWithConfig(ctx, config.DefaultPath(), args)
}

func runAddWithConfig(
	ctx context.Context,
	configPath string,
	args []string,
) error {
	flags := flag.NewFlagSet("gh-release add", flag.ContinueOnError)
	flags.SetOutput(os.Stdout)
	flags.Usage = addUsage

	if err := flags.Parse(args); err != nil {
		return err
	}

	args = flags.Args()

	if len(args) != 1 {
		flags.Usage()
		return fmt.Errorf("expected exactly one repository URL")
	}

	repo, err := repository.Parse(ctx, args[0])
	if err != nil {
		return err
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	if err := cfg.AddRepository(repo); err != nil {
		return err
	}

	if err := config.Save(configPath, cfg); err != nil {
		return err
	}

	fmt.Printf(
		"added %s/%s (%s)\n",
		repo.Host,
		repo.FullName(),
		repo.Provider,
	)

	return nil
}

func printUsage() {
	fmt.Println(`gh-release - Git release tracker

Usage:
  gh-release [flags]
  gh-release add [flags] <repository-url>

Commands:
  add       Add a repository to track

Flags:
  -config string
            configuration file

Examples:
  gh-release
  gh-release add https://github.com/charmbracelet/bubbletea
  gh-release add https://gitlab.com/gitlab-org/gitlab
  gh-release add https://codeberg.org/forgejo/forgejo
  gh-release --config ~/.config/gh-release/config.toml`)
}

func addUsage() {
	fmt.Println(`Usage:
  gh-release add [flags] <repository-url>

Add a repository to the release tracker.

Supported repositories:
  https://github.com/owner/repository
  https://gitlab.com/owner/repository
  https://codeberg.org/owner/repository

Flags:`)
	fmt.Println("  -config string")
	fmt.Println("            configuration file")
}
