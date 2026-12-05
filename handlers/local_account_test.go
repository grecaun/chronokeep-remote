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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

// releasedEmail is the email a row gets when another account has the one it had.
func releasedEmail(id int64) string {
	return fmt.Sprintf("released-%v@accounts.invalid", id)
}

func TestEmailMovesOntoAnOldRow(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	stale := variables.accounts[1]
	mover := variables.accounts[2]
	_, err := localAccount(auth.Account{Identifier: 800, Name: stale.Name, Email: stale.Email}, stale.Type)
	assert.NoError(t, err)
	_, err = localAccount(auth.Account{Identifier: 801, Name: mover.Name, Email: mover.Email}, mover.Type)
	assert.NoError(t, err)

	t.Log("Once the first account is gone, another can change to its email.")
	fake().gone[800] = true
	account, err := localAccount(auth.Account{Identifier: 801, Name: mover.Name, Email: stale.Email}, mover.Type)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, mover.Identifier, account.Identifier)
		assert.Equal(t, stale.Email, account.Email)
	}
	old, err := database.GetAccountByID(stale.Identifier)
	if assert.NoError(t, err) && assert.NotNil(t, old) {
		assert.Equal(t, releasedEmail(stale.Identifier), old.Email)
	}

	t.Log("Looking up an email finds who has it in the accounts API, not an old row that still has it.")
	taken := variables.accounts[0]
	_, err = localAccount(auth.Account{Identifier: 802, Name: taken.Name, Email: taken.Email}, taken.Type)
	assert.NoError(t, err)
	fake().only[strings.ToUpper(taken.Email)] = auth.Account{Identifier: 803, Name: "New Owner", Email: taken.Email, Type: "user", Access: map[string]string{auth.Service: "free"}}
	found, err := findAccount(taken.Email)
	if assert.NoError(t, err) && assert.NotNil(t, found) {
		assert.NotEqual(t, taken.Identifier, found.Identifier)
		assert.Equal(t, int64(803), found.AuthIdentifier)
	}
}

func TestLocalAccount(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	existing := variables.accounts[1]

	t.Log("An account from before the accounts API is found by email and tied to it.")
	account, err := localAccount(auth.Account{Identifier: 500, Name: "New Name", Email: existing.Email}, "paid")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, existing.Identifier, account.Identifier, "same account, so its keys stay")
		assert.Equal(t, int64(500), account.AuthIdentifier)
		assert.Equal(t, "New Name", account.Name)
		assert.Equal(t, "paid", account.Type)
	}
	stored, err := database.GetAccountByAuthID(500)
	if assert.NoError(t, err) && assert.NotNil(t, stored) {
		assert.Equal(t, existing.Identifier, stored.Identifier)
		assert.Equal(t, "paid", stored.Type)
	}

	t.Log("Once tied, a changed email in the accounts API is copied over.")
	account, err = localAccount(auth.Account{Identifier: 500, Name: "New Name", Email: "moved@test.com"}, "paid")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, existing.Identifier, account.Identifier)
		assert.Equal(t, "moved@test.com", account.Email)
	}
	old, err := database.GetAccount(existing.Email)
	assert.NoError(t, err)
	assert.Nil(t, old)

	t.Log("An account remote hasn't seen is added.")
	account, err = localAccount(auth.Account{Identifier: 501, Name: "Brand New", Email: "brandnew@test.com"}, "free")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.NotZero(t, account.Identifier)
		assert.Equal(t, int64(501), account.AuthIdentifier)
		assert.Equal(t, "free", account.Type)
	}
	accounts, err := database.GetAccounts()
	assert.NoError(t, err)
	assert.Len(t, accounts, len(variables.accounts)+1)

	t.Log("The accounts API decides who has an email, so a row that had it gives it up.")
	account, err = localAccount(auth.Account{Identifier: 502, Name: "New Owner", Email: "brandnew@test.com"}, "free")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, int64(502), account.AuthIdentifier)
	}
	released, err := database.GetAccountByAuthID(501)
	if assert.NoError(t, err) && assert.NotNil(t, released) {
		assert.Equal(t, releasedEmail(released.Identifier), released.Email)
		t.Log("It gets its account's email back the next time that account is seen.")
		account, err = localAccount(auth.Account{Identifier: 501, Name: "Brand New", Email: "renamed@test.com"}, "free")
		if assert.NoError(t, err) && assert.NotNil(t, account) {
			assert.Equal(t, released.Identifier, account.Identifier)
			assert.Equal(t, "renamed@test.com", account.Email)
		}
	}

	t.Log("An account tied here and deleted here comes back for the same accounts API account.")
	deleted := variables.accounts[2]
	_, err = localAccount(auth.Account{Identifier: 503, Name: deleted.Name, Email: deleted.Email}, deleted.Type)
	assert.NoError(t, err)
	assert.NoError(t, database.DeleteAccount(deleted.Identifier))
	account, err = localAccount(auth.Account{Identifier: 503, Name: deleted.Name, Email: deleted.Email}, deleted.Type)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, deleted.Identifier, account.Identifier)
		assert.Equal(t, int64(503), account.AuthIdentifier)
	}

	t.Log("An account deleted before the accounts API doesn't come back for a new account with its email.")
	gone := variables.accounts[0]
	assert.NoError(t, database.DeleteAccount(gone.Identifier))
	account, err = localAccount(auth.Account{Identifier: 504, Name: "Someone Else", Email: gone.Email}, "free")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.NotEqual(t, gone.Identifier, account.Identifier)
		keys, err := database.GetAccountKeys(account.Identifier)
		assert.NoError(t, err)
		assert.Empty(t, keys, "the new account doesn't get the old one's keys")
	}
}

