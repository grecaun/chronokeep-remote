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

package mysql

import (
	"chronokeep/remote/database"
	"chronokeep/remote/util"
	"context"
	"strconv"

	"errors"
	"fmt"
	"time"

	"database/sql"

	"github.com/go-playground/validator/v10"
	_ "github.com/go-sql-driver/mysql"
	log "github.com/sirupsen/logrus"
)

type MySQL struct {
	db       *sql.DB
	config   *util.Config
	validate *validator.Validate
}

// GetDatabase Used to get a database with given configuration information.
func (m *MySQL) GetDatabase(inCfg *util.Config) (*sql.DB, error) {
	if m.db != nil {
		return m.db, nil
	}
	if inCfg == nil {
		return nil, fmt.Errorf("no valid config supplied")
	}

	m.config = inCfg
	conString := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true",
		m.config.DBUser,
		m.config.DBPassword,
		m.config.DBHost,
		m.config.DBPort,
		m.config.DBName,
	)

	dbCon, err := sql.Open(m.config.DBDriver, conString)
	if err != nil {
		return nil, fmt.Errorf("unable to open database connection: %v", err)
	}
	dbCon.SetMaxIdleConns(database.MaxIdleConnections)
	dbCon.SetMaxOpenConns(database.MaxOpenConnections)
	dbCon.SetConnMaxLifetime(database.MaxConnectionLifetime)

	m.db = dbCon
	return m.db, nil
}

// GetDB Used as a general way to get a database.
func (m *MySQL) GetDB() (*sql.DB, error) {
	if m.db != nil {
		return m.db, nil
	}
	if m.config != nil {
		return m.GetDatabase(m.config)
	}
	return nil, errors.New("config file not established")
}

// Setup Automatically creates and updates tables for all of our information.
func (m *MySQL) Setup(config *util.Config) error {
	if config == nil {
		return fmt.Errorf("no valid config supplied")
	}
	// Set up Validator
	m.validate = validator.New()
	log.Info("Setting up database.")
	// Connect to DB with database name.
	_, err := m.GetDatabase(config)
	if err != nil {
		return fmt.Errorf("error connecting to database; %v", err)
	}

	dbVersion := m.checkVersion()

	if dbVersion < 1 {
		return m.createTables()
	} else if dbVersion < database.CurrentVersion {
		log.Info(fmt.Sprintf("Updating database from verison %v to %v", dbVersion, database.CurrentVersion))
		return m.updateTables(dbVersion, database.CurrentVersion)
	}

	return nil
}

