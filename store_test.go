package main

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUserStore(t *testing.T) {
	ctx := context.Background()

	addr, stop, err := startMySQL(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	db, err := sql.Open("mysql", fmt.Sprintf("root@tcp(%s)/%s", addr, dbName))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := NewUserStore(db)
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	u, err := store.Create(ctx, "Bob", "bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 {
		t.Fatal("expected non-zero id")
	}

	found, err := store.FindByEmail(ctx, "bob@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if found.Name != "Bob" {
		t.Fatalf("got name %q, want Bob", found.Name)
	}
}
