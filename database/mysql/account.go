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

package mysql

import (
	"chronokeep/remote/database"
	"chronokeep/remote/types"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	MaxLoginAttempts = 4
)

func (m *MySQL) getAccountInternal(email, key *string, id *int64) (*types.Account, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var res *sql.Rows
	if email != nil {
		res, err = db.QueryContext(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, account_password, account_locked, "+
				"account_wrong_pass, account_token, account_refresh_token, account_locked_until, account_lockouts FROM account WHERE account_deleted=FALSE "+
				"AND account_email=?;",
			email,
		)
	} else if key != nil {
		res, err = db.QueryContext(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, account_password, account_locked, "+
				"account_wrong_pass, account_token, account_refresh_token, account_locked_until, account_lockouts FROM account NATURAL JOIN api_key WHERE "+
				"account_deleted=FALSE AND key_deleted=FALSE AND key_value=?;",
			key,
		)
	} else if id != nil {
		res, err = db.QueryContext(
			ctx,
			"SELECT account_id, account_name, account_email, account_type, account_password, account_locked, "+
				"account_wrong_pass, account_token, account_refresh_token, account_locked_until, account_lockouts FROM account WHERE account_deleted=FALSE "+
				"AND account_id=?;",
			id,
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
			&outAccount.Password,
			&outAccount.Locked,
			&outAccount.WrongPassAttempts,
			&outAccount.Token,
			&outAccount.RefreshToken,
			&outAccount.LockedUntil,
			&outAccount.Lockouts,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
		outAccount.CheckLock(time.Now())
	} else {
		return nil, nil
	}
	return &outAccount, nil
}

// GetAccount Gets an account based on the email address provided.
func (m *MySQL) GetAccount(email string) (*types.Account, error) {
	return m.getAccountInternal(&email, nil, nil)
}

// GetAccountByKey Gets an account based upon an API key provided.
func (m *MySQL) GetAccountByKey(key string) (*types.Account, error) {
	return m.getAccountInternal(nil, &key, nil)
}

// GetAccoutByID Gets an account based upon the Account ID.
func (m *MySQL) GetAccountByID(id int64) (*types.Account, error) {
	return m.getAccountInternal(nil, nil, &id)
}

// GetAccounts Get all accounts that have not been deleted.
func (m *MySQL) GetAccounts() ([]types.Account, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, account_name, account_email, account_type, account_password, account_locked, "+
			"account_wrong_pass, account_token, account_refresh_token, account_locked_until, account_lockouts FROM account WHERE account_deleted=FALSE;",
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
			&account.Password,
			&account.Locked,
			&account.WrongPassAttempts,
			&account.Token,
			&account.RefreshToken,
			&account.LockedUntil,
			&account.Lockouts,
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
		account.CheckLock(time.Now())
		outAccounts = append(outAccounts, account)
	}
	return outAccounts, nil
}

// AddAccount Adds an account to the database.
func (m *MySQL) AddAccount(account types.Account) (*types.Account, error) {
	// Check if password has been hashed.
	if !account.PasswordIsHashed() {
		return nil, errors.New("password not hashed")
	}
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"INSERT INTO account(account_name, account_email, account_type, account_password) VALUES (?, ?, ?, ?)",
		account.Name,
		account.Email,
		account.Type,
		account.Password,
	)
	if err != nil {
		return nil, fmt.Errorf("unable to add account: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("unable to determine ID for account: %v", err)
	}
	return &types.Account{
		Identifier: id,
		Name:       account.Name,
		Email:      account.Email,
		Type:       account.Type,
	}, nil
}

// DeleteAccount Deletes an account from view, does not permanently delete from database.
// This does not delete events associated with this account, but does set keys to deleted.
func (m *MySQL) DeleteAccount(id int64) error {
	db, err := m.GetDB()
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
func (m *MySQL) ResurrectAccount(email string) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_deleted=FALSE WHERE account_email=?",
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

// GetDeletedAccount Returns a deleted account.
func (m *MySQL) GetDeletedAccount(email string) (*types.Account, error) {
	db, err := m.GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.QueryContext(
		ctx,
		"SELECT account_id, account_name, account_email, account_type FROM account WHERE account_deleted=TRUE AND account_email=?;",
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
		)
		if err != nil {
			return nil, fmt.Errorf("error getting account information: %v", err)
		}
	} else {
		return nil, nil
	}
	return &outAccount, nil
}

