#!/usr/bin/env bash
# Quick smoke-test against a running service.
# Usage: ./scripts/test.sh [BASE_URL]

BASE="${1:-http://localhost:8080}"

pass=0
fail=0

check() {
  local desc="$1"
  local expected="$2"
  local actual="$3"
  if echo "$actual" | grep -q "$expected"; then
    echo "  PASS  $desc"
    ((pass++))
  else
    echo "  FAIL  $desc"
    echo "        expected to contain: $expected"
    echo "        got: $actual"
    ((fail++))
  fi
}

echo ""
echo "=== Balance Service Smoke Tests ==="
echo "Target: $BASE"
echo ""

# -- Health check --
echo "[health]"
r=$(curl -sf "$BASE/health")
check "GET /health returns ok" "ok" "$r"
echo ""

# -- Get initial balances --
echo "[GET /user/{id}/balance - initial state]"
for uid in 1 2 3; do
  r=$(curl -sf "$BASE/user/$uid/balance")
  check "user $uid balance is 0.00" '"balance":"0.00"' "$r"
done
echo ""

TXN_ID="txn-$(date +%s%N)"

# -- Win transaction --
echo "[POST win transaction for user 1]"
r=$(curl -sf -X POST "$BASE/user/1/transaction" \
  -H "Source-Type: game" \
  -H "Content-Type: application/json" \
  -d "{\"state\":\"win\",\"amount\":\"10.15\",\"transactionId\":\"$TXN_ID\"}")
check "win returns balance 10.15" '"balance":"10.15"' "$r"
echo ""

# -- Idempotency: same transactionId again --
echo "[Idempotency: repeat same transactionId]"
r=$(curl -sf -X POST "$BASE/user/1/transaction" \
  -H "Source-Type: game" \
  -H "Content-Type: application/json" \
  -d "{\"state\":\"win\",\"amount\":\"10.15\",\"transactionId\":\"$TXN_ID\"}")
check "duplicate returns already processed" "already processed" "$r"

# Balance should still be 10.15
r=$(curl -sf "$BASE/user/1/balance")
check "balance unchanged after duplicate" '"balance":"10.15"' "$r"
echo ""

# -- Lose transaction --
echo "[POST lose transaction for user 1]"
r=$(curl -sf -X POST "$BASE/user/1/transaction" \
  -H "Source-Type: payment" \
  -H "Content-Type: application/json" \
  -d "{\"state\":\"lose\",\"amount\":\"1.15\",\"transactionId\":\"txn-lose-$(date +%s%N)\"}")
check "lose returns balance 9.00" '"balance":"9.00"' "$r"
echo ""

# -- Insufficient balance --
echo "[POST lose with insufficient balance]"
r=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/user/2/transaction" \
  -H "Source-Type: server" \
  -H "Content-Type: application/json" \
  -d "{\"state\":\"lose\",\"amount\":\"100.00\",\"transactionId\":\"txn-insuf-$(date +%s%N)\"}")
check "insufficient balance returns non-200" "422" "$r"
echo ""

# -- Unknown user --
echo "[GET unknown user]"
r=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/user/9999/balance")
check "unknown user returns 404" "404" "$r"
echo ""

# -- Invalid Source-Type --
echo "[POST invalid Source-Type]"
r=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/user/1/transaction" \
  -H "Source-Type: invalid" \
  -H "Content-Type: application/json" \
  -d "{\"state\":\"win\",\"amount\":\"1.00\",\"transactionId\":\"txn-bad-src-$(date +%s%N)\"}")
check "invalid Source-Type returns 400" "400" "$r"
echo ""

echo "=================================="
echo "Results: $pass passed, $fail failed"
echo ""
exit $fail
