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
	"errors"
	"chronokeep/remote/database"
	"chronokeep/remote/types"
	"testing"
	"time"
)

var (
	keys  []types.Key
	times []time.Time
)

func setupKeyTests() {
	setupAccountTests()
	if len(times) < 1 {
		times = []time.Time{
			time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local),
			time.Now().Add(time.Hour * 20).Truncate(time.Second),
			time.Date(2016, 4, 1, 4, 11, 5, 0, time.Local),
		}
	}
	// Made again for each test, since some of them change the keys.
	keys = []types.Key{
		{
			AccountIdentifier: accounts[0].Identifier,
			Value:             "030001-1ACSDD-K2389A-00123B",
			Type:              "default",
			Name:              "reader1",
			ValidUntil:        &times[0],
		},
		{
			AccountIdentifier: accounts[0].Identifier,
			Value:             "030001-1ACSDD-K2389A-22123B",
			Type:              "write",
			Name:              "reader2",
			ValidUntil:        &times[1],
		},
		{
			AccountIdentifier: accounts[1].Identifier,
			Value:             "030001-1ACSDD-KH789A-00123B",
			Type:              "delete",
			Name:              "reader3",
			ValidUntil:        &times[2],
		},
		{
			AccountIdentifier: accounts[1].Identifier,
			Value:             "030001-1ACSCT-K2389A-22123B",
			Type:              "write",
			Name:              "reader4",
			ValidUntil:        nil,
		},
		{
			AccountIdentifier: accounts[1].Identifier,
			Value:             "030001-1ACSDD-K2389A-00123B-55223A",
			Type:              "default",
			Name:              "reader1",
			ValidUntil:        &times[0],
		},
	}
}

func TestAddKey(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupKeyTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	key, err := db.AddKey(keys[0])
	if err != nil {
		t.Fatalf("Error adding key: %v", err)
	}
	if !key.Equal(&keys[0]) {
		t.Errorf("Expected key %+v, found %+v", keys[0], *key)
	}
	if key.Name != keys[0].Name {
		t.Errorf("Expected key to be named %s, found %s.", keys[0].Name, key.Name)
	}
	key, err = db.AddKey(keys[1])
	if err != nil {
		t.Fatalf("Error adding key: %v", err)
	}
	if !key.Equal(&keys[1]) {
		t.Errorf("Expected key %+v, found %+v", keys[1], *key)
	}
	key, err = db.AddKey(keys[2])
	if err != nil {
		t.Fatalf("Error adding key: %v", err)
	}
	if !key.Equal(&keys[2]) {
		t.Errorf("Expected key %+v, found %+v", keys[2], *key)
	}
	if key.Name != keys[2].Name {
		t.Errorf("Expected key to be named %s, found %s.", keys[2].Name, key.Name)
	}
	key, err = db.AddKey(keys[3])
	if err != nil {
		t.Fatalf("Error adding key: %v", err)
	}
	if !key.Equal(&keys[3]) {
		t.Errorf("Expected key %+v, found %+v", keys[3], *key)
	}
	key, err = db.AddKey(keys[3])
	if err == nil {
		t.Errorf("Expected error adding key that exists, found key %+v", key)
	}
	key, err = db.AddKey(keys[4])
	if err == nil {
		t.Errorf("Expected error adding key with duplicate account and reader name, found key %+v", key)
	}
}

func TestGetAccountKeys(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupKeyTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	k, err := db.GetAccountKeys(account1.Identifier)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 0 {
		t.Errorf("Expected no keys found for account but found %v keys.", len(k))
	}
	db.AddKey(keys[0])
	db.AddKey(keys[2])
	k, err = db.GetAccountKeys(account1.Identifier)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 1 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 1, len(k))
	}
	k, err = db.GetAccountKeys(account2.Identifier)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 1 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 1, len(k))
	}
	db.AddKey(keys[1])
	db.AddKey(keys[3])
	k, err = db.GetAccountKeys(account1.Identifier)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 2 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 2, len(k))
	}
	k, err = db.GetAccountKeys(account2.Identifier)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 2 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 2, len(k))
	}
}

