package main

import (
	"fmt"
	"os"
	"path/filepath"
	"teamocil-go/internal/command"
	"teamocil-go/internal/layout"
)

const version = "3.1.0-go"

func main() {
	var layoutFile string
	var showList, showHelp, showVersion bool
	var dryRun, debug bool

	// First, scan os.Args for flags and layout file
	args := os.Args[1:]
	var positionalArgs []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--layout", "-l":
			if i+1 < len(args) {
				layoutFile = args[i+1]
				i++
			}
		case "--list":
			showList = true
		case "--dry-run":
			dryRun = true
		case "--debug":
			debug = true
		case "--help", "-h":
			showHelp = true
		case "--version", "-v":
			showVersion = true
		default:
			// If it looks like a flag, skip
			if len(arg) > 0 && arg[0] == '-' {
				continue
			}
			positionalArgs = append(positionalArgs, arg)
		}
	}

	if showHelp {
		printHelp()
		return
	}
	if showVersion {
		printVersion()
		return
	}
	if showList {
		listLayouts()
		return
	}

	// Support using filename directly as argument (e.g. teamocil-go sample)
	if layoutFile == "" && len(positionalArgs) > 0 {
		name := positionalArgs[0]
		tryFiles := []string{
			name,
			name + ".yaml",
			name + ".yml",
			filepath.Join(os.Getenv("HOME"), ".teamocil", name+".yaml"),
			filepath.Join(os.Getenv("HOME"), ".teamocil", name+".yml"),
		}
		for _, f := range tryFiles {
			if _, err := os.Stat(f); err == nil {
				layoutFile = f
				break
			}
		}
		if layoutFile == "" {
			fmt.Printf("Layout file not found: %s\n", name)
			os.Exit(1)
		}
	}
	if layoutFile == "" {
		fmt.Println("Please specify a layout file: --layout <file.yaml> or provide a layout name directly")
		printHelp()
		os.Exit(1)
	}

	cfg, err := layout.ParseConfig(layoutFile)
	if err != nil {
		fmt.Printf("Failed to parse config: %v\n", err)
		os.Exit(1)
	}

	if len(cfg.Sessions) == 0 {
		fmt.Println("[ERROR] Config file does not contain any session or windows, cannot apply layout.")
		os.Exit(2)
	}
	for _, session := range cfg.Sessions {
		if len(session.Windows) == 0 {
			fmt.Printf("[ERROR] session '%s' does not contain any windows, cannot apply layout.\n", session.Name)
			continue
		}
		fmt.Printf("Creating session: %s\n", session.Name)
		baseIndex := session.PaneBaseIndex
		for _, win := range session.Windows {
			if len(win.Panes) == 0 {
				fmt.Printf("[ERROR] window '%s' does not contain any panes, skipping.\n", win.Name)
				continue
			}
			fmt.Printf("Creating window: %s\n", win.Name)
			cmds := []string{
				fmt.Sprintf("tmux rename-window -t %s %s", win.Name, win.Name),
				fmt.Sprintf("tmux set-window-option -t %s synchronize-panes on", win.Name),
			}
			for _, cmd := range cmds {
				if dryRun {
					fmt.Println(cmd)
				} else {
					fmt.Println(cmd)
					_ = command.RunTmuxCmd(cmd)
				}
			}
			for i, pane := range win.Panes {
				pane.Index = i
				paneCmds := pane.AsTmux(baseIndex)
				if len(paneCmds) == 0 {
					fmt.Printf("[ERROR] pane '%s' did not generate any tmux commands, skipping.\n", pane.Name)
					continue
				}
				for _, cmd := range paneCmds {
					if dryRun {
						fmt.Println(cmd)
					} else {
						fmt.Println(cmd)
						_ = command.RunTmuxCmd(cmd)
					}
				}
			}
		}
	}
	if debug {
		fmt.Println("[DEBUG] All sessions/windows/panes have been processed")
	}
}

func printHelp() {
	fmt.Println(`Usage: teamocil-go [options]

Options:
	-l, --layout <file>   Specify layout file (YAML)
	--list                List all available layout files
	--dry-run             Print tmux commands only, do not execute
	--debug               Debug mode
	-h, --help            Show help information
	-v, --version         Show version information
`)
}

func printVersion() {
	fmt.Printf("teamocil-go version %s\n", version)
}

func listLayouts() {
	files, err := filepath.Glob("*.yaml")
	if err != nil {
		fmt.Println("Failed to find layout files:", err)
		return
	}
	fmt.Println("Available layout files:")
	for _, f := range files {
		fmt.Println("  ", f)
	}
}
