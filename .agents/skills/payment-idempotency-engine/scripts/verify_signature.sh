#!/usr/bin/env bash
set -e

printf "%s%s%s%s" "$1" "$2" "$3" "$4" | sha512sum
