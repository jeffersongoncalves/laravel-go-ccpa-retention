![Laravel Go CCPA Retention](banners/laravel-go-ccpa-retention.png)

# Laravel Go CCPA Retention

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-ccpa-retention?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ccpa-retention/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-ccpa-retention/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-ccpa-retention/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-ccpa-retention?style=flat-square)](LICENSE.md)

CCPA retention (Cal. Civ. Code §1798.100(a)(3): no longer than reasonably necessary) for [Laravel for Go](https://go.laravel.com): once a column's retention period ends, anonymize it with its own strategy (`Keep` columns are nullified: the legal duty to keep them ended too). Runs daily; tombstones make it idempotent and let `ccpa:retention-reapply` erase data a backup restore brought back. The work is the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine's, over the retention periods declared with [laravel-go-ccpa](https://github.com/jeffersongoncalves/laravel-go-ccpa).

Go port of [jeffersongoncalves/laravel-ccpa-retention](https://github.com/jeffersongoncalves/laravel-ccpa-retention).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-ccpa-retention
```

```go
import (
	"github.com/jeffersongoncalves/laravel-go-ccpa"
	"github.com/jeffersongoncalves/laravel-go-ccpa-retention"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

laravel.Options{
	Packages: []laravel.Package{
		ccpa.New(func(cfg *privacy.Config) {
			cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
				{Column: "name", Anonymize: privacy.Mask, Retention: privacy.Years(1)},
				{Column: "ssn", Anonymize: privacy.Keep, Retention: privacy.Years(5)}, // legal duty
			}}}
		}),
		ccparetention.New(), // ccpa:retention daily
	},
}
```

Periods count from the model's `RetentionStart` column (`created_at` by default). Disclose each period in your notice at collection (§1798.100(a)(3)).

## Usage

```bash
your-app ccpa:retention --dry-run   # Customer.name (1y): would anonymize 1
your-app ccpa:retention
your-app ccpa:retention-reapply     # after restoring a backup
```

```go
report, err := ccparetention.Run(ctx, false) // []privacy.RetentionRow{Model, Column, Retention, Records}
n, err := ccparetention.Reapply(ctx)
```

Errors come back as `error` (no hash key, query errors). Differences from the PHP package: no events or notifications; the engine does the work.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
