# mise

A CLI that provides a suite of AI-assisted tools to help you manage your
[Tandoor](https://tandoor.dev) recipes. LLMs are not perfect, and mise will
certainly get some things wrong, but if you have hundreds or thousands of
recipes, it can help you manage them semi-autonomously.

## Features

- Import recipes from social media videos like YouTube, TikTok, and Instagram.
- Normalize messy ingredient rows so amount, unit, and food land in the right
  fields, reusing Tandoor's existing foods and units.
- Assign keywords to a recipe following your own custom keyword schema.
- Manage your local AI models, tracking downloads, disk usage, and unused
  weights for Ollama.

## Install

```sh
go install github.com/derethil/mise@latest
```

Or build from source:

```sh
git clone https://github.com/derethil/mise.git
cd mise
go build -o mise .
```

A Nix flake is also provided (`nix build .#mise`).

The commands above build mise without transcription, so `mise import` won't work
unless you build with the `whisper` tag (see [Dependencies](#dependencies)).

## Dependencies

mise depends on a few external tools during some commands, primarily `ffmpeg`
and `yt-dlp`. The Nix package bundles everything automatically.

Transcription uses [whisper.cpp](https://github.com/ggerganov/whisper.cpp)'s Go
bindings directly instead of going through Ollama or mise's AI provider
abstraction. Neither supports whisper at the moment (see
[genkit/issues#5899](https://github.com/genkit-ai/genkit/issues/5899) and
[ollama/issues/11798](https://github.com/ollama/ollama/issues/11798)) . This
means you need its headers and shared libraries installed both to build mise and
to run it afterward, and build with the `whisper` tag:

```sh
CGO_CFLAGS="-I/path/to/whisper.cpp/include" \
CGO_LDFLAGS="-L/path/to/whisper.cpp/lib" \
go build -tags=whisper -o mise .
```

The Nix package handles this for you.

Unfortunately, this also means transcription can only be run locally. If you are
running mise on a low-end machine, you may want to wait to run imports until
after the cloud whisper API is merged.

## Configuration

`mise` reads a config file from `$XDG_CONFIG_HOME/mise/config.toml` - see
[the example config](./docs/EXAMPLE_CONFIG.toml) for an example. You can also
configure mise using env vars e.g. `MISE_TANDOOR_TOKEN` or with a global flag
e.g. `--tandoor-url`.

Environment variables use `MISE_`, then the section and key in uppercase; for
example, `tandoor.token` becomes `MISE_TANDOOR_TOKEN`.

### Providers

Ollama is the only supported provider right now. `small`/`large` let you pick
different models for lighter vs. more demanding tasks or you can provide a
--model flag to override the model for one run.

`models.whisper` sets the whisper.cpp model used for transcription: `tiny`,
`base`, `small`, `medium`, `large`, or `turbo`. The smaller ones also have `.en`
English-only variants. It downloads on first use, or you can pull it ahead of
time with `mise models whisper pull`.

## Commands

- `mise configure` - manage configuration file
- `mise import <url>` - import a recipe from a social media video
- `mise recipe normalize` - cleans up a recipe's ingredients by ensuring each
  amount/unit/food lands in the correct Tandoor field
- `mise recipe keyword` - assigns keywords to a recipe according to the keyword
  schema in your schema file
- `mise recipe backup` / `restore` - snapshot a recipe's JSON before you mess
  with it, or roll back to a snapshot later.
- `mise models` - manage the Ollama and whisper.cpp models mise uses
- `mise logs` - print the path to the current mise log file

Global flags:

- `-m, --model` - override the AI model to use for a single command
- `-v, --verbose` - enable debug logging (`-vv` for verbose output from the
  underlying AI library)
- `-c, --config` - override config file path

## Importing videos

`mise import <url>` downloads a TikTok, Instagram, or YouTube video with
`yt-dlp`, transcribes it locally, and drafts a recipe from the transcript and
caption. It then runs the same flow as `mise recipe normalize` to match
ingredients to your existing Tandoor foods and units and (optionally, with the
`--keyword` flag) also runs the auto-keyword flow `mise recipe keyword`.

**OCR is not supported yet so some steps may be missed.**

## Keyword schemas

`mise recipe keyword` has no built-in keyword assignment system, so you can tell
mise to follow whatever schema you prefer. It reads your schema file
(`$XDG_CONFIG_HOME/mise/keyword_schema.md` by default), injects it into the
prompt, and uses it to decide which keywords to add to a recipe.

```markdown
## Cuisine

Assign the broad cuisine (Chinese, Japanese, American, French) and, when the
dish belongs to a distinct regional cooking tradition, that region as well
(Szechuan, Cajun, Sicilian). A region never appears without its broad cuisine.

## Dish type

Assign exactly one: Main, Side, Bread, Appetizer, Breakfast, Dessert, or Drink.
```

Each `##` heading is one "keyword category". You can tell the model to return
multiple keywords for a category if needed but mise makes a separate model call
per category to improve accuracy. Anything above the first heading is included
in every call. A schema with no headings is simply one call.

Existing Tandoor keywords are also shown to the model so it typically reuses
them instead of creating a similar keyword.

A more fully-featured keyword classification system can be seen in
[this example schema file](./docs/EXAMPLE_KEYWORD_SCHEMA.md).

## License

MIT, see [LICENSE](./LICENSE).
