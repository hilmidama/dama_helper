package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type Config struct {
	JiraURL      string `json:"jira_url"`
	Email        string `json:"email"`
	APIToken     string `json:"api_token"`
	Project      string `json:"project"`
	AnthropicKey string `json:"anthropic_key"`
}

var (
	configMu   sync.RWMutex
	configPath = filepath.Join(".", "config.json")
)

func LoadConfig() (*Config, error) {
	configMu.RLock()
	defer configMu.RUnlock()

	data, err := os.ReadFile(configPath)
	if os.IsNotExist(err) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func saveConfig(cfg *Config) error {
	configMu.Lock()
	defer configMu.Unlock()

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0600)
}

func ConfigHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg, err := LoadConfig()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// Mask secrets in response
		out := *cfg
		if out.APIToken != "" {
			out.APIToken = "••••••••"
		}
		if out.AnthropicKey != "" {
			out.AnthropicKey = "••••••••"
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)

	case http.MethodPost:
		var incoming Config
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		// If secrets are masked, keep the existing values
		existing, _ := LoadConfig()
		if incoming.APIToken == "••••••••" && existing != nil {
			incoming.APIToken = existing.APIToken
		}
		if incoming.AnthropicKey == "••••••••" && existing != nil {
			incoming.AnthropicKey = existing.AnthropicKey
		}

		if err := saveConfig(&incoming); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "saved"})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
