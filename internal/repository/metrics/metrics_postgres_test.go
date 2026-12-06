package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	logs "github.com/omcg33/go-metrics/internal/logger"
	"github.com/stretchr/testify/assert"
)

func TestUpdateMetrics_RetriesRetriableThreeTimes(t *testing.T) {
	retriable := &pgconn.PgError{Code: pgerrcode.ConnectionFailure}
	dbMock := &beginFailConn{errs: []error{retriable, retriable, retriable}}

	err := newPgRepo(t, dbMock).UpdateMetrics(nil)

	assert.ErrorIs(t, err, retriable)
	assert.Equal(t, 3, dbMock.begins)
}

func TestUpdateMetrics_SucceedsOnRetry(t *testing.T) {
	retriable := &pgconn.PgError{Code: pgerrcode.ConnectionFailure}
	dbMock := &beginFailConn{errs: []error{retriable}}

	err := newPgRepo(t, dbMock).UpdateMetrics(nil)

	assert.NoError(t, err)
	assert.Equal(t, 2, dbMock.begins)
}

func TestUpdateMetrics_NonRetriableStops(t *testing.T) {
	nonRetriable := &pgconn.PgError{Code: pgerrcode.UniqueViolation}
	dbMock := &beginFailConn{errs: []error{nonRetriable}}

	err := newPgRepo(t, dbMock).UpdateMetrics(nil)

	assert.ErrorIs(t, err, nonRetriable)
	assert.Equal(t, 1, dbMock.begins)
}

func newPgRepo(t *testing.T, db driver.Connector) *MetricsPostgressRepository {
	t.Helper()
	repo := &MetricsPostgressRepository{
		logger:     logs.NewNop(),
		classifier: NewPostgresErrorClassifier(),
		db:         sql.OpenDB(db),
	}
	t.Cleanup(func() { repo.db.Close() })
	return repo
}

type beginFailConn struct {
	begins int
	errs   []error
}

func (c *beginFailConn) Connect(context.Context) (driver.Conn, error) { return c, nil }
func (c *beginFailConn) Driver() driver.Driver                         { return beginFailDriver{} }
func (c *beginFailConn) Prepare(string) (driver.Stmt, error)           { return nil, driver.ErrBadConn }
func (c *beginFailConn) Close() error                                  { return nil }
func (c *beginFailConn) Begin() (driver.Tx, error) {
	i := c.begins
	c.begins++
	if i < len(c.errs) && c.errs[i] != nil {
		return nil, c.errs[i]
	}
	return okTx{}, nil
}

type okTx struct{}

func (okTx) Commit() error   { return nil }
func (okTx) Rollback() error { return nil }

type beginFailDriver struct{}

func (beginFailDriver) Open(string) (driver.Conn, error) { return nil, driver.ErrBadConn }
