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
	"fmt"
	"strings"
	"sync"
	"testing"
)

// fakeAccounts stands in for the accounts API in tests. Each account has one current token, the
// way logins worked before they moved to the accounts API, and accounts can be locked. An account's
// type on remote comes from the account remote keeps, so tests can set it up there.
type fakeAccounts struct {
	lock   sync.Mutex
	tokens map[string]string
	locked map[string]bool
	// only holds accounts the accounts API has that remote hasn't seen yet.
	only map[string]auth.Account
	// gone holds the ids of accounts the accounts API no longer has.
	gone map[int64]bool
	next int
}

func newFakeAccounts() *fakeAccounts {
	return &fakeAccounts{
		tokens: make(map[string]string),
		locked: make(map[string]bool),
		only:   make(map[string]auth.Account),
		gone:   make(map[int64]bool),
	}
}

func (f *fakeAccounts) Verify(token string) (*auth.Account, string, error) {
	f.lock.Lock()
	email := ""
	for e, t := range f.tokens {
		if t == token && token != "" {
			email = e
		}
	}
	locked := f.locked[email]
	f.lock.Unlock()
	// A token is made for one account, and expired ones are never accepted, like a real one.
	if email == "" || locked || !strings.HasSuffix(token, "-"+email) || strings.HasPrefix(token, "expired-") {
		return nil, "", auth.ErrUnauthorized
	}
	account, err := database.GetAccount(email)
	if err != nil {
		return nil, "", err
	}
	if account == nil {
		return nil, "", auth.ErrUnauthorized
	}
	return &auth.Account{
		Identifier: 1000 + account.Identifier,
		Name:       account.Name,
		Email:      account.Email,
		Type:       "user",
		Access:     map[string]string{auth.Service: account.Type},
	}, account.Type, nil
}

// GetAccount finds an account by email: one remote hasn't seen yet, or one it keeps, by the id it's tied
// to or the one Verify gives it.
func (f *fakeAccounts) GetAccount(email string) (*auth.Account, error) {
	f.lock.Lock()
	for e, account := range f.only {
		if strings.EqualFold(e, email) && !f.gone[account.Identifier] {
			f.lock.Unlock()
			return &account, nil
		}
	}
	f.lock.Unlock()
	account, err := database.GetAccount(email)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, auth.ErrNotFound
	}
	id := account.AuthIdentifier
	if id == 0 {
		id = 1000 + account.Identifier
	}
	f.lock.Lock()
	gone := f.gone[id]
	f.lock.Unlock()
	if gone {
		return nil, auth.ErrNotFound
	}
	return &auth.Account{
		Identifier: id,
		Name:       account.Name,
		Email:      account.Email,
		Type:       "user",
		Access:     map[string]string{auth.Service: account.Type},
	}, nil
}

// InactiveAccounts gives the accounts the accounts API no longer has.
func (f *fakeAccounts) InactiveAccounts() ([]int64, error) {
	f.lock.Lock()
	defer f.lock.Unlock()
	ids := make([]int64, 0)
	for id, gone := range f.gone {
		if gone {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// fake returns the fake accounts API the tests are using.
func fake() *fakeAccounts {
	return accountsAPI.(*fakeAccounts)
}

// createTokens makes a new token for an account. It isn't accepted until setToken stores it, the
// same as logging in used to.
func createTokens(email string) (*string, *string, error) {
	f := fake()
	f.lock.Lock()
	f.next++
	token := fmt.Sprintf("token-%v-%v", f.next, email)
	refresh := fmt.Sprintf("refresh-%v-%v", f.next, email)
	f.lock.Unlock()
	return &token, &refresh, nil
}

// createExpiredTokens makes tokens that have expired, which the accounts API refuses.
func createExpiredTokens(email string) (*string, *string, error) {
	token, refresh, err := createTokens(email)
	if err != nil {
		return nil, nil, err
	}
	expired := "expired-" + *token
	return &expired, refresh, nil
}

// setToken makes token the account's current token. An empty token logs it out.
func setToken(account types.Account, token string) error {
	f := fake()
	f.lock.Lock()
	defer f.lock.Unlock()
	f.tokens[account.Email] = token
	return nil
}

// lockAccount locks an account in the accounts API, so its tokens stop working.
func lockAccount(t *testing.T, email string, args ...interface{}) {
	f := fake()
	f.lock.Lock()
	defer f.lock.Unlock()
	f.locked[email] = true
}

// unlockAccount unlocks an account in the accounts API.
func unlockAccount(account types.Account) error {
	f := fake()
	f.lock.Lock()
	defer f.lock.Unlock()
	f.locked[account.Email] = false
	return nil
}
