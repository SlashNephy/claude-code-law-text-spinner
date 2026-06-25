package main

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"claude-code-law-text-spinner/domain"
)

const (
	CIVIL_CODE_LAW_ID   = "129AC0000000089" // 民法
	CONSTITUTION_LAW_ID = "321CONSTITUTION" // 日本国憲法
)

func main() {
	ctx := context.Background()
	if err := do(ctx, CIVIL_CODE_LAW_ID, DisplayFormatFull); err != nil {
		slog.Error("operation failed", "error", err.Error())
		os.Exit(1)
	}
}

func do(ctx context.Context, lawID string, format DisplayFormat) error {
	settings, err := domain.LoadClaudeCodeUserSettings()
	if err != nil {
		return err
	}

	lawData, err := domain.FetchEGovLawData(ctx, lawID)
	if err != nil {
		return err
	}

	newVerbs := BuildVerbs(lawData, format)
	if len(newVerbs) == 0 {
		slog.Warn("no verbs extracted from law data")
		return nil
	}

	slog.Info("extracted verbs", slog.Int("verbs", len(newVerbs)))
	_, _ = fmt.Fprintln(os.Stderr, strings.Join(newVerbs, "\n"))

	settings["spinnerVerbs"] = &domain.ClaudeCodeSpinnerVerbs{
		Mode:  "replace",
		Verbs: newVerbs,
	}

	if !askForConfirmation("Update ~/.claude/settings.json?") {
		slog.Info("settings update aborted")
		return nil
	}

	if err = domain.SaveClaudeCodeUserSettings(settings); err != nil {
		return err
	}

	slog.Info("settings updated")

	return nil
}

func askForConfirmation(prompt string) bool {
	fmt.Printf("%s [y/N]: ", prompt)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		slog.Warn("read failed", "error", err.Error())
		return false
	}

	input = strings.TrimSpace(input)
	input = strings.ToLower(input)
	return input == "y" || input == "yes"
}
