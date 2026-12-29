package bugtracksql

import (
	"database/sql/driver"
	"sync/atomic"

	"github.com/cipl-sheik/bugtracking-go"
)

// bugtrackTx wraps a driver.Tx. It also holds the current active span of
// the transaction. On Commit/Rollback the span is set to nil.
type bugtrackTx struct {
	tx   driver.Tx
	span atomic.Pointer[bugtrack.Span]
}

func newTx(tx driver.Tx, span *bugtrack.Span) *bugtrackTx {
	t := &bugtrackTx{tx: tx}
	t.span.Store(span)
	return t
}

// Commit implements driver.Tx.
func (t *bugtrackTx) Commit() error {
	err := t.tx.Commit()
	t.finish(err, bugtrack.SpanStatusOK)
	return err
}

// Rollback implements driver.Tx.
func (t *bugtrackTx) Rollback() error {
	err := t.tx.Rollback()
	t.finish(err, bugtrack.SpanStatusAborted)
	return err
}

// spanOrNil returns the transaction span of an active transaction or nil.
func (t *bugtrackTx) spanOrNil() *bugtrack.Span {
	if t == nil {
		return nil
	}
	return t.span.Load()
}

func (t *bugtrackTx) finish(err error, status bugtrack.SpanStatus) {
	if t == nil {
		return
	}
	span := t.span.Swap(nil)
	if span == nil {
		return
	}
	if err != nil {
		span.Status = bugtrack.SpanStatusInternalError
	} else {
		span.Status = status
	}
	span.Finish()
}
