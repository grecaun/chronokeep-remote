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

package postgres

import (
	"strings"
	"fmt"
	"chronokeep/remote/types"
	"testing"
	"time"
)

var (
	accounts      []types.Account
	testPassword1 string = "password"
	testPassword2 string = "newpassword"
)

func setupAccountTests() {
	if len(accounts) < 1 {
		accounts = []types.Account{
			{
				Name:  "John Smith",
				Email: "j@test.com",
				Type:  "admin",
			},
			{
				Name:  "Jerry Garcia",
				Email: "jgarcia@test.com",
				Type:  "free",
			},
			{
				Name:  "Rose MacDonald",
				Email: "rose2004@test.com",
				Type:  "paid",
			},
			{
				Name:  "Tia Johnson",
				Email: "tiatheway@test.com",
				Type:  "free",
			},
			{
				Name:  "Thomas Donaldson",
				Email: "tdon@test.com",
				Type:  "admin",
			},
			{
				Name:  "Ester White",
				Email: "white@test.com",
				Type:  "test",
			},
			{
				Name:  "Ricky Reagan",
				Email: "rreagan@test.com",
				Type:  "free",
			},
		}
	}
}

func TestAddAccount(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	// Ensure adding accounts works properly.
	t.Log("Adding accounts")
	setupAccountTests()
	oAccount := accounts[0]
	nAccount, err := db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	if !oAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", oAccount, *nAccount)
	}
	oAccount = accounts[1]
	nAccount, err = db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	if !oAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", oAccount, *nAccount)
	}
	oAccount = accounts[2]
	nAccount, err = db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	if !oAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", oAccount, *nAccount)
	}
	oAccount = accounts[3]
	nAccount, err = db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	if !oAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", oAccount, *nAccount)
	}
	// Test for collisions.
	_, err = db.AddAccount(accounts[2])
	if err == nil {
		t.Error("Expected error adding account with duplicate email.")
	}
}

func TestGetAccount(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	// Test getting known accounts.
	oAccount := accounts[0]
	nAccount, err := db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	dAccount, err := db.GetAccount(oAccount.Email)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if !dAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount, *dAccount)
	}
	if dAccount.Identifier != nAccount.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount.Identifier, dAccount.Identifier)
	}
	oAccount = accounts[1]
	nAccount, err = db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	dAccount, err = db.GetAccount(oAccount.Email)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if !dAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount, *dAccount)
	}
	if dAccount.Identifier != nAccount.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount.Identifier, dAccount.Identifier)
	}
	oAccount = accounts[2]
	nAccount, err = db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	dAccount, err = db.GetAccount(oAccount.Email)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if !dAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount, *dAccount)
	}
	if dAccount.Identifier != nAccount.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount.Identifier, dAccount.Identifier)
	}
	oAccount = accounts[3]
	nAccount, err = db.AddAccount(oAccount)
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	t.Logf("New account ID: %v", nAccount.Identifier)
	dAccount, err = db.GetAccount(oAccount.Email)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if !dAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount, *dAccount)
	}
	if dAccount.Identifier != nAccount.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount.Identifier, dAccount.Identifier)
	}
	// Test getting unknown accounts.
	dAccount, err = db.GetAccount("random@test.com")
	if err != nil {
		t.Fatalf("Error finding account not in existence: %v", err)
	}
	if dAccount != nil {
		t.Error("Expected not to find an account but one was found.")
	}
}

func TestGetAccounts(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	retAccounts, err := db.GetAccounts()
	if err != nil {
		t.Fatalf("Error getting accounts: %v", err)
	}
	if len(retAccounts) != 0 {
		t.Errorf("Expected number of accounts is %v but %v were found.", 0, len(retAccounts))
	}
	db.AddAccount(accounts[0])
	db.AddAccount(accounts[1])
	db.AddAccount(accounts[2])
	retAccounts, err = db.GetAccounts()
	if err != nil {
		t.Fatalf("Error getting accounts: %v", err)
	}
	if len(retAccounts) != 3 {
		t.Errorf("Expected number of accounts is %v but %v were found.", 3, len(retAccounts))
	}
	db.AddAccount(accounts[3])
	db.AddAccount(accounts[4])
	db.AddAccount(accounts[5])
	db.AddAccount(accounts[6])
	retAccounts, err = db.GetAccounts()
	if err != nil {
		t.Fatalf("Error getting accounts: %v", err)
	}
	if len(retAccounts) != 7 {
		t.Errorf("Expected number of accounts is %v but %v were found.", 7, len(retAccounts))
	}
}