func TestGetAccountKeysByKey(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupKeyTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	k, err := db.GetAccountKeysByKey(keys[0].Value)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 0 {
		t.Errorf("Expected no keys found for account but found %v keys.", len(k))
	}
	db.AddKey(keys[0])
	db.AddKey(keys[2])
	k, err = db.GetAccountKeysByKey(keys[0].Value)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 1 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 1, len(k))
	}
	k, err = db.GetAccountKeysByKey(keys[1].Value)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 0 {
		t.Errorf("Expected no keys found for account but found %v keys.", len(k))
	}
	k, err = db.GetAccountKeysByKey(keys[2].Value)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 1 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 1, len(k))
	}
	db.AddKey(keys[1])
	db.AddKey(keys[3])
	k, err = db.GetAccountKeysByKey(keys[1].Value)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 2 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 2, len(k))
	}
	k, err = db.GetAccountKeysByKey(keys[3].Value)
	if err != nil {
		t.Fatalf("Error getting account keys: %v", err)
	}
	if len(k) != 2 {
		t.Errorf("Expected %v keys found for account but found %v keys.", 2, len(k))
	}
}

func TestGetKey(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupKeyTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	db.AddKey(keys[2])
	db.AddKey(keys[3])
	key, err := db.GetKey(keys[0].Value)
	if err != nil {
		t.Fatalf("Error getting key: %v", err)
	}
	if !key.Equal(&keys[0]) {
		t.Errorf("Expected key %+v, found %+v.", keys[0], *key)
	}
	if key.Name != keys[0].Name {
		t.Errorf("Expected key to be named %s, found %s.", keys[0].Name, key.Name)
	}
	key, err = db.GetKey(keys[1].Value)
	if err != nil {
		t.Fatalf("Error getting key: %v", err)
	}
	if !key.Equal(&keys[1]) {
		t.Errorf("Expected key %+v, found %+v.", keys[1], *key)
	}
	key, err = db.GetKey(keys[2].Value)
	if err != nil {
		t.Fatalf("Error getting key: %v", err)
	}
	if !key.Equal(&keys[2]) {
		t.Errorf("Expected key %+v, found %+v.", keys[2], *key)
	}
	if key.Name != keys[2].Name {
		t.Errorf("Expected key to be named %s, found %s.", keys[2].Name, key.Name)
	}
	key, err = db.GetKey(keys[3].Value)
	if err != nil {
		t.Fatalf("Error getting key: %v", err)
	}
	if !key.Equal(&keys[3]) {
		t.Errorf("Expected key %+v, found %+v.", keys[3], *key)
	}
	key, err = db.GetKey("test-value")
	if err != nil {
		t.Fatalf("Error getting non-existant key: %v", err)
	}
	if key != nil {
		t.Errorf("Expected no key but found %+v.", *key)
	}
}

func TestDeleteKey(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupKeyTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	db.AddKey(keys[2])
	db.AddKey(keys[3])
	err = db.DeleteKey(keys[0])
	if err != nil {
		t.Fatalf("Error deleting key: %v", err)
	}
	k, _ := db.GetKey(keys[0].Value)
	if k != nil {
		t.Errorf("Found deleted key: %+v", k)
	}
	err = db.DeleteKey(keys[1])
	if err != nil {
		t.Fatalf("Error deleting key: %v", err)
	}
	k, _ = db.GetKey(keys[1].Value)
	if k != nil {
		t.Errorf("Found deleted key: %+v", k)
	}
	err = db.DeleteKey(keys[2])
	if err != nil {
		t.Fatalf("Error deleting key: %v", err)
	}
	k, _ = db.GetKey(keys[2].Value)
	if k != nil {
		t.Errorf("Found deleted key: %+v", k)
	}
	err = db.DeleteKey(keys[3])
	if err != nil {
		t.Fatalf("Error deleting key: %v", err)
	}
	k, _ = db.GetKey(keys[3].Value)
	if k != nil {
		t.Errorf("Found deleted key: %+v", k)
	}
	err = db.DeleteKey(keys[3])
	if err == nil {
		t.Error("Expected error from deletion of already deleted key.")
	}
}