// UpdateAccount Updates account information in the database.
func (m *MySQL) UpdateAccount(account types.Account) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_name=?, account_type=? WHERE account_deleted=FALSE AND account_email=?",
		account.Name,
		account.Type,
		account.Email,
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

// ChangePassword Updates a user's password. It can also force a logout of the user. Only checks first value in the logout array if values are specified.
func (m *MySQL) ChangePassword(email, newPassword string, logout ...bool) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	stmt := "UPDATE account SET account_password=? WHERE account_email=?;"
	if len(logout) > 0 && logout[0] {
		stmt = "UPDATE account SET account_password=?, account_token='', account_refresh_token='' WHERE account_email=?;"
	}
	res, err := db.ExecContext(
		ctx,
		stmt,
		newPassword,
		email,
	)
	if err != nil {
		return fmt.Errorf("error changing password: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on password change: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error changing password, rows affected: %v", rows)
	}
	return nil
}

// UpdateTokens Updates a user's tokens.
func (m *MySQL) UpdateTokens(account types.Account) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_token=?, account_refresh_token=? WHERE account_email=?;",
		account.Token,
		account.RefreshToken,
		account.Email,
	)
	if err != nil {
		return fmt.Errorf("error updating tokens: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on token update: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error updating tokens, rows affected: %v", rows)
	}
	return nil
}

// ChangeEmail Updates an account email. Also forces a logout of the impacted account.
func (m *MySQL) ChangeEmail(oldEmail, newEmail string) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_email=?, account_token='', account_refresh_token='' WHERE account_email=?;",
		newEmail,
		oldEmail,
	)
	if err != nil {
		return fmt.Errorf("error updating account email: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on email change: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error changing email, rows affected: %v", rows)
	}
	return nil
}

// InvalidPassword Increments/locks an account due to an invalid password.
func (m *MySQL) InvalidPassword(account types.Account) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	pAcc, err := m.GetAccount(account.Email)
	if err != nil {
		return fmt.Errorf("error trying to retrieve account: %v", err)
	}
	if pAcc == nil {
		return errors.New("account not found")
	}
	// Work out the new lock state from the account as read, which has already unlocked it if its lock ran
	// out, then store all of it.
	database.FailedLogin(pAcc, time.Now())
	stmt := "UPDATE account SET account_locked=?, account_wrong_pass=?, account_locked_until=?, " +
		"account_lockouts=? WHERE account_email=?;"
	if pAcc.Locked {
		stmt = "UPDATE account SET account_locked=?, account_wrong_pass=?, account_locked_until=?, " +
			"account_lockouts=?, account_token='', account_refresh_token='' WHERE account_email=?;"
	}
	res, err := db.ExecContext(
		ctx,
		stmt,
		pAcc.Locked,
		pAcc.WrongPassAttempts,
		pAcc.LockedUntil,
		pAcc.Lockouts,
		account.Email,
	)
	if err != nil {
		return fmt.Errorf("error updating invalid password information: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on invalid password information update: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error updating invalid password information, rows affected: %v", rows)
	}
	return nil
}

// ValidPassword Resets the incorrect password on an account.
func (m *MySQL) ValidPassword(account types.Account) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	acc, err := m.GetAccount(account.Email)
	if err != nil {
		return fmt.Errorf("error retrieving account to check locked status: %v", err)
	}
	if acc.Locked {
		return errors.New("account locked")
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_wrong_pass=0, account_locked=FALSE, account_locked_until=0, "+
			"account_lockouts=0 WHERE account_email=?;",
		account.Email,
	)
	if err != nil {
		return fmt.Errorf("error updating valid password information: %v", err)
	}
	_, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on valid password information update: %v", err)
	}
	return nil
}

// UnlockAccount Unlocks an account that's been locked.
func (m *MySQL) UnlockAccount(account types.Account) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	if !account.Locked {
		return errors.New("account not locked")
	}
	res, err := db.ExecContext(
		ctx,
		"UPDATE account SET account_wrong_pass=0, account_locked=FALSE, account_locked_until=0, "+
			"account_lockouts=0 WHERE account_email=?;",
		account.Email,
	)
	if err != nil {
		return fmt.Errorf("error unlocking account: %v", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error checking rows affected on account unlock: %v", err)
	}
	if rows != 1 {
		return fmt.Errorf("error unlocking account, rows affected: %v", rows)
	}
	return nil
}

