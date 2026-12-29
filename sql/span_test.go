package bugtracksql

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/cipl-sheik/bugtracking-go"
	"github.com/cipl-sheik/bugtracking-go/internal/bugtracktest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartSpan_NoParentReturnsNil(t *testing.T) {
	t.Parallel()
	span := startQuerySpan(context.Background(), nil, &config{system: SystemPostgreSQL}, opQuery, "SELECT 1")
	assert.Nil(t, span, "startSpan without parent must return nil")
}

func TestStartSpan_SpanData(t *testing.T) {
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		ctx := f.NewContext(context.Background())
		ctx, parent := bugtrack.StartSpan(ctx, "root")
		t.Cleanup(parent.Finish)

		cfg := &config{
			system:        SystemPostgreSQL,
			driverName:    "pgx",
			dbName:        "appdb",
			host:          "db.example.com",
			port:          5432,
			socketAddress: "10.0.0.1",
			socketPort:    5433,
		}
		span := startQuerySpan(ctx, nil, cfg, opQuery, "SELECT 1")
		require.NotNil(t, span)

		assert.Equal(t, "SELECT ?", span.Description)
		assert.Equal(t, "SELECT ?", span.Data["db.query.text"])
		assert.Equal(t, "postgresql", span.Data["db.system.name"])
		assert.Equal(t, "pgx", span.Data["db.driver.name"])
		assert.Equal(t, "appdb", span.Data["db.namespace"])
		assert.Equal(t, "db.example.com", span.Data["server.address"])
		assert.Equal(t, 5432, span.Data["server.port"])
		assert.Equal(t, "10.0.0.1", span.Data["server.socket.address"])
		assert.Equal(t, 5433, span.Data["server.socket.port"])
		// db.user is absent — user info is not collected.
		assert.Nil(t, span.Data["db.user"])
	})
}

func TestFinishSpan_StatusMapping(t *testing.T) {
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		ctx := f.NewContext(context.Background())
		ctx, parent := bugtrack.StartSpan(ctx, "root")
		t.Cleanup(parent.Finish)

		okSpan := startQuerySpan(ctx, nil, &config{system: SystemPostgreSQL}, opQuery, "SELECT 1")
		require.NotNil(t, okSpan, "startSpan must return a span when a parent is present")
		finishSpan(okSpan, nil)
		assert.Equal(t, bugtrack.SpanStatusOK, okSpan.Status)

		errSpan := startQuerySpan(ctx, nil, &config{system: SystemPostgreSQL}, opExec, "INSERT INTO t VALUES (1)")
		finishSpan(errSpan, errors.New("boom"))
		assert.Equal(t, bugtrack.SpanStatusInternalError, errSpan.Status)
	})
}

func TestStartQuerySpan_UsesTransactionParent(t *testing.T) {
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		ctx := f.NewContext(context.Background())
		ctx, parent := bugtrack.StartSpan(ctx, "root")
		t.Cleanup(parent.Finish)

		cfg := &config{system: SystemPostgreSQL}
		conn := &bugtrackConn{cfg: cfg}
		txSpan := startTxSpan(ctx, cfg)
		require.NotNil(t, txSpan)
		conn.activeTx = newTx(nil, txSpan)

		querySpan := startQuerySpan(context.Background(), conn, cfg, opQuery, "SELECT 42")
		require.NotNil(t, querySpan)
		assert.Equal(t, txSpan.SpanID, querySpan.ParentSpanID)
		assert.Equal(t, "SELECT ?", querySpan.Description)
	})
}

type testConn struct{}

func (testConn) Prepare(string) (driver.Stmt, error) { return nil, nil }
func (testConn) Close() error                        { return nil }
func (testConn) Begin() (driver.Tx, error)           { return testTx{}, nil }

type testTx struct{}

func (testTx) Commit() error   { return nil }
func (testTx) Rollback() error { return nil }

func TestBeginClearsActiveTxSpan(t *testing.T) {
	conn := &bugtrackConn{conn: testConn{}, cfg: &config{system: SystemPostgreSQL}}
	conn.activeTx = newTx(nil, &bugtrack.Span{})

	tx, err := conn.Begin()
	require.NoError(t, err)
	assert.Nil(t, conn.txSpanOrNil())

	require.NoError(t, tx.Commit())
	assert.Nil(t, conn.txSpanOrNil())
}

func TestBugTrackTxFinishClearsConnSpan(t *testing.T) {
	bugtracktest.Run(t, func(t *testing.T, f *bugtracktest.Fixture) {
		ctx := f.NewContext(context.Background())
		ctx, parent := bugtrack.StartSpan(ctx, "root")
		t.Cleanup(parent.Finish)

		cfg := &config{system: SystemPostgreSQL}
		conn := &bugtrackConn{cfg: cfg}
		span := startTxSpan(ctx, cfg)
		require.NotNil(t, span)

		tx := newTx(nil, span)
		conn.activeTx = tx
		tx.finish(nil, bugtrack.SpanStatusOK)

		assert.Nil(t, conn.txSpanOrNil())
		assert.Equal(t, bugtrack.SpanStatusOK, span.Status)
	})
}
