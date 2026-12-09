# 17. Package functions, with interfaces declared by the consumer

## Context

The package's operations need the merchant configuration and an HTTP client, both of which belong to the application that installed it. An application's own code needs to call the operations from handlers, jobs and listeners, and to replace them in tests.

## Alternatives Considered

### 1. A client object the application constructs and passes around

- **Cons:** the application has to store and inject it; the framework already has a way to find a package's service from a context.

### 2. Package functions that take a `ctx` and find the service from it (chosen)

- **Pros:** the same shape as the framework's own `httpclient.Get(ctx, ...)` and `event.Dispatch(ctx, ...)`; nothing to wire; the function works in a handler, a job, a listener and a command.
- **Cons:** a call with a context that does not carry the application cannot work.

### 3. An exported interface that the package defines and the application implements

- **Cons:** Go interfaces are best declared by the code that uses them; a wide package-owned interface forces every fake to implement every operation.

## Decision

Operations are functions: `wayforpay.Refund(ctx, ...)`. Each finds its `*Package` with `laravel.ServicesOf[*Package](ctx)`, which `Package.Register` made possible through `app.Services(p)`. A context that does not belong to an application with the package listed is a programmer's error, as in the framework, so the lookup panics; the panic message is extended with `add wayforpay.New() to laravel.Options.Packages`.

Functions have no `Get` prefix and write initialisms in one case (`URL`, `IP`, `ID`, `CVV`, `JSON`, `IBAN`, `OKPO`, `MFO`, `P2P`). Every function returns `error` last.

The package exports no interface. An application that wants to fake an operation declares the one-method interface it uses, which `wayforpay.Refund` satisfies through a small adapter:

```go
type Refunder interface {
	Refund(ctx context.Context, orderReference string, amount float64, currency, comment string) (map[string]any, error)
}
```

For an end-to-end test it does not need an interface at all: it fakes the HTTP transport with `httpclienttest` and calls the real function.

## Consequences

- Application code stays free of package types it does not use.
- There is no object to construct in a test; building the application with `wayforpay.New()` in `Packages` is enough.
- The package-level API is a flat list of functions, listed by `go doc`.
