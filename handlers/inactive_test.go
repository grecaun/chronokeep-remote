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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestInactiveAccountKeys(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	defer func() {
		inactiveLock.Lock()
		inactiveAccounts = make(map[int64]bool)
		inactiveLock.Unlock()
	}()
	get := func(key string) int {
		request := httptest.NewRequest(http.MethodGet, "/", strings.NewReader(""))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+key)
		response := httptest.NewRecorder()
		assert.NoError(t, h.GetReaders(echo.New().NewContext(request, response)))
		return response.Code
	}
	key := variables.knownValues["read"]
	mkey, err := database.GetKeyAndAccount(key)
	if !assert.NoError(t, err) || !assert.NotNil(t, mkey) || !assert.NotNil(t, mkey.Account) {
		t.FailNow()
	}
	owner := *mkey.Account
	_, err = localAccount(auth.Account{Identifier: 800, Name: owner.Name, Email: owner.Email}, owner.Type)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, get(key))

	t.Log("A key stops working once the accounts API says its account is inactive.")
	f := fake()
	f.lock.Lock()
	f.gone[800] = true
	f.lock.Unlock()
	assert.NoError(t, refreshInactiveAccounts())
	assert.Equal(t, http.StatusUnauthorized, get(key))

	t.Log("It works again once the account is active again.")
	f.lock.Lock()
	f.gone[800] = false
	f.lock.Unlock()
	assert.NoError(t, refreshInactiveAccounts())
	assert.Equal(t, http.StatusOK, get(key))
}
