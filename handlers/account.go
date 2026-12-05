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
	"chronokeep/remote/types"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

// Logging in, passwords and managing accounts happen in the accounts API. Remote only answers
// questions about the accounts it keeps, which own its keys.

func (h Handler) GetAccount(c *echo.Context) error {
	var request types.GetAccountRequest
	err := c.Bind(&request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request", nil)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	// only allow admins to look at accounts not their own
	if "admin" != account.Type && request.Email != nil && !strings.EqualFold(account.Email, *request.Email) {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", nil)
	}
	if request.Email != nil {
		// an account that can use remote but hasn't been here yet is made now
		account, err = findAccount(*request.Email)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Account", err)
		}
		if account == nil {
			return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
		}
	}
	keys, err := database.GetAccountKeys(account.Identifier)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.JSON(http.StatusOK, types.GetAccountResponse{
		Account: *account,
		Keys:    keys,
	})
}

func (h Handler) GetAccounts(c *echo.Context) error {
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if "admin" != account.Type {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", nil)
	}
	accounts, err := database.GetAccounts()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Database Error", err)
	}
	return c.JSON(http.StatusOK, types.GetAllAccountsResponse{
		Accounts: accounts,
	})
}
