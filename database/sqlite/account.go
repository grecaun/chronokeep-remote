/*
Chronokeep Results - Race Results API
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
	"database/sql"
	"errors"
	"fmt"
	"time"
)

func (s *SQLite) getAccountInternal(email, key *string, id, authID *int64) (*types.Account, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var res *sql.Rows
	if email != nil {
		res, err = db.QueryContext(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE "+
				"AND LOWER(account_email)=LOWER(?);",
			email,
		)
	} else if key != nil {
		res, err = db.QueryContext(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account NATURAL JOIN api_key WHERE "+
				"account_deleted=FALSE AND key_deleted=FALSE AND key_value=?;",
			key,
		)
	} else if id != nil {
		res, err = db.QueryContext(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE "+
				"AND account_id=?;",
			id,
		)
	} else if authID != nil {
		res, err = db.QueryContext(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE "+
				"AND account_auth_id=?;",
			authID,
		)
	} else {
		return nil, errors.New("no valid identifying value provided to internal method")
	}
	if err != nil {
		return nil, fmt.Errorf("error retrieving account: %v", err)
	}
	defer res.Close()
	var outAccount types.Account
	if res.Next() {
		err := res.Scan(
			&outAccount.Identifier,
			&outAccount.Name,
			&outAccount.Email,
			&outAccount.Type,
			&outAccount.AuthIdentifier,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading account: %v", err)
		}
		return nil, nil
	}
	return &outAccount, nil
}

// GetAccount Gets an account based on the email address provided.
func (s *SQLite) GetAccount(email string) (*types.Account, error) {
	return s.getAccountInternal(&email, nil, nil, nil)
}

// GetAccountByKey Gets an account based upon an API key provided.
func (s *SQLite) GetAccountByKey(key string) (*types.Account, error) {
	return s.getAccountInternal(nil, &key, nil, nil)
}

// GetAccoutByID Gets an account based upon the Account ID.
func (s *SQLite) GetAccountByID(id int64) (*types.Account, error) {
	return s.getAccountInternal(nil, nil, &id, nil)
}

// GetAccountByAuthID Gets an account based upon its id in the accounts API.
func (s *SQLite) GetAccountByAuthID(id int64) (*types.Account, error) {
	return s.getAccountInternal(nil, nil, nil, &id)
}

// GetAccounts Get all accounts that have not been deleted.
func (s *SQLite) GetAccounts() ([]types.Account, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=FALSE;",
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving accounts: %v", err)
	}
	defer res.Close()
	var outAccounts []types.Account
	for res.Next() {
		var account types.Account
		err := res.Scan(
			&account.Identifier,
			&account.Name,
			&account.Email,
			&account.Type,
			&account.AuthIdentifier,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
		outAccounts = append(outAccounts, account)
	}
	// a read that was cut short looks like it's done
	if err := res.Err(); err != nil {
		return nil, fmt.Errorf("error reading account: %v", err)
	}
	return outAccounts, nil
}

// AddAccount Adds an account to the database. Passwords are kept by the accounts API, so the
// password column is left empty.
func (s *SQLite) AddAccount(account types.Account) (*types.Account, error) {
	var authID *int64
	if account.AuthIdentifier != 0 {
		authID = &account.AuthIdentifier
	}
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO account(account_name, account_email, account_type, account_password, account_auth_id) VALUES (?, ?, ?, '', ?)",
		account.Name,
		account.Email,
		account.Type,
		authID,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to add account: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("unable to determine ID for account: %v", err)
	}
	return &types.Account{
		Identifier:     id,
		Name:           account.Name,
		Email:          account.Email,
		Type:           account.Type,
		AuthIdentifier: account.AuthIdentifier,
	}, nil
}

// DeleteAccount Deletes an account from view, does not permanently delete from database.
// This does not delete events associated with this account, but does set keys to deleted.
func (s *SQLite) DeleteAccount(id int64) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	res, err := tx.ExecContext(
		ctx,
		"UPDATE account SET account_deleted=TRUE WHERE account_id=?",
		id,
	)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error deleting account: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error checking rows affected on delete account: %v", err)
	}
	if rows != 1 {
		tx.Rollback()
		return fmt.Errorf("error deleting account, rows affected: %v", rows)
	}
	_, err = tx.ExecContext(
		ctx,
		"UPDATE api_key SET key_deleted=TRUE WHERE account_id=?",
		id,
	)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error deleting keys attached to account: %v", err)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

// ResurrectAccount Brings an account out of the deleted state.
func (s *SQLite) ResurrectAccount(email string) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_deleted=FALSE WHERE LOWER(account_email)=LOWER(?)",
		email,
	)
	if err != nil {
		return fmt.Errorf("error resurrecting account: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on resurrect account: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error resurrecting account, rows affected: %v", rows)
	}
	return nil
}

// ReleaseEmail gives every account but keep, deleted or not, that has the email (in any case)
// released-<id>@accounts.invalid instead, which nobody can have since .invalid never exists.
func (s *SQLite) ReleaseEmail(email string, keep int64) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.ExecContext(
		ctx,
		"UPDATE account SET account_email='released-' || account_id || '@accounts.invalid' WHERE LOWER(account_email)=LOWER(?) AND account_id<>?;",
		email,
		keep,
	)
	if err != nil {
		return fmt.Errorf("error releasing account email: %v", err)
	}
	return nil
}

// GetDeletedAccount Returns a deleted account.
func (s *SQLite) GetDeletedAccount(email string) (*types.Account, error) {
	db, err := s.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, account_name, account_email, account_type, COALESCE(account_auth_id, 0) FROM account WHERE account_deleted=TRUE AND LOWER(account_email)=LOWER(?);",
		email,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving account: %v", err)
	}
	defer res.Close()
	var outAccount types.Account
	if res.Next() {
		err := res.Scan(
			&outAccount.Identifier,
			&outAccount.Name,
			&outAccount.Email,
			&outAccount.Type,
			&outAccount.AuthIdentifier,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
	} else {
		// a read that was cut short looks like there isn't one
		if err := res.Err(); err != nil {
			return nil, fmt.Errorf("error reading account: %v", err)
		}
		return nil, nil
	}
	return &outAccount, nil
}

// UpdateAccount Updates an account's name, email, type and accounts API id, found by its id.
func (s *SQLite) UpdateAccount(account types.Account) error {
	var authID *int64
	if account.AuthIdentifier != 0 {
		authID = &account.AuthIdentifier
	}
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_name=?, account_email=?, account_type=?, account_auth_id=? WHERE account_deleted=FALSE AND account_id=?",
		account.Name,
		account.Email,
		account.Type,
		authID,
		account.Identifier,
	)
	if err != nil {
		return fmt.Errorf("error updating account: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on update account: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error updating account, rows affected: %v", rows)
	}
	return nil
}