func TestUpdateAccount(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	// Ensure adding accounts works properly.
	nAccount, err := db.AddAccount(accounts[0])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	nAccount.Name = "New Name 1"
	err = db.UpdateAccount(*nAccount)
	if err != nil {
		t.Fatalf("Error updating account: %v", err)
	}
	dAccount, _ := db.GetAccount(nAccount.Email)
	if nAccount.Identifier != dAccount.Identifier {
		t.Errorf("Account ID expected to be %v but found %v instead.", nAccount.Identifier, dAccount.Identifier)
	}
	if dAccount.Name != "New Name 1" {
		t.Errorf("Account name expected to be %v but found %v instead.", "New Name 1", dAccount.Name)
	}
	nAccount, err = db.AddAccount(accounts[1])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	nAccount.Type = "New Type 1"
	err = db.UpdateAccount(*nAccount)
	if err != nil {
		t.Fatalf("Error updating account: %v", err)
	}
	dAccount, _ = db.GetAccount(nAccount.Email)
	if nAccount.Identifier != dAccount.Identifier {
		t.Errorf("Account ID expected to be %v but found %v instead.", nAccount.Identifier, dAccount.Identifier)
	}
	if dAccount.Type != "New Type 1" {
		t.Errorf("Account name expected to be %v but found %v instead.", "New Type 1", dAccount.Type)
	}
	nAccount, err = db.AddAccount(accounts[2])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	nAccount.Name = "New Name 2"
	err = db.UpdateAccount(*nAccount)
	dAccount, _ = db.GetAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error updating account: %v", err)
	}
	if nAccount.Identifier != dAccount.Identifier {
		t.Errorf("Account ID expected to be %v but found %v instead.", nAccount.Identifier, dAccount.Identifier)
	}
	if dAccount.Name != "New Name 2" {
		t.Errorf("Account name expected to be %v but found %v instead.", "New Name 2", dAccount.Name)
	}
	nAccount, err = db.AddAccount(accounts[3])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	nAccount.Type = "New Type 2"
	err = db.UpdateAccount(*nAccount)
	if err != nil {
		t.Fatalf("Error updating account: %v", err)
	}
	dAccount, _ = db.GetAccount(nAccount.Email)
	if nAccount.Identifier != dAccount.Identifier {
		t.Errorf("Account ID expected to be %v but found %v instead.", nAccount.Identifier, dAccount.Identifier)
	}
	if dAccount.Type != "New Type 2" {
		t.Errorf("Account name expected to be %v but found %v instead.", "New Type 2", dAccount.Type)
	}
	// Test for collisions.
	_, err = db.AddAccount(accounts[2])
	if err == nil {
		t.Error("Expected error adding account with duplicate email.")
	}
}

