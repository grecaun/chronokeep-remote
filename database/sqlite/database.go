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

package sqlite

import (
	"chronokeep/remote/database"
	"chronokeep/remote/util"

	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	_ "github.com/mattn/go-sqlite3"
	log "github.com/sirupsen/logrus"
)

type SQLite struct {
	db       *sql.DB
	config   *util.Config
	validate *validator.Validate
}

// GetDatabase Used to get a database with given configuration information.
func (s *SQLite) GetDatabase(inCfg *util.Config) (*sql.DB, error) {
	if s.db != nil {
		return s.db, nil
	}
	if inCfg == nil {
		return nil, fmt.Errorf("no valid config supplied")
	}
	if inCfg.DBName == "" {
		return nil, fmt.Errorf("no database name supplied")
	}

	s.config = inCfg

	dbCon, err := sql.Open("sqlite3", inCfg.DBName+"?parseTime=true")
	if err != nil {
		return nil, fmt.Errorf("unable to open database connection: %v", err)
	}

	s.db = dbCon
	return s.db, nil
}

// GetDB Used as a general way to get a database.
func (s *SQLite) GetDB() (*sql.DB, error) {
	if s.db != nil {
		return s.db, nil
	}
	if s.config != nil {
		return s.GetDatabase(s.config)
	}
	return nil, errors.New("config file not established")
}

