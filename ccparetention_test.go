package ccparetention_test

import (
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-ccpa-retention"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestAnonymizesOnceAndReappliesAfterARestore(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			privacy.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					{Column: "name", Anonymize: privacy.Mask, Retention: privacy.Years(1)},
					{Column: "ssn", Anonymize: privacy.Keep, Retention: privacy.Years(5)},
				}}}
			}),
			ccparetention.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":      "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"DATABASE_URL": "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	if err := schema.Create(ctx, "customers", func(t *schema.Blueprint) {
		t.ID()
		t.String("name").Nullable()
		t.String("ssn").Nullable()
		t.Timestamp("created_at")
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("customers").Insert(ctx, db.Values{"name": "Ann", "ssn": "123", "created_at": time.Now().AddDate(-2, 0, 0)}); err != nil {
		t.Fatal(err)
	}
	name := func() string { return must(db.Table("customers").Pluck[string](ctx, "name"))[0] }

	total := 0
	for _, row := range must(ccparetention.Run(ctx, true)) {
		total += row.Records
	}
	if total != 1 || name() != "Ann" {
		t.Fatalf("dry run: %d records, name %q: only name expired, nothing changes", total, name())
	}

	client.Command("ccpa:retention").AssertSuccessful().AssertOutputContains("Customer.name (1y): anonymized 1")
	if name() != "A**" {
		t.Errorf("name = %q", name())
	}
	must(ccparetention.Run(ctx, false))
	if name() != "A**" {
		t.Errorf("anonymized twice: %q", name())
	}

	if _, err := db.Table("customers").Update(ctx, db.Values{"name": "Ann"}); err != nil {
		t.Fatal(err)
	}
	if n := must(ccparetention.Reapply(ctx)); n != 1 || name() != "A**" {
		t.Errorf("reapply = %d, name %q: the restored value is erased again", n, name())
	}
}
