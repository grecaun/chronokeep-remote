#!/bin/bash
# An example of the run.sh that chronokeep-remote.service starts. Copy it to /chronokeep/remote/run.sh
# and fill in the values, which are secrets: the real run.sh is never committed.

export DB_CONNECTOR="postgres"
export DB_NAME="chronokeep_remote"
export DB_HOST="localhost"
export DB_PORT=25060
export DB_USER="chronokeep_remote"
export DB_PASSWORD="<database password>"
export PORT=8112
export VERSION="production"
export AUTOTLS="disabled"
export DOMAIN="remote.chronokeep.com"
# the accounts API's internal address and its INTERNAL_KEY
export ACCOUNTS_URL="http://127.0.0.1:8114"
export INTERNAL_KEY="<the accounts API's INTERNAL_KEY>"
export BAN_ALLOWLIST=""

DIR=/chronokeep/remote
now=`date +"%Y-%m-%d"`
${DIR}/remote &>> ${DIR}/logs/${now}-output.log
