#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
set -euo pipefail
cd "$(dirname "$(realpath "$0")")"
exec python3 install.py "$@"
