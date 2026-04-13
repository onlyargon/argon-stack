package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ProjectName string
	ProjectDir  string
	UseConvex   bool
	UseClerk    bool
	UseShadcn   bool
	UseStarter  bool
}

func Run() (*Config, error) {
	reader := bufio.NewReader(os.Stdin)

	printBanner()

	name, err := askString(reader, "Project name", "my-app")
	if err != nil {
		return nil, err
	}

	dir, err := filepath.Abs(name)
	if err != nil {
		return nil, err
	}

	if info, _ := os.Stat(dir); info != nil {
		entries, _ := os.ReadDir(dir)
		if len(entries) > 0 {
			return nil, fmt.Errorf("directory %q already exists and is not empty", name)
		}
	}

	useConvex, err := askBool(reader, "Add Convex (backend + realtime DB)?", true)
	if err != nil {
		return nil, err
	}

	useClerk, err := askBool(reader, "Add Clerk (auth + protected routes)?", true)
	if err != nil {
		return nil, err
	}

	useShadcn, err := askBool(reader, "Add shadcn/ui v2 (Base UI primitives)?", true)
	if err != nil {
		return nil, err
	}

	useStarter, err := askBool(reader, "Add starter pages (landing, auth, dashboard)?", true)
	if err != nil {
		return nil, err
	}

	if useStarter && !useClerk {
		fmt.Println("\n  ⚠  Starter pages require Clerk — enabling Clerk automatically.")
		useClerk = true
	}

	cfg := &Config{
		ProjectName: name,
		ProjectDir:  dir,
		UseConvex:   useConvex,
		UseClerk:    useClerk,
		UseShadcn:   useShadcn,
		UseStarter:  useStarter,
	}

	printSummary(cfg)

	ok, err := askBool(reader, "Proceed?", true)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("aborted")
	}

	return cfg, nil
}

func printBanner() {
	fmt.Println()
	fmt.Println("  ╭──────────────────────────────────╮")
	fmt.Println("  │        ⚡ argon-stack             │")
	fmt.Println("  │   Next.js · Convex · Clerk · UI  │")
	fmt.Println("  ╰──────────────────────────────────╯")
	fmt.Println()
}

func printSummary(cfg *Config) {
	fmt.Println()
	fmt.Println("  ── Summary ──────────────────────────")
	fmt.Printf("  Project:    %s\n", cfg.ProjectName)
	fmt.Printf("  Directory:  %s\n", cfg.ProjectDir)
	fmt.Printf("  Convex:     %s\n", boolIcon(cfg.UseConvex))
	fmt.Printf("  Clerk:      %s\n", boolIcon(cfg.UseClerk))
	fmt.Printf("  shadcn/ui:  %s\n", boolIcon(cfg.UseShadcn))
	fmt.Printf("  Starter:    %s\n", boolIcon(cfg.UseStarter))
	fmt.Println("  ─────────────────────────────────────")
	fmt.Println()
}

func boolIcon(b bool) string {
	if b {
		return "✓"
	}
	return "✗"
}

func askString(r *bufio.Reader, label, fallback string) (string, error) {
	fmt.Printf("  %s (%s): ", label, fallback)
	input, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	input = strings.TrimSpace(input)
	if input == "" {
		return fallback, nil
	}
	return input, nil
}

func askBool(r *bufio.Reader, label string, fallback bool) (bool, error) {
	hint := "Y/n"
	if !fallback {
		hint = "y/N"
	}
	fmt.Printf("  %s [%s]: ", label, hint)
	input, err := r.ReadString('\n')
	if err != nil {
		return false, err
	}
	input = strings.TrimSpace(strings.ToLower(input))
	switch input {
	case "":
		return fallback, nil
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return fallback, nil
	}
}
