#!env bash

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/env.sh"

# Overrides to values defined in "${SCRIPT_DIR}/env.sh"
export POSTGRES_DATABASE="jung_test"
export LEMMATIZED_DIR="${SCRIPT_DIR}/resources/test/data/lemmatized"
