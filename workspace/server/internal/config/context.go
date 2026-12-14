package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// LoadAgentContext reads the actual Pi prompt and model limits at API boot. Keeping this
// outside Load also lets commands which do not compose the agent reuse the API config file.
func (c *Config) LoadAgentContext() error {
	if err := validateAgentContext(c.Agent.Context); err != nil {
		return err
	}
	if strings.TrimSpace(c.Agent.Context.SystemPrompt) == "" {
		prompt, err := os.ReadFile(c.Agent.Context.SystemPromptPath)
		if err != nil {
			return fmt.Errorf("load agent.context.system_prompt_path: %w", err)
		}
		if strings.TrimSpace(string(prompt)) == "" {
			return errors.New("agent.context.system_prompt_path must not be empty")
		}
		c.Agent.Context.SystemPrompt = string(prompt)
	}
	var models struct {
		Providers map[string]struct {
			Models []struct {
				ID            string `json:"id"`
				ContextWindow int    `json:"contextWindow"`
				MaxTokens     int    `json:"maxTokens"`
			} `json:"models"`
		} `json:"providers"`
	}
	raw, err := os.ReadFile(c.Agent.Context.ModelsPath)
	if err != nil {
		return fmt.Errorf("load agent.context.models_path: %w", err)
	}
	if err := json.Unmarshal(raw, &models); err != nil {
		return fmt.Errorf("decode agent.context.models_path: %w", err)
	}
	modelCount := 0
	for providerID, provider := range models.Providers {
		for _, model := range provider.Models {
			modelCount++
			if model.ContextWindow <= 0 || model.MaxTokens <= 0 {
				return fmt.Errorf("model %s/%s must declare positive contextWindow and maxTokens", providerID, model.ID)
			}
			if c.Agent.Context.MaxInputTokens >= model.ContextWindow-model.MaxTokens {
				return fmt.Errorf("agent.context.max_input_tokens < contextWindow - maxTokens fails for %s/%s (%d >= %d - %d)",
					providerID, model.ID, c.Agent.Context.MaxInputTokens, model.ContextWindow, model.MaxTokens)
			}
		}
	}
	if modelCount == 0 {
		return errors.New("agent.context.models_path declares no models")
	}
	harness := koanf.New(".")
	if err := harness.Load(file.Provider(c.Harness.ConfigPath), yaml.Parser()); err != nil {
		return fmt.Errorf("load harness.config_path: %w", err)
	}
	maxRunTokens := harness.Int("max_run_tokens")
	if maxRunTokens <= 0 {
		return errors.New("harness max_run_tokens must be positive")
	}
	reserved := c.Agent.Context.MaxInputTokens*c.Agent.Context.MinTurnsPerRun + c.Agent.Context.SummaryMaxTokens
	if reserved > maxRunTokens {
		return fmt.Errorf("agent.context.max_input_tokens * min_turns_per_run + summary_max_tokens <= harness max_run_tokens is required (%d > %d)", reserved, maxRunTokens)
	}
	return nil
}

func validateAgentContext(context AgentContext) error {
	var errs []error
	if strings.TrimSpace(context.ServiceArea) == "" {
		errs = append(errs, errors.New("agent.context.service_area must name the planning area"))
	}
	for name, value := range map[string]int{
		"agent.context.max_input_tokens":   context.MaxInputTokens,
		"agent.context.compact_at_tokens":  context.CompactAtTokens,
		"agent.context.keep_recent_tokens": context.KeepRecentTokens,
		"agent.context.summary_max_tokens": context.SummaryMaxTokens,
		"agent.context.min_turns_per_run":  context.MinTurnsPerRun,
	} {
		if value <= 0 {
			errs = append(errs, fmt.Errorf("%s must be positive", name))
		}
	}
	if context.RawToolResults < 0 {
		errs = append(errs, errors.New("agent.context.raw_tool_results must not be negative"))
	}
	if context.CompactAtTokens >= context.MaxInputTokens {
		errs = append(errs, errors.New("agent.context.compact_at_tokens < max_input_tokens is required"))
	}
	if context.KeepRecentTokens >= context.CompactAtTokens {
		errs = append(errs, errors.New("agent.context.keep_recent_tokens < compact_at_tokens is required"))
	}
	if strings.TrimSpace(context.SystemPromptPath) == "" {
		errs = append(errs, errors.New("agent.context.system_prompt_path is empty"))
	}
	if strings.TrimSpace(context.ModelsPath) == "" {
		errs = append(errs, errors.New("agent.context.models_path is empty"))
	}
	return errors.Join(errs...)
}
