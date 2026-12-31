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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestGetKeys(t *testing.T) {
	// POST, /r/key
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired token
	t.Log("Testing expired token.")
	token, _, err = createExpiredTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account := variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test locked account
	lockAccount(t, variables.accounts[0].Email, e, h)
	t.Log("Testing locked account.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test bad request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	body, err := json.Marshal(types.GetKeysRequest{
		Email: &variables.accounts[0].Email,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test empty request -- valid
	t.Log("Testing empty request -- valid.")
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetKeysResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			keys, err := database.GetAccountKeys(variables.accounts[0].Identifier)
			if assert.NoError(t, err) {
				assert.Equal(t, len(keys), len(resp.Keys))
				for _, key := range keys {
					found := false
					for _, inner := range resp.Keys {
						if key.Value == inner.Value {
							found = true
							assert.Equal(t, key.Name, inner.Name)
							assert.Equal(t, key.Type, inner.Type)
							if key.ValidUntil != nil {
								assert.Equal(t, key.ValidUntil.Local(), inner.ValidUntil.Local())
							} else {
								assert.Equal(t, key.ValidUntil, inner.ValidUntil)
							}
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// test other email -- admin -- valid
	t.Log("Testing other email -- admin -- valid.")
	body, err = json.Marshal(types.GetKeysRequest{
		Email: &variables.accounts[1].Email,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.GetKeysResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			keys, err := database.GetAccountKeys(variables.accounts[1].Identifier)
			if assert.NoError(t, err) {
				assert.Equal(t, len(keys), len(resp.Keys))
				for _, key := range keys {
					found := false
					for _, inner := range resp.Keys {
						if key.Value == inner.Value {
							found = true
							assert.Equal(t, key.Name, inner.Name)
							assert.Equal(t, key.Type, inner.Type)
							if key.ValidUntil != nil {
								assert.Equal(t, key.ValidUntil.Local(), inner.ValidUntil.Local())
							} else {
								assert.Equal(t, key.ValidUntil, inner.ValidUntil)
							}
						}
					}
					assert.True(t, found)
				}
			}
		}
	}
	// test other email -- non-admin -- invalid
	t.Log("Testing other email -- non-admin -- invalid.")
	token, _, err = createTokens(variables.accounts[2].Email)
	if err != nil {
		t.Fatalf("Error creating tokens: %v", err)
	}
	account = variables.accounts[2]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating tokens: %v", err)
	}
	body, err = json.Marshal(types.GetKeysRequest{
		Email: &variables.accounts[1].Email,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// test own email in other case -- non-admin -- valid
	t.Log("Testing own email in other case -- non-admin -- valid.")
	upper := strings.ToUpper(variables.accounts[2].Email)
	body, err = json.Marshal(types.GetKeysRequest{
		Email: &upper,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
	}
	// test unknown account
	t.Log("Testing unknown email.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating tokens: %v", err)
	}
	email := "unknown@test.com"
	body, err = json.Marshal(types.GetKeysRequest{
		Email: &email,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.GetKeys(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

func TestAddKey(t *testing.T) {
	// POST, /r/key/add
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired token
	t.Log("Testing expired token.")
	token, _, err = createExpiredTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account := variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test locked account
	lockAccount(t, variables.accounts[0].Email, e, h)
	t.Log("Testing locked account.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test empty request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	body, err := json.Marshal(types.AddKeyRequest{
		Email: &variables.accounts[0].Email,
		Key: types.RequestKey{
			Type: "read",
			Name: "reader12",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test valid request -- self
	t.Log("Testing valid request -- self add.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.AddKeyRequest{
		Key: types.RequestKey{
			Type: "read",
			Name: "reader13",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.ModifyKeyResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			keys, err := database.GetKey(resp.Key.Value)
			if assert.NoError(t, err) {
				assert.Equal(t, keys.Value, resp.Key.Value)
				assert.Equal(t, keys.Name, resp.Key.Name)
				assert.Equal(t, keys.Type, resp.Key.Type)
				if keys.ValidUntil != nil {
					assert.Equal(t, keys.ValidUntil.Local(), resp.Key.ValidUntil.Local())
				} else {
					assert.Equal(t, keys.ValidUntil, resp.Key.ValidUntil)
				}
			}
		}
	}
	// test valid request -- admin for other
	t.Log("Testing valid request -- admin for other.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.AddKeyRequest{
		Email: &variables.accounts[2].Email,
		Key: types.RequestKey{
			Type: "read",
			Name: "reader14",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.ModifyKeyResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			keys, err := database.GetKey(resp.Key.Value)
			if assert.NoError(t, err) {
				assert.Equal(t, keys.Value, resp.Key.Value)
				assert.Equal(t, keys.Name, resp.Key.Name)
				assert.Equal(t, keys.Type, resp.Key.Type)
				if keys.ValidUntil != nil {
					assert.Equal(t, keys.ValidUntil.Local(), resp.Key.ValidUntil.Local())
				} else {
					assert.Equal(t, keys.ValidUntil, resp.Key.ValidUntil)
				}
			}
		}
	}
	// test invalid request -- non-admin for other
	t.Log("Testing valid request -- non-admin for other.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.AddKeyRequest{
		Email: &variables.accounts[2].Email,
		Key: types.RequestKey{
			Type: "read",
			Name: "reader15",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// test unknown email
	t.Log("Testing unknown email.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	email := "unknown@test.com"
	body, err = json.Marshal(types.AddKeyRequest{
		Email: &email,
		Key: types.RequestKey{
			Type: "read",
			Name: "reader16",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// validation -- type
	t.Log("Testing type validation.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.AddKeyRequest{
		Key: types.RequestKey{
			Type: "",
			Name: "reader17",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	body, err = json.Marshal(types.AddKeyRequest{
		Key: types.RequestKey{
			Type: "unknown",
			Name: "reader18",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPost, "/r/key/add", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.AddKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
}

func TestUpdateKey(t *testing.T) {
	// PUT, /r/key/update
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired token
	t.Log("Testing expired token.")
	token, _, err = createExpiredTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account := variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test locked account
	lockAccount(t, variables.accounts[0].Email, e, h)
	t.Log("Testing locked account.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test empty request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	body, err := json.Marshal(types.UpdateKeyRequest{
		Key: types.RequestKey{
			Value: variables.keys[variables.accounts[0].Email][0].Value,
			Name:  "updated-name",
			Type:  "read",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test valid request -- self update
	t.Log("Testing valid request -- self add.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	validUntil := time.Now().Add(50 * time.Hour).Format("2006/01/02 15:04:05")
	key := types.RequestKey{
		Value:      variables.keys[variables.accounts[1].Email][0].Value,
		Name:       "updated-name",
		Type:       "read",
		ValidUntil: validUntil,
	}
	body, err = json.Marshal(types.UpdateKeyRequest{
		Key: key,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.ModifyKeyResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			keys, err := database.GetKey(resp.Key.Value)
			if assert.NoError(t, err) {
				assert.Equal(t, keys.Value, resp.Key.Value)
				assert.Equal(t, keys.Name, resp.Key.Name)
				assert.Equal(t, keys.Type, resp.Key.Type)
				if keys.ValidUntil != nil {
					assert.Equal(t, keys.ValidUntil.Local(), resp.Key.ValidUntil.Local())
				} else {
					assert.Equal(t, keys.ValidUntil, resp.Key.ValidUntil)
				}
				assert.Equal(t, key.Name, keys.Name)
				assert.Equal(t, key.Value, keys.Value)
				assert.Equal(t, key.Type, keys.Type)
			}
		}
	}
	// test valid request -- admin update other
	t.Log("Testing valid request -- admin update other.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	validUntil = time.Now().Add(50 * time.Hour).Format("2006/01/02 15:04:05")
	key = types.RequestKey{
		Value:      variables.keys[variables.accounts[1].Email][2].Value,
		Name:       "updated-name-2",
		Type:       "write",
		ValidUntil: validUntil,
	}
	body, err = json.Marshal(types.UpdateKeyRequest{
		Key: key,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		var resp types.ModifyKeyResponse
		if assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &resp)) {
			keys, err := database.GetKey(resp.Key.Value)
			if assert.NoError(t, err) {
				assert.Equal(t, keys.Value, resp.Key.Value)
				assert.Equal(t, keys.Name, resp.Key.Name)
				assert.Equal(t, keys.Type, resp.Key.Type)
				if keys.ValidUntil != nil {
					assert.Equal(t, keys.ValidUntil.Local(), resp.Key.ValidUntil.Local())
				} else {
					assert.Equal(t, keys.ValidUntil, resp.Key.ValidUntil)
				}
				assert.Equal(t, key.Name, keys.Name)
				assert.Equal(t, key.Value, keys.Value)
				assert.Equal(t, key.Type, keys.Type)
			}
		}
	}
	// test invalid request -- non-admin update other
	t.Log("Testing invalid request -- non-admin update other.")
	token, _, err = createTokens(variables.accounts[2].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[2]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	validUntil = time.Now().Add(50 * time.Hour).Format("2006/01/02 15:04:05")
	key = types.RequestKey{
		Value:      variables.keys[variables.accounts[1].Email][2].Value,
		Name:       "updated-name-2",
		Type:       "write",
		ValidUntil: validUntil,
	}
	body, err = json.Marshal(types.UpdateKeyRequest{
		Key: key,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// test unknown key
	t.Log("Test unknown key.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	validUntil = time.Now().Add(50 * time.Hour).Format("2006/01/02 15:04:05")
	key = types.RequestKey{
		Value:      "unknown-key-value",
		Name:       "updated-name-2",
		Type:       "write",
		ValidUntil: validUntil,
	}
	body, err = json.Marshal(types.UpdateKeyRequest{
		Key: key,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// validation -- type
	t.Log("Testing type validation.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.UpdateKeyRequest{
		Key: types.RequestKey{
			Value: variables.keys[variables.accounts[1].Email][2].Value,
			Type:  "",
			Name:  "reader15",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	body, err = json.Marshal(types.UpdateKeyRequest{
		Key: types.RequestKey{
			Value: variables.keys[variables.accounts[1].Email][2].Value,
			Type:  "unknown",
			Name:  "reader16",
		},
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodPut, "/r/key/update", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.UpdateKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
}

func TestDeleteKey(t *testing.T) {
	// DELETE, /r/key/delete
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	// Test empty auth header
	t.Log("Testing empty auth header.")
	request := httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	c := e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid auth header
	t.Log("Testing invalid auth header.")
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test invalid token
	t.Log("Testing invalid token.")
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer invalid-bearer-token")
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test unknown email
	t.Log("Testing unknown email in token.")
	token, _, err := createTokens("unknown@test.com")
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test expired token
	t.Log("Testing expired token.")
	token, _, err = createExpiredTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account := variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test not logged in
	t.Log("Testing not logged in.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	// Test locked account
	lockAccount(t, variables.accounts[0].Email, e, h)
	t.Log("Testing locked account.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
	err = unlockAccount(account)
	if err != nil {
		t.Fatalf("Error unlocking account during test: %v", err)
	}
	// test empty request
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	t.Log("Testing empty request.")
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test bad request
	t.Log("Testing bad request.")
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("////")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test invalid content type
	t.Log("Testing invalid content type.")
	body, err := json.Marshal(types.DeleteKeyRequest{
		Key: variables.keys[variables.accounts[0].Email][0].Value,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMETextHTML)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusBadRequest, response.Code)
	}
	// test valid request -- self delete
	t.Log("Testing valid request -- self delete.")
	token, _, err = createTokens(variables.accounts[1].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	keyVal := variables.keys[variables.accounts[1].Email][0].Value
	body, err = json.Marshal(types.DeleteKeyRequest{
		Key: keyVal,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	key, err := database.GetKey(keyVal)
	if assert.NoError(t, err) {
		assert.NotNil(t, key)
	}
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		key, err = database.GetKey(keyVal)
		if assert.NoError(t, err) {
			assert.Nil(t, key)
		}
	}
	// test valid request -- admin delete
	t.Log("Testing valid request -- admin delete other.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	keyVal = variables.keys[variables.accounts[1].Email][1].Value
	body, err = json.Marshal(types.DeleteKeyRequest{
		Key: keyVal,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	key, err = database.GetKey(keyVal)
	if assert.NoError(t, err) {
		assert.NotNil(t, key)
	}
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusOK, response.Code)
		key, err = database.GetKey(keyVal)
		if assert.NoError(t, err) {
			assert.Nil(t, key)
		}
	}
	// test invalid request -- non-admin delete other
	t.Log("Testing invalid request -- non-admin delete other.")
	token, _, err = createTokens(variables.accounts[2].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[2]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	keyVal = variables.keys[variables.accounts[1].Email][2].Value
	body, err = json.Marshal(types.DeleteKeyRequest{
		Key: keyVal,
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	key, err = database.GetKey(keyVal)
	if assert.NoError(t, err) {
		assert.NotNil(t, key)
	}
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
		key, err = database.GetKey(keyVal)
		if assert.NoError(t, err) {
			assert.NotNil(t, key)
		}
	}
	// test unknown key
	t.Log("Testing unknown key.")
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[0]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	body, err = json.Marshal(types.DeleteKeyRequest{
		Key: "invalid-key-value",
	})
	if err != nil {
		t.Fatalf("Error encoding request into json object: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string(body)))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
	// test token for wrong account //->//
	t.Log("Test token with embeded email not belonging to account it is attached to.")
	account = variables.accounts[0]
	err = setToken(account, "totally-not-valid-token")
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	token, _, err = createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	account = variables.accounts[1]
	err = setToken(account, *token)
	if err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	request = httptest.NewRequest(http.MethodDelete, "/r/key/delete", strings.NewReader(string("")))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
	response = httptest.NewRecorder()
	c = e.NewContext(request, response)
	if assert.NoError(t, h.DeleteKey(c)) {
		assert.Equal(t, http.StatusUnauthorized, response.Code)
	}
}

// A date that can't be read is refused, since the key would never expire.
func TestKeysRefuseInvalidDates(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	token, _, err := createTokens(variables.accounts[0].Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	if err := setToken(variables.accounts[0], *token); err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	send := func(call echo.HandlerFunc, key types.RequestKey) *httptest.ResponseRecorder {
		body, err := json.Marshal(types.AddKeyRequest{Key: key})
		if err != nil {
			t.Fatalf("Error encoding request body into json object: %v", err)
		}
		request := httptest.NewRequest(http.MethodPost, "/key", strings.NewReader(string(body)))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
		response := httptest.NewRecorder()
		assert.NoError(t, call(e.NewContext(request, response)))
		return response
	}
	existing := variables.knownValues["write"]
	for _, call := range []echo.HandlerFunc{h.AddKey, h.UpdateKey} {
		response := send(call, types.RequestKey{Name: "dated", Value: existing, Type: "write", ValidUntil: "Dec 31 2030"})
		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Contains(t, response.Body.String(), "Invalid Valid Until Date")
		response = send(call, types.RequestKey{Name: "dated " + time.Now().String(), Value: existing, Type: "write", ValidUntil: "12/31/2030"})
		assert.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
}

func TestKeyNameTakenSaysWhy(t *testing.T) {
	variables, finalize := setupTests(t)
	defer finalize(t)
	e := echo.New()
	h := Handler{}
	h.Setup()
	owner := variables.accounts[0]
	token, _, err := createTokens(owner.Email)
	if err != nil {
		t.Fatalf("Error creating test tokens: %v", err)
	}
	if err := setToken(owner, *token); err != nil {
		t.Fatalf("Error updating test tokens: %v", err)
	}
	send := func(call echo.HandlerFunc, name, value string) *httptest.ResponseRecorder {
		body, err := json.Marshal(types.AddKeyRequest{Key: types.RequestKey{Name: name, Value: value, Type: "write"}})
		if err != nil {
			t.Fatalf("Error encoding request body into json object: %v", err)
		}
		request := httptest.NewRequest(http.MethodPost, "/key", strings.NewReader(string(body)))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+*token)
		response := httptest.NewRecorder()
		assert.NoError(t, call(e.NewContext(request, response)))
		return response
	}
	for _, name := range []string{"In Use", "Gone", "Other"} {
		assert.Equal(t, http.StatusOK, send(h.AddKey, name, "").Code)
	}
	keys, err := database.GetAccountKeys(owner.Identifier)
	if err != nil {
		t.Fatalf("Error getting keys: %v", err)
	}
	other := ""
	for _, key := range keys {
		switch key.Name {
		case "Gone":
			assert.NoError(t, database.DeleteKey(key))
		case "Other":
			other = key.Value
		}
	}
	for _, call := range []echo.HandlerFunc{h.AddKey, h.UpdateKey} {
		response := send(call, " in use ", other)
		assert.Equal(t, http.StatusConflict, response.Code)
		assert.Contains(t, response.Body.String(), "Another Key Already Has That Name")
		response = send(call, "gone", other)
		assert.Equal(t, http.StatusConflict, response.Code)
		assert.Contains(t, response.Body.String(), "Used By A Deleted Key")
	}
}
