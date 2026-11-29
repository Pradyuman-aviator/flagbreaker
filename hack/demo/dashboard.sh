#!/usr/bin/env bash
# Opens Flagbreaker's read-only dashboard: every FlagGuard, whether its flag
# is on, its phase, request readings and timeline, refreshed every 2 seconds.
# It forwards a local port to the controller; stop it with Ctrl-C.
#
#   hack/demo/dashboard.sh            # http://localhost:8091
#   DASHBOARD_PORT=18091 hack/demo/dashboard.sh

source "$(dirname "${BASH_SOURCE[0]}")/../lib.sh"

log "dashboard at http://localhost:${DASHBOARD_PORT} (Ctrl-C to stop)"
exec "$KUBECTL" port-forward -n flagbreaker-system deployment/flagbreaker "${DASHBOARD_PORT}:8083" --address 127.0.0.1
