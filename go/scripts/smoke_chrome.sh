#!/bin/sh
# Smoke test of the chrome engine with the system Google Chrome: run-script
# checks navigator.webdriver and the user agent, then the MCP server answers
# initialize and tools/list. Usage: scripts/smoke_chrome.sh [autobrowser binary]
set -eu

BIN=${1:-./autobrowser}
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
export AUTOBROWSER_BROWSER_ENGINE=chrome

cat >"$TMP/probe.yaml" <<'EOF'
session:
  headless: true
steps:
  - open: "data:text/html,<title>probe</title>"
  - evaluate: "navigator.webdriver"
    as: webdriver
  - evaluate: "navigator.userAgent"
    as: ua
EOF

"$BIN" run-script --file "$TMP/probe.yaml" >"$TMP/out.json"
cat "$TMP/out.json"
grep -q '"success": true' "$TMP/out.json" || {
	echo "FAIL: run-script failed"
	exit 1
}
grep -q '"webdriver": false' "$TMP/out.json" || {
	echo "FAIL: navigator.webdriver is not false"
	exit 1
}
if grep -q 'HeadlessChrome' "$TMP/out.json"; then
	echo "FAIL: user agent contains HeadlessChrome"
	exit 1
fi

# stdin stays open a moment: the server stops at EOF without answering
{
	echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"smoke","version":"0"}}}'
	echo '{"jsonrpc":"2.0","method":"notifications/initialized"}'
	echo '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
	sleep 3
} | "$BIN" mcp >"$TMP/mcp.out"
grep -q '"browser_navigate"' "$TMP/mcp.out" || {
	cat "$TMP/mcp.out"
	echo "FAIL: tools/list"
	exit 1
}
echo "OK: chrome engine smoke passed"
