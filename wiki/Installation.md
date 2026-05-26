# Installation

## Requirements

- Go 1.21 or later

## Install with `go install`

```sh
go install github.com/tpyle/reqx@latest
```

This places the `reqx` binary in `$GOPATH/bin` (or `$HOME/go/bin` if `GOPATH` is not set). Make sure that directory is on your `PATH`.

## Build from Source

```sh
git clone https://github.com/tpyle/reqx.git
cd reqx
go build -o reqx .
```

Move the resulting binary wherever you like:

```sh
mv reqx /usr/local/bin/
```

## Verify

```sh
reqx --help
```

You should see the top-level help output listing the available subcommands.

## Shell Completion

reqx uses [cobra](https://github.com/spf13/cobra), which provides built-in completion support for bash, zsh, fish, and PowerShell.

```sh
# bash
reqx completion bash > /etc/bash_completion.d/reqx

# zsh
reqx completion zsh > "${fpath[1]}/_reqx"

# fish
reqx completion fish > ~/.config/fish/completions/reqx.fish
```