func TestFindAccount(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	f := fake()
	f.only["newreg@test.com"] = auth.Account{Identifier: 600, Name: "New Registration", Email: "newreg@test.com", Type: "user", Access: map[string]string{"remote": "paid"}}
	f.only["resultsonly@test.com"] = auth.Account{Identifier: 601, Name: "Results Only", Email: "resultsonly@test.com", Type: "user", Access: map[string]string{"results": "free"}}

	account, err := findAccount(variables.accounts[0].Email)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, variables.accounts[0].Identifier, account.Identifier)
	}
	account, err = findAccount("newreg@test.com")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, "paid", account.Type)
		assert.Equal(t, int64(600), account.AuthIdentifier)
	}
	account, err = findAccount("resultsonly@test.com")
	assert.NoError(t, err)
	assert.Nil(t, account, "can't use remote")
	account, err = findAccount("nobody@test.com")
	assert.NoError(t, err)
	assert.Nil(t, account)
}

func TestVerifyTokenUsesAccountsType(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	account := variables.accounts[1]
	token, _, err := createTokens(account.Email)
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, setToken(account, *token))
	// The type on remote comes from the accounts API each time, so a change there shows at once.
	assert.NoError(t, database.UpdateAccount(types.Account{Identifier: account.Identifier, Name: account.Name, Email: account.Email, Type: "paid"}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+*token)
	verified, err := verifyToken(req)
	if assert.NoError(t, err) && assert.NotNil(t, verified) {
		assert.Equal(t, "paid", verified.Type)
		assert.Equal(t, 1000+account.Identifier, verified.AuthIdentifier)
	}
}

func TestAddKeyForAccountNotSeenYet(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	f := fake()
	f.only["newtimer@test.com"] = auth.Account{Identifier: 700, Name: "New Timer", Email: "newtimer@test.com", Type: "user", Access: map[string]string{"remote": "free"}}
	admin := variables.accounts[0]
	token, _, err := createTokens(admin.Email)
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, setToken(admin, *token))
	e := echo.New()
	h := Handler{}
	h.Setup()
	add := func(email string) *httptest.ResponseRecorder {
		body, err := json.Marshal(types.AddKeyRequest{
			Email: &email,
			Key:   types.RequestKey{Name: "Timer Key", Type: "write"},
		})
		if err != nil {
			t.Fatalf("Error encoding request: %v", err)
		}
		request := httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
		response := httptest.NewRecorder()
		assert.NoError(t, h.AddKey(e.NewContext(request, response)))
		return response
	}

	t.Log("An admin can add a key for an account that's only in the accounts API so far.")
	assert.Equal(t, http.StatusOK, add("newtimer@test.com").Code)
	account, err := database.GetAccountByAuthID(700)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		keys, err := database.GetAccountKeys(account.Identifier)
		assert.NoError(t, err)
		assert.Len(t, keys, 1)
	}

	t.Log("An account that can't use remote isn't made.")
	f.only["resultsonly@test.com"] = auth.Account{Identifier: 701, Name: "Results Only", Email: "resultsonly@test.com", Type: "user", Access: map[string]string{"results": "free"}}
	assert.Equal(t, http.StatusNotFound, add("resultsonly@test.com").Code)
	assert.Equal(t, http.StatusNotFound, add("nobody@test.com").Code)
}
