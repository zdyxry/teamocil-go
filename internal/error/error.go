package errorx

import "fmt"

type ConfigError struct {
	Msg string
}

func (e *ConfigError) Error() string {
	return fmt.Sprintf("Config error: %s", e.Msg)
}
