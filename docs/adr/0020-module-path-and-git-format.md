# 20. Module path and git object format

## Context

Go modules are fetched through the module proxy and the version control system, and the module path is also the import path of every user. Two choices have to be made before the first release: the path, and the git object format of the repository (SHA-1 or SHA-256).

## Decision

- The module path is `github.com/AratKruglik/wayforpay-laravel-go`; the package name is `wayforpay`, at the root of the module. `go.mod` says `go 1.27` and requires `go.laravel.com v0.3.0`; the `go` directive is not raised without a reason.
- The repository uses **SHA-1** git objects, the default.

The path was chosen without a separate confirmation round; the cost of being wrong is to rename the module path (a find and replace in imports and `go.mod`) before the first version is published.

SHA-256 repositories exist and are attractive, but `go get <path>@<commit>` through a VCS and `proxy.golang.org` could not be verified for one without a pushed remote, so the repository stays on SHA-1. If SHA-256 is wanted later, check `GOFLAGS=-mod=mod GOPROXY=direct go get <path>@<commit>` against the pushed repository first.

The CI workflow therefore checks out with `actions/checkout` as it is, with no object-format option.

## Consequences

- `go get github.com/AratKruglik/wayforpay-laravel-go` resolves the way it does for any module.
- Changing the module path or the object format later means changing every importer or re-initialising the repository; it is cheapest before the first published version.
