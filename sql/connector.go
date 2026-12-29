package bugtracksql

import (
	"context"
	"database/sql/driver"
	"io"
)

// bugtrackConnector wraps a driver.Connector so that returned connections are
// wrapped with bugtrackConn.
type bugtrackConnector struct {
	connector driver.Connector
	drv       driver.Driver
	cfg       *config
}

func newConnector(c driver.Connector, cfg *config) *bugtrackConnector {
	return &bugtrackConnector{
		connector: c,
		drv:       newDriver(c.Driver(), cfg),
		cfg:       cfg,
	}
}

// Connect implements driver.Connector.
func (c *bugtrackConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return newConn(conn, c.cfg), nil
}

// Driver implements driver.Connector.
func (c *bugtrackConnector) Driver() driver.Driver { return c.drv }

// Close checks if underlying connector implements io.Closer to Close
// the connection.
func (c *bugtrackConnector) Close() error {
	if cl, ok := c.connector.(io.Closer); ok {
		return cl.Close()
	}
	return nil
}
