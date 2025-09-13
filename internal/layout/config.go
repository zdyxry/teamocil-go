package layout

import (
	"fmt"
	"os"
	"strings"
	"teamocil-go/internal/tmux"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Sessions []tmux.Session `yaml:"sessions"`
	Session  tmux.Session   `yaml:"session"` // Compatible with single session
}

func ParseConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	// Compatible with single session configuration
	if len(cfg.Sessions) == 0 && cfg.Session.Name != "" {
		cfg.Sessions = append(cfg.Sessions, cfg.Session)
	}
	// Compatible with top-level windows configuration
	if len(cfg.Sessions) == 0 && cfg.Session.Name == "" {
		// Try to parse top-level windows
		var raw map[string]interface{}
		if err := yaml.Unmarshal(data, &raw); err == nil {
			if windows, ok := raw["windows"]; ok {
				winArr, ok := windows.([]interface{})
				if ok {
					var winList []tmux.Window
					homeDir, _ := os.UserHomeDir()
					for _, winRaw := range winArr {
						winMap, ok := winRaw.(map[string]interface{})
						if !ok {
							continue
						}
						var win tmux.Window
						if name, ok := winMap["name"].(string); ok {
							win.Name = name
						}
						if layout, ok := winMap["layout"].(string); ok {
							win.Layout = layout
						}
						var winRoot string
						if root, ok := winMap["root"].(string); ok {
							winRoot = root
							if winRoot == "~" {
								winRoot = homeDir
							} else if strings.HasPrefix(winRoot, "~/") {
								winRoot = strings.Replace(winRoot, "~", homeDir, 1)
							}
						}
						panesRaw, ok := winMap["panes"]
						if ok {
							var newPanes []tmux.Pane
							switch panes := panesRaw.(type) {
							case []interface{}:
								for _, p := range panes {
									switch v := p.(type) {
									case string:
										newPanes = append(newPanes, tmux.Pane{Commands: []string{v}, Root: winRoot})
									case map[string]interface{}:
										paneBytes, _ := yaml.Marshal(v)
										var paneObj tmux.Pane
										_ = yaml.Unmarshal(paneBytes, &paneObj)
										if paneObj.Root == "" {
											paneObj.Root = winRoot
										}
										newPanes = append(newPanes, paneObj)
									}
								}
							}
							win.Panes = newPanes
						}
						winList = append(winList, win)
					}
					sessionName := fmt.Sprintf("teamocil-session-%d", os.Getpid())
					defaultSession := tmux.Session{
						Name:    sessionName,
						Windows: winList,
					}
					cfg.Sessions = append(cfg.Sessions, defaultSession)
				}
			}
		}
	}
	return &cfg, nil
}
