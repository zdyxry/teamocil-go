package main

import (
	"flag"
	"fmt"
	"os"
	"teamocil-go/internal/command"
	"teamocil-go/internal/layout"
)

func main() {
	config := flag.String("config", "", "YAML config file path")
	debug := flag.Bool("debug", false, "Debug mode (print commands only, do not execute)")
	flag.Parse()

	if *config == "" {
		fmt.Println("Please specify the config file path: --config layout.yaml")
		os.Exit(1)
	}

	cfg, err := layout.ParseConfig(*config)
	if err != nil {
		fmt.Printf("Failed to parse config: %v\n", err)
		os.Exit(1)
	}

	for _, session := range cfg.Sessions {
		fmt.Printf("Creating session: %s\n", session.Name)
		baseIndex := session.PaneBaseIndex
		for _, win := range session.Windows {
			fmt.Printf("Creating window: %s\n", win.Name)
			// Support window rename command
			renameCmd := fmt.Sprintf("tmux rename-window -t %s %s", win.Name, win.Name)
			setOptionCmd := fmt.Sprintf("tmux set-window-option -t %s synchronize-panes on", win.Name)
			_ = command.RunTmuxCmd(renameCmd, *debug)
			_ = command.RunTmuxCmd(setOptionCmd, *debug)
			for i, pane := range win.Panes {
				pane.Index = i
				cmds := pane.AsTmux(baseIndex)
				for _, cmd := range cmds {
					_ = command.RunTmuxCmd(cmd, *debug)
				}
			}
		}
	}
	if *debug {
		fmt.Println("[DEBUG] All sessions/windows/panes have been processed")
	}
}
