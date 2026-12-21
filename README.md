# Chronokeep Remote

An API for remote storage of chip reads from timed races. Chronokeep's readers upload the tags
they read to it, along with heartbeats and notifications such as low battery, so reads can be
collected from anywhere.

## API

Most requests are authorized with an API key, sent as `Authorization: Bearer <key>`.
The account and key routes use an access token from the Chronokeep accounts API instead (see
[Accounts](#accounts)).

| Group | Routes |
|---|---|
| Reads | `GET /reads`, `POST /reads/add`, `DELETE /reads/delete` |
| Readers | `GET /readers` |
| Heartbeats | `POST /heartbeat`, `GET /heartbeats` |
| Notifications | `POST /notifications/save`, `GET /notifications/get` |
| Accounts and keys | `/account`, `/account/all`, `/key`, `/key/add`, `/key/update`, `/key/delete` |
| Health | `/health` |

### Heartbeats and notifications

Each reader's latest heartbeat is kept. As well as the time and reader, a heartbeat can carry:

- `temperature`: the device's temperature in °C (-100 to 200). A heartbeat without one clears the stored value.
- `stopping`: why the device is stopping (`shutdown`, `restart`, `update` or `quit`, up to 20 characters), sent
  with its last heartbeat. The next normal heartbeat clears it.
- `current_ma`: the current the device draws from its battery, in milliamps (-100000 to 100000), from Portals with a
  current sensor.
- `battery_percent`: the battery level the device works out (0 to 100). Portal leaves it out while charging.

A heartbeat without one of these clears the stored value. `GET /heartbeats` leaves a field out when there isn't one.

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
| `ACCOUNTS_URL` | Yes | The accounts API's internal address, such as `http://127.0.0.1:8114`. |
| `INTERNAL_KEY` | Yes | The accounts API's `INTERNAL_KEY`. At least 20 characters. |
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

`deploy/` holds what the server needs besides the program: `update.sh` and `zip-logs.sh` (which
archives the previous month's logs), copied to `/chronokeep/remote/` as they are, the service file, the
nginx site, and an example of the `run.sh` it starts, with
placeholders for its secrets, since the real one is never committed.

The API serves plain HTTP on `PORT` (8112 on the server) behind nginx, so the firewall has to keep
that port closed, leaving nginx as the only way in. Otherwise tokens and keys could be sent to it
unencrypted.

## Security

### Accounts

Logging in, refreshing tokens, passwords, locking and adding or changing accounts all happen in the
Chronokeep accounts API, so the same login works here and on results. Remote has no login routes.

Each request to an account or key route sends its access token to the accounts API's internal
`/verify`, which says whose token it is and what type of account (`admin`, `free` or `paid`) it is
on remote. Remote keeps its own row for each account, since keys belong to it. The first time an
account is seen it's matched to the row with the same email, so accounts from before the accounts
API keep their keys, and from then on its name, email and type are copied from the accounts API on
each request. An account the accounts API has that remote hasn't seen yet is added when it first
logs in, or when an admin looks it up or adds a key for it.

A row is only ever matched to the account it belongs to. The accounts API decides who has an email,
so when an account has an email another row here still has, deleted or not, that row gives it up for
a placeholder (`released-<id>@accounts.invalid`). A row tied to an account gets that account's email
back the next time it's seen. Looking an account up by email asks the accounts API who has the email,
rather than trusting a row here that might still have it. Keys point at the row's id, not its email,
so an account keeps its keys when it changes its email in the accounts API.

API keys aren't checked with the accounts API on each request. Instead remote asks the accounts API's
internal `/accounts/inactive` when it starts and every minute after, and a key whose account was
deleted, was locked by an admin, or can't use remote anymore is treated as not found. If the accounts
API can't be reached, the last list it gave stays in use.

If the accounts API turns down `INTERNAL_KEY`, remote logs it as an error rather than treating it as
a bad token. Account and key routes answer 401 while the accounts API can't be reached; API keys
keep working, so readers can still send reads and heartbeats, apart from those of accounts it said
were inactive before it went down.

The old password and token columns are left in the account table, since the accounts API's
`-import` reads passwords from them.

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
