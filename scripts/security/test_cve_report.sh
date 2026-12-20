#!/usr/bin/env bash
# Tests for cve-report.sh with a fake osv-scanner (fixtures in testdata/security/) and a fake gh that
# records its calls. No network, no GitHub, no real scanners.
#
#   scripts/security/test_cve_report.sh

set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/financeapp-cve-test.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT

passed=0
ok() { passed=$((passed + 1)); printf 'PASS %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }
command -v jq >/dev/null || { echo "SKIP jq not installed"; exit 0; }

fake="$tmp/fake"; mkdir -p "$fake/bin"
export FAKE_DIR="$fake"
cat > "$fake/bin/osv-scanner" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_DIR/osv.log"
case " $* " in *" --help "*) exit 0 ;; esac
[ "${FAKE_OSV_FAIL:-0}" = 0 ] || { echo boom >&2; exit 127; }
cat "$FAKE_OSV_JSON"
[ "$FAKE_OSV_JSON" = "$FAKE_DIR/clean.json" ] || exit 1
STUB
cat > "$fake/bin/gh" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_DIR/gh.log"
case "$*" in
  *"labels/security"*) [ "${FAKE_LABEL_SECURITY:-1}" = 1 ] ;;
  *"--paginate"*"issues?state=open"*) cat "$FAKE_DIR/issues.json" ;;
  *) : ;;
esac
STUB
chmod +x "$fake/bin/"*
cp "$repo/testdata/security/osv-scanner-sample.json" "$fake/sample.json"
cp "$repo/testdata/security/osv-scanner-clean.json" "$fake/clean.json"
export PATH="$fake/bin:$PATH"
export CVE_REPO="example/repo" CVE_IMAGE=""
reset() { rm -f "$fake"/*.log; echo '[]' > "$fake/issues.json"; export FAKE_OSV_JSON="$fake/sample.json"; unset FAKE_OSV_FAIL; export FAKE_LABEL_SECURITY=1; }
run() { set +e; "$here/cve-report.sh" "$@" > "$tmp/out.md" 2> "$tmp/err.txt"; rc=$?; set -e; }

# 1. report table, no gh calls without --publish
reset; run
[ "$rc" = 0 ] || { cat "$tmp/err.txt"; fail "print: exit $rc"; }
grep -q '3 finding(s):\*\* critical 1, high 1, medium 1, low 0, unknown 0' "$tmp/out.md" || { cat "$tmp/out.md"; fail "counts wrong"; }
grep -q '^| Go | example.com/fake/httplib | 1.2.0 | GHSA-aaaa-bbbb-cccc | HIGH | 1.2.5 |$' "$tmp/out.md" || { cat "$tmp/out.md"; fail "Go row missing"; }
grep -q '^| npm | fake-parser | 3.1.0 | GHSA-dddd-eeee-ffff | CRITICAL | 3.1.4 |$' "$tmp/out.md" || fail "npm row (severity from CVSS) missing"
grep -q '^| npm | fake-parser | 3.1.0 | GHSA-gggg-hhhh-iiii | MEDIUM | - |$' "$tmp/out.md" || fail "npm row (MODERATE -> MEDIUM) missing"
[ ! -e "$fake/gh.log" ] || fail "gh called without --publish"
ok "report with counts and table; no gh calls without --publish"

# 2. creates the issue when none exists
reset; run --publish
[ "$rc" = 0 ] || { cat "$tmp/err.txt"; fail "create: exit $rc"; }
grep -q -- '-X POST repos/example/repo/issues -f title=Weekly dependency and CVE report ' "$fake/gh.log" || { cat "$fake/gh.log"; fail "create: no POST"; }
grep -q 'labels\[\]=area:infra' "$fake/gh.log" && grep -q 'labels\[\]=security' "$fake/gh.log" || fail "create: labels"
grep -q 'PATCH' "$fake/gh.log" && fail "create: unexpected PATCH"
ok "creates one issue with area:infra and security labels"

# 3. no security label in the repo
reset; FAKE_LABEL_SECURITY=0 run --publish
grep -q 'labels\[\]=area:infra' "$fake/gh.log" || fail "label: area:infra missing"
grep -q 'labels\[\]=security' "$fake/gh.log" && fail "label: security added although it does not exist"
ok "security label only when it exists"

# 4. updates the existing issue (exact title, ignores pull requests and other titles)
reset
cat > "$fake/issues.json" <<'JSON'
[{"number": 7, "title": "Weekly dependency and CVE report (old)"},
 {"number": 8, "title": "Weekly dependency and CVE report", "pull_request": {}},
 {"number": 42, "title": "Weekly dependency and CVE report"}]
JSON
run --publish
[ "$rc" = 0 ] || fail "update: exit $rc"
grep -q -- '-X PATCH repos/example/repo/issues/42 ' "$fake/gh.log" || { cat "$fake/gh.log"; fail "update: no PATCH of #42"; }
grep -q 'POST' "$fake/gh.log" && fail "update: duplicate issue created"
ok "updates the existing issue by exact title; no duplicate"

# 5. clean report
reset; export FAKE_OSV_JSON="$fake/clean.json"; echo '[{"number": 5, "title": "Weekly dependency and CVE report"}]' > "$fake/issues.json"
run --publish
grep -q "Clean: no known vulnerabilities found on $(date -u +%F)" "$tmp/out.md" || { cat "$tmp/out.md"; fail "clean: wording"; }
grep -q 'PATCH repos/example/repo/issues/5 ' "$fake/gh.log" || fail "clean: not updated"
ok "zero findings: clean body with date, existing issue updated"

# 6. scanner failure is an error, and nothing is published
reset; FAKE_OSV_FAIL=1 run --publish
[ "$rc" != 0 ] || fail "scanner failure: exit 0"
[ ! -e "$fake/gh.log" ] || fail "scanner failure: gh was called"
ok "scanner failure: non-zero, nothing published"

printf '\n%s checks passed\n' "$passed"
