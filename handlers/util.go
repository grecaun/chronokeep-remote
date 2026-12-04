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

package handlers

import (
	"chronokeep/remote/auth"
	"chronokeep/remote/types"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	log "github.com/sirupsen/logrus"
)

// APIError holds information on an error from the API
type APIError struct {
	Message string `json:"message,omitempty"`
}

func getAPIError(c *echo.Context, code int, message string, err error) error {
	log.WithFields(log.Fields{
		"message": message,
		"error":   err,
		"code":    code,
	}).Error("API Error.")
	return c.JSON(code, APIError{Message: message})
}

// writeKeyError reports why a key can't be used to send reads, heartbeats or
// notifications, or returns a nil error for a write key.
func writeKeyError(key *types.Key) (string, error) {
	switch key.Type {
	case "write":
		return "", nil
	case "delete":
		return "Delete Keys Cannot Write", errors.New("delete key attempting to write")
	default:
		return "Unauthorized", errors.New("read key attempting to write")
	}
}

func retrieveKey(r *http.Request) (*string, error) {
	bearToken := r.Header.Get("Authorization")
	strArr := strings.Split(bearToken, " ")
	if len(strArr) != 2 {
		return nil, errors.New("unknown authorization header")
	}
	return &strArr[1], nil
}

// verifyToken asks the accounts API whose access token a request has, and returns the account
// remote keeps for it, with its type on remote.
func verifyToken(r *http.Request) (*types.Account, error) {
	token, err := retrieveKey(r)
	if err != nil {
		return nil, err
	}
	authAccount, accessType, err := accountsAPI.Verify(*token)
	if err != nil {
		return nil, err
	}
	return localAccount(*authAccount, accessType)
}

// localAccount returns the account remote keeps for an account in the accounts API, making it
// the first time it's seen. An account that was here before logging in moved to the accounts API
// is found by its email and tied to its accounts API id. Its name, email and type are kept the same
// as the accounts API's.
func localAccount(authAccount auth.Account, accessType string) (*types.Account, error) {
	account, err := database.GetAccountByAuthID(authAccount.Identifier)
	if err != nil {
		return nil, err
	}
	if account == nil {
		account, err = database.GetAccount(authAccount.Email)
		if err != nil {
			return nil, err
		}
		if account != nil && account.AuthIdentifier != 0 {
			return nil, fmt.Errorf("email %v belongs to another accounts api account", authAccount.Email)
		}
	}
	if account == nil {
		// An account deleted here comes back if the accounts API still has it.
		deleted, err := database.GetDeletedAccount(authAccount.Email)
		if err != nil {
			return nil, err
		}
		if deleted != nil {
			err = database.ResurrectAccount(authAccount.Email)
			if err != nil {
				return nil, err
			}
			account, err = database.GetAccount(authAccount.Email)
			if err != nil {
				return nil, err
			}
		}
	}
	updated := types.Account{
		Name:           authAccount.Name,
		Email:          authAccount.Email,
		Type:           accessType,
		AuthIdentifier: authAccount.Identifier,
	}
	if account == nil {
		return database.AddAccount(updated)
	}
	updated.Identifier = account.Identifier
	if !account.Equals(&updated) || account.AuthIdentifier != updated.AuthIdentifier {
		err = database.UpdateAccount(updated)
		if err != nil {
			return nil, err
		}
	}
	return &updated, nil
}

// findAccount finds the account remote keeps for an email. If remote hasn't seen it yet it asks
// the accounts API, and makes one if the account can use remote. It returns nil if there's no
// such account.
func findAccount(email string) (*types.Account, error) {
	account, err := database.GetAccount(email)
	if err != nil {
		return nil, err
	}
	if account != nil {
		return account, nil
	}
	authAccount, err := accountsAPI.GetAccount(email)
	if errors.Is(err, auth.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	accessType := authAccount.ServiceType()
	if accessType == "" {
		return nil, nil
	}
	return localAccount(*authAccount, accessType)
}
