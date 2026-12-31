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

func (s *SQLite) GetReads(account int64, reader_name string, from, to int64) ([]types.Read, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	toVal := to
	if to < from {
		toVal = from + 360
	}
	res, err := db.QueryContext(
		ctx,
		"SELECT key_value, identifier, seconds, milliseconds, ident_type, type, antenna,"+
			" reader, rssi FROM a_read NATURAL JOIN api_key WHERE account_id=? AND "+
			"LOWER(key_name)=LOWER(?) AND seconds>=? AND seconds<=?;",
		account,
		reader_name,
		from,
		toVal,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving reads: %v", err)
	}
	defer res.Close()
	var outReads []types.Read
	for res.Next() {
		var read types.Read
		err := res.Scan(
			&read.Key,
			&read.Identifier,
			&read.Seconds,
			&read.Milliseconds,
			&read.IdentType,
			&read.Type,
			&read.Antenna,
			&read.Reader,
			&read.RSSI,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting read: %v", err)
		}
		outReads = append(outReads, read)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading reads: %v", err)
	}
	return outReads, nil
}

func (s *SQLite) AddReads(key string, reads []types.Read) ([]types.Read, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("unable to begin transaction: %v", err)
	}
	stmt, err := tx.PrepareContext(
		ctx,
		"INSERT OR IGNORE INTO a_read("+
			"key_value, "+
			"identifier, "+
			"seconds, "+
			"milliseconds, "+
			"ident_type, "+
			"type, "+
			"antenna, "+
			"reader, "+
			"rssi"+
			") VALUES ("+
			"?, "+
			"?, "+
			"?, "+
			"?, "+
			"?, "+
			"?, "+
			"?, "+
			"?, "+
			"?"+
			");",
	)
	if err != nil {
		return nil, fmt.Errorf("unable to prepare statement for read add: %v", err)
	}
	defer stmt.Close()
	var outReads []types.Read
	for _, read := range reads {
		_, err := stmt.ExecContext(
			ctx,
			key,
			read.Identifier,
			read.Seconds,
			read.Milliseconds,
			read.IdentType,
			read.Type,
			read.Antenna,
			read.Reader,
			read.RSSI,
		)
		if err != nil {
			tx.Rollback()
			return outReads, fmt.Errorf("error adding reads to database: %v", err)
		}
		outReads = append(outReads, read)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("unable to commit transaction: %v", err)
	}
	return reads, nil
}

func (s *SQLite) DeleteReaderReads(account int64, reader_name string, from, to int64) (int64, error) {
	if to < from {
		return 0, errors.New("second input variable must be greater than first")
	}
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM a_read AS r WHERE r.seconds>=? AND r.seconds<=? AND EXISTS "+
			"(SELECT * FROM api_key AS a WHERE r.key_value=a.key_value AND "+
			"a.account_id=? AND LOWER(a.key_name)=LOWER(?));",
		from,
		to,
		account,
		reader_name,
	)
	if err != nil {
		return 0, fmt.Errorf("unable to delete reads: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("unable to determine rows affected by delete: %v", err)
	}
	return rows, nil
}

func (s *SQLite) DeleteKeyReads(key string) (int64, error) {
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM a_read WHERE key_value=?;",
		key,
	)
	if err != nil {
		return 0, fmt.Errorf("unable to delete reads: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("unable to determine rows affected by delete: %v", err)
	}
	return rows, nil
}

func (s *SQLite) DeleteReaderReadsBefore(account int64, reader_name string, to int64) (int64, error) {
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM a_read AS r WHERE r.seconds<=? AND EXISTS (SELECT * FROM api_key AS a WHERE "+
			"r.key_value=a.key_value AND a.account_id=? AND LOWER(a.key_name)=LOWER(?));",
		to,
		account,
		reader_name,
	)
	if err != nil {
		return 0, fmt.Errorf("unable to delete reads: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("unable to determine rows affected by delete: %v", err)
	}
	return rows, nil
}

// DeleteReaderReadsAfter deletes a reader's reads from the given time on.
func (s *SQLite) DeleteReaderReadsAfter(account int64, reader_name string, from int64) (int64, error) {
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM a_read AS r WHERE r.seconds>=? AND EXISTS (SELECT * FROM api_key AS a WHERE "+
			"r.key_value=a.key_value AND a.account_id=? AND LOWER(a.key_name)=LOWER(?));",
		from,
		account,
		reader_name,
	)
	if err != nil {
		return 0, fmt.Errorf("unable to delete reads: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("unable to determine rows affected by delete: %v", err)
	}
	return rows, nil
}

func (s *SQLite) DeleteReaderReadsBetween(account int64, reader_name string) (int64, error) {
	db, err := s.GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"DELETE FROM a_read AS r WHERE EXISTS (SELECT * FROM api_key AS a WHERE "+
			"r.key_value=a.key_value AND a.account_id=? AND LOWER(a.key_name)=LOWER(?));",
		account,
		reader_name,
	)
	if err != nil {
		return 0, fmt.Errorf("unable to delete reads: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("unable to determine rows affected by delete: %v", err)
	}
	return rows, nil
}

