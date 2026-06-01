# filepile-cli

Command-line client for a [FilePile](https://github.com/WilmervH/Filepile) filesharing server.

## Install

### Homebrew

```sh
brew install wilmervh/tap/filepile
```

### From source (requires Go)

```sh
go install github.com/wilmervh/filepile-cli/cmd/filepile@latest
```

### Prebuilt binaries

Download an archive for your OS/arch from the [Releases page](https://github.com/wilmervh/filepile-cli/releases) and put the `filepile` binary on your `PATH`.

## Configure

The CLI needs to know which FilePile server to talk to. Precedence (highest wins): `--server` flag → `FILEPILE_URL` env var → config file.

```sh
filepile config set server http://filepile.example.com:3000
filepile config get server   # prints value and source
filepile config path         # prints config file location
```

## Usage

```sh
filepile upload ./report.pdf
# fileId: aB3xQ
# share:  http://filepile.example.com:3000/api/download/aB3xQ

filepile info aB3xQ
# filename:    report.pdf
# size:        1.2 MiB (1258291 B)
# uploaded:    2026-06-01T19:35:07.473Z
# expires in:  9m47s

filepile download aB3xQ           # saves to ./report.pdf
filepile download aB3xQ -o /tmp/  # saves to /tmp/report.pdf
filepile download aB3xQ -o ./renamed.pdf
filepile download aB3xQ -o ./report.pdf --force  # overwrite existing

filepile stats
```

## License

MIT