func TestDeleteAccount(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	nAccount, _ := db.AddAccount(accounts[0])
	times := []time.Time{
		time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local),
		time.Now().Add(time.Hour * 20).Truncate(time.Second),
	}
	keys := []types.Key{
		{
			AccountIdentifier: nAccount.Identifier,
			Value:             "030001-1ACSDD-K2389A-00123B",
			Type:              "default",
			Name:              "reader1",
			ValidUntil:        &times[0],
		},
		{
			AccountIdentifier: nAccount.Identifier,
			Value:             "030001-1ACSDD-K2389A-22123B",
			Type:              "write",
			Name:              "reader2",
			ValidUntil:        &times[1],
		},
	}
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	err = db.DeleteAccount(nAccount.Identifier)
	if err != nil {
		t.Fatalf("Error deleting account: %v", err)
	}
	dAccount, _ := db.GetAccount(nAccount.Email)
	if dAccount != nil {
		t.Error("Unexpectedly found a deleted account.")
	}
	keys, _ = db.GetAccountKeys(nAccount.Identifier)
	if len(keys) != 0 {
		t.Errorf("expected to find %v keys after deleting account, found %v", 0, len(keys))
	}
	_, err = db.AddAccount(accounts[0])
	if err == nil {
		t.Error("No error found when trying to add a deleted account.")
	}
	nAccount, _ = db.AddAccount(accounts[1])
	err = db.DeleteAccount(nAccount.Identifier)
	if err != nil {
		t.Fatalf("Error deleting account: %v", err)
	}
	dAccount, _ = db.GetAccount(nAccount.Email)
	if dAccount != nil {
		t.Error("Unexpectedly found a deleted account.")
	}
	_, err = db.AddAccount(accounts[1])
	if err == nil {
		t.Error("No error found when trying to add a deleted account.")
	}
	nAccount, _ = db.AddAccount(accounts[2])
	err = db.DeleteAccount(nAccount.Identifier)
	if err != nil {
		t.Fatalf("Error deleting account: %v", err)
	}
	dAccount, _ = db.GetAccount(nAccount.Email)
	if dAccount != nil {
		t.Error("Unexpectedly found a deleted account.")
	}
	_, err = db.AddAccount(accounts[2])
	if err == nil {
		t.Error("No error found when trying to add a deleted account.")
	}
}

func TestResurrectAccount(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	nAccount, _ := db.AddAccount(accounts[0])
	db.DeleteAccount(nAccount.Identifier)
	err = db.ResurrectAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error resurrecting account: %v", err)
	}
	dAccount, _ := db.GetAccount(nAccount.Email)
	if dAccount == nil {
		t.Error("Account was not resurrected.")
	}
	nAccount, _ = db.AddAccount(accounts[1])
	db.DeleteAccount(nAccount.Identifier)
	err = db.ResurrectAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error resurrecting account: %v", err)
	}
	dAccount, _ = db.GetAccount(nAccount.Email)
	if dAccount == nil {
		t.Error("Account was not resurrected.")
	}
	nAccount, _ = db.AddAccount(accounts[4])
	db.DeleteAccount(nAccount.Identifier)
	err = db.ResurrectAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error resurrecting account: %v", err)
	}
	dAccount, _ = db.GetAccount(nAccount.Email)
	if dAccount == nil {
		t.Error("Account was not resurrected.")
	}
}

func TestGetDeletedAccount(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	nAccount, _ := db.AddAccount(accounts[0])
	dAccount, err := db.GetDeletedAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error getting deleted account %v", err)
	}
	if dAccount != nil {
		t.Errorf("Deleted account found: %v", nAccount.Email)
	}
	db.DeleteAccount(nAccount.Identifier)
	dAccount, err = db.GetDeletedAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error getting deleted account %v", err)
	}
	if dAccount == nil {
		t.Error("Deleted account not found.")
	}
	nAccount, _ = db.AddAccount(accounts[3])
	db.DeleteAccount(nAccount.Identifier)
	dAccount, err = db.GetDeletedAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error getting deleted account %v", err)
	}
	if dAccount == nil {
		t.Error("Deleted account not found.")
	}
	nAccount, _ = db.AddAccount(accounts[5])
	db.DeleteAccount(nAccount.Identifier)
	dAccount, err = db.GetDeletedAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error getting deleted account %v", err)
	}
	if dAccount == nil {
		t.Error("Deleted account not found.")
	}
	nAccount, _ = db.AddAccount(accounts[6])
	db.DeleteAccount(nAccount.Identifier)
	dAccount, err = db.GetDeletedAccount(nAccount.Email)
	if err != nil {
		t.Fatalf("Error getting deleted account %v", err)
	}
	if dAccount == nil {
		t.Error("Deleted account not found.")
	}
}

