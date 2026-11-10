package config_test

import (
	"strings"
	"testing"

	"github.com/jmmorell/mealmanager/internal/config"
)

func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestLoadFailsNamingTheVariableWhenTheAPIKeyIsMissing(t *testing.T) {
	_, err := config.Load(env(nil))

	if err == nil {
		t.Fatal("Load succeeded without an API key")
	}
	if !strings.Contains(err.Error(), "MEALMANAGER_API_KEY") {
		t.Errorf("error %q does not name MEALMANAGER_API_KEY", err)
	}
}

func TestLoadListensOnlyOnLoopbackByDefault(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{"MEALMANAGER_API_KEY": "secret"}))
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Addr != "127.0.0.1:8080" {
		t.Errorf("Addr = %q, want 127.0.0.1:8080", cfg.Addr)
	}
	if cfg.DBPath != "mealmanager.db" {
		t.Errorf("DBPath = %q, want mealmanager.db", cfg.DBPath)
	}
	if cfg.APIKey != "secret" {
		t.Errorf("APIKey = %q, want secret", cfg.APIKey)
	}
}

func TestLoadPrefersValuesFromTheEnvironment(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{
		"MEALMANAGER_API_KEY": "secret",
		"MEALMANAGER_ADDR":    "0.0.0.0:9000",
		"MEALMANAGER_DB_PATH": "/data/meals.db",
	}))
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Addr != "0.0.0.0:9000" {
		t.Errorf("Addr = %q, want 0.0.0.0:9000", cfg.Addr)
	}
	if cfg.DBPath != "/data/meals.db" {
		t.Errorf("DBPath = %q, want /data/meals.db", cfg.DBPath)
	}
}
