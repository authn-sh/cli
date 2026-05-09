# authn-sh/cli

The `authn` developer CLI for [authn.sh](https://authn.sh) — a single static Go binary for the things you'd otherwise open the dashboard for: list projects/environments, manage API keys, tail webhook deliveries.

> Status: **0.1.x pre-release.** Surface and command names may change before `1.0`.

## Install

### Pre-built binaries

Download the latest release for your platform from [GitHub Releases](https://github.com/authn-sh/cli/releases). Extract the archive and place `authn` somewhere on your `$PATH`.

### From source

```bash
go install github.com/authn-sh/cli@latest
```

The binary is named `authn`.

## Configure

> **v0.1 uses a manually configured secret key.** Device-code login (`authn login`) lands in v0.2.

```bash
authn config set secret-key sk_test_…
authn config set api-base https://api.authn.sh        # optional, defaults to api.authn.sh
authn config set workspace acme                       # optional, for `authn whoami`
authn config set default-project prj_…                # optional
authn config set default-env env_…                    # optional
```

Configuration is stored at `$XDG_CONFIG_HOME/authn/config.json` (mode `0600`).

## Commands

```text
authn version              Print version, commit, and Go version
authn whoami               Show the workspace, project, environment, and key prefix currently configured
authn config <get|set|list|unset> <key> [<value>]
authn projects list
authn environments list --project prj_…
authn keys list --env env_…
authn keys rotate <apik_…>
authn webhooks tail [--endpoint whe_…]
```

Global flags: `--output table|json`, `--env env_…`, `--config <path>`.

Color output respects `NO_COLOR`.

### `webhooks tail`

`authn webhooks tail` polls `GET /v1/webhooks/deliveries` every 2 seconds and prints new rows. The streaming/long-poll variant lands in a later milestone.

## What's new in v0.1

- `version`, `whoami`, `config get|set|list|unset`
- `projects list`, `environments list`, `keys list`, `keys rotate`
- `webhooks tail` (polling fallback)
- `--output json` for scriptable output
- `goreleaser`-built binaries for linux/macOS/windows × amd64/arm64

## Development

```bash
make build       # builds ./bin/authn
make test
make lint
make snapshot    # goreleaser release --snapshot --clean
```

## License

[AGPL-3.0](LICENSE).