func TestGetAccountByKey(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	// Test getting known accounts.
	nAccount1, _ := db.AddAccount(accounts[0])
	nAccount2, _ := db.AddAccount(accounts[1])
	times := []time.Time{
		time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local),
		time.Now().Add(time.Hour * 20).Truncate(time.Second),
	}
	keys := []types.Key{
		{
			AccountIdentifier: nAccount1.Identifier,
			Value:             "030001-1ACSDD-K2389A-00123B",
			Type:              "default",
			Name:              "reader1",
			ValidUntil:        &times[0],
		},
		{
			AccountIdentifier: nAccount2.Identifier,
			Value:             "030001-1ACSDD-K2389A-22123B",
			Type:              "write",
			Name:              "reader2",
			ValidUntil:        &times[1],
		},
	}
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	dAccount, err := db.GetAccountByKey(keys[0].Value)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if dAccount == nil {
		t.Fatalf("Account not found. (1)")
	}
	if !dAccount.Equals(nAccount1) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount1, *dAccount)
	}
	if dAccount.Identifier != nAccount1.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount1.Identifier, dAccount.Identifier)
	}
	dAccount, err = db.GetAccountByKey(keys[1].Value)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if dAccount == nil {
		t.Fatalf("Account not found. (2)")
	}
	if !dAccount.Equals(nAccount2) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount2, *dAccount)
	}
	if dAccount.Identifier != nAccount2.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount2.Identifier, dAccount.Identifier)
	}
}

func TestGetAccountByID(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	// Test getting known accounts.
	oAccount := accounts[0]
	nAccount, _ := db.AddAccount(oAccount)
	dAccount, err := db.GetAccountByID(nAccount.Identifier)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if !dAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount, *dAccount)
	}
	if dAccount.Identifier != nAccount.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount.Identifier, dAccount.Identifier)
	}
	oAccount = accounts[1]
	nAccount, _ = db.AddAccount(oAccount)
	dAccount, err = db.GetAccountByID(nAccount.Identifier)
	if err != nil {
		t.Fatalf("Error getting account: %v", err)
	}
	if !dAccount.Equals(nAccount) {
		t.Errorf("Account expected to be equal. %+v was expected, found %+v", *nAccount, *dAccount)
	}
	if dAccount.Identifier != nAccount.Identifier {
		t.Errorf("Account id expected to be %v but found %v.", nAccount.Identifier, dAccount.Identifier)
	}
}

func TestInternalAccount(t *testing.T) {
	// test nil, nil, nil for get internal account
	db, finalize, _ := setupTests(t)
	defer finalize(t)
	_, err := db.getAccountInternal(nil, nil, nil, nil)
	if err == nil {
		t.Fatalf("Expected error getting account internal with no values given.")
	}
}

func TestBadDatabaseAccount(t *testing.T) {
	// test bad database connection
	db := badTestSetup(t)
	_, err := db.GetAccount("")
	if err == nil {
		t.Fatalf("Expected error getting account by email.")
	}
	_, err = db.GetAccountByKey("")
	if err == nil {
		t.Fatalf("Expected error getting account by key.")
	}
	_, err = db.GetAccountByID(0)
	if err == nil {
		t.Fatalf("Expected error getting account by id.")
	}
	_, err = db.GetAccounts()
	if err == nil {
		t.Fatalf("Expected error getting accounts.")
	}
	_, err = db.AddAccount(types.Account{})
	if err == nil {
		t.Fatalf("Expected error adding empty account.")
	}
	err = db.DeleteAccount(0)
	if err == nil {
		t.Fatalf("Expected error deleting account.")
	}
	err = db.ResurrectAccount("")
	if err == nil {
		t.Fatalf("Expected error resurrecting account.")
	}
	_, err = db.GetDeletedAccount("")
	if err == nil {
		t.Fatalf("Expected error getting deleted account.")
	}
	err = db.UpdateAccount(types.Account{})
	if err == nil {
		t.Fatalf("Expected error updating account.")
	}
	_, err = db.getAccountInternal(nil, nil, nil, nil)
	if err == nil {
		t.Fatalf("Expected error getting account internal with no values given.")
	}
}

