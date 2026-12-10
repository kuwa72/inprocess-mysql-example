# 本番MySQLとの差異メモ

このリポジトリのテストは [go-mysql-server](https://github.com/dolthub/go-mysql-server) v0.20.0
（同梱の `memory` バックエンド）を使っている。MySQLプロトコル互換だが **本物の mysqld ではない**。
CIでは気づけず本番でだけ起きる事故を防ぐため、差異を整理する。

出典: go-mysql-server README / issues、[Dolt の MySQL 互換性ドキュメント](https://docs.dolthub.com/sql-reference/sql-support)。
v0.20.0 時点の情報。バージョンアップで変わる可能性がある。

## 1. 致命的に効かないもの（テストが意味をなさなくなる領域）

| 機能 | memory バックエンドの挙動 | 本番との差 |
|---|---|---|
| トランザクション | `START TRANSACTION` / `COMMIT` / `ROLLBACK` は **no-op**（[issue #1506](https://github.com/dolthub/go-mysql-server/issues/1506)） | ロールバック・分離レベル・デッドロックの検証は **一切できない** |
| インデックス | インデックス参照・JOINでも内部的に **全件スキャン**（[issue #1347](https://github.com/dolthub/go-mysql-server/issues/1347)） | 実行計画・N+1・スロークエリの検証はできない |
| 並行実行 | **スレッドセーフでない**（[issue #1306](https://github.com/dolthub/go-mysql-server/issues/1306)）。DDL/DMLは単一goroutineに限定する必要がある | レースコンディションや同時更新のテストは不可能 |

**この3つに依存するロジック（トランザクション境界、パフォーマンス、並行制御）は、
このCIでは検証できない。** testcontainers 等で本物の mysqld を使う必要がある。

## 2. 動くが本番と異なるもの

- **エンジンの出自**: go-mysql-server は独自実装のSQLエンジン。オプティマイザ・型変換・
  エラーメッセージ・エラーコードは mysqld の再現ではなく「互換を目指したもの」。
  エラーコードやメッセージ文字列に依存するコード（例: 1062 = duplicate entry の判定）は
  個別に確認が必要。
- **認証・権限**: デフォルトは認証なし相当。GRANT/ユーザー管理はエミュレーションで、
  本番の `mysql.user` ベースの権限モデルとは別物。権限まわりのテストには使えない。
- **永続化なし**: プロセス内のインメモリのみ。再起動で消える（テスト用途ではむしろ利点）。
- **文字セット・照合順序**: utf8mb4 等は扱えるが、照合順序の細部（`utf8mb4_0900_ai_ci` など
  MySQL 8.0 固有の collation の完全な一致）は保証されない。大小文字・半角全角の比較結果が
  本番と違う可能性がある。
- **AUTO_INCREMENT**: この例では動作するが、採番の詳細（ギャップ、rollback後の挙動、
  `auto_increment_increment` 等のサーバー変数）は再現されない。そもそもトランザクションが
  no-op なので rollback 絡みの採番挙動は問いようがない。

## 3. そもそも存在しないもの

- レプリケーション、バイナリログ
- ストアドプロシージャ・トリガーの完全な互換（サポートは進んでいるが完全ではない）
- `EXPLAIN` の本番相当の実行計画（コストベースのオプティマイザが違う）
- `INFORMATION_SCHEMA` / `SHOW` 系の一部（対応範囲は限定的）
- SSL/TLS接続、unix socket の細かい挙動
- サーバー変数の大部分（`sql_mode` など、設定しても効果がない/無視されるものがある）

## 4. 使い分けの指針

| テストしたいこと | 手段 |
|---|---|
| CRUD・SQL文の構文・アプリ側のマッピングロジック | **このリポジトリの方式**（速い・CIにサービス不要） |
| トランザクション・整合性制約の実挙動 | testcontainers で本物の mysqld |
| パフォーマンス・実行計画 | 本物の mysqld + 本番相当のデータ量 |
| マイグレーションの冪等性・DDL | 本物の mysqld 推奨（memory はDDLもスレッドセーフでない） |

実用的には、ユニット〜薄い結合テストを go-mysql-server で速く回し、
トランザクションが絡む核心部分だけ本物の mysqld に寄せる二層構造が現実的。
