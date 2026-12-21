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
	"chronokeep/remote/database"
	"chronokeep/remote/util"
	"context"
	"strconv"

	"errors"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	log "github.com/sirupsen/logrus"
)

type Postgres struct {
	db       *pgxpool.Pool
	config   *util.Config
	validate *validator.Validate
}

// GetDatabase Used to get a database with given configuration information.
func (p *Postgres) GetDatabase(inCfg *util.Config) (*pgxpool.Pool, error) {
	if p.db != nil {
		return p.db, nil
	}
	if inCfg == nil {
		return nil, fmt.Errorf("no valid config supplied")
	}

	p.config = inCfg
	conString := fmt.Sprintf(
		"%s://%s:%s@%s:%d/%s",
		p.config.DBDriver,
		p.config.DBUser,
		p.config.DBPassword,
		p.config.DBHost,
		p.config.DBPort,
		p.config.DBName,
	)

	if !inCfg.Development {
		conString = conString + "?sslmode=require"
	}

	dbCon, err := pgxpool.New(context.Background(), conString)
	if err != nil {
		return nil, fmt.Errorf("unable to open database connection: %v", err)
	}

	// pgxpool.New does not verify the connection
	// therefor a ping is necessary to ensure validity
	err = dbCon.Ping(context.Background())
	if err != nil {
		return nil, fmt.Errorf("unable to open database connection: %v", err)
	}

	p.db = dbCon
	return p.db, nil
}

// GetDB Used as a general way to get a database.
func (p *Postgres) GetDB() (*pgxpool.Pool, error) {
	if p.db != nil {
		return p.db, nil
	}
	if p.config != nil {
		return p.GetDatabase(p.config)
	}
	return nil, errors.New("config file not established")
}

// Setup Automatically creates and updates tables for all of our information.
func (p *Postgres) Setup(config *util.Config) error {
	if config == nil {
		return fmt.Errorf("no valid config supplied")
	}
	// Set up Validator
	p.validate = validator.New()
	log.Info("Setting up database.")
	// Connect to DB with database name.
	_, err := p.GetDatabase(config)
	if err != nil {
		return fmt.Errorf("error connecting to database; %v", err)
	}

	dbVersion := p.checkVersion()

	if dbVersion < 1 {
		return p.createTables()
	} else if dbVersion < database.CurrentVersion {
		log.Info(fmt.Sprintf("Updating database from verison %v to %v", dbVersion, database.CurrentVersion))
		return p.updateTables(dbVersion, database.CurrentVersion)
	}

	return nil
}

