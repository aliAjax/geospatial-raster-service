package config

import (
	"os"
	"strings"
)

func EnvSnapshot() map[string]string {
	out := map[string]string{}
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "GEORASTER_") {
			parts := strings.SplitN(e, "=", 2)
			if len(parts) == 2 {
				out[parts[0]] = parts[1]
			}
		}
	}
	return out
}
func RedactedSnapshot() map[string]string {
	out := EnvSnapshot()
	for k := range out {
		if strings.Contains(strings.ToLower(k), "secret") || strings.Contains(strings.ToLower(k), "password") {
			out[k] = "[REDACTED]"
		}
	}
	return out
}