// Setup Automatically creates and updates tables for all of our information.
func (s *SQLite) Setup(config *util.Config) error {
	if config == nil {
		return fmt.Errorf("no valid config supplied")
	}
	// Set up Validator.
	s.validate = validator.New()
	log.Info("Setting up database.")
	// Connect to DB with database name.
	_, err := s.GetDatabase(config)
	if err != nil {
		return fmt.Errorf("error connecting to database: %v", err)
	}

	// Check our database version.
	dbVersion := s.checkVersion()

	// Error checking version, most likely means tables are not created.
	if dbVersion < 1 {
		err = s.createTables()
		if err != nil {
			return err
		}
		// Otherwise check if our database is out of date and update if necessary.
	} else if dbVersion < database.CurrentVersion {
		log.Info(fmt.Sprintf("Updating database from version %v to %v", dbVersion, database.CurrentVersion))
		err = s.updateTables(dbVersion, database.CurrentVersion)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *SQLite) dropTables() error {
	db, err := s.GetDatabase(s.config)
	if err != nil {
		return fmt.Errorf("error connecting to database to drop tables: %v", err)
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.ExecContext(
		ctx,
		"DROP TABLE heartbeat; DROP TABLE notification; DROP TABLE a_read; DROP TABLE api_key; DROP TABLE account; DROP TABLE settings;",
	)
	if err != nil {
		return fmt.Errorf("error dropping tables: %v", err)
	}
	return nil
}

func (s *SQLite) SetSetting(name, value string) error {
	db, err := s.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.ExecContext(
		ctx,
		"INSERT INTO settings(name, value) VALUES ($1, $2) ON CONFLICT (name) DO UPDATE SET value=$2;",
		name,
		value,
	)
	if err != nil {
		return fmt.Errorf("error setting settings value: %v", err)
	}
	return nil
}

type myQuery struct {
	name  string
	query string
}

func (s *SQLite) createTables() error {
	log.Info("Creating database tables.")
	queries := []myQuery{
		// SETTINGS TABLE
		{
			name: "SettingsTable",
			query: "CREATE TABLE IF NOT EXISTS settings(" +
				"name VARCHAR(200) NOT NULL, " +
				"value VARCHAR(200) NOT NULL, " +
				"UNIQUE (name));",
		},
		// ACCOUNT TABLE
		{
			name: "AccountTable",
			query: "CREATE TABLE IF NOT EXISTS account(" +
				"account_id INTEGER PRIMARY KEY AUTOINCREMENT, " +
				"account_name VARCHAR(100) NOT NULL, " +
				"account_email VARCHAR(100) NOT NULL, " +
				"account_password VARCHAR(300) NOT NULL, " +
				"account_type VARCHAR(20) NOT NULL, " +
				"account_wrong_pass INT NOT NULL DEFAULT 0, " +
				"account_locked BOOL DEFAULT FALSE, " +
				"account_token VARCHAR(1000) NOT NULL DEFAULT '', " +
				"account_refresh_token VARCHAR(1000) NOT NULL DEFAULT '', " +
				"account_locked_until INTEGER NOT NULL DEFAULT 0, " +
				"account_lockouts INT NOT NULL DEFAULT 0, " +
				"account_auth_id BIGINT DEFAULT NULL, " +
				"account_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"account_updated_at DATETIME DEFAULT CURRENT_TIMESTAMP," +
				"account_deleted BOOL DEFAULT FALSE, " +
				"UNIQUE(account_email), " +
				"UNIQUE(account_auth_id)" +
				");",
		},
		// KEY TABLE
		{
			name: "KeyTable",
			query: "CREATE TABLE IF NOT EXISTS api_key(" +
				"account_id INTEGER NOT NULL, " +
				"key_name VARCHAR(100) NOT NULL," +
				"key_value VARCHAR(100) NOT NULL, " +
				"key_type VARCHAR(20) NOT NULL, " +
				"valid_until DATETIME DEFAULT NULL, " +
				"key_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"key_updated_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"key_deleted BOOL DEFAULT FALSE, " +
				"UNIQUE(key_value), " +
				"UNIQUE(account_id, key_name), " +
				"FOREIGN KEY (account_id) REFERENCES account(account_id)" +
				");",
		},
		// READ TABLE
		{
			name: "ReadTable",
			query: "CREATE TABLE IF NOT EXISTS a_read(" +
				"key_value VARCHAR(100) NOT NULL, " +
				"identifier VARCHAR(100) NOT NULL, " +
				"seconds BIGINT NOT NULL DEFAULT 0, " +
				"milliseconds INT NOT NULL DEFAULT 0, " +
				"ident_type VARCHAR(25) NOT NULL DEFAULT 'chip', " +
				"type VARCHAR(25) NOT NULL DEFAULT '', " +
				"antenna INT NOT NULL DEFAULT 0, " +
				"reader VARCHAR(50) NOT NULL DEFAULT '', " +
				"rssi VARCHAR(10) NOT NULL DEFAULT '', " +
				"read_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"UNIQUE(key_value, identifier, seconds, milliseconds, ident_type), " +
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value)" +
				");",
		},
		// NOTIFICATIONS TABLE
		{
			name: "NotificationsTable",
			query: "CREATE TABLE IF NOT EXISTS notification(" +
				"notification_id INTEGER PRIMARY KEY AUTOINCREMENT, " +
				"key_value VARCHAR(100) NOT NULL, " +
				"notification_type VARCHAR(100) NOT NULL, " +
				"notification_when BIGINT NOT NULL, " +
				"notification_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"UNIQUE(key_value, notification_when) ON CONFLICT IGNORE, " +
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value)" +
				");",
		},
		// HEARTBEAT TABLE
		{
			name: "HeartbeatTable",
			query: "CREATE TABLE IF NOT EXISTS heartbeat(" +
				"key_value VARCHAR(100) NOT NULL, " +
				"heartbeat_device VARCHAR(100) NOT NULL DEFAULT '', " +
				"heartbeat_location VARCHAR(100) NOT NULL DEFAULT '', " +
				"heartbeat_now BIGINT NOT NULL DEFAULT 0, " +
				"heartbeat_uptime BIGINT NOT NULL DEFAULT 0, " +
				"heartbeat_battery VARCHAR(50) NOT NULL DEFAULT '', " +
				"heartbeat_charging BOOL NOT NULL DEFAULT FALSE, " +
				"heartbeat_hash VARCHAR(100) NOT NULL DEFAULT '', " +
				"heartbeat_upload_errors BIGINT NOT NULL DEFAULT 0, " +
				"heartbeat_readers_connected INT NOT NULL DEFAULT 0, " +
				"heartbeat_readers_total INT NOT NULL DEFAULT 0, " +
				"heartbeat_reading BOOL NOT NULL DEFAULT FALSE, " +
				"heartbeat_chip_type VARCHAR(20) NOT NULL DEFAULT '', " +
				"heartbeat_temperature REAL DEFAULT NULL, " +
				"heartbeat_stopping VARCHAR(20) NOT NULL DEFAULT '', " +
				"heartbeat_current_ma INT DEFAULT NULL, " +
				"heartbeat_battery_percent INT DEFAULT NULL, " +
				"heartbeat_received BIGINT NOT NULL DEFAULT 0, " +
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value), " +
				"PRIMARY KEY (key_value)" +
				");",
		},
		// Reader (key) names are unique per account, ignoring case.
		{
			name:  "KeyNameNoCaseIndex",
			query: "CREATE UNIQUE INDEX IF NOT EXISTS api_key_account_name_nocase ON api_key(account_id, LOWER(key_name));",
		},
		// UPDATE ACCOUNT FUNC
		{
			name: "UpdateAccountFunc",
			query: "CREATE TRIGGER UpdateAccountTime UPDATE OF account_name, account_email, account_password, " +
				"account_type, account_wrong_pass, account_locked, account_deleted ON account " +
				"BEGIN" +
				"    UPDATE account SET account_updated_at=CURRENT_TIMESTAMP WHERE account_id=account_id;" +
				"END;",
		},
		// UPDATE KEY FUNC
		{
			name: "UpdateKeyFunc",
			query: "CREATE TRIGGER UpdateKeyTime UPDATE OF account_id, key_name, key_type, allowed_hosts, " +
				"valid_until, key_deleted ON api_key " +
				"BEGIN" +
				"    UPDATE api_key SET key_updated_at=CURRENT_TIMESTAMP WHERE key_value=key_value;" +
				"END;",
		},
	}

	if s.db == nil {
		return fmt.Errorf("database not setup")
	}

	// Get a context and cancel function to create our tables, defer the cancel until we're done.
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	for _, single := range queries {
		log.Info(fmt.Sprintf("Executing query for: %s", single.name))
		_, err := tx.ExecContext(ctx, single.query)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error executing %s query: %v", single.name, err)
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("unable to commit transaction: %v", err)
	}

	s.SetSetting("version", strconv.Itoa(database.CurrentVersion))

	return nil
}

