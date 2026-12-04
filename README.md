# Chronokeep Remote

An API for remote storage of chip reads from timed races. Chronokeep's readers upload the tags
they read to it, along with heartbeats and notifications such as low battery, so reads can be
collected from anywhere.

## API

Most requests are authorized with an API key, sent as `Authorization: Bearer <key>`.
Account management uses the token from `POST /account/login` instead.

| Group | Routes |
|---|---|
| Reads | `GET /reads`, `POST /reads/add`, `DELETE /reads/delete` |
| Readers | `GET /readers` |
| Heartbeats | `POST /heartbeat`, `GET /heartbeats` |
| Notifications | `POST /notifications/save`, `GET /notifications/get` |
| Accounts and keys | `/account/...`, `/key/...` |
| Health | `/health` |

### Heartbeats and notifications

Each reader's latest heartbeat is kept. As well as the time and reader, a heartbeat can carry:

- `temperature`: the device's temperature in °C (-100 to 200). A heartbeat without one clears the stored value.
- `stopping`: why the device is stopping (`shutdown`, `restart`, `update` or `quit`, up to 20 characters), sent
  with its last heartbeat. The next normal heartbeat clears it.

`GET /heartbeats` leaves either field out when there isn't one.

Notifications can be `SHUTTING_DOWN`, `RESTARTING`, `HIGH_TEMP`, `MAX_TEMP`, `BATTERY_LOW` or
`BATTERY_CRITICAL`. Any other type is rejected, including the old `UPS_` types. Notifications already saved
with those types are kept.

## Configuration

Settings come from environment variables.

| Variable | Required | Description |
|---|---|---|
| `DB_CONNECTOR` | | `mysql` (default) or `postgres`. |
| `DB_NAME` | Yes | Database name. |
| `DB_HOST` | Yes | Database host. |
| `DB_PORT` | Yes | Database port. |
| `DB_USER` | Yes | Database user. |
| `DB_PASSWORD` | | Database password. |
| `PORT` | | Port to listen on. Defaults to `8181`. |
| `VERSION` | | `production` for production. Anything else runs in development mode, which logs request and response bodies (with secrets hidden). |
| `AUTOTLS` | | `enabled` to serve HTTPS with a Let's Encrypt certificate. |
| `DOMAIN` | With `AUTOTLS` | The domain the certificate is for. |
| `SECRET_KEY` | Yes | Signs account tokens. At least 20 characters. |
| `REFRESH_KEY` | Yes | Signs refresh tokens. At least 20 characters. |
| `ADMIN_EMAIL`, `ADMIN_NAME`, `ADMIN_PASS` | First run | Used to create the first admin account when there are no accounts. |
| `SMTP_HOST`, `SMTP_PORT` | | Mail server for alerts, such as an account being locked again and again. `SMTP_PORT` defaults to `587`, which must support STARTTLS. Without `SMTP_HOST`, alerts are only logged. |
| `SMTP_USER`, `SMTP_PASSWORD` | | Mail server login. |
| `SMTP_FROM` | | The address alerts come from. Defaults to `SMTP_USER`. |
| `ALERT_EMAIL` | | Also gets every alert. |
| `BAN_ALLOWLIST` | | IPs or CIDRs, separated by commas, that are never banned for probing (see below). |

## Running

```sh
go build
./remote
```

The database's tables are created on first run and upgraded automatically when a new
version needs it.

## Deployment

On the server the program lives in `/chronokeep/remote/` and runs as the `chronokeep-remote`
systemd service, writing its logs to `/chronokeep/remote/logs/`. `update.sh` installs the latest
GitHub release there and restarts the service. Releases only contain the program and
`version.txt`.

Root's crontab runs `update.sh` every hour, restarts the service at 00:01 each day so each
day's log is its own file, syncs the logs to Google Drive each morning, and archives the
previous month's logs on the 1st. If you use the fail2ban jail below, also reload it just
after the daily restart so it reads the new log file.

## Security

### Logins

Each IP address can make 10 requests to `/account/login` and `/account/refresh` at once, then one
every 6 seconds; anything more gets a 429. The IP is found the same way as for probe bans
(see below), so clients behind nginx are counted apart and nobody can fake theirs.

Five wrong passwords in a row lock an account, admin accounts included, for 15 minutes. Each lock
after that, without a successful login in between, is twice as long as the last (30 minutes, an
hour, and so on), up to a day. When a lock runs out the account can log in again, and a successful
login resets the count. An admin can still unlock an account early. Logins for the same account are
checked one at a time, so guesses sent together can't all be checked before the lock lands.

From the third lock in a row, each lock is logged as a warning and, if `SMTP_HOST` is set, emailed
to the account and to `ALERT_EMAIL`.

Every failed login, whether the email has no account, the password is wrong or the account is
locked, answers `Invalid Credentials` after 2 seconds, so neither the answer nor the time it takes
shows which emails have accounts or which accounts are locked.

### Development logging

In development mode, request and response bodies are logged with passwords, tokens and key values
replaced by `[hidden]`, and the `Authorization` and `Cookie` headers hidden. Bodies that aren't JSON
are left out.

### Probe bans

Scanners regularly ask for files this API never serves, looking for something to exploit:
`.env` files, `.php` scripts, `.git` folders, WordPress and phpMyAdmin pages and so on. The first
such request from an IP gets a 404 and bans that IP for 24 hours; while banned, it gets a 403
for everything. Bans are checked before routing and request logging, and kept in memory, so a
restart clears them.

- The IP is the connection's, except that a connection from the loopback address (nginx) uses
  the `X-Forwarded-For` nginx sets. Anyone else's `X-Forwarded-For` is ignored, so it can't be
  faked to get another address banned.
- Loopback, private and link-local addresses are never banned, and neither is anything in
  `BAN_ALLOWLIST`. Add race venues and timing networks there: one infected device on a venue's
  shared Wi-Fi could otherwise get the venue's address banned, readers included.
- Each ban is logged once, as `Banned <ip> for 24h0m0s after it asked for "<path>".`

To block these IPs at the server's firewall as well, for longer and on every port, see
[deploy/fail2ban](deploy/fail2ban/README.md).

## Testing

```sh
go test ./...
```

The tests need MySQL and Postgres databases named `remote_test` on `database.lan`, with user
and password `remote_test`, and use a local `remote_test.sqlite` file for SQLite.

## License

GNU Affero General Public License v3. See [LICENSE](LICENSE).
