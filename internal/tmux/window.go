package tmux

type Window struct {
	Name   string
	Layout string
	Panes  []Pane
}
