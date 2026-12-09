# 13. Configuration comes from the environment; there is no install command

## Context

A Laravel for Go package declares its settings in code: `Register` reads them from `app.Env()`, the environment Laravel reads its own settings from, which is `.env` on a developer's machine and the process environment on a server. The framework has no config files to publish and no mechanism for a package to copy files into an application.

## Decision

`Package.Register` reads these variables and builds a `Config`:

| Variable | Default | Reader |
|---|---|---|
| `WAYFORPAY_MERCHANT_ACCOUNT` | `""` | `env.String` |
| `WAYFORPAY_SECRET_KEY` | `""` | `env.String` |
| `WAYFORPAY_MERCHANT_DOMAIN` | `""` | `env.String` |
| `WAYFORPAY_TIMEOUT` | `30` seconds | `env.Value` with a parser that accepts only a positive whole number |
| `WAYFORPAY_HOLD_TIMEOUT` | not set | `env.Value` with a parser that accepts only a positive whole number |

Functions passed to `New(configure ...func(cfg *Config))` run afterwards and may change any setting, for an application that wants to set a value in code.

- The credentials are read with `env.String`, not `env.Require`, so an application can set them through `New(configure...)`. A blank secret key is still harmless for incoming webhooks (ADR 0019); a missing key for outgoing requests surfaces at the first call, not at startup.
- A `WAYFORPAY_HOLD_TIMEOUT` that is not a positive whole number stops the application at startup, with the framework's message `... isn't a positive whole number`. A whole number outside 60..1728000 is checked when a hold is created (ADR 0007), because it only matters to holds.
- A `WAYFORPAY_TIMEOUT` that is not a positive whole number stops the application at startup: the HTTP client treats a zero timeout as no limit at all. The timeout is stored as a `time.Duration`.
- There is no install command. The variables are listed in the README, to copy into `.env.example`.
- `Register` is repeatable: the framework may call it twice on the same value, and the second call produces the same `Config`, one `CaptureClientIP` in each middleware group and one service registration.
- `Config` masks `SecretKey` through `fmt.Formatter` and `slog.LogValuer` and is tagged `json:"-"` (ADR 0019).

## Consequences

- No config file to publish or to keep in sync with the package.
- Applications that do not use `.env.example` need nothing beyond their normal environment.
- Settings that fail to parse are reported at startup together with the framework's own invalid settings.
