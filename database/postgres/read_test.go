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
	"chronokeep/remote/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	reads []types.Read
	now   int64
)

func setupReadsTests() {
	setupKeyTests()
	if now < 1 {
		now = 1123341123
	}
	if len(reads) < 1 {
		reads = []types.Read{
			{
				Identifier:   "165123",
				Seconds:      now,
				Milliseconds: 600,
				IdentType:    "chip",
				Type:         "reader",
				Antenna:      2,
				Reader:       "test",
				RSSI:         "-50",
			},
			{
				Identifier:   "1",
				Seconds:      now + 25,
				Milliseconds: 20,
				IdentType:    "chip",
				Type:         "reader",
				Antenna:      2,
				Reader:       "test",
				RSSI:         "-50",
			},
			{
				Identifier:   "15",
				Seconds:      now + 35,
				Milliseconds: 70,
				IdentType:    "chip",
				Type:         "reader",
			},
			{
				Identifier:   "162a",
				Seconds:      now + 55,
				Milliseconds: 123,
				IdentType:    "bib",
				Type:         "manual",
			},
			{
				Identifier:   "82",
				Seconds:      now + 365,
				Milliseconds: 42,
				IdentType:    "chip",
				Type:         "reader",
			},
			{
				Identifier:   "255",
				Seconds:      now + 400,
				Milliseconds: 273,
				IdentType:    "bib",
				Type:         "manual",
			},
			{
				Identifier:   "1365",
				Seconds:      now + 700,
				Milliseconds: 102,
				IdentType:    "chip",
				Type:         "reader",
			},
		}
	}
}

func TestAddReads(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupReadsTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	res, err := db.AddReads(keys[0].Value, reads)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	if len(res) != len(reads) {
		t.Errorf("Expected %v reads to be returned, %v returned.", len(reads), len(res))
	}
	db.AddReads(keys[0].Value, reads)
	res, err = db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	for _, outer := range reads {
		found := false
		for _, inner := range res {
			if outer.Equals(&inner) {
				found = true
			}
		}
		if found == false {
			t.Fatalf("Expected to find a read added.")
		}
	}
	if len(res) != len(reads) {
		t.Errorf("Expected %v reads to be returned, %v returned.", len(reads), len(res))
	}
	res, err = db.AddReads(keys[1].Value, reads[0:2])
	if err != nil {
		t.Fatalf("Error adding reads: %v", err)
	}
	if len(res) != 2 {
		t.Errorf("Expected %v reads to be added, %v added.", 2, len(res))
	}
	res, err = db.AddReads(keys[1].Value, reads[1:3])
	if err != nil {
		t.Fatalf("Error adding reads: %v", err)
	}
	if len(res) != 2 {
		t.Errorf("Expected %v reads to be added, %v added.", 2, len(res))
	}
	res, err = db.GetReads(keys[1].AccountIdentifier, keys[1].Name, now, now+1000)
	if err != nil {
		t.Fatalf("error getting reads: %v", err)
	}
	if len(res) != 3 {
		t.Errorf("Expected %v reads to be returned, %v returned.", 3, len(res))
	}
}

func TestGetReads(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupReadsTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	res, err := db.GetReads(keys[1].AccountIdentifier, keys[1].Name, now, now+1000)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	if len(res) > 0 {
		t.Fatalf("Found results when none should exist: %v", len(res))
	}
	db.AddReads(keys[0].Value, reads)
	res, err = db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	if len(res) != len(reads) {
		t.Errorf("Expected %v reads to be returned, %v returned.", len(reads), len(res))
	}
	res, err = db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+55)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	if len(res) != 4 {
		t.Errorf("Expected %v reads to be returned, %v returned.", 4, len(res))
	}
	res, err = db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	if len(res) != 1 {
		t.Errorf("Expected %v reads to be returned, %v returned.", 1, len(res))
	}
	res, err = db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now+35, now+400)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	if len(res) != 4 {
		t.Errorf("Expected %v reads to be returned, %v returned.", 4, len(res))
	}
	res, err = db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now-400)
	if err != nil {
		t.Fatalf("error adding reads: %v", err)
	}
	if len(res) != 4 {
		t.Errorf("Expected %v reads to be returned, %v returned.", 4, len(res))
	}
}

