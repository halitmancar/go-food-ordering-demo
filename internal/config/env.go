package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Only explicit files are read. Values are never evaluated as shell input.
func (o *Options) settings() error {
	f, err := os.Open(o.Env)
	if err != nil {
		return err
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("invalid settings line")
		}
		v = strings.Trim(strings.TrimSpace(v), "\"'")
		switch strings.TrimSpace(k) {
		case "OPENAI_API_KEY":
			o.Key = v
		case "OPENAI_MODEL":
			if o.Model == "" && v != "" {
				o.Model = "openai:" + v
			}
		}
	}
	return scan.Err()
}
