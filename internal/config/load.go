package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
	"github.com/urfave/cli/v3"
)

func DefaultConfigPath() string {
	return filepath.Join(ConfigDir, "config.toml")
}

func Load(cmd *cli.Command, configPath string) (Config, error) {
	cfg, _, err := load(configPath, flagValues(cmd))
	return cfg, err
}

func load(configPath string, flags map[string]any) (Config, *koanf.Koanf, error) {
	configured := koanf.New(".")

	if _, err := os.Stat(configPath); err == nil {
		if err := configured.Load(file.Provider(configPath), toml.Parser()); err != nil {
			return Config{}, nil, err
		}
	}

	if err := configured.Load(env.ProviderWithValue("MISE_", ".", envValues()), nil); err != nil {
		return Config{}, nil, err
	}

	if err := configured.Load(confmap.Provider(flags, "."), nil); err != nil {
		return Config{}, nil, err
	}

	k := koanf.New(".")
	if err := k.Load(structs.Provider(defaultConfig, "key"), nil); err != nil {
		return Config{}, nil, err
	}

	if err := k.Merge(configured); err != nil {
		return Config{}, nil, err
	}

	var cfg Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{Tag: "key"}); err != nil {
		return Config{}, nil, err
	}

	return cfg, configured, nil
}

func envValues() func(string, string) (string, any) {
	fields := map[string]schemaField{}

	walkSchema(reflect.TypeFor[Config](), "", func(f schemaField) {
		envName := "MISE_" + strings.ToUpper(strings.ReplaceAll(f.Key, ".", "_"))
		fields[envName] = f
	})

	return func(envName, value string) (string, any) {
		f, ok := fields[envName]
		if !ok {
			return "", nil
		}

		if f.Type == fieldTypeStrings {
			if value == "" {
				return f.Key, []string{}
			}
			return f.Key, strings.Split(value, ",")
		}

		return f.Key, value
	}
}

func flagValues(cmd *cli.Command) map[string]any {
	values := map[string]any{}

	for _, command := range cmd.Lineage() {
		for _, flag := range command.Flags {
			if f, ok := generatedFlags[flag]; ok && cmd.IsSet(f.FlagName) {
				values[f.Key] = flagValue(cmd, f)
			}
		}
	}

	return values
}

func flagValue(cmd *cli.Command, f schemaField) any {
	switch f.Type {
	case fieldTypeStrings:
		return cmd.StringSlice(f.FlagName)
	case fieldTypeInt:
		return cmd.Int(f.FlagName)
	case fieldTypeBool:
		return cmd.Bool(f.FlagName)
	default:
		return cmd.String(f.FlagName)
	}
}
