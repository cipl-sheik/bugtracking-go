<p align="center">
  <a href="https://bugtrack.local/?utm_source=github&utm_medium=logo" target="_blank">
    <picture>
      <source srcset="https://bugtrack-brand.storage.googleapis.com/bugtrack-logo-white.png" media="(prefers-color-scheme: dark)" />
      <img src="https://bugtrack-brand.storage.googleapis.com/bugtrack-wordmark-dark-280x84.png" alt="BugTrack" width="280">
    </picture>
  </a>
</p>

# Official BugTrack SDK for Go

[![Build Status](https://github.com/cipl-sheik/bugtracking-go/actions/workflows/test.yml/badge.svg)](https://github.com/cipl-sheik/bugtracking-go/actions/workflows/test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/cipl-sheik/bugtracking-go)](https://goreportcard.com/report/github.com/cipl-sheik/bugtracking-go)
[![Discord](https://img.shields.io/discord/621778831602221064)](https://discord.gg/Ww9hbqr)
[![X Follow](https://img.shields.io/twitter/follow/bugtrack?label=bugtrack&style=social)](https://x.com/intent/follow?screen_name=bugtrack)
[![go.dev](https://img.shields.io/badge/go.dev-pkg-007d9c.svg?style=flat)](https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go)

`bugtrack-go` provides a BugTrack client implementation for the Go programming
language. This is the next generation of the Go SDK for [BugTrack](https://bugtrack.local/),
intended to replace the `raven-go` package.

> Looking for the old `raven-go` SDK documentation? See the Legacy client section [here](https://docs.bugtrack.local/clients/go/).
> If you want to start using `bugtrack-go` instead, check out the [migration guide](https://docs.bugtrack.local/platforms/go/migration/).

## Requirements

The only requirement is a Go compiler.

We follow Go's [official release policy](https://go.dev/doc/devel/release#policy),
supporting the two most recent Go releases. Each major Go release is supported
until there are two newer major releases. The exact versions are defined in
[`GitHub workflow`](.github/workflows/test.yml).

In addition, we run tests against the current master branch of the Go toolchain,
though support for this configuration is best-effort.

## Installation

`bugtrack-go` can be installed like any other Go library through `go get`:

```console
$ go get github.com/cipl-sheik/bugtracking-go@latest
```

Check out the [list of released versions](https://github.com/cipl-sheik/bugtracking-go/releases).

## Configuration

To use `bugtrack-go`, you’ll need to import the `bugtrack-go` package and initialize
it with your DSN and other [options](https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go#ClientOptions).

If not specified in the SDK initialization, the
[DSN](https://docs.bugtrack.local/product/bugtrack-basics/dsn-explainer/),
[Release](https://docs.bugtrack.local/product/releases/) and
[Environment](https://docs.bugtrack.local/product/bugtrack-basics/environments/)
are read from the environment variables `BUGTRACK_DSN`, `BUGTRACK_RELEASE` and
`BUGTRACK_ENVIRONMENT`, respectively.

More on this in the [Configuration section of the official BugTrack Go SDK documentation](https://docs.bugtrack.local/platforms/go/configuration/).

## Usage

The SDK supports reporting errors and tracking application performance.

To get started, have a look at one of our [examples](_examples/):
- [Basic error instrumentation](_examples/basic/main.go)
- [Error and tracing for HTTP servers](_examples/http/main.go)

We also provide a [complete API reference](https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go).

For more detailed information about how to get the most out of `bugtrack-go`,
check out the official documentation:

- [BugTrack Go SDK documentation](https://docs.bugtrack.local/platforms/go/)
- Guides:
  - [net/http](https://docs.bugtrack.local/platforms/go/guides/http/)
  - [echo](https://docs.bugtrack.local/platforms/go/guides/echo/)
  - [fasthttp](https://docs.bugtrack.local/platforms/go/guides/fasthttp/)
  - [fiber](https://docs.bugtrack.local/platforms/go/guides/fiber/)
  - [gin](https://docs.bugtrack.local/platforms/go/guides/gin/)
  - [iris](https://docs.bugtrack.local/platforms/go/guides/iris/)
  - [logrus](https://docs.bugtrack.local/platforms/go/guides/logrus/)
  - [negroni](https://docs.bugtrack.local/platforms/go/guides/negroni/)
  - [slog](https://docs.bugtrack.local/platforms/go/guides/slog/)
  - [zerolog](https://docs.bugtrack.local/platforms/go/guides/zerolog/)

## Resources

- [Bug Tracker](https://github.com/cipl-sheik/bugtracking-go/issues)
- [GitHub Project](https://github.com/cipl-sheik/bugtracking-go)
- [![go.dev](https://img.shields.io/badge/go.dev-pkg-007d9c.svg?style=flat)](https://pkg.go.dev/github.com/cipl-sheik/bugtracking-go)
- [![Documentation](https://img.shields.io/badge/documentation-bugtrack.local-green.svg)](https://docs.bugtrack.local/platforms/go/)
- [![Discussions](https://img.shields.io/github/discussions/cipl-sheik/bugtracking-go.svg)](https://github.com/cipl-sheik/bugtracking-go/discussions)
- [![Discord](https://img.shields.io/discord/621778831602221064)](https://discord.gg/Ww9hbqr)
- [![Stack Overflow](https://img.shields.io/badge/stack%20overflow-bugtrack-green.svg)](http://stackoverflow.com/questions/tagged/bugtrack)
- [![Twitter Follow](https://img.shields.io/twitter/follow/bugtrack?label=bugtrack&style=social)](https://twitter.com/intent/follow?screen_name=bugtrack)

## License

Licensed under
[The MIT License](https://opensource.org/licenses/mit/), see
[`LICENSE`](LICENSE).

## Community

Join BugTrack's [`#go` channel on Discord](https://discord.gg/Ww9hbqr) to get
involved and help us improve the SDK!
