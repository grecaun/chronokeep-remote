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

package types

import (
	"errors"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
)

var (
	timeFormats = [...]string{
		"2006/01/02",
		"2006/1/2",
		"01/02/2006",
		"1/2/2006",
		"2006-01-02",
		"2006-1-2",
		"01-02-2006",
		"1-2-2006",
	}
	dateTimeFormats = [...]string{
		"2006/01/02 15:04:05",
		"2006-01-02 15:04:05",
	}
)

// Key outline for data stored about an PI key
// Account should be a unique value for the account that owns the Key.
// Types are: read (readonly), write (read, write), delete (read, delete; can't write reads).
// "default" is accepted on input and stored as read.
// Allowed hosts are the hosts the calls are allowed to come from. Default of empty string is all hosts.
type Key struct {
	AccountIdentifier int64      `json:"account_id"`
	Name              string     `json:"name" validate:"required"`
	Value             string     `json:"value"`
	Type              string     `json:"type" validate:"required"`
	ValidUntil        *time.Time `json:"valid_until"`
}

type RequestKey struct {
	Name       string `json:"name" validate:"required"`
	Value      string `json:"value"`
	Type       string `json:"type" validate:"required"`
	ValidUntil string `json:"valid_until"`
}

func (k *Key) Equal(other *Key) bool {
	return k.AccountIdentifier == other.AccountIdentifier &&
		k.Name == other.Name &&
		k.Value == other.Value &&
		k.Type == other.Type &&
		// This next expression is TRUE if both are nil or both are not nil and they are equal.
		((k.ValidUntil != nil && other.ValidUntil != nil && k.ValidUntil.Equal(*other.ValidUntil)) || (k.ValidUntil == nil && other.ValidUntil == nil))
}

// Validate Ensures valid data in the structure.
func (k *Key) Validate(validate *validator.Validate) error {
	valid := false
	switch k.Type {
	case "default":
		k.Type = "read"
		valid = true
	case "read":
		valid = true
	case "write":
		valid = true
	case "delete":
		valid = true
	}
	if !valid {
		return errors.New("invalid key type specified")
	}
	// TODO: validation on the allowed hosts
	return validate.Struct(k)
}

// Validate Ensures valid data in the structure. A "default" type is changed to "read".
func (k *RequestKey) Validate(validate *validator.Validate) error {
	valid := false
	switch k.Type {
	case "default":
		k.Type = "read"
		valid = true
	case "read":
		valid = true
	case "write":
		valid = true
	case "delete":
		valid = true
	}
	if !valid {
		return errors.New("invalid key type specified")
	}
	// TODO: validation on the allowed hosts
	return validate.Struct(k)
}

// Expired Reports whether the key has expired.
func (k Key) Expired() bool {
	if k.ValidUntil == nil {
		return false
	}
	return k.ValidUntil.Before(time.Now())
}

// ToKey Returns a Key struct with proper information.
func (k RequestKey) ToKey() Key {
	out := Key{
		Name:  strings.TrimSpace(k.Name),
		Value: k.Value,
		Type:  k.Type,
	}
	if out.Type == "default" {
		out.Type = "read"
	}
	out.ValidUntil = k.GetValidUntil()
	return out
}

// HasInvalidDate Reports whether ValidUntil was given but isn't a date we can read. The key would never expire.
func (k RequestKey) HasInvalidDate() bool {
	return len(strings.TrimSpace(k.ValidUntil)) > 0 && k.GetValidUntil() == nil
}

// GetValidUntil Returns a *time.Time value if the Request key has a valid time, or it returns nil.
func (k RequestKey) GetValidUntil() *time.Time {
	text := strings.TrimSpace(k.ValidUntil)
	valid, err := time.Parse(time.RFC3339, text)
	if err == nil {
		return &valid
	}
	for _, val := range dateTimeFormats {
		valid, err = time.ParseInLocation(val, text, time.Local)
		if err == nil {
			return &valid
		}
	}
	// a date without a time is good until the end of that day
	for _, val := range timeFormats {
		valid, err = time.ParseInLocation(val, text, time.Local)
		if err == nil {
			valid = valid.Add(time.Hour * 23).Add(time.Minute * 59).Add(time.Second * 59)
			return &valid
		}
	}
	return nil
}

