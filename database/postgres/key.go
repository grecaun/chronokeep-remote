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

package postgres

import (
	"chronokeep/remote/database"
	"chronokeep/remote/types"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func (p *Postgres) GetAccountKeys(account int64) ([]types.Key, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT account_id, key_name, key_value, key_type, valid_until FROM api_key WHERE key_deleted=FALSE AND account_id=$1;",
		account,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %v", err)
	}
	defer res.Close()
	var outKeys []types.Key
	for res.Next() {
		var key types.Key
		err := res.Scan(
			&key.AccountIdentifier,
			&key.Name,
			&key.Value,
			&key.Type,
			&key.ValidUntil,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting key: %v", err)
		}
		outKeys = append(outKeys, key)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading key: %v", err)
	}
	return outKeys, nil
}

func (p *Postgres) GetAccountKeysByKey(key string) ([]types.Key, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT account_id, key_name, key_value, key_type, valid_until FROM api_key a WHERE key_deleted=FALSE AND "+
			"EXISTS (SELECT * FROM api_key b WHERE a.account_id=b.account_id AND b.key_value=$1);",
		key,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %v", err)
	}
	defer res.Close()
	var outKeys []types.Key
	for res.Next() {
		var key types.Key
		err := res.Scan(
			&key.AccountIdentifier,
			&key.Name,
			&key.Value,
			&key.Type,
			&key.ValidUntil,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting key: %v", err)
		}
		outKeys = append(outKeys, key)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading key: %v", err)
	}
	return outKeys, nil
}

func (p *Postgres) GetKey(key string) (*types.Key, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Query(
		ctx,
		"SELECT account_id, key_name, key_value, key_type, valid_until FROM api_key WHERE key_deleted=FALSE AND key_value=$1;",
		key,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving key: %v", err)
	}
	defer res.Close()
	var outKey types.Key
	if res.Next() {
		err := res.Scan(
			&outKey.AccountIdentifier,
			&outKey.Name,
			&outKey.Value,
			&outKey.Type,
			&outKey.ValidUntil,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting key: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading key: %v", err)
		}
		return nil, nil
	}
	return &outKey, nil
}

func (p *Postgres) AddKey(key types.Key) (*types.Key, error) {
	db, err := p.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Exec(
		ctx,
		"INSERT INTO api_key(account_id, key_name, key_value, key_type, valid_until) VALUES ($1, $2, $3, $4, $5);",
		key.AccountIdentifier,
		key.Name,
		key.Value,
		key.Type,
		key.ValidUntil,
	)
	if isDuplicate(err) {
		return nil, database.ErrKeyNameTaken
	}
	if err != nil {
		return nil, fmt.Errorf("unable to add key: %v", err)
	}
	if res.RowsAffected() < 1 {
		return nil, errors.New("insert appears to be unsuccessful")
	}
	return &types.Key{
		AccountIdentifier: key.AccountIdentifier,
		Name:              key.Name,
		Value:             key.Value,
		Type:              key.Type,
		ValidUntil:        key.ValidUntil,
	}, nil
}

func (p *Postgres) DeleteKey(key types.Key) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Exec(
		ctx,
		"UPDATE api_key SET key_deleted=TRUE WHERE key_deleted=FALSE AND key_value=$1;",
		key.Value,
	)
	if err != nil {
		return fmt.Errorf("error deleting key: %v", err)
	}
	if res.RowsAffected() != 1 {
		return fmt.Errorf("error deleting key, rows affected: %v", res.RowsAffected())
	}
	return nil
}

func (p *Postgres) UpdateKey(key types.Key) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.Exec(
		ctx,
		"UPDATE api_key SET key_name=$1, key_type=$2, valid_until=$3 WHERE key_deleted=FALSE AND key_value=$4;",
		key.Name,
		key.Type,
		key.ValidUntil,
		key.Value,
	)
	if isDuplicate(err) {
		return database.ErrKeyNameTaken
	}
	if err != nil {
		return fmt.Errorf("error updating key: %v", err)
	}
	if res.RowsAffected() != 1 {
		return fmt.Errorf("error updating key, rows affected: %v", res.RowsAffected())
	}
	return nil
}

// isDuplicate is whether a key couldn't be saved because its name is taken. Values are random, so they never match.
func isDuplicate(err error) bool {
	const uniqueViolation = "23505"
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}
