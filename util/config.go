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

package util

import (
	"os"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// GetConfig returns a config struct filled with values stored in local environment variables
func GetConfig() (*Config, error) {
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		return nil, errors.New("DB_NAME not found in environment")
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		return nil, errors.New("DB_HOST not found in environment")
	}

	dbPort, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil || dbPort < 0 {
		return nil, errors.New("DB_PORT not found in environment")
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		return nil, errors.New("DB_USER not found in environment")
	}

	dbPassword := os.Getenv("DB_PASSWORD")

	dbDriver := os.Getenv("DB_CONNECTOR")
	if dbDriver == "" {
		dbDriver = "mysql"
	}

	recordInterval, err := strconv.Atoi(os.Getenv("RECORD_INTERVAL"))
	if err != nil || recordInterval < 60 {
		recordInterval = 300
	}

	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil || port < 200 {
		port = 8181
	}

	development := os.Getenv("VERSION") != "production"

	autotls := os.Getenv("AUTOTLS") == "enabled"

	// The accounts API's internal address. Logging in happens there, and every account token is checked there.
	accounts_url := os.Getenv("ACCOUNTS_URL")
	if accounts_url == "" {
		return nil, errors.New("ACCOUNTS_URL not set")
	}

	// Sent with every call to the accounts API. It has to match the accounts API's INTERNAL_KEY.
	internal_key := os.Getenv("INTERNAL_KEY")
	if internal_key == "" || len(internal_key) < 20 {
		return nil, errors.New("INTERNAL_KEY not set or under 20 characters")
	}

	domain := os.Getenv("DOMAIN")

	// IPs or CIDRs, separated by commas, that are never banned for probing (see handlers.ProbeBanner)
	var banAllowlist []string
	for _, entry := range strings.Split(os.Getenv("BAN_ALLOWLIST"), ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			banAllowlist = append(banAllowlist, entry)
		}
	}

	return &Config{
		DBName:         dbName,
		DBHost:         dbHost,
		DBPort:         dbPort,
		DBUser:         dbUser,
		DBPassword:     dbPassword,
		DBDriver:       dbDriver,
		RecordInterval: recordInterval,
		Port:           port,
		Development:    development,
		AutoTLS:        autotls,
		AccountsURL:    accounts_url,
		InternalKey:    internal_key,
		Domain:         domain,
		BanAllowlist:   banAllowlist,
	}, nil
}

// Config is the struct that holds all of the config values for connecting to a database
type Config struct {
	DBName         string
	DBHost         string
	DBPort         int
	DBUser         string
	DBPassword     string
	DBDriver       string
	RecordInterval int
	Port           int
	Development    bool
	AutoTLS        bool
	AccountsURL    string
	InternalKey    string
	Domain         string
	BanAllowlist   []string
}
