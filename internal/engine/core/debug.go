package core

import (
	"os"
	"strings"
	"sync"
)

var (
	debugOnce    sync.Once
	debugEnabled bool
)

func IsDebugEnabled() bool {
	debugOnce.Do(func() {
		value := strings.ToLower(strings.TrimSpace(os.Getenv("DEBUG")))
		debugEnabled = value == "true" || value == "1" || value == "yes" || value == "on"
	})

	return debugEnabled
}