func (s *SQLite) checkVersion() int {
	log.Info("Checking database version.")
	if s.db == nil {
		return -1
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var name string
	var version string
	err := s.db.QueryRowContext(
		ctx,
		"SELECT name, value FROM settings WHERE name='version';",
	).Scan(&name, &version)
	if err != nil {
		return -1
	}
	v, err := strconv.Atoi(version)
	if err != nil {
		return -1
	}
	return v
}

func (s *SQLite) updateTables(oldVersion, newVersion int) error {
	if s.db == nil {
		return fmt.Errorf("database not set up")
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	// Update from version 1 to 2
	if oldVersion < 2 && newVersion >= 2 {
		log.Debug("Updating to database version 2.")
		_, err := tx.ExecContext(
			ctx,
			"CREATE TABLE IF NOT EXISTS notification("+
				"notification_id INTEGER PRIMARY KEY AUTOINCREMENT, "+
				"key_value VARCHAR(100) NOT NULL, "+
				"notification_type VARCHAR(100) NOT NULL, "+
				"notification_when BIGINT NOT NULL, "+
				"notification_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, "+
				"UNIQUE(key_value, notification_when) ON CONFLICT IGNORE, "+
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value)"+
				");",
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error updating from verison %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 2 to 3
	if oldVersion < 3 && newVersion >= 3 {
		log.Debug("Updating to database version 3.")
		_, err := tx.ExecContext(
			ctx,
			"CREATE TABLE IF NOT EXISTS heartbeat("+
				"key_value VARCHAR(100) NOT NULL, "+
				"heartbeat_device VARCHAR(100) NOT NULL DEFAULT '', "+
				"heartbeat_location VARCHAR(100) NOT NULL DEFAULT '', "+
				"heartbeat_now BIGINT NOT NULL DEFAULT 0, "+
				"heartbeat_uptime BIGINT NOT NULL DEFAULT 0, "+
				"heartbeat_battery VARCHAR(50) NOT NULL DEFAULT '', "+
				"heartbeat_charging BOOL NOT NULL DEFAULT FALSE, "+
				"heartbeat_hash VARCHAR(100) NOT NULL DEFAULT '', "+
				"heartbeat_upload_errors BIGINT NOT NULL DEFAULT 0, "+
				"heartbeat_readers_connected INT NOT NULL DEFAULT 0, "+
				"heartbeat_readers_total INT NOT NULL DEFAULT 0, "+
				"heartbeat_reading BOOL NOT NULL DEFAULT FALSE, "+
				"heartbeat_chip_type VARCHAR(20) NOT NULL DEFAULT '', "+
				"heartbeat_received BIGINT NOT NULL DEFAULT 0, "+
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value), "+
				"PRIMARY KEY (key_value)"+
				");",
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error updating from verison %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 3 to 4
	if oldVersion < 4 && newVersion >= 4 {
		log.Debug("Updating to database version 4.")
		// Fails if an account already has two keys whose names differ only by case.
		_, err := tx.ExecContext(
			ctx,
			"CREATE UNIQUE INDEX IF NOT EXISTS api_key_account_name_nocase ON api_key(account_id, LOWER(key_name));",
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error updating from verison %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 4 to 5
	if oldVersion < 5 && newVersion >= 5 {
		log.Debug("Updating to database version 5.")
		_, err := tx.ExecContext(
			ctx,
			"ALTER TABLE heartbeat ADD COLUMN heartbeat_temperature REAL DEFAULT NULL;",
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 5 to 6
	if oldVersion < 6 && newVersion >= 6 {
		log.Debug("Updating to database version 6.")
		_, err := tx.ExecContext(
			ctx,
			"ALTER TABLE heartbeat ADD COLUMN heartbeat_stopping VARCHAR(20) NOT NULL DEFAULT '';",
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	if oldVersion < 7 && newVersion >= 7 {
		log.Debug("Updating to database version 7.")
		for _, query := range []string{
			"ALTER TABLE account ADD COLUMN account_locked_until INTEGER NOT NULL DEFAULT 0;",
			"ALTER TABLE account ADD COLUMN account_lockouts INT NOT NULL DEFAULT 0;",
		} {
			_, err := tx.ExecContext(
				ctx,
				query,
			)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
			}
		}
	}
	if oldVersion < 8 && newVersion >= 8 {
		log.Debug("Updating to database version 8.")
		// Logging in moved to the accounts API. Each account here is tied to its account there by id.
		for _, query := range []string{
			"ALTER TABLE account ADD COLUMN account_auth_id BIGINT DEFAULT NULL;",
			"CREATE UNIQUE INDEX IF NOT EXISTS account_auth_id_unique ON account(account_auth_id);",
		} {
			_, err := tx.ExecContext(
				ctx,
				query,
			)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
			}
		}
	}
	if oldVersion < 9 && newVersion >= 9 {
		log.Debug("Updating to database version 9.")
		// Portals with a current sensor send the current they draw and their battery percentage.
		for _, query := range []string{
			"ALTER TABLE heartbeat ADD COLUMN heartbeat_current_ma INT DEFAULT NULL;",
			"ALTER TABLE heartbeat ADD COLUMN heartbeat_battery_percent INT DEFAULT NULL;",
		} {
			_, err := tx.ExecContext(
				ctx,
				query,
			)
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
			}
		}
	}
	_, err = tx.ExecContext(
		ctx,
		"UPDATE settings SET value=$1 WHERE name='version';",
		strconv.Itoa(newVersion),
	)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

func (s *SQLite) updateDB(newdb *sql.DB) {
	s.db = newdb
}

// Close Closes database.
func (s *SQLite) Close() {
	s.db.Close()
}
