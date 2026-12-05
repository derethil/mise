// Package config provides configuration management for the application
package config

import (
	"path/filepath"

	"github.com/derethil/mise/internal/config/section"
)

type Config struct {
	Tandoor       section.TandoorConfig       `key:"tandoor" category:"TANDOOR OPTIONS"`
	Backup        section.BackupConfig        `key:"backup"`
	Providers     section.ProvidersConfig     `key:"providers" category:"PROVIDER OPTIONS"`
	Models        section.ModelsConfig        `key:"models"`
	Keywords      section.KeywordsConfig      `key:"keywords" command:"recipe keyword"`
	Import        section.ImportConfig        `key:"import" command:"import"`
	Normalize     section.NormalizeConfig     `key:"normalize" command:"recipe normalize"`
	Extract       section.ExtractConfig       `key:"extract" command:"import"`
	Transcription section.TranscriptionConfig `key:"transcription" command:"import"`
}

var defaultConfig = Config{
	Tandoor: section.TandoorConfig{
		BaseURL:   "https://tandoor.dev",
		BackupDir: filepath.Join(DataDir, "tandoor_backups"),
	},
	Backup: section.BackupConfig{
		Keep: 0,
	},
	Providers: section.ProvidersConfig{
		Ollama: section.OllamaConfig{
			BaseURL:   "http://localhost:11434",
			Timeout:   600,
			Autostart: false,
		},
	},
	Keywords: section.KeywordsConfig{
		SchemaFile: filepath.Join(ConfigDir, "keyword_schema.md"),
	},
	Extract: section.ExtractConfig{
		Format:             "best[ext=mp4]/bestvideo[ext=mp4]+bestaudio[ext=m4a]/best",
		MaxDurationMinutes: 30,
	},
	Transcription: section.TranscriptionConfig{
		DefaultLanguage:  "en",
		DefaultTranslate: false,
	},
}
