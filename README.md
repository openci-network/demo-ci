# OpenCI demo

This repository exercises [OpenCI](https://openci.network/) with a small Go project. Run `go test -count=1 ./...` from the repository root. No external credentials, network service or private dependencies are needed.

## What to look for on a pull request

The OpenCI check should run the root package and the `english` subpackage at the exact pull request commit. Compare the two package results with the local command above. The check is informational and does not merge or deploy changes.

The Go module, source, and tests are from [go-humanize v1.0.1](https://github.com/dustin/go-humanize/tree/v1.0.1) by Dustin Sallings and contributors. The original [MIT license](LICENSE) and copyright notice are included. This is an independent test fixture, not a fork on GitHub or an endorsement by the upstream authors.
