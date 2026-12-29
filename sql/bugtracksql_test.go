package bugtracksql_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"

	bugtracksql "github.com/cipl-sheik/bugtracking-go/sql"
	"github.com/cipl-sheik/bugtracking-go/sql/internal/fakedriver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpen_ErrorsWhenSystemUnrecognized(t *testing.T) {
	t.Parallel()
	fakedriver.Register("fake-ctx-open-req", fakedriver.NewCtx())
	_, err := bugtracksql.Open("fake-ctx-open-req", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable to autodetect db.system")
	assert.Contains(t, err.Error(), "fake-ctx-open-req")
}

func TestOpen_AutodetectsSystemFromDriverName(t *testing.T) {
	t.Parallel()
	fakedriver.Register("mysql", fakedriver.NewCtx())

	db, err := bugtracksql.Open("mysql", "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), "INSERT INTO t VALUES (1)")
	require.NoError(t, err)
}

func TestOpenDB_RequiresDatabaseSystem(t *testing.T) {
	t.Parallel()
	conn := fakedriver.NewCtxConnector(fakedriver.NewCtx())
	_, err := bugtracksql.OpenDB(conn)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "WithDatabaseSystem is required")
}

func TestWrapDriver_RequiresDatabaseSystem(t *testing.T) {
	t.Parallel()
	_, err := bugtracksql.WrapDriver(fakedriver.NewCtx())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "WithDatabaseSystem is required")
}

func TestWrapConnector_RequiresDatabaseSystem(t *testing.T) {
	t.Parallel()
	conn := fakedriver.NewCtxConnector(fakedriver.NewCtx())
	_, err := bugtracksql.WrapConnector(conn)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "WithDatabaseSystem is required")
}

