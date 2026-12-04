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

package types

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

// Account is a structure holding information on accounts that have access
// to this module. Logging in, passwords and locking accounts are handled by the
// accounts API; this is the copy remote keeps so keys, reads and heartbeats have an
// account to belong to.
type Account struct {
	Identifier int64 `json:"-"`
	// AuthIdentifier is the account's id in the accounts API, or 0 if it hasn't logged in
	// through the accounts API yet.
	AuthIdentifier int64  `json:"-"`
	Name           string `json:"name" validate:"required"`
	Email          string `json:"email" validate:"email,required"`
	Type           string `json:"type" validate:"required"`
}

// Equals is used to check if the fields of an Account other than the identifier are identical.
func (a *Account) Equals(other *Account) bool {
	if other == nil {
		return false
	}
	return a.Name == other.Name &&
		a.Email == other.Email &&
		a.Type == other.Type
}

// Validate Ensures that the struct is viable for entry into the database.
func (a *Account) Validate(validate *validator.Validate) error {
	valid := false
	switch a.Type {
	case "admin":
		valid = true
	case "free":
		valid = true
	case "paid":
		valid = true
	case "registration":
		valid = true
	}
	if !valid {
		return errors.New("invalid account type specified")
	}
	return validate.Struct(a)
}
