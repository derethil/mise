package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/urfave/cli/v3"
)

type ConfigSuite struct {
	suite.Suite
	origConfigDir string
}

func (s *ConfigSuite) SetupTest() {
	s.origConfigDir = ConfigDir
	ConfigDir = s.T().TempDir()
}

func (s *ConfigSuite) TearDownTest() {
	ConfigDir = s.origConfigDir
}

func (s *ConfigSuite) writeConfigFile(contents string) {
	err := os.WriteFile(filepath.Join(ConfigDir, "config.toml"), []byte(contents), 0o644)
	s.Require().NoError(err)
}

func (s *ConfigSuite) load(args ...string) Config {
	return s.loadWithFlags(Flags(), args...)
}

func (s *ConfigSuite) loadWithFlags(flags []cli.Flag, args ...string) Config {
	var (
		cfg Config
		err error
	)

	cmd := &cli.Command{
		Name:  "mise",
		Flags: flags,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			cfg, err = Load(cmd, DefaultConfigPath())
			return err
		},
	}

	runErr := cmd.Run(context.Background(), append([]string{"mise"}, args...))
	s.Require().NoError(runErr)
	s.Require().NoError(err)

	return cfg
}

func (s *ConfigSuite) TestDefaults() {
	cfg := s.load()

	s.Equal("https://tandoor.dev", cfg.Tandoor.BaseURL)
	s.Empty(cfg.Tandoor.Token)
	s.Equal(filepath.Join(DataDir, "tandoor_backups"), cfg.Tandoor.BackupDir)

	s.Equal("http://localhost:11434", cfg.Providers.Ollama.BaseURL)
	s.Empty(cfg.Models.Small)
	s.Empty(cfg.Models.Large)
}

func (s *ConfigSuite) TestFlagsHaveCategories() {
	categories := make(map[string]string)
	for _, flag := range Flags() {
		categories[flag.Names()[0]] = flag.(cli.CategorizableFlag).GetCategory()
	}

	s.Equal("TANDOOR OPTIONS", categories["tandoor-url"])
	s.Equal("PROVIDER OPTIONS", categories["ollama-url"])
	s.Equal("PROVIDER OPTIONS", categories["start-ollama"])
	s.NotContains(categories, "tandoor.token")
	s.NotContains(categories, "schema-file")
	s.NotContains(categories, "keep")

	for _, flag := range FlagsForCommand("recipe keyword") {
		categories[flag.Names()[0]] = flag.(cli.CategorizableFlag).GetCategory()
	}
	s.Empty(categories["schema-file"])
	s.Empty(categories["keep"])
}

func (s *ConfigSuite) TestOnlyExplicitFlagsAreGenerated() {
	s.Equal(
		[]string{"tandoor-url", "ollama-url", "start-ollama"},
		flagNames(Flags()),
	)
	s.Equal(
		[]string{"keyword", "sort", "format", "cookies-file", "cookies-from-browser", "impersonate", "yt-dlp-path", "ffmpeg-path", "yt-dlp-arg", "max-duration", "default-language", "default-translate"},
		flagNames(FlagsForCommand("import")),
	)
	s.Equal(
		[]string{"schema-file", "keep"},
		flagNames(FlagsForCommand("recipe keyword")),
	)
}

func (s *ConfigSuite) TestSharedFlagNameOnlySetsItsOwnCommandsKey() {
	cfg := s.loadWithFlags(FlagsForCommand("recipe normalize"), "--sort")

	s.True(cfg.Normalize.SortSteps)
	s.False(cfg.Import.SortSteps)
}

func (s *ConfigSuite) TestGeneratedDefaultTextDoesNotSetFlagValue() {
	var maxDuration *cli.IntFlag
	for _, flag := range FlagsForCommand("import") {
		if flag.Names()[0] == "max-duration" {
			maxDuration = flag.(*cli.IntFlag)
		}
	}

	s.Require().NotNil(maxDuration)
	s.Equal("30", maxDuration.DefaultText)
	s.Zero(maxDuration.Value)
}

func (s *ConfigSuite) TestLabelConfiguredFlagsLabelsKeysSetInConfig() {
	s.writeConfigFile("[import]\nsort_steps = false\n[extract]\nformat = \"\"\nytdlp_args = [\"--a\", \"--b\"]\n")
	handwritten := &cli.BoolFlag{Name: "sort", Usage: "handwritten"}
	flags := FlagsForCommand("import")

	s.Require().NoError(LabelConfiguredFlags(DefaultConfigPath(), append(flags, handwritten)))

	help := map[string]string{}
	for _, flag := range flags {
		help[flag.Names()[0]] = flag.String()
	}
	s.Contains(help["sort"], "(config: false)")
	s.Contains(help["format"], `(config: "")`)
	s.Contains(help["yt-dlp-arg"], "(config: --a,--b)")
	s.Contains(help["keyword"], "(default: false)")
	s.NotContains(handwritten.String(), "(config:")
}

func flagNames(flags []cli.Flag) []string {
	names := make([]string, 0, len(flags))
	for _, flag := range flags {
		names = append(names, flag.Names()[0])
	}

	return names
}