func TestRegister_AutodetectsSystemFromName(t *testing.T) {
	t.Parallel()
	err := bugtracksql.Register("postgres", fakedriver.NewCtx())
	require.NoError(t, err)

	db, err := sql.Open("bugtracksql-postgres", "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), "SELECT 1")
	require.NoError(t, err)
}

func TestOpen_PassthroughContextDriver(t *testing.T) {
	t.Parallel()
	fakedriver.Register("fake-ctx-open", fakedriver.NewCtx())
	db, err := bugtracksql.Open("fake-ctx-open", "",
		bugtracksql.WithDatabaseSystem(bugtracksql.SystemPostgreSQL),
		bugtracksql.WithDatabaseName("appdb"),
		bugtracksql.WithServerAddress("localhost", 5432),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	require.NoError(t, db.PingContext(ctx))

	_, err = db.ExecContext(ctx, "INSERT INTO t VALUES (1)")
	require.NoError(t, err)

	rows, err := db.QueryContext(ctx, "SELECT 1")
	require.NoError(t, err)
	_ = rows.Close()
}

func TestOpen_PassthroughLegacyDriver(t *testing.T) {
	t.Parallel()
	fakedriver.Register("fake-legacy-open", fakedriver.NewLegacy())
	db, err := bugtracksql.Open("fake-legacy-open", "",
		bugtracksql.WithDatabaseSystem("mysql"),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), "INSERT INTO t VALUES (1)")
	require.NoError(t, err)
	_, err = db.QueryContext(context.Background(), "SELECT 1")
	require.NoError(t, err)
}

func TestOpen_PropagatesDriverError(t *testing.T) {
	t.Parallel()
	drv := fakedriver.NewCtx()
	drv.SetFailure(fakedriver.ErrDriver)
	fakedriver.Register("fake-ctx-err", drv)
	db, err := bugtracksql.Open("fake-ctx-err", "", bugtracksql.WithDatabaseSystem("postgresql"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), "INSERT INTO t VALUES (1)")
	require.ErrorIs(t, err, fakedriver.ErrDriver)
}

func TestRegister_WrappedDriverUsable(t *testing.T) {
	t.Parallel()
	err := bugtracksql.Register("reg-ctx",
		fakedriver.NewCtx(),
		bugtracksql.WithDatabaseSystem("postgresql"),
	)
	require.NoError(t, err)

	db, err := sql.Open("bugtracksql-reg-ctx", "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), "SELECT 1")
	require.NoError(t, err)
}

func TestRegister_ErrorsWhenSystemUnrecognized(t *testing.T) {
	t.Parallel()
	// Unknown driver name and no explicit WithDatabaseSystem — Register must
	// error with an autodetect-miss message.
	err := bugtracksql.Register("reg-missing", fakedriver.NewCtx())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unable to autodetect db.system")
}

func TestOpen_PassthroughMinimalDriver(t *testing.T) {
	t.Parallel()
	fakedriver.Register("fake-minimal-open", fakedriver.NewMinimal())
	db, err := bugtracksql.Open("fake-minimal-open", "",
		bugtracksql.WithDatabaseSystem("sqlite"),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	_, err = db.ExecContext(ctx, "INSERT INTO t VALUES (1)")
	require.NoError(t, err)

	rows, err := db.QueryContext(ctx, "SELECT 1")
	require.NoError(t, err)
	_ = rows.Close()
}

func TestOpen_MinimalDriverPropagatesStmtError(t *testing.T) {
	t.Parallel()
	drv := fakedriver.NewMinimal()
	drv.SetFailure(fakedriver.ErrDriver)
	fakedriver.Register("fake-minimal-err", drv)
	db, err := bugtracksql.Open("fake-minimal-err", "", bugtracksql.WithDatabaseSystem("sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), "INSERT INTO t VALUES (1)")
	require.ErrorIs(t, err, fakedriver.ErrDriver)
}

func TestBeginTx_RejectsNonDefaultOptsOnLegacyDriver(t *testing.T) {
	t.Parallel()
	fakedriver.Register("fake-legacy-begintx", fakedriver.NewLegacy())
	db, err := bugtracksql.Open("fake-legacy-begintx", "",
		bugtracksql.WithDatabaseSystem("mysql"),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())

	_, err = db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "non-default TxOptions")

	_, err = db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "non-default TxOptions")
}

func TestOpenDB_PropagatesConnectorClose(t *testing.T) {
	t.Parallel()
	conn := fakedriver.NewCtxConnector(fakedriver.NewCtx())
	db, err := bugtracksql.OpenDB(conn, bugtracksql.WithDatabaseSystem("postgresql"))
	require.NoError(t, err)

	require.NoError(t, db.PingContext(context.Background()))
	require.NoError(t, db.Close())

	assert.Equal(t, 1, conn.CloseCount(),
		"bugtrackConnector.Close must delegate to the inner io.Closer")
}

func TestWrapConnector_LegacyDriverHidesDriverContext(t *testing.T) {
	t.Parallel()
	conn := fakedriver.NewLegacyConnector(fakedriver.NewLegacy())
	db, err := bugtracksql.OpenDB(conn, bugtracksql.WithDatabaseSystem("mysql"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, ok := db.Driver().(driver.DriverContext)
	assert.False(t, ok, "wrapper must not claim DriverContext when inner driver lacks it")
}

func TestWrapConnector_CtxDriverExposesDriverContext(t *testing.T) {
	t.Parallel()
	conn := fakedriver.NewCtxConnector(fakedriver.NewCtx())
	db, err := bugtracksql.OpenDB(conn, bugtracksql.WithDatabaseSystem("postgresql"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, ok := db.Driver().(driver.DriverContext)
	assert.True(t, ok, "wrapper must expose DriverContext when inner driver implements it")
}

func TestOpenDB_WrapsConnector(t *testing.T) {
	t.Parallel()
	connector, err := fakedriver.NewCtx().OpenConnector("")
	require.NoError(t, err)
	db, err := bugtracksql.OpenDB(connector, bugtracksql.WithDatabaseSystem("postgresql"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(context.Background(), "SELECT 1")
	require.NoError(t, err)
}
