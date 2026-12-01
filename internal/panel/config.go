package panel

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the panel's own file. It does not belong to the audio services.
type Config struct {
	Target string `yaml:"target"`
}

// Load reads gui.yaml. A missing file uses the local dashboard.
func Load(path string) (Config, error) {
	c := Config{Target: "http://127.0.0.1:4680"}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return c, fmt.Errorf("gui config: %w", err)
	}
	if err := yaml.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("gui config %s: %w", path, err)
	}
	if c.Target == "" {
		c.Target = "http://127.0.0.1:4680"
	}
	c.Target = NormalizeTarget(c.Target)
	return c, nil
}

// Save writes the dashboard URL.
func Save(path string, c Config) error {
	c.Target = NormalizeTarget(c.Target)
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// NormalizeTarget adds http:// when the scheme is missing and drops a trailing slash.
func NormalizeTarget(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "http://127.0.0.1:4680"
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	return strings.TrimRight(s, "/")
}
