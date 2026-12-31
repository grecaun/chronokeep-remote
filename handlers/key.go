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
	db "chronokeep/remote/database"
	"chronokeep/remote/types"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func (h Handler) GetKeys(c *echo.Context) error {
	var request types.GetKeysRequest
	err := c.Bind(&request)
	if err != nil {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if account.Type != "admin" && request.Email != nil && !strings.EqualFold(account.Email, *request.Email) {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("not admin / ownership error"))
	}
	if request.Email != nil {
		// an account that can use remote but hasn't been here yet is made now
		account, err = findAccount(*request.Email)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key Account", err)
		}
		if account == nil {
			return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
		}
	}
	keys, err := database.GetAccountKeys(account.Identifier)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Keys", err)
	}
	return c.JSON(http.StatusOK, types.GetKeysResponse{
		Keys: keys,
	})
}

func (h Handler) AddKey(c *echo.Context) error {
	// Adding new Key; Binding request body to key struct.
	var request types.AddKeyRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	// Verifying token.
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	// Validating key.
	if err := request.Key.Validate(h.validate); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Field(s)", err)
	}
	if request.Key.HasInvalidDate() {
		return getAPIError(c, http.StatusBadRequest, "Invalid Valid Until Date", nil)
	}
	// Checking for admin or ownership.
	if account.Type != "admin" && request.Email != nil && !strings.EqualFold(account.Email, *request.Email) {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("not admin / ownership error"))
	}
	// If email is set we add a key to that account, otherwise add it to the calling person's account.
	accountid := account.Identifier
	if request.Email != nil {
		// Getting key account holder for id value.
		// an account that can use remote but hasn't been here yet is made now
		keyAccount, err := findAccount(*request.Email)
		if err != nil {
			return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key Account", err)
		}
		if keyAccount == nil {
			return getAPIError(c, http.StatusNotFound, "Account Not Found", nil)
		}
		accountid = keyAccount.Identifier
	}
	// Adding key to database.
	// Create new API Key for our key to add.
	newKey, err := uuid.NewRandom()
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Key Generation Error", err)
	}
	key, err := database.AddKey(types.Key{
		AccountIdentifier: accountid,
		Name:              strings.TrimSpace(request.Key.Name),
		Value:             newKey.String(),
		Type:              request.Key.Type,
		ValidUntil:        request.Key.GetValidUntil(),
	})
	if errors.Is(err, db.ErrKeyNameTaken) {
		return keyNameTaken(c, accountid, request.Key.Name)
	}
	if err != nil || key == nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Key", err)
	}
	return c.JSON(http.StatusOK, types.ModifyKeyResponse{
		Key: *key,
	})
}

func (h Handler) DeleteKey(c *echo.Context) error {
	var request types.DeleteKeyRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if len(request.Key) < 1 {
		return getAPIError(c, http.StatusBadRequest, "Bad Request", errors.New("no key specified"))
	}
	// Get Key to be deleted.
	multiKey, err := getKeyAndAccount(request.Key)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key/Account", err)
	}
	if multiKey == nil || multiKey.Key == nil || multiKey.Account == nil {
		return getAPIError(c, http.StatusNotFound, "Key Not Found", nil)
	}
	// Deny access to non admins who do not own the key
	if account.Type != "admin" && account.Identifier != multiKey.Account.Identifier {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("not an admin / ownership error"))
	}
	err = database.DeleteKey(*multiKey.Key)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Deleting Key", err)
	}
	return c.NoContent(http.StatusOK)
}

func (h Handler) UpdateKey(c *echo.Context) error {
	var request types.UpdateKeyRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	account, err := verifyToken(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized Token", err)
	}
	if err := request.Key.Validate(h.validate); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Field(s)", err)
	}
	if request.Key.HasInvalidDate() {
		return getAPIError(c, http.StatusBadRequest, "Invalid Valid Until Date", nil)
	}
	// Get Account associated with this key
	keyAccount, err := database.GetAccountByKey(request.Key.Value)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key Account", err)
	}
	if keyAccount == nil {
		return getAPIError(c, http.StatusNotFound, "Key Not Found", nil)
	}
	// Deny access to non admins who do not own the key
	if account.Type != "admin" && account.Identifier != keyAccount.Identifier {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("not an admin / ownership error"))
	}
	err = database.UpdateKey(request.Key.ToKey())
	if errors.Is(err, db.ErrKeyNameTaken) {
		return keyNameTaken(c, keyAccount.Identifier, request.Key.Name)
	}
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Unable To Update Key", err)
	}
	key, err := database.GetKey(request.Key.Value)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Updated Key", err)
	}
	if key == nil {
		return getAPIError(c, http.StatusNotFound, "Key Not Found After Update", nil)
	}
	return c.JSON(http.StatusOK, types.ModifyKeyResponse{
		Key: *key,
	})
}

// keyNameTaken says that a key's name can't be used, and whether it's a deleted key that has it, since those aren't listed.
func keyNameTaken(c *echo.Context, account int64, name string) error {
	message := "That Name Was Used By A Deleted Key. Pick Another Name."
	keys, err := database.GetAccountKeys(account)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Keys", err)
	}
	for _, key := range keys {
		if strings.EqualFold(key.Name, strings.TrimSpace(name)) {
			message = "Another Key Already Has That Name"
		}
	}
	return getAPIError(c, http.StatusConflict, message, db.ErrKeyNameTaken)
}
