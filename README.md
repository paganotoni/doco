[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

# Welcome to Doco

Doco is a documentation website generator for your projects written in Go. It takes a folder with markdown files and generates a deployable static website.

![Doco Banner](docs/assets/banner.png "Doco Banner")

## Installation

```sh
go install github.com/paganotoni/doco/cmd/doco@latest
```

From there you can use the `doco` cli to generate a static website from your markdown files. For more info take a look at [doco's website](https://doco.sh).

## Development

```sh
go test ./...
# browser tests, they need Chrome or Chromium
go test -tags e2e ./cmd/doco
```

Tests for known bugs are skipped, run them with `DOCO_KNOWN_BUGS=1`.
