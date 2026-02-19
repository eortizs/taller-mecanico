package config

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config configuración de la aplicación
type Config struct {
	App      AppConfig      `yaml:"app"`
	WhatsApp WhatsAppConfig `yaml:"whatsapp"`
	LLM      LLMConfig      `yaml:"llm"`
}

// AppConfig configuración general
type AppConfig struct {
	Name     string `yaml:"name"`
	Timezone string `yaml:"timezone"`
}

// WhatsAppConfig configuración de WhatsApp
type WhatsAppConfig struct {
	DBPath           string   `yaml:"db_path"`
	AutoReconnect    bool     `yaml:"auto_reconnect"`
	WhitelistEnabled bool     `yaml:"whitelist_enabled"`
	Whitelist        []string `yaml:"whitelist"`
}

// LLMConfig configuración de LLM
type LLMConfig struct {
	Enabled     bool    `yaml:"enabled"`
	Provider    string  `yaml:"provider"`
	Model       string  `yaml:"model"`
	APIKey      string  `yaml:"api_key"`
	MaxTokens   int     `yaml:"max_tokens"`
	Temperature float64 `yaml:"temperature"`
}

// Load carga configuración desde archivos
func Load() Config {
	// Configuración por defecto
	cfg := Config{
		App: AppConfig{
			Name:     "Taller Mecánico Bot",
			Timezone: "America/Mexico_City",
		},
		WhatsApp: WhatsAppConfig{
			DBPath:           "./data/whatsapp.db",
			AutoReconnect:    true,
			WhitelistEnabled: false,
			Whitelist:        []string{},
		},
		LLM: LLMConfig{
			Enabled:     false,
			Provider:    "openai",
			Model:       "gpt-4o-mini",
			MaxTokens:   500,
			Temperature: 0.7,
		},
	}

	// Cargar desde config.yaml si existe
	if data, err := os.ReadFile("config.yaml"); err == nil {
		yaml.Unmarshal(data, &cfg)
	}

	// Sobrescribir con variables de entorno
	if v := os.Getenv("APP_NAME"); v != "" {
		cfg.App.Name = v
	}
	if v := os.Getenv("OPENAI_API_KEY"); v != "" {
		cfg.LLM.APIKey = v
		cfg.LLM.Enabled = true
	}
	if v := os.Getenv("LLM_MODEL"); v != "" {
		cfg.LLM.Model = v
	}

	// Parsear whitelist desde env
	if v := os.Getenv("WHATSAPP_WHITELIST"); v != "" {
		cfg.WhatsApp.Whitelist = strings.Split(v, ",")
		cfg.WhatsApp.WhitelistEnabled = true
	}

	return cfg
}
