package config

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/urfave/cli/v3"
)

func Flags() []cli.Flag {
	return FlagsForCommand("")
}

func FlagsForCommand(command string) []cli.Flag {
	var flags []cli.Flag

	walkSchema(reflect.TypeFor[Config](), "", func(f schemaField) {
		if f.FlagName == "" || f.Command != command {
			return
		}

		flags = append(flags, newFlag(f))
	})

	return flags
}

func newFlag(f schemaField) cli.Flag {
	defaultText := valueText(defaultConfig, f)
	var aliases []string
	if f.Alias != "" {
		aliases = []string{f.Alias}
	}

	switch f.Type {
	case fieldTypeStrings:
		return &stringSliceFlag{StringSliceFlag: &cli.StringSliceFlag{
			Name: f.FlagName, Aliases: aliases, Usage: f.Usage, Category: f.Category,
			DefaultText: defaultText, OnlyOnce: true,
		}}
	case fieldTypeInt:
		return &cli.IntFlag{Name: f.FlagName, Aliases: aliases, Usage: f.Usage, Category: f.Category, DefaultText: defaultText}
	case fieldTypeBool:
		return &cli.BoolFlag{Name: f.FlagName, Aliases: aliases, Usage: f.Usage, Category: f.Category, DefaultText: defaultText}
	default:
		return &cli.StringFlag{Name: f.FlagName, Aliases: aliases, Usage: f.Usage, Category: f.Category, DefaultText: defaultText}
	}
}

// stringSliceFlag accepts a comma-separated list in one occurrence. urfave/cli
// otherwise presents every slice as a repeatable multi-value flag in help.
type stringSliceFlag struct {
	*cli.StringSliceFlag
}

func (f *stringSliceFlag) String() string {
	return cli.FlagStringer(f)
}

func (f *stringSliceFlag) IsMultiValueFlag() bool {
	return false
}

func valueText(cfg Config, f schemaField) string {
	value := reflect.ValueOf(cfg).FieldByIndex(f.Index).Interface()
	if values, ok := value.([]string); ok {
		return strings.Join(values, ",")
	}

	return fmt.Sprint(value)
}

func LabelConfiguredFlags(configPath string, flags []cli.Flag) error {
	cfg, configured, err := load(configPath, nil)
	if err != nil {
		return err
	}

	fields := map[string]schemaField{}
	walkSchema(reflect.TypeFor[Config](), "", func(f schemaField) {
		if f.FlagName != "" {
			fields[f.FlagName] = f
		}
	})

	for _, flag := range flags {
		f, ok := fields[flag.Names()[0]]
		if !ok || !configured.Exists(f.Key) {
			continue
		}

		text := valueText(cfg, f)
		if text == "" {
			text = `""`
		}

		setHelpText(flag, fmt.Sprintf("%s (config: %s)", f.Usage, text))
	}

	return nil
}

func setHelpText(flag cli.Flag, usage string) {
	switch f := flag.(type) {
	case *cli.BoolFlag:
		f.Usage, f.HideDefault = usage, true
	case *cli.IntFlag:
		f.Usage, f.HideDefault = usage, true
	case *cli.StringFlag:
		f.Usage, f.HideDefault = usage, true
	case *stringSliceFlag:
		f.Usage, f.HideDefault = usage, true
	}
}
