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
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

// inactiveRefresh is how often remote asks the accounts API which accounts are inactive.
const inactiveRefresh = time.Minute

var (
	inactiveLock sync.RWMutex
	// inactiveAccounts holds the accounts API ids of accounts that were deleted, were locked by an
	// admin, or can't use remote anymore. Their keys aren't taken.
	inactiveAccounts = make(map[int64]bool)
)

// refreshInactiveAccounts asks the accounts API which accounts are inactive now. If it can't be
// reached, the last list it gave stays in use.
func refreshInactiveAccounts() error {
	ids, err := accountsAPI.InactiveAccounts()
	if err != nil {
		return err
	}
	inactive := make(map[int64]bool, len(ids))
	for _, id := range ids {
		inactive[id] = true
	}
	inactiveLock.Lock()
	inactiveAccounts = inactive
	inactiveLock.Unlock()
	return nil
}

// WatchInactiveAccounts gets the inactive accounts now and again every minute, so keys stop working
// soon after their account is deleted or locked without asking the accounts API on every call.
func WatchInactiveAccounts() {
	if err := refreshInactiveAccounts(); err != nil {
		log.Errorf("Unable to get inactive accounts from the accounts API: %v", err)
	}
	go func() {
		ticker := time.NewTicker(inactiveRefresh)
		defer ticker.Stop()
		for range ticker.C {
			if err := refreshInactiveAccounts(); err != nil {
				log.Errorf("Unable to get inactive accounts from the accounts API: %v", err)
			}
		}
	}()
}

// accountInactive is true for an account the accounts API says was deleted, locked by an admin, or
// can't use remote anymore.
func accountInactive(account types.Account) bool {
	inactiveLock.RLock()
	defer inactiveLock.RUnlock()
	return account.AuthIdentifier != 0 && inactiveAccounts[account.AuthIdentifier]
}

// getKeyAndAccount gets a key and the account it belongs to, the same as the database does, except a
// key whose account is inactive isn't found.
func getKeyAndAccount(key string) (*types.MultiKey, error) {
	mkey, err := database.GetKeyAndAccount(key)
	if err != nil || mkey == nil || mkey.Account == nil {
		return mkey, err
	}
	// An account that isn't tied to the accounts API yet, because it hasn't logged in since logins
	// moved there, is looked up there and tied to it, so its keys stop working once it's deleted,
	// locked or can't use remote anymore. If the accounts API can't be reached, its keys keep working
	// until it can.
	if mkey.Account.AuthIdentifier == 0 {
		found, err := findAccount(mkey.Account.Email)
		if err != nil {
			log.Errorf("Unable to check %v with the accounts API: %v", mkey.Account.Email, err)
		} else if found == nil || found.Identifier != mkey.Account.Identifier {
			// nobody has its email now, or it's another account's
			return nil, nil
		} else {
			mkey.Account = found
		}
	}
	if accountInactive(*mkey.Account) {
		return nil, nil
	}
	return mkey, nil
}
