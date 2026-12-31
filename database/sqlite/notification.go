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
	"chronokeep/remote/types"
	"context"
	"errors"
	"fmt"
	"time"
)

func (s *SQLite) GetNotification(account int64, reader_name string) (*types.Notification, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT n.notification_id, n.notification_type, n.notification_when "+
			"FROM (SELECT key_value AS kv, MAX(notification_when) AS max_when FROM notification GROUP BY key_value) AS b JOIN notification AS n ON b.max_when=n.notification_when AND b.kv=n.key_value "+
			"NATURAL JOIN api_key AS a "+
			"WHERE a.account_id=? AND LOWER(a.key_name)=LOWER(?) AND n.notification_when>?;",
		account,
		reader_name,
		time.Now().Add(time.Minute*-5).Unix(),
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving notification: %v", err)
	}
	defer res.Close()
	var out types.Notification
	var when int64
	if res.Next() {
		err := res.Scan(
			&out.Identifier,
			&out.Type,
			&when,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting notifications: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading notifications: %v", err)
		}
		return nil, nil
	}
	out.When = time.Unix(when, 0)
	return &out, nil
}

func (s *SQLite) SaveNotification(notification *types.RequestNotification, key string) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	valid := false
	switch notification.Type {
	case "SHUTTING_DOWN", "RESTARTING", "HIGH_TEMP", "MAX_TEMP", "BATTERY_LOW", "BATTERY_CRITICAL":
		valid = true
	}
	if !valid {
		return fmt.Errorf("%v is not a valid type", notification.Type)
	}
	when, err := time.Parse(time.RFC3339, notification.When)
	if err != nil {
		return fmt.Errorf("unable to parse time value: %v", err)
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO notification(notification_type, notification_when, key_value) VALUES(?, ?, ?);",
		notification.Type,
		when.Unix(),
		key,
	)
	if err != nil {
		return fmt.Errorf("unable to add notification: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected: %v", err)
	}
	if rows < 1 {
		return errors.New("insert appears to be unsuccessful")
	}
	return nil
}

