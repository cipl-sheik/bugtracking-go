// Package bugtracksql provides BugTrack instrumentation for database/sql drivers.
//
// It wraps an existing driver so that queries and executions become BugTrack
// spans and are surfaced in the Queries module.
//
// Example:
//
//	import (
//	    _ "modernc.org/sqlite"
//	    "github.com/cipl-sheik/bugtracking-go"
//	    bugtracksql "github.com/cipl-sheik/bugtracking-go/sql"
//	)
//
//	db, err := bugtracksql.Open("sqlite", ":memory:",
//	    bugtracksql.WithDatabaseSystem(bugtracksql.SystemSQLite),
//	    bugtracksql.WithDatabaseName("main"),
//	)
//
// For well-known drivers (postgres, pgx, mysql, sqlite, sqlite3, sqlserver,
// mssql, mariadb, oracle, godror, clickhouse, snowflake, ...), Open
// and Register can infer db.system from the registration name, so the option
// is optional:
//
//	db, err := bugtracksql.Open("postgres", dsn) // db.system = "postgresql"
//
// OpenDB, WrapDriver, and WrapConnector cannot see a driver name and always
// require WithDatabaseSystem.
package bugtracksql
