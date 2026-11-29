# cmdflat

cmdflat is a local desktop window and a flatten command that turn a multi-line shell command into one line, so you do not have to paste that command into a website.

It runs completely locally. There is no sign-in, no telemetry, and no outbound network traffic. The window does not open a local HTTP port.

## Install

Download a binary from [GitHub Releases](https://github.com/yjones-coder/cmdflat-app/releases):

- `cmdflat-*` for the desktop window and the flatten command together.
- `cmdflat-cli-*` if you only want the flatten command without GUI libraries.

Alternatively, if you have a Go toolchain, you can build or install the CLI-only tool, which needs no GUI libraries:

```sh
git clone https://github.com/yjones-coder/cmdflat-app
cd cmdflat-app
CGO_ENABLED=0 go build -o cmdflat ./cmd/cmdflat
```

```sh
go install github.com/yjones-coder/cmdflat-app/cmd/cmdflat@main
```

## Usage

Run `cmdflat` with no arguments to open the window. Paste your command, click **Make one line** or press `Ctrl+Enter` (`Cmd+Enter` on macOS), and the flattened one-line result is copied to your clipboard.

Run `cmdflat flatten` to flatten a command on the command line from an argument or from standard input:

```sh
cmdflat flatten 'echo a
echo b'
```

```sh
printf 'echo a\necho b' | cmdflat flatten
```

Run `cmdflat --help` to see usage information.

## Platform requirements

### Linux

The GUI binary is built against WebKit2GTK ABI 4.1. Install the runtime packages for your distribution:

- Debian / Ubuntu 22.04+ and Debian 12+: `libgtk-3-0` and `libwebkit2gtk-4.1-0`
- Fedora 40+: `gtk3` and `webkit2gtk4.1`
- Arch Linux: `gtk3` and `webkit2gtk-4.1`

If you are building the window from source on Linux, you also need `gcc`, `pkg-config`, `libgtk-3-dev`, `libwebkit2gtk-4.1-dev`, and Wails CLI `v2.17.1`. Build from `companion/`:

```sh
wails build -tags webkit2_41
```

### Windows

Windows 10 or Windows 11 with the WebView2 runtime, which is included on Windows 11 and on most Windows 10 systems. The app will not download WebView2 for you.

### macOS

macOS 10.13+ on Intel or macOS 11.0+ on Apple Silicon. Install Xcode command line tools if you are building it yourself.

## Development

Run the Go test suite from the module root. No Wails installation is required for this:

```sh
go test -count=1 ./...
```

Building the desktop window requires Wails CLI `v2.17.1` (`wails build -tags webkit2_41` from `companion/`). Do not use `wails dev` to run the local-only app, as `wails dev` binds a development server on `localhost:34115`.

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to send a change.

## Licence

Apache Licence 2.0, copyright Ythan Jones. See [LICENSE](LICENSE).
