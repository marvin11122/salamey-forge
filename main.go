package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func getenv(k string) string { return os.Getenv(k) }

func writeReportFiles(root string, r *Report) {
	var md strings.Builder
	r.markdown(&md)
	_ = os.WriteFile(filepath.Join(root, "REPORT.md"), []byte(md.String()), 0o644)
	b, _ := json.MarshalIndent(r, "", "  ")
	_ = os.WriteFile(filepath.Join(root, "report.json"), b, 0o644)
	var h strings.Builder
	r.html(&h)
	_ = os.WriteFile(filepath.Join(root, "report.html"), []byte(h.String()), 0o644)
}

// text/markdown/html renderers (from scanner lineage)
func (r *Report) markdown(w interface{ Write([]byte) (int, error) }) {
	fmt.Fprintf(w, "# SALAMEY FORGE Audit\n\n- Root: `%s`\n- **Health: %d/100 (%s)**\n- Files: %d · Lines: %d\n\n", r.Root, r.Health, r.Grade, r.Files, r.TotalLines)
	fmt.Fprintln(w, "## Findings")
	for _, f := range r.Findings {
		fmt.Fprintf(w, "- **%s** `%s:%d` — %s\n", f.Kind, f.Path, f.Line, f.Text)
	}
}
func (r *Report) html(w interface{ Write([]byte) (int, error) }) {
	fmt.Fprintf(w, "<!doctype html><meta charset=utf-8><title>SALAMEY FORGE</title><body style='font-family:monospace;background:#0b0b10;color:#eee;padding:2rem'><h1>✦ SALAMEY FORGE</h1><p>Health <b>%d/100 (%s)</b> · %d files · %d lines</p><pre>%s</pre></body>", r.Health, r.Grade, r.Files, r.TotalLines, htmlEscape(fmt.Sprintf("%+v", r.Findings)))
}
func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

func usage() {
	fmt.Println("SALAMEY FORGE v" + version + " — AI coding agent in your terminal (charm.land)")
	fmt.Println("Usage:")
	fmt.Println("  salamey-forge [path]                 open TUI cockpit (default)")
	fmt.Println("  salamey-forge scan [path]            deterministic repo scan (text)")
	fmt.Println("  salamey-forge scan [path] --json     scan as JSON")
	fmt.Println("  salamey-forge models                 list providers + key status")
	fmt.Println("  salamey-forge vm run FILE.svm [root] run SALAMEY VM program")
	fmt.Println("  salamey-forge vm asm                 print VM instruction set")
	fmt.Println("  salamey-forge plan [path]            beam-searched fix plan")
	fmt.Println("  salamey-forge version")
	fmt.Println("\nEnv: OPENAI_API_KEY, ANTHROPIC_API_KEY, OPENROUTER_API_KEY, XAI_API_KEY, DEEPSEEK_API_KEY")
	fmt.Println("     SALAMEY_PROVIDER, SALAMEY_MODEL, SALAMEY_BASE_URL, SALAMEY_API_KEY (OpenAI-compatible)")
}

func main() {
	args := os.Args[1:]
	cmd := "tui"
	root := "."
	format := ""
	if len(args) > 0 && args[0] == "vm" {
		runVMCLI(args[1:])
		return
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "scan", "models", "plan", "version", "--version", "-v", "help", "--help", "-h":
			cmd = args[i]
		case "--json":
			format = "json"
		default:
			if !strings.HasPrefix(args[i], "-") {
				root = args[i]
			}
		}
	}
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println("salamey-forge " + version)
		return
	case "help", "--help", "-h":
		usage()
		return
	case "models":
		p := loadConfig()
		fmt.Printf("%-22s %-42s %-28s %s\n", "PROVIDER", "BASE URL", "KEY ENV", "STATUS")
		for _, pr := range Presets {
			st := "✖ missing"
			if os.Getenv(pr.APIKey) != "" || pr.Name == "Ollama (local)" || pr.Name == "LM Studio (local)" {
				st = "✔ ready"
			}
			if pr.Name == p.Name {
				st += " ● active"
			}
			fmt.Printf("%-22s %-42s %-28s %s\n", pr.Name, pr.BaseURL, pr.APIKey, st)
		}
		return
	case "plan":
		r, err := scanRepo(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		PrintPlan(r)
		return
	case "scan":
		r, err := scanRepo(root)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		if format == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(r)
			return
		}
		fmt.Printf("✦ SALAMEY FORGE scan  health=%d/100 (%s) files=%d lines=%d findings=%d dup=%d\n", r.Health, r.Grade, r.Files, r.TotalLines, len(r.Findings), len(r.Duplicates))
		for _, f := range r.Findings[:min(30, len(r.Findings))] {
			fmt.Printf("  %-16s %s:%d %s\n", f.Kind, f.Path, f.Line, truncate(f.Text, 100))
		}
		if r.Health < 60 {
			os.Exit(2)
		}
		return
	default: // TUI
		p := loadConfig()
		prog := tea.NewProgram(newModel(root, p))
		if _, err := prog.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "tui error:", err)
			os.Exit(1)
		}
	}
}