func (s *ConfigSuite) TestConfigFileOverridesDefaults() {
	s.writeConfigFile(`
[tandoor]
token = "from-file"
base_url = "https://from-file.example"
`)

	cfg := s.load()

	s.Equal("from-file", cfg.Tandoor.Token)
	s.Equal("https://from-file.example", cfg.Tandoor.BaseURL)
}

func (s *ConfigSuite) TestOllamaAutostartFromConfigFile() {
	s.writeConfigFile("[providers.ollama]\nautostart = true\n")

	cfg := s.load()

	s.True(cfg.Providers.Ollama.Autostart)
}

func (s *ConfigSuite) TestEnvOverridesConfigFile() {
	s.writeConfigFile(`
[tandoor]
base_url = "https://from-file.example"
`)
	s.T().Setenv("MISE_TANDOOR_BASE_URL", "https://from-env.example")

	cfg := s.load()

	s.Equal("https://from-env.example", cfg.Tandoor.BaseURL)
}

func (s *ConfigSuite) TestFlagOverridesEnv() {
	s.T().Setenv("MISE_TANDOOR_BASE_URL", "https://from-env.example")

	cfg := s.load("--tandoor-url", "https://from-flag.example")

	s.Equal("https://from-flag.example", cfg.Tandoor.BaseURL)
}

func (s *ConfigSuite) TestEnvKeyDisambiguation() {
	s.T().Setenv("MISE_TANDOOR_BASE_URL", "https://disambiguated.example")

	cfg := s.load()

	s.Equal("https://disambiguated.example", cfg.Tandoor.BaseURL)
}

func (s *ConfigSuite) TestUnknownEnvVarsAreIgnored() {
	s.T().Setenv("MISE_SOME_UNRELATED_SETTING", "should-be-ignored")

	cfg := s.load()

	s.Equal("https://tandoor.dev", cfg.Tandoor.BaseURL)
}

func (s *ConfigSuite) TestFlagOptOutStillLoadsFromEnv() {
	s.T().Setenv("MISE_TANDOOR_BACKUP_DIR", "/tmp/from-env")

	cfg := s.load()

	s.Equal("/tmp/from-env", cfg.Tandoor.BackupDir)

	for _, flag := range Flags() {
		s.NotContains(flag.Names(), "backup-dir")
	}
}

func (s *ConfigSuite) TestModelFlagOptOutStillLoadsFromEnv() {
	s.T().Setenv("MISE_MODELS_SMALL", "ollama/from-env")

	cfg := s.load()

	s.Equal("ollama/from-env", cfg.Models.Small)

	for _, flag := range Flags() {
		s.NotContains(flag.Names(), "small-model")
	}
}

func TestConfigSuite(t *testing.T) {
	suite.Run(t, new(ConfigSuite))
}

func (s *ConfigSuite) TestKeywordsKeepFlagAcceptsMultipleValues() {
	cfg := s.loadWithFlags(FlagsForCommand("recipe keyword"), "--keep", "Uncategorized,Basics")

	s.Equal([]string{"Uncategorized", "Basics"}, cfg.Keywords.Keep)
}

func (s *ConfigSuite) TestYtdlpArgFlagAcceptsMultipleValues() {
	cfg := s.loadWithFlags(FlagsForCommand("import"), "--yt-dlp-arg=--no-playlist,--write-info-json")

	s.Equal([]string{"--no-playlist", "--write-info-json"}, cfg.Extract.YtdlpArgs)
}

func (s *ConfigSuite) TestEnvListSplitsOnCommasLikeTheFlag() {
	s.T().Setenv("MISE_EXTRACT_YTDLP_ARGS", "--no-playlist,--write-info-json")

	cfg := s.loadWithFlags(FlagsForCommand("import"))

	s.Equal([]string{"--no-playlist", "--write-info-json"}, cfg.Extract.YtdlpArgs)
}

func (s *ConfigSuite) TestKeywordsKeepFromConfigFile() {
	s.writeConfigFile(`
[keywords]
keep = ["Uncategorized", "Basics"]
`)

	cfg := s.load()

	s.Equal([]string{"Uncategorized", "Basics"}, cfg.Keywords.Keep)
}

func (s *ConfigSuite) TestKeywordsSchemaFileDefault() {
	cfg := s.load()

	s.Contains(cfg.Keywords.SchemaFile, "keyword_schema.md")
}

func (s *ConfigSuite) TestProviderTimeoutDefault() {
	cfg := s.load()

	s.Equal(600, cfg.Providers.Ollama.Timeout)
}

func (s *ConfigSuite) TestProviderTimeoutFromFile() {
	s.writeConfigFile("[providers.ollama]\ntimeout = 900\n")

	cfg := s.load()

	s.Equal(900, cfg.Providers.Ollama.Timeout)
}

func (s *ConfigSuite) TestProviderTimeoutFromEnv() {
	s.T().Setenv("MISE_PROVIDERS_OLLAMA_TIMEOUT", "120")

	cfg := s.load()

	s.Equal(120, cfg.Providers.Ollama.Timeout)
}
