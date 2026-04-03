package domain

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type ClaudeCodeSpinnerVerbs struct {
	Mode  string   `json:"mode"`
	Verbs []string `json:"verbs"`
}

func GetClaudeCodeUserSettingsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".claude", "settings.json"), nil
}

func LoadClaudeCodeUserSettings() (map[string]any, error) {
	path, err := GetClaudeCodeUserSettingsPath()
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var settings map[string]any
	if err = json.Unmarshal(content, &settings); err != nil {
		return nil, err
	}
	return settings, nil
}

func SaveClaudeCodeUserSettings(settings map[string]any) error {
	path, err := GetClaudeCodeUserSettingsPath()
	if err != nil {
		return err
	}

	updatedContent, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	if err = os.WriteFile(path, updatedContent, 0o644); err != nil {
		return err
	}
	return nil
}
