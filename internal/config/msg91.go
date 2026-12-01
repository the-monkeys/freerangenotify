package config

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/the-monkeys/freerangenotify/internal/domain/channelconnection"
)

func (c MSG91ProviderConfig) ConnectionConfig() (*channelconnection.MSG91ConnectionConfig, error) {
	out := &channelconnection.MSG91ConnectionConfig{Limits: c.Limits}
	if c.TemplatesJSON == "" {
		return out, nil
	}
	if len(c.TemplatesJSON) > 128000 {
		return nil, fmt.Errorf("MSG91 template configuration is too large")
	}
	decoder := json.NewDecoder(strings.NewReader(c.TemplatesJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&out.Templates); err != nil {
		return nil, fmt.Errorf("MSG91 templates_json must contain registered template bindings")
	}
	var extra interface{}
	if decoder.Decode(&extra) != io.EOF {
		return nil, fmt.Errorf("MSG91 templates_json must contain one JSON value")
	}
	return out, nil
}