func (p *Postgres) dropTables() error {
	db, err := p.GetDB()
	if err != nil {
		return fmt.Errorf("error connecting to database to drop tables: %v", err)
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.Exec(
		ctx,
		"DROP TABLE heartbeat, notification, read, api_key, settings, account;",
	)
	if err != nil {
		return fmt.Errorf("error dropping tables: %v", err)
	}
	return nil
}

func (p *Postgres) SetSetting(name, value string) error {
	db, err := p.GetDB()
	if err != nil {
		return err
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	_, err = db.Exec(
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

func (p *Postgres) createTables() error {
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
				"account_id BIGSERIAL NOT NULL, " +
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
				"account_created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP, " +
				"account_updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP," +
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
				"valid_until TIMESTAMPTZ DEFAULT NULL, " +
				"key_deleted BOOL DEFAULT FALSE, " +
				"key_created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP, " +
				"key_updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP, " +
				"UNIQUE(key_value), " +
				"UNIQUE(account_id, key_name)," +
				"FOREIGN KEY (account_id) REFERENCES account(account_id)" +
				");",
		},
		// READ TABLE
		{
			name: "ReadTable",
			query: "CREATE TABLE IF NOT EXISTS read(" +
				"key_value VARCHAR(100) NOT NULL, " +
				"identifier VARCHAR(100) NOT NULL, " +
				"seconds BIGINT NOT NULL DEFAULT 0, " +
				"milliseconds INT NOT NULL DEFAULT 0, " +
				"ident_type VARCHAR(25) NOT NULL DEFAULT 'chip', " +
				"type VARCHAR(25) NOT NULL DEFAULT '', " +
				"antenna INT NOT NULL DEFAULT 0, " +
				"reader VARCHAR(50) NOT NULL DEFAULT '', " +
				"rssi VARCHAR(10) NOT NULL DEFAULT '', " +
				"read_created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP, " +
				"UNIQUE(key_value, identifier, seconds, milliseconds, ident_type), " +
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value)" +
				");",
		},
		// NOTIFICATIONS TABLE
		{
			name: "NotificationsTable",
			query: "CREATE TABLE IF NOT EXISTS notification(" +
				"notification_id BIGSERIAL NOT NULL, " +
				"key_value VARCHAR(100) NOT NULL, " +
				"notification_type VARCHAR(100) NOT NULL, " +
				"notification_when BIGINT NOT NULL, " +
				"notification_created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP, " +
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
				"heartbeat_temperature DOUBLE PRECISION DEFAULT NULL, " +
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
		// UPDATE KEY FUNC
		{
			name: "UpdateKeyFunc",
			query: "CREATE OR REPLACE FUNCTION key_timestamp_column() " +
				"RETURNS TRIGGER AS $$ " +
				"BEGIN " +
				"NEW.key_updated_at = now();" +
				"RETURN NEW;" +
				"END;" +
				"$$ language 'plpgsql';",
		},
		// TRIGGERS FOR UPDATING UPDATED_AT timestamps
		{
			name:  "KeyTableTrigger",
			query: "CREATE TRIGGER update_key_timestamp BEFORE UPDATE ON api_key FOR EACH ROW EXECUTE PROCEDURE key_timestamp_column();",
		},
	}

	if p.db == nil {
		return fmt.Errorf("database not setup")
	}

	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()

	for _, single := range queries {
		log.Info(fmt.Sprintf("Executing query for: %s", single.name))
		_, err := p.db.Exec(ctx, single.query)
		if err != nil {
			return fmt.Errorf("error executing %s query: %v", single.name, err)
		}
	}

	p.SetSetting("version", strconv.Itoa(database.CurrentVersion))

	return nil
}

func (p *Postgres) checkVersion() int {
	log.Info("Checking database version.")
	if p.db == nil {
		return -1
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	var name string
	var version string
	err := p.db.QueryRow(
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

func (p *Postgres) updateTables(oldVersion, newVersion int) error {
	if p.db == nil {
		return fmt.Errorf("database not set up")
	}
	ctx, cancelfunc := context.WithTimeout(context.Background(), time.Second*5)
	defer cancelfunc()
	tx, err := p.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("unable to start transaction: %v", err)
	}
	// Update from version 1 to 2
	if oldVersion < 2 && newVersion >= 2 {
		log.Debug("Updating to database version 2.")
		_, err := tx.Exec(
			ctx,
			"CREATE TABLE IF NOT EXISTS notification("+
				"notification_id BIGSERIAL NOT NULL, "+
				"key_value VARCHAR(100) NOT NULL, "+
				"notification_type VARCHAR(100) NOT NULL, "+
				"notification_when BIGINT NOT NULL, "+
				"notification_created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP, "+
				"UNIQUE(key_value, notification_when), "+
				"FOREIGN KEY (key_value) REFERENCES api_key(key_value), "+
				"PRIMARY KEY (notification_id)"+
				");",
		)
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("error updating from verison %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 2 to 3
	if oldVersion < 3 && newVersion >= 3 {
		log.Debug("Updating to database version 3.")
		_, err := tx.Exec(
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
			tx.Rollback(ctx)
			return fmt.Errorf("error updating from verison %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 3 to 4
	if oldVersion < 4 && newVersion >= 4 {
		log.Debug("Updating to database version 4.")
		// Fails if an account already has two keys whose names differ only by case.
		_, err := tx.Exec(
			ctx,
			"CREATE UNIQUE INDEX IF NOT EXISTS api_key_account_name_nocase ON api_key(account_id, LOWER(key_name));",
		)
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("error updating from verison %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 4 to 5
	if oldVersion < 5 && newVersion >= 5 {
		log.Debug("Updating to database version 5.")
		_, err := tx.Exec(
			ctx,
			"ALTER TABLE heartbeat ADD COLUMN heartbeat_temperature DOUBLE PRECISION DEFAULT NULL;",
		)
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	// Update from version 5 to 6
	if oldVersion < 6 && newVersion >= 6 {
		log.Debug("Updating to database version 6.")
		_, err := tx.Exec(
			ctx,
			"ALTER TABLE heartbeat ADD COLUMN heartbeat_stopping VARCHAR(20) NOT NULL DEFAULT '';",
		)
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
		}
	}
	if oldVersion < 7 && newVersion >= 7 {
		log.Debug("Updating to database version 7.")
		for _, query := range []string{
			"ALTER TABLE account ADD COLUMN account_locked_until BIGINT NOT NULL DEFAULT 0;",
			"ALTER TABLE account ADD COLUMN account_lockouts INT NOT NULL DEFAULT 0;",
		} {
			_, err := tx.Exec(
				ctx,
				query,
			)
			if err != nil {
				tx.Rollback(ctx)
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
			_, err := tx.Exec(
				ctx,
				query,
			)
			if err != nil {
				tx.Rollback(ctx)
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
			_, err := tx.Exec(
				ctx,
				query,
			)
			if err != nil {
				tx.Rollback(ctx)
				return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
			}
		}
	}
	_, err = tx.Exec(
		ctx,
		"UPDATE settings SET value=$1 WHERE name='version';",
		strconv.Itoa(newVersion),
	)
	if err != nil {
		tx.Rollback(ctx)
		return fmt.Errorf("error updating from version %d to %d: %v", oldVersion, newVersion, err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		tx.Rollback(ctx)
		return fmt.Errorf("error committing transaction: %v", err)
	}
	return nil
}

func (p *Postgres) updateDB(newdb *pgxpool.Pool) {
	p.db = newdb
}

func (p *Postgres) Close() {
	p.db.Close()
}
