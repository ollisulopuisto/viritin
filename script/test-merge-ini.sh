#!/bin/sh
# Tests for the awk script that merges the add-on's "Extra configuration" into
# the generated viritin.ini.
#
#   ./script/test-merge-ini.sh
#
# A line it could not place used to vanish without a word. Issue #81 reported
# overriding WebServerIPAddress there and seeing no change, with nothing in the
# log to say whether the setting had been read at all.
set -eu

# shellcheck disable=SC1007  # CDPATH= is a deliberate empty assignment for cd
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
MERGE="$ROOT/viritin/rootfs/usr/bin/merge-ini.awk"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT INT TERM

fail=0
printf '[Configuration]\nIPAddress=default\n\n[WebServer]\nWebServerIPAddress=default\n' > "$WORK/generated"

merge() { # $1 = the fragment
  printf '%s\n' "$1" > "$WORK/extra"
  if ! awk -f "$MERGE" "$WORK/extra" "$WORK/generated" > "$WORK/out" 2> "$WORK/err"; then
    echo "  FAIL awk itself failed"; cat "$WORK/err"; fail=1
  fi
}
has() { # $1 = what, $2 = file, $3 = text
  if grep -qF -- "$3" "$WORK/$2"; then echo "  ok   $1"; else
    echo "  FAIL $1 (expected '$3')"; sed 's/^/       /' "$WORK/$2"; fail=1; fi
}
hasnt() {
  if grep -qF -- "$3" "$WORK/$2"; then
    echo "  FAIL $1 (did not expect '$3')"; sed 's/^/       /' "$WORK/$2"; fail=1
  else echo "  ok   $1"; fi
}
quiet() {
  if [ -s "$WORK/err" ]; then echo "  FAIL $1"; sed 's/^/       /' "$WORK/err"; fail=1
  else echo "  ok   $1"; fi
}

echo "- settings under their section header"
merge '; a comment

[webserver]
WebServerIPAddress=192.0.2.1
[New]
Key=1'
has   "an existing setting is replaced"  out "WebServerIPAddress=192.0.2.1"
hasnt "the generated value is gone"      out "WebServerIPAddress=default"
has   "a new section is added"           out "[New]"
quiet "nothing is reported"

echo "- settings with no section header"
merge 'IPAddress=192.0.2.1
WebGUIPassword=hunter2'
has   "the ignored setting is named"     err "'IPAddress'"
has   "so is the next one"               err "'WebGUIPassword'"
hasnt "its value stays out of the log"   err "hunter2"
has   "the generated file is unchanged"  out "IPAddress=default"

echo "- a header and a setting on one line"
merge '[WebServer] WebServerIPAddress=192.0.2.1 WebGUIPassword=hunter2'
has   "it is reported"                   err "line 1"
hasnt "its value stays out of the log"   err "hunter2"
merge '[Configuration]
[WebServer] WebServerIPAddress=192.0.2.1'
has   "also after a good header"         err "line 2"
hasnt "and it does not end up as a key"  out "[WebServer] WebServerIPAddress"

echo "- a line that is not a setting"
merge '[WebServer]
WebServerIPAddress: 192.0.2.1'
has   "it is reported"                   err "line 2"

if [ "$fail" -ne 0 ]; then exit 1; fi
echo "All merge checks passed."
