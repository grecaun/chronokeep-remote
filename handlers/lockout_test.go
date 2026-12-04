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
	"chronokeep/remote/database/sqlite"
	"chronokeep/remote/types"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

// tryLogin sends a login and returns the status code and error message.
func tryLogin(t *testing.T, h Handler, email, password string) (int, string) {
	body, err := json.Marshal(types.LoginRequest{
		Email:    email,
		Password: password,
	})
	if err != nil {
		t.Fatalf("Error encoding request body into json object: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/account/login", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	assert.NoError(t, h.Login(echo.New().NewContext(request, response)))
	var apiError APIError
	_ = json.Unmarshal(response.Body.Bytes(), &apiError)
	return response.Code, apiError.Message
}

// endLock makes an account's lock run out, as if its time had passed.
func endLock(t *testing.T, email string) {
	sqlDB, err := database.(*sqlite.SQLite).GetDB()
	if err != nil {
		t.Fatalf("Error getting database: %v", err)
	}
	_, err = sqlDB.Exec("UPDATE account SET account_locked_until=? WHERE account_email=?;", time.Now().Add(-time.Second).Unix(), email)
	if err != nil {
		t.Fatalf("Error ending lock: %v", err)
	}
}

func TestLoginLockout(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	email := variables.knownValues["admin"]
	lock := func() {
		for i := 0; i <= db.MaxLoginAttempts; i++ {
			code, message := tryLogin(t, h, email, "not-the-password")
			assert.Equal(t, http.StatusUnauthorized, code)
			assert.Equal(t, "Invalid Credentials", message)
		}
	}
	t.Log("Testing admin accounts lock after too many wrong passwords.")
	lock()
	account, err := database.GetAccount(email)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.True(t, account.Locked)
		assert.Equal(t, 1, account.Lockouts)
		assert.InDelta(t, time.Now().Add(db.FirstLockout).Unix(), account.LockedUntil, 5)
	}
	t.Log("Testing the right password while locked looks like a wrong one.")
	code, message := tryLogin(t, h, email, variables.testPassword1)
	assert.Equal(t, http.StatusUnauthorized, code)
	assert.Equal(t, "Invalid Credentials", message)
	t.Log("Testing an unknown email gets the same answer.")
	code, message = tryLogin(t, h, "nobody@test.com", variables.testPassword1)
	assert.Equal(t, http.StatusUnauthorized, code)
	assert.Equal(t, "Invalid Credentials", message)
	t.Log("Testing each lock in a row is twice as long.")
	endLock(t, email)
	lock()
	account, err = database.GetAccount(email)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.True(t, account.Locked)
		assert.Equal(t, 2, account.Lockouts)
		assert.InDelta(t, time.Now().Add(db.FirstLockout*2).Unix(), account.LockedUntil, 5)
	}
	t.Log("Testing logging in after the lock runs out.")
	endLock(t, email)
	code, _ = tryLogin(t, h, email, variables.testPassword1)
	assert.Equal(t, http.StatusOK, code)
	account, err = database.GetAccount(email)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.False(t, account.Locked)
		assert.Equal(t, 0, account.Lockouts)
		assert.Equal(t, 0, account.WrongPassAttempts)
	}
}

func TestLoginGuessesAtOnce(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	email := variables.knownValues["admin"]
	// Guesses sent together are checked one at a time, so no more than allowed get checked before the
	// lock, and the right password sent among them can't get in once it's locked.
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tryLogin(t, h, email, "not-the-password")
		}()
	}
	wg.Wait()
	account, err := database.GetAccount(email)
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.True(t, account.Locked)
		assert.Equal(t, db.MaxLoginAttempts+1, account.WrongPassAttempts)
	}
	code, _ := tryLogin(t, h, email, variables.testPassword1)
	assert.Equal(t, http.StatusUnauthorized, code)
}

func TestFailedLoginsTakeTheSameTime(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	h := Handler{}
	h.Setup()
	loginFailureTime = time.Second * 3
	defer func() {
		loginFailureTime = 0
	}()
	for _, tc := range []struct {
		name     string
		email    string
		password string
	}{
		{"unknown email", "nobody@test.com", "not-the-password"},
		{"wrong password", variables.knownValues["admin"], "not-the-password"},
	} {
		t.Logf("Testing %s.", tc.name)
		started := time.Now()
		code, _ := tryLogin(t, h, tc.email, tc.password)
		assert.Equal(t, http.StatusUnauthorized, code)
		took := time.Since(started)
		assert.GreaterOrEqual(t, took, loginFailureTime)
		assert.Less(t, took, loginFailureTime+time.Second/2)
	}
}

func TestLockoutLength(t *testing.T) {
	assert.Equal(t, db.FirstLockout, db.LockoutLength(1))
	assert.Equal(t, db.FirstLockout*2, db.LockoutLength(2))
	assert.Equal(t, db.FirstLockout*4, db.LockoutLength(3))
	assert.Equal(t, db.MaxLockout, db.LockoutLength(8))
	assert.Equal(t, db.MaxLockout, db.LockoutLength(1000))
}

func TestCheckLock(t *testing.T) {
	now := time.Now()
	account := types.Account{Locked: true, WrongPassAttempts: 5, LockedUntil: now.Add(time.Minute).Unix()}
	account.CheckLock(now)
	assert.True(t, account.Locked)
	account.CheckLock(now.Add(time.Minute))
	assert.False(t, account.Locked)
	assert.Equal(t, 0, account.WrongPassAttempts)
}