func TestUpdateKey(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupKeyTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	keys[0].Type = "write"
	keys[0].Name = "reader8"
	validTime := time.Now().Add(time.Minute * 30).Truncate(time.Second)
	keys[0].ValidUntil = &validTime
	err = db.UpdateKey(keys[0])
	if err != nil {
		t.Fatalf("Error updating key: %v", err)
	}
	key, _ := db.GetKey(keys[0].Value)
	if !key.Equal(&keys[0]) {
		t.Errorf("Expected key %+v, found %+v.", keys[0], *key)
	}
	if key.Name != keys[0].Name {
		t.Errorf("Expected key name to be %s, found %s.", keys[0].Name, key.Name)
	}
	keys[1].AccountIdentifier = accounts[0].Identifier + 200
	keys[1].Value = "update-value-test"
	err = db.UpdateKey(keys[1])
	if err == nil {
		t.Error("Expected error from update with no changed values.")
	}
	key, _ = db.GetKey(keys[1].Value)
	if key != nil {
		t.Errorf("Found key with modified key value: %+v", key)
	}
}

func TestBadDatabaseKey(t *testing.T) {
	db := badTestSetup(t)
	_, err := db.GetAccountKeys(0)
	if err == nil {
		t.Fatal("Expected error getting account keys.")
	}
	_, err = db.GetKey("")
	if err == nil {
		t.Fatal("Expected error getting key.")
	}
	_, err = db.AddKey(types.Key{})
	if err == nil {
		t.Fatal("Expected error adding key.")
	}
	err = db.DeleteKey(types.Key{})
	if err == nil {
		t.Fatal("Expected error deleting key.")
	}
	err = db.UpdateKey(types.Key{})
	if err == nil {
		t.Fatal("Expected error updating key.")
	}
}

func TestNoDatabaseKey(t *testing.T) {
	db := Postgres{}
	_, err := db.GetAccountKeys(0)
	if err == nil {
		t.Fatal("Expected error getting account keys.")
	}
	_, err = db.GetKey("")
	if err == nil {
		t.Fatal("Expected error getting key.")
	}
	_, err = db.AddKey(types.Key{})
	if err == nil {
		t.Fatal("Expected error adding key.")
	}
	err = db.DeleteKey(types.Key{})
	if err == nil {
		t.Fatal("Expected error deleting key.")
	}
	err = db.UpdateKey(types.Key{})
	if err == nil {
		t.Fatal("Expected error updating key.")
	}
}

func TestKeyNameTaken(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupKeyTests()
	account, err := db.AddAccount(accounts[0])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	key := func(value, name string) types.Key {
		return types.Key{AccountIdentifier: account.Identifier, Value: value, Name: name, Type: "write"}
	}
	for _, k := range []types.Key{key("taken-1", "Finish"), key("taken-2", "Start"), key("taken-3", "Deleted")} {
		if _, err := db.AddKey(k); err != nil {
			t.Fatalf("Error adding key: %v", err)
		}
	}
	if err := db.DeleteKey(key("taken-3", "Deleted")); err != nil {
		t.Fatalf("Error deleting key: %v", err)
	}
	for _, name := range []string{"Finish", "finish", "Deleted", "DELETED"} {
		if _, err := db.AddKey(key("taken-new", name)); !errors.Is(err, database.ErrKeyNameTaken) {
			t.Errorf("Adding a key named %v: expected the name to be taken, found %v", name, err)
		}
		if err := db.UpdateKey(key("taken-2", name)); !errors.Is(err, database.ErrKeyNameTaken) {
			t.Errorf("Renaming a key to %v: expected the name to be taken, found %v", name, err)
		}
	}
	// a key can change the case of its own name
	if err := db.UpdateKey(key("taken-2", "START")); err != nil {
		t.Errorf("Error changing the case of a key's name: %v", err)
	}
}
