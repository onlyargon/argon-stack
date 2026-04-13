package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/onlyargon/argon-stack/internal/cli"
)

//go:embed all:templates
var templates embed.FS

func Generate(cfg *cli.Config) error {
	fmt.Println()
	fmt.Println("  ⚡ Scaffolding project...")

	if err := os.MkdirAll(cfg.ProjectDir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	layers := []string{"base"}
	if cfg.UseConvex {
		layers = append(layers, "convex")
	}
	if cfg.UseClerk {
		layers = append(layers, "clerk")
	}
	if cfg.UseShadcn {
		layers = append(layers, "shadcn")
	}
	if cfg.UseStarter {
		layers = append(layers, "starter")
	}

	data := map[string]any{
		"ProjectName": cfg.ProjectName,
		"UseConvex":   cfg.UseConvex,
		"UseClerk":    cfg.UseClerk,
		"UseShadcn":   cfg.UseShadcn,
		"UseStarter":  cfg.UseStarter,
	}

	for _, layer := range layers {
		prefix := "templates/" + layer
		err := fs.WalkDir(templates, prefix, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			rel, _ := filepath.Rel(prefix, path)
			dest := filepath.Join(cfg.ProjectDir, rel)

			// .tmpl files get rendered, others get copied directly
			if strings.HasSuffix(path, ".tmpl") {
				dest = strings.TrimSuffix(dest, ".tmpl")
				return renderTemplate(path, dest, data)
			}
			return copyFile(path, dest)
		})
		if err != nil {
			return fmt.Errorf("layer %s: %w", layer, err)
		}
		fmt.Printf("  ✓ %s\n", layer)
	}

	fmt.Println()
	fmt.Println("  📦 Installing dependencies with pnpm...")
	if err := runCmd(cfg.ProjectDir, "pnpm", "install"); err != nil {
		fmt.Println("  ⚠  pnpm install failed — run it manually after fixing env")
	}

	if cfg.UseShadcn {
		fmt.Println("  🎨 Initializing shadcn/ui...")
		if err := runCmd(cfg.ProjectDir, "pnpx", "shadcn@latest", "init", "-y", "-d"); err != nil {
			fmt.Println("  ⚠  shadcn init failed — run `pnpx shadcn@latest init` manually")
		}
	}

	if cfg.UseConvex {
		fmt.Println()
		fmt.Println("  💡 Run `pnpx convex dev` to start Convex after setting env vars.")
	}

	printNextSteps(cfg)
	return nil
}

func renderTemplate(srcPath, destPath string, data map[string]any) error {
	content, err := templates.ReadFile(srcPath)
	if err != nil {
		return err
	}

	funcMap := template.FuncMap{
		"lower": strings.ToLower,
	}

	tmpl, err := template.New(filepath.Base(srcPath)).Funcs(funcMap).Parse(string(content))
	if err != nil {
		return fmt.Errorf("parse template %s: %w", srcPath, err)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return tmpl.Execute(f, data)
}

func copyFile(srcPath, destPath string) error {
	content, err := templates.ReadFile(srcPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	return os.WriteFile(destPath, content, 0644)
}

func runCmd(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func printNextSteps(cfg *cli.Config) {
	fmt.Println()
	fmt.Println("  ✅ Done! Next steps:")
	fmt.Println()
	fmt.Printf("    1. cd %s\n", cfg.ProjectName)

	step := 2

	if cfg.UseClerk || cfg.UseConvex {
		fmt.Printf("    %d. Copy your env file:\n", step)
		fmt.Println("       cp .env.example .env.local")
		step++
	}

	if cfg.UseClerk {
		fmt.Printf("    %d. Add your Clerk keys to .env.local:\n", step)
		fmt.Println("       - NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY")
		fmt.Println("       - CLERK_SECRET_KEY")
		if cfg.UseConvex {
			fmt.Println("       - CLERK_JWT_ISSUER_DOMAIN")
		}
		step++
	}

	if cfg.UseConvex {
		fmt.Printf("    %d. Add your Convex values to .env.local:\n", step)
		fmt.Println("       - NEXT_PUBLIC_CONVEX_URL")
		fmt.Println("       - CONVEX_DEPLOYMENT")
		step++

		fmt.Printf("    %d. Start Convex in one terminal:\n", step)
		fmt.Println("       pnpx convex dev")
		step++
	}

	fmt.Printf("    %d. Start the app:\n", step)
	fmt.Println("       pnpm dev")
	step++

	if cfg.UseClerk {
		fmt.Printf("    %d. Open http://localhost:3000/sign-up to create your first user.\n", step)
	} else {
		fmt.Printf("    %d. Open http://localhost:3000.\n", step)
	}
	fmt.Println()
}
