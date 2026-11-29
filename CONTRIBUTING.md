# Contributing

Changes land through pull requests and are reviewed before they are merged.

## Work locally

1. Fork the repository and clone your fork.
2. Create a branch from the default branch.
3. Run the tests from the module root:

```sh
go test -count=1 ./...
go vet ./...
```

To build the desktop window on Linux you also need `gcc`, `pkg-config`, `libgtk-3-dev`, `libwebkit2gtk-4.1-dev`, and Wails CLI `v2.17.1`. Build from `companion/`:

```sh
wails build -tags webkit2_41
```

4. Open a pull request against the default branch. Say what changed and why.
5. Wait for review. Do not merge your own unreviewed change.

## Style

Public wording uses plain British English. Do not use em dashes.

## Issues

Use GitHub issues for bugs and proposals. Search first. Include the command you ran, the expected result, and what happened instead.