func TestDeleteReads(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupReadsTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	count, err := db.DeleteReaderReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(0), count)
	}
	db.AddReads(keys[0].Value, reads)
	db.AddReads(keys[1].Value, reads)
	count, err = db.DeleteReaderReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(len(reads)), count)
		res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
		assert.Equal(t, 0, len(res))
	}
	db.AddReads(keys[0].Value, reads)
	count, err = db.DeleteReaderReads(keys[0].AccountIdentifier, keys[0].Name, now, now+35)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(3), count)
		res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
		assert.Equal(t, 4, len(res))
	}
	db.AddReads(keys[0].Value, reads)
	count, err = db.DeleteReaderReads(keys[0].AccountIdentifier, keys[0].Name, now+100, now+500)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(2), count)
		res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
		assert.Equal(t, 5, len(res))
	}
	res, _ := db.GetReads(keys[1].AccountIdentifier, keys[1].Name, now, now+1000)
	assert.Equal(t, len(reads), len(res))
}

func TestDeleteKeyReads(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupReadsTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	count, err := db.DeleteKeyReads(keys[0].Value)
	if err != nil {
		t.Fatalf("error deleting non existant reads: %v", err)
	}
	if count != 0 {
		t.Fatalf("count expected to be %v, deleted %v", 0, count)
	}
	db.AddReads(keys[1].Value, reads)
	db.AddReads(keys[0].Value, reads)
	count, err = db.DeleteKeyReads(keys[0].Value)
	if err != nil {
		t.Fatalf("error deleting non existant reads: %v", err)
	}
	if count != int64(len(reads)) {
		t.Fatalf("count expected to be %v, deleted %v", len(reads), count)
	}
	res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
	if len(res) != 0 {
		t.Fatalf("epected to find %v reads but found %v", 0, len(res))
	}
	res, _ = db.GetReads(keys[1].AccountIdentifier, keys[1].Name, now, now+1000)
	assert.Equal(t, len(reads), len(res))
}

func TestDeleteReaderReadsBefore(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupReadsTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	count, err := db.DeleteReaderReadsBefore(keys[0].AccountIdentifier, keys[0].Name, now+1000)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(0), count)
	}
	db.AddReads(keys[1].Value, reads)
	db.AddReads(keys[0].Value, reads)
	count, err = db.DeleteReaderReadsBefore(keys[0].AccountIdentifier, keys[0].Name, now+1000)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(len(reads)), count)
		res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
		assert.Equal(t, 0, len(res))
	}
	db.AddReads(keys[0].Value, reads)
	count, err = db.DeleteReaderReadsBefore(keys[0].AccountIdentifier, keys[0].Name, now+35)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(3), count)
		res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
		assert.Equal(t, 4, len(res))
	}
	db.AddReads(keys[0].Value, reads)
	count, err = db.DeleteReaderReadsBefore(keys[0].AccountIdentifier, keys[0].Name, now+500)
	if assert.NoError(t, err) {
		assert.Equal(t, int64(6), count)
		res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
		assert.Equal(t, 1, len(res))
	}
	res, _ := db.GetReads(keys[1].AccountIdentifier, keys[1].Name, now, now+1000)
	assert.Equal(t, len(reads), len(res))
}

func TestDeleteReaderReadsAfter(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupReadsTests()
	account1, _ := db.AddAccount(accounts[0])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	db.AddReads(keys[1].Value, reads)
	db.AddReads(keys[0].Value, reads)
	count, err := db.DeleteReaderReadsAfter(keys[0].AccountIdentifier, keys[0].Name, now+35)
	if assert.NoError(t, err) {
		res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
		assert.Equal(t, int64(len(reads)-len(res)), count)
		assert.NotEmpty(t, res)
		for _, r := range res {
			assert.True(t, r.Seconds < now+35)
		}
	}
	// the other reader keeps all of its reads
	res, _ := db.GetReads(keys[1].AccountIdentifier, keys[1].Name, now, now+1000)
	assert.Equal(t, len(reads), len(res))
}

