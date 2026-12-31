/*
Chronokeep Remote - Remote Tag Read API
Copyright (C) 2026 James Sentinella

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package sqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// cutConnector connects to a database that drops the connection after sending `rows` reads.
type cutConnector struct{ rows int }

type cutConn struct{ rows int }

type cutRows struct{ left int }

func (c cutConnector) Connect(context.Context) (driver.Conn, error) { return cutConn(c), nil }
func (c cutConnector) Driver() driver.Driver                       { return nil }

func (c cutConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c cutConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }
func (c cutConn) Close() error                        { return nil }
func (c cutConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &cutRows{left: c.rows}, nil
}

func (r *cutRows) Columns() []string {
	return []string{"key_value", "identifier", "seconds", "milliseconds", "ident_type", "type", "antenna", "reader", "rssi"}
}
func (r *cutRows) Close() error { return nil }
func (r *cutRows) Next(dest []driver.Value) error {
	if r.left < 1 {
		return errors.New("connection lost")
	}
	r.left--
	copy(dest, []driver.Value{"key", "100", int64(r.left), int64(0), "chip", "reader", int64(1), "1", "-50"})
	return nil
}

func TestReadsCutShortAreAnError(t *testing.T) {
	db := &SQLite{db: sql.OpenDB(cutConnector{rows: 2})}
	reads, err := db.GetReads(1, "reader", 0, 100)
	assert.Error(t, err)
	assert.Empty(t, reads)
}

func TestLookupsCutShortAreAnError(t *testing.T) {
	db := &SQLite{db: sql.OpenDB(cutConnector{})}
	for name, look := range map[string]func() error{
		"GetAccount":          func() error { _, err := db.GetAccount("a@test.com"); return err },
		"GetAccounts":         func() error { _, err := db.GetAccounts(); return err },
		"GetAccountByAuthID":  func() error { _, err := db.GetAccountByAuthID(1); return err },
		"GetAccountKeys":      func() error { _, err := db.GetAccountKeys(1); return err },
		"GetAccountKeysByKey": func() error { _, err := db.GetAccountKeysByKey("key"); return err },
		"GetKey":              func() error { _, err := db.GetKey("key"); return err },
		"GetKeyAndAccount":    func() error { _, err := db.GetKeyAndAccount("key"); return err },
		"GetNotification":     func() error { _, err := db.GetNotification(1, "reader"); return err },
	} {
		assert.Error(t, look(), name)
	}
}