func TestNoDatabaseAccount(t *testing.T) {
	// test whether or not we've connected to a database
	db := &Postgres{}
	_, err := db.GetAccount("")
	if err == nil {
		t.Fatalf("Expected error getting account by email.")
	}
	_, err = db.GetAccountByKey("")
	if err == nil {
		t.Fatalf("Expected error getting account by key.")
	}
	_, err = db.GetAccountByID(0)
	if err == nil {
		t.Fatalf("Expected error getting account by id.")
	}
	_, err = db.GetAccounts()
	if err == nil {
		t.Fatalf("Expected error getting accounts.")
	}
	_, err = db.AddAccount(types.Account{})
	if err == nil {
		t.Fatalf("Expected error adding empty account.")
	}
	err = db.DeleteAccount(0)
	if err == nil {
		t.Fatalf("Expected error deleting account.")
	}
	err = db.ResurrectAccount("")
	if err == nil {
		t.Fatalf("Expected error resurrecting account.")
	}
	_, err = db.GetDeletedAccount("")
	if err == nil {
		t.Fatalf("Expected error getting deleted account.")
	}
	err = db.UpdateAccount(types.Account{})
	if err == nil {
		t.Fatalf("Expected error updating account.")
	}
	_, err = db.getAccountInternal(nil, nil, nil, nil)
	if err == nil {
		t.Fatalf("Expected error getting account internal with no values given.")
	}
}

func TestAccountAuthIdentifier(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	// An account from before the accounts API has no id from it until it's tied to one.
	nAccount, err := db.AddAccount(accounts[0])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	if nAccount.AuthIdentifier != 0 {
		t.Errorf("Expected no accounts API id, found %v.", nAccount.AuthIdentifier)
	}
	found, err := db.GetAccountByAuthID(77)
	if err != nil {
		t.Fatalf("Error getting account by accounts API id: %v", err)
	}
	if found != nil {
		t.Errorf("Expected no account with accounts API id 77, found %+v.", *found)
	}
	nAccount.AuthIdentifier = 77
	nAccount.Email = "changed@test.com"
	err = db.UpdateAccount(*nAccount)
	if err != nil {
		t.Fatalf("Error updating account: %v", err)
	}
	found, err = db.GetAccountByAuthID(77)
	if err != nil {
		t.Fatalf("Error getting account by accounts API id: %v", err)
	}
	if found == nil || found.Identifier != nAccount.Identifier || found.Email != "changed@test.com" || found.AuthIdentifier != 77 {
		t.Fatalf("Expected the updated account, found %+v.", found)
	}
	// A new account can be added with its accounts API id, but two can't share one.
	added, err := db.AddAccount(types.Account{Name: "New", Email: "new@test.com", Type: "free", AuthIdentifier: 78})
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	if added.AuthIdentifier != 78 {
		t.Errorf("Expected accounts API id 78, found %v.", added.AuthIdentifier)
	}
	_, err = db.AddAccount(types.Account{Name: "Other", Email: "other@test.com", Type: "free", AuthIdentifier: 78})
	if err == nil {
		t.Error("Expected error adding a second account with the same accounts API id.")
	}
	accounts, err := db.GetAccounts()
	if err != nil {
		t.Fatalf("Error getting accounts: %v", err)
	}
	if len(accounts) != 2 {
		t.Errorf("Expected 2 accounts, found %v.", len(accounts))
	}
	none := Postgres{}
	_, err = none.GetAccountByAuthID(77)
	if err == nil {
		t.Error("Expected error getting account by accounts API id without a database.")
	}
}

func TestReleaseEmail(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupAccountTests()
	kept, err := db.AddAccount(accounts[0])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	deleted, err := db.AddAccount(accounts[1])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	db.DeleteAccount(deleted.Identifier)
	// Only the account that's kept still has its email afterwards.
	err = db.ReleaseEmail(strings.ToUpper(kept.Email), kept.Identifier)
	if err != nil {
		t.Fatalf("Error releasing email: %v", err)
	}
	found, err := db.GetAccountByID(kept.Identifier)
	if err != nil || found == nil || found.Email != kept.Email {
		t.Errorf("Expected %v to keep its email, found %+v (%v).", kept.Email, found, err)
	}
	err = db.ReleaseEmail(deleted.Email, 0)
	if err != nil {
		t.Fatalf("Error releasing email: %v", err)
	}
	gone, err := db.GetDeletedAccount(deleted.Email)
	if err != nil || gone != nil {
		t.Errorf("Expected nobody to have %v, found %+v (%v).", deleted.Email, gone, err)
	}
	released, err := db.GetDeletedAccount(fmt.Sprintf("released-%v@accounts.invalid", deleted.Identifier))
	if err != nil || released == nil || released.Identifier != deleted.Identifier {
		t.Errorf("Expected the deleted account to have the released email, found %+v (%v).", released, err)
	}
}