func TestDeleteReaderReadsBetween(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	defer finalize(t)
	setupReadsTests()
	account1, _ := db.AddAccount(accounts[0])
	account2, _ := db.AddAccount(accounts[1])
	keys[0].AccountIdentifier = account1.Identifier
	keys[1].AccountIdentifier = account1.Identifier
	keys[2].AccountIdentifier = account2.Identifier
	keys[3].AccountIdentifier = account2.Identifier
	keys[4].AccountIdentifier = account1.Identifier
	db.AddKey(keys[0])
	db.AddKey(keys[1])
	count, err := db.DeleteReaderReadsBetween(keys[0].AccountIdentifier, keys[0].Name)
	if err != nil {
		t.Fatalf("error deleting non existant reads: %v", err)
	}
	if count != 0 {
		t.Fatalf("count expected to be %v, deleted %v", 0, count)
	}
	db.AddReads(keys[0].Value, reads)
	db.AddReads(keys[1].Value, reads)
	count, err = db.DeleteReaderReadsBetween(keys[0].AccountIdentifier, keys[0].Name)
	if err != nil {
		t.Fatalf("error deleting non existant reads: %v", err)
	}
	if count != int64(len(reads)) {
		t.Fatalf("count expected to be %v, deleted %v", 0, count)
	}
	res, _ := db.GetReads(keys[0].AccountIdentifier, keys[0].Name, now, now+1000)
	if len(res) != 0 {
		t.Fatalf("epected to find %v reads but found %v", 0, len(res))
	}
	res, _ = db.GetReads(keys[1].AccountIdentifier, keys[1].Name, now, now+1000)
	if len(res) != len(reads) {
		t.Fatalf("epected to find %v reads but found %v", 0, len(res))
	}
}

func TestBadDatabaseRead(t *testing.T) {
	db := badTestSetup(t)
	_, err := db.GetReads(0, "", 0, 0)
	if err == nil {
		t.Fatal("Expected error on get reads.")
	}
	_, err = db.AddReads("", make([]types.Read, 0))
	if err == nil {
		t.Fatal("Expected error on add reads.")
	}
	_, err = db.DeleteReaderReads(0, "", 0, 0)
	if err == nil {
		t.Fatal("Expected error on delete reads.")
	}
	_, err = db.DeleteKeyReads("")
	if err == nil {
		t.Fatal("Expected error on delete key reads.")
	}
	_, err = db.DeleteReaderReadsBetween(0, "")
	if err == nil {
		t.Fatal("Expected error on delete reader reads.")
	}
}

func TestNoDatabaseRead(t *testing.T) {
	db := Postgres{}
	_, err := db.GetReads(0, "", 0, 0)
	if err == nil {
		t.Fatal("Expected error on get reads.")
	}
	_, err = db.AddReads("", make([]types.Read, 0))
	if err == nil {
		t.Fatal("Expected error on add reads.")
	}
	_, err = db.DeleteReaderReads(0, "", 0, 0)
	if err == nil {
		t.Fatal("Expected error on delete reads.")
	}
	_, err = db.DeleteKeyReads("")
	if err == nil {
		t.Fatal("Expected error on delete key reads.")
	}
	_, err = db.DeleteReaderReadsBetween(0, "")
	if err == nil {
		t.Fatal("Expected error on delete reader reads.")
	}
}

// Before, reads that couldn't be saved kept their connection, and enough of them stopped everything.
func TestAddReadsGivesItsConnectionBack(t *testing.T) {
	db, finalize, err := setupTests(t)
	if err != nil {
		t.Fatalf("Error setting up test. %v", err)
	}
	defer finalize(t)
	setupNotificationTests()
	account, err := db.AddAccount(accounts[0])
	if err != nil {
		t.Fatalf("Error adding account: %v", err)
	}
	if _, err := db.AddKey(types.Key{AccountIdentifier: account.Identifier, Value: "leak-key", Type: "write", Name: "Finish"}); err != nil {
		t.Fatalf("Error adding key: %v", err)
	}
	tooLong := []types.Read{{Identifier: "100", IdentType: "chip", Type: "reader", RSSI: "-50.123456789"}}
	if _, err := db.AddReads("leak-key", tooLong); err == nil {
		t.Error("Expected an error adding a read that doesn't fit.")
	}
	if taken := db.db.Stat().AcquiredConns(); taken != 0 {
		// so clearing up after the test doesn't wait for it
		db.db.Reset()
		t.Errorf("Expected every connection back, %v still taken.", taken)
	}
}