func (m *MySQL) dropTables() error {
	db, err := m.GetDB()
	if err != nil {
		return fmt.Errorf("error connecting to database to drop tables: %v", err)
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.ExecContext(
		ctx,
		"DROP TABLE heartbeat, notification, a_read, api_key, settings, account;",
	)
	if err != nil {
		return fmt.Errorf("error dropping tables: %v", err)
	}
	return nil
}

func (m *MySQL) SetSetting(name, value string) error {
	db, err := m.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.ExecContext(
		ctx,
		"INSERT INTO settings(name, value) VALUES (?, ?) ON DUPLICATE KEY UPDATE value=VALUES(value);",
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

func (m *MySQL) createTables() error {
	log.Info("Creating database tables.")
	queries := []myQuery{
		// SETTINGS TABLE
		{
			name: "SettingsTable",
			query: "CREATE TABLE IF NOT EXISTS settings(" +
				"name VARCHAR(200) NOT NULL, " +
				"value VARCHAR(200) NOT NULL, " +
				"UNIQUE (name)" +
				");",
		},
		// ACCOUNT TABLE
		{
			name: "AccountTable",
			query: "CREATE TABLE IF NOT EXISTS account(" +
				"account_id BIGINT NOT NULL AUTO_INCREMENT, " +
				"account_name VARCHAR(100) NOT NULL, " +
				"account_email VARCHAR(100) NOT NULL, " +
				"account_password VARCHAR(300) NOT NULL, " +
				"account_type VARCHAR(20) NOT NULL, " +
				"account_wrong_pass INT NOT NULL DEFAULT 0, " +
				"account_locked BOOL DEFAULT FALSE, " +
				"account_token VARCHAR(1000) NOT NULL DEFAULT '', " +
				"account_refresh_token VARCHAR(1000) NOT NULL DEFAULT '', " +
				"account_locked_until BIGINT NOT NULL DEFAULT 0, " +
				"account_lockouts INT NOT NULL DEFAULT 0, " +
				"account_auth_id BIGINT DEFAULT NULL, " +
				"account_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"account_updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP," +
				"account_deleted BOOL DEFAULT FALSE, " +
				"UNIQUE(account_email), " +
				"UNIQUE(account_auth_id), " +
				"PRIMARY KEY (account_id)" +
				");",
		},
		// KEY TABLE
		{
			name: "KeyTable",
			query: "CREATE TABLE IF NOT EXISTS api_key(" +
				"account_id BIGINT NOT NULL, " +
				"key_name VARCHAR(100) NOT NULL," +
				"key_value VARCHAR(100) NOT NULL, " +
				"key_type VARCHAR(20) NOT NULL, " +
				"valid_until DATETIME DEFAULT NULL, " +
				"key_deleted BOOL DEFAULT FALSE, " +
				"key_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"key_updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, " +
				"UNIQUE(key_value), " +
				"UNIQUE(account_id, key_name)," +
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
				"notification_id BIGINT NOT NULL AUTO_INCREMENT, " +
				"key_value VARCHAR(100) NOT NULL, " +
				"notification_type VARCHAR(100) NOT NULL, " +
				"notification_when BIGINT NOT NULL, " +
				"notification_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, " +
				"UNIQUE(key_value, notification_when), " +
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value), " +
				"PRIMARY KEY (notification_id)" +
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
				"heartbeat_temperature DOUBLE DEFAULT NULL, " +
				"heartbeat_stopping VARCHAR(20) NOT NULL DEFAULT '', " +
				"heartbeat_current_ma INT DEFAULT NULL, " +
				"heartbeat_battery_percent INT DEFAULT NULL, " +
				"heartbeat_received BIGINT NOT NULL DEFAULT 0, " +
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value), " +
				"PRIMARY KEY (key_value)" +
				");",
		},
	}

	if m.db == nil {
		return fmt.Errorf("database not setup")
	}

	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("unable to begin transaction: %v", err)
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

	m.SetSetting("version", strconv.Itoa(database.CurrentVersion))

	return nil
}

func (m *MySQL) checkVersion() int {
	log.Info("Checking database version.")
	if m.db == nil {
		return -1
	}
	res, err := m.db.Query("SELECT * FROM settings WHERE name='version';")
	if err != nil {
		return -1
	}
	if res.Next() {
		var name string
		var version int
		err = res.Scan(&name, &version)
		if err != nil {
			return -1
		}
		return version
	}
	return -1
}

func (m *MySQL) updateTables(oldVersion, newVersion int) error {
	if m.db == nil {
		return fmt.Errorf("database not set up")
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	// Update from version 1 to 2
	if oldVersion < 2 && newVersion >= 2 {
		log.Debug("Updating to database version 2.")
		_, err := tx.ExecContext(
			ctx,
			"CREATE TABLE IF NOT EXISTS notification("+
				"notification_id BIGINT NOT NULL AUTO_INCREMENT, "+
				"key_value VARCHAR(100) NOT NULL, "+
				"notification_type VARCHAR(100) NOT NULL, "+
				"notification_when BIGINT NOT NULL, "+
				"notification_created_at DATETIME DEFAULT CURRENT_TIMESTAMP, "+
				"UNIQUE(key_value, notification_when), "+
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value), "+
				"PRIMARY KEY (notification_id)"+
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
	// Reader names already ignore case here: the utf8mb4 *_ci collations make
	// UNIQUE(account_id, key_name) case-insensitive, so there is nothing to change.
	// Update from version 4 to 5
	if oldVersion < 5 && newVersion >= 5 {
		log.Debug("Updating to database version 5.")
		_, err := tx.ExecContext(
			ctx,
			"ALTER TABLE heartbeat ADD COLUMN heartbeat_temperature DOUBLE DEFAULT NULL;",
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
			"ALTER TABLE account ADD COLUMN account_locked_until BIGINT NOT NULL DEFAULT 0;",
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
			"CREATE UNIQUE INDEX account_auth_id_unique ON account(account_auth_id);",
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
		"UPDATE settings SET value=? WHERE name='version';",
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

func (m *MySQL) updateDB(newdb *sql.DB) {
	m.db = newdb
}

func (m *MySQL) Close() {
	m.db.Close()
}
