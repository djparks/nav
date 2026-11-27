# nav

`nav` is a small interactive command-line cheatsheet tool inspired by [navi](https://github.com/denisidoro/navi). Search local command snippets, fill in placeholders, and print or run the resulting command.

## Build

Install Go 1.24.13 or later, then build from the project directory:

```sh
go build -o nav .
```

## Configure

By default, nav loads `.cheat` files from a `cheats` directory next to the executable if it exists, or `~/.local/share/nav/cheats` otherwise. The checkout includes example cheatsheets in `cheats/`.

To use your own directory, set `path = ~/cheats` in `~/.config/nav/config`, set `NAV_PATH`, or pass `--path`. The flag takes precedence over the environment variable, which takes precedence over the configuration file. `NAV_CONFIG` overrides the configuration file location; `XDG_CONFIG_HOME` and `XDG_DATA_HOME` override the default config and data directories.

## Run

```sh
./nav                         # browse and select a cheat
./nav --list                  # list cheats without the interactive selector
./nav -q docker               # start with a search query
./nav --path ~/cheats --list  # use a specific cheatsheet directory
./nav --help                  # show all options
```

After selecting a cheat, enter any requested placeholder values. nav shows the completed command and asks before running it; `--print` prints it instead.

See [GUIDE.md](GUIDE.md) for the cheatsheet format, keyboard shortcuts, shell integration, and further details.
