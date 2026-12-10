# inprocess-mysql-example

プロセス組み込みMySQL（[go-mysql-server](https://github.com/dolthub/go-mysql-server)）を使ったCI実証。

外部のmysqldもコンテナも不要で、テストプロセス内にMySQLプロトコル互換サーバーを立て、
`go-sql-driver/mysql` 経由で実際のSQL（`database/sql`）をテストできる。
CIでは `go test` だけで完結し、GitHub Actions 上で MySQL サービスを起動する必要がない。

## 構成

- `main.go` — `startMySQL`: インメモリDBを載せた go-mysql-server を 127.0.0.1 上で起動する
- `store.go` — `UserStore`: `database/sql` 越しにMySQLプロトコルで話すアプリ側ロジック
- `store_test.go` — テスト対象が本物と同じ経路（TCP + MySQLプロトコル）で動くことを確認
- `.github/workflows/ci.yml` — `go vet` + `go test -race` のみ。DBサービス定義なし

## 実行

```
go test ./...
go run .
```

## 注意

go-mysql-server はMySQL互換のエンジンであり、本物のmysqldではない。
本番との差異と使い分けの指針は [docs/production-diff.md](docs/production-diff.md) を参照。
