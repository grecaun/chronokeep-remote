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

package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func testAccountsServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if "internal-key-for-tests-1234" != r.Header.Get("X-Internal-Key") {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"message": "Internal Key Missing Or Wrong"})
			return
		}
		var request map[string]string
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		account := Account{Identifier: 7, Name: "Test", Email: "test@test.com", Type: "user", Access: map[string]string{Service: "paid"}}
		switch r.URL.Path {
		case "/verify":
			assert.Equal(t, Service, request["service"])
			switch request["token"] {
			case "good":
				json.NewEncoder(w).Encode(map[string]interface{}{"account": account, "type": "paid"})
			case "noaccess":
				w.WriteHeader(http.StatusForbidden)
			case "broken":
				w.WriteHeader(http.StatusInternalServerError)
			default:
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"message": "Unauthorized"})
			}
		case "/accounts/inactive":
			assert.Equal(t, Service, request["service"])
			json.NewEncoder(w).Encode(map[string]interface{}{"accounts": []int64{3, 9}})
		case "/account":
			if "test@test.com" == request["email"] {
				json.NewEncoder(w).Encode(map[string]interface{}{"account": account})
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestAccountsAPIVerify(t *testing.T) {
	server := testAccountsServer(t)
	defer server.Close()
	api := NewAccountsAPI(server.URL+"/", "internal-key-for-tests-1234")

	account, accessType, err := api.Verify("good")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, int64(7), account.Identifier)
		assert.Equal(t, "test@test.com", account.Email)
		assert.Equal(t, "paid", accessType)
		assert.Equal(t, "paid", account.ServiceType())
	}
	_, _, err = api.Verify("bad")
	assert.ErrorIs(t, err, ErrUnauthorized)
	_, _, err = api.Verify("noaccess")
	assert.ErrorIs(t, err, ErrNoAccess)
	_, _, err = api.Verify("broken")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrUnauthorized)

	t.Log("A wrong internal key is an error, not a bad token.")
	wrong := NewAccountsAPI(server.URL, "wrong-internal-key-12345")
	_, _, err = wrong.Verify("good")
	assert.ErrorIs(t, err, ErrInternalKey)
	_, err = wrong.GetAccount("test@test.com")
	assert.ErrorIs(t, err, ErrInternalKey)

	t.Log("An accounts API that can't be reached is an error, not a refusal.")
	server.Close()
	_, _, err = api.Verify("good")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrUnauthorized)
}

func TestAccountsAPIGetAccount(t *testing.T) {
	server := testAccountsServer(t)
	defer server.Close()
	api := NewAccountsAPI(server.URL, "internal-key-for-tests-1234")

	account, err := api.GetAccount("test@test.com")
	if assert.NoError(t, err) && assert.NotNil(t, account) {
		assert.Equal(t, "Test", account.Name)
	}
	_, err = api.GetAccount("nobody@test.com")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestServiceType(t *testing.T) {
	admin := Account{Type: "admin"}
	assert.Equal(t, "admin", admin.ServiceType())
	none := Account{Type: "user"}
	assert.Equal(t, "", none.ServiceType())
	results := Account{Type: "user", Access: map[string]string{"results": "paid"}}
	assert.Equal(t, "", results.ServiceType())
}

func TestAccountsAPIInactiveAccounts(t *testing.T) {
	server := testAccountsServer(t)
	defer server.Close()
	api := NewAccountsAPI(server.URL, "internal-key-for-tests-1234")

	ids, err := api.InactiveAccounts()
	if assert.NoError(t, err) {
		assert.Equal(t, []int64{3, 9}, ids)
	}
	wrong := NewAccountsAPI(server.URL, "wrong-internal-key-12345")
	_, err = wrong.InactiveAccounts()
	assert.ErrorIs(t, err, ErrInternalKey)
	server.Close()
	_, err = api.InactiveAccounts()
	assert.Error(t, err)
}
