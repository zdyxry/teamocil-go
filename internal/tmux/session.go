package tmux

type Session struct {
	Name          string   `yaml:"name"`
	PaneBaseIndex int      `yaml:"pane_base_index"`
	Windows       []Window `yaml:"windows"`
}
