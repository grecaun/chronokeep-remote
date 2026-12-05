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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Service is this API's name in the accounts API.
const Service = "remote"

var (
	// ErrUnauthorized means the token is bad, expired or logged out, or the account is locked or deleted.
	ErrUnauthorized = errors.New("token not accepted by accounts api")
	// ErrNoAccess means the token is good but the account can't use this API.
	ErrNoAccess = errors.New("account has no access to remote")
	// ErrNotFound means the accounts API has no account with that email.
	ErrNotFound = errors.New("account not found in accounts api")
	// ErrInternalKey means the accounts API turned down INTERNAL_KEY, so the two aren't set the same.
	ErrInternalKey = errors.New("accounts api refused INTERNAL_KEY, check it matches the accounts api's")
)

// internalKeyMessage is the message the accounts API sends when the internal key is missing or wrong.
const internalKeyMessage = "Internal Key Missing Or Wrong"

// Account is an account as the accounts API describes it.
type Account struct {
	Identifier int64             `json:"id"`
	Name       string            `json:"name"`
	Email      string            `json:"email"`
	Type       string            `json:"type"`
	Locked     bool              `json:"locked"`
	Access     map[string]string `json:"access"`
}

// ServiceType returns the account type this account has on remote, or an empty string if it
// can't use remote. Admins are admins on every API.
func (a *Account) ServiceType() string {
	output := ""
	if "admin" == a.Type {
		output = "admin"
	} else if a.Access != nil {
		output = a.Access[Service]
	}
	return output
}

// Accounts is how remote checks the access tokens it's sent and looks up accounts. Logging in
// happens in the accounts API, not here.
//
// For now every token is sent to the accounts API to check. The tokens are signed so they could be
// checked here instead, with the key from the accounts API's /key, by adding another Accounts that
// does that and using it in handlers.Setup.
type Accounts interface {
	// Verify returns the account a token belongs to and its type on remote.
	Verify(token string) (*Account, string, error)
	// GetAccount looks up an account by email.
	GetAccount(email string) (*Account, error)
	// InactiveAccounts gives the ids of accounts whose keys remote should stop taking.
	InactiveAccounts() ([]int64, error)
}

// AccountsAPI calls the accounts API's internal endpoints.
type AccountsAPI struct {
	url    string
	key    string
	client *http.Client
}

// NewAccountsAPI makes an AccountsAPI for the accounts API's internal address and key.
func NewAccountsAPI(url, key string) *AccountsAPI {
	return &AccountsAPI{
		url: strings.TrimRight(url, "/"),
		key: key,
		client: &http.Client{
			Timeout: time.Second * 5,
		},
	}
}

// post sends a JSON request to the accounts API and reads the JSON answer into response. It returns
// the status code so the caller can tell a refusal from a failure.
func (a *AccountsAPI) post(path string, request interface{}, response interface{}) (int, error) {
	body, err := json.Marshal(request)
	if err != nil {
		return 0, fmt.Errorf("error encoding request to accounts api: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, a.url+path, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("error making request to accounts api: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Key", a.key)
	res, err := a.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("error calling accounts api: %v", err)
	}
	defer res.Body.Close()
	if http.StatusUnauthorized == res.StatusCode {
		var apiError struct {
			Message string `json:"message"`
		}
		// A wrong key has to show up as an error, or every token would look bad and nobody could log in.
		if nil == json.NewDecoder(res.Body).Decode(&apiError) && internalKeyMessage == apiError.Message {
			return res.StatusCode, ErrInternalKey
		}
		return res.StatusCode, nil
	}
	if http.StatusOK != res.StatusCode {
		return res.StatusCode, nil
	}
	err = json.NewDecoder(res.Body).Decode(response)
	if err != nil {
		return res.StatusCode, fmt.Errorf("error reading accounts api response: %v", err)
	}
	return res.StatusCode, nil
}

// Verify asks the accounts API whose token this is and what type of account it is on remote.
func (a *AccountsAPI) Verify(token string) (*Account, string, error) {
	var response struct {
		Account Account `json:"account"`
		Type    string  `json:"type"`
	}
	status, err := a.post(
		"/verify",
		map[string]string{
			"token":   token,
			"service": Service,
		},
		&response,
	)
	if err != nil {
		return nil, "", err
	}
	switch status {
	case http.StatusOK:
		return &response.Account, response.Type, nil
	case http.StatusUnauthorized:
		return nil, "", ErrUnauthorized
	case http.StatusForbidden:
		return nil, "", ErrNoAccess
	}
	return nil, "", fmt.Errorf("accounts api answered verify with %v", status)
}

// GetAccount asks the accounts API for the account with this email.
func (a *AccountsAPI) GetAccount(email string) (*Account, error) {
	var response struct {
		Account Account `json:"account"`
	}
	status, err := a.post(
		"/account",
		map[string]string{
			"email": email,
		},
		&response,
	)
	if err != nil {
		return nil, err
	}
	switch status {
	case http.StatusOK:
		return &response.Account, nil
	case http.StatusNotFound:
		return nil, ErrNotFound
	}
	return nil, fmt.Errorf("accounts api answered get account with %v", status)
}

// InactiveAccounts asks the accounts API which accounts were deleted, were locked by an admin, or
// can't use remote anymore, so their keys stop working here.
func (a *AccountsAPI) InactiveAccounts() ([]int64, error) {
	var response struct {
		Accounts []int64 `json:"accounts"`
	}
	status, err := a.post(
		"/accounts/inactive",
		map[string]string{
			"service": Service,
		},
		&response,
	)
	if err != nil {
		return nil, err
	}
	if http.StatusOK != status {
		return nil, fmt.Errorf("accounts api answered inactive accounts with %v", status)
	}
	return response.Accounts, nil
}
