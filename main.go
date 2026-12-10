package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	sqle "github.com/dolthub/go-mysql-server"
	"github.com/dolthub/go-mysql-server/memory"
	"github.com/dolthub/go-mysql-server/server"
	gmsql "github.com/dolthub/go-mysql-server/sql"
	_ "github.com/go-sql-driver/mysql"
)

const dbName = "appdb"

// startMySQL starts an in-process MySQL-compatible server on 127.0.0.1:port.
// Pass port 0 to pick a free port. Returns the actual address and a stop func.
func startMySQL(ctx context.Context, port int) (addr string, stop func(), err error) {
	pro := memory.NewDBProvider(memory.NewDatabase(dbName))
	engine := sqle.NewDefault(pro)

	cfg := server.Config{
		Protocol: "tcp",
		Address:  fmt.Sprintf("127.0.0.1:%d", port),
	}
	s, err := server.NewServer(cfg, engine, gmsql.NewContext, memory.NewSessionBuilder(pro), nil)
	if err != nil {
		return "", nil, err
	}
	// shortcut: Start() blocks on Accept, so run it in a goroutine and assume the
	// listener is ready immediately (it is bound before Start). Errors after that
	// are not propagated; upgrade if startup failure needs to be observable.
	go s.Start()
	return s.Listener.Addr().String(), func() { s.Close() }, nil
}

func main() {
	ctx := context.Background()
	addr, stop, err := startMySQL(ctx, 3306)
	if err != nil {
		log.Fatal(err)
	}
	defer stop()

	db, err := sql.Open("mysql", fmt.Sprintf("root@tcp(%s)/%s", addr, dbName))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	store := NewUserStore(db)
	if err := store.Migrate(ctx); err != nil {
		log.Fatal(err)
	}
	u, err := store.Create(ctx, "Alice", "alice@example.com")
	if err != nil {
		log.Fatal(err)
	}
	found, err := store.FindByEmail(ctx, u.Email)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("created and found user: id=%d name=%s email=%s\n", found.ID, found.Name, found.Email)
}

// unused but keeps the import graph obvious: gmsql types are used via memory
var _ = gmsql.NewContext
