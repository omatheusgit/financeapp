"""Consistency rules: what every screen must agree on, computed again from the transaction list."""

import datetime as dt
import threading

from client import TZ, INCOME, EXPENSE, TRANSFER, when

FAILURES = []
PASSED = [0]
_lock = threading.Lock()


def check(name, ok, detail=""):
    with _lock:
        if ok:
            PASSED[0] += 1
        else:
            FAILURES.append(f"{name}: {detail}")
    return ok


def balances_from(txs):
    total = {}
    for t in txs:
        src, amount = t["sourceAccountId"], t["sourceAmount"]
        if t["type"] in (1, INCOME):
            total[src] = total.get(src, 0) + amount
        elif t["type"] == EXPENSE:
            total[src] = total.get(src, 0) - amount
        else:
            total[src] = total.get(src, 0) - amount
            dst = t["destinationAccountId"]
            total[dst] = total.get(dst, 0) + t["destinationAmount"]
    return total


def check_ledger(user, label):
    """Balances, transaction list and net worth agree, and the list holds what the user did."""
    txs = user.server_txs()
    by_id = {t["id"]: t for t in txs}
    check(f"{label}: ids repeated in the list", len(by_id) == len(txs), f"{len(txs) - len(by_id)} repeated")

    accounts = user.server_accounts()
    derived = balances_from(txs)
    for account_id, account in accounts.items():
        check(f"{label}: balance of {account['name']}", int(account["balance"]) == derived.get(account_id, 0),
              f"server says {account['balance']}, transactions add up to {derived.get(account_id, 0)}")

    orphans = {t["sourceAccountId"] for t in txs} - set(accounts)
    check(f"{label}: transactions of accounts that do not exist", not orphans, str(orphans))

    for tx_id, body in user.txs.items():
        stored = by_id.get(tx_id)
        if not check(f"{label}: saved transaction is listed", stored is not None, f"{user.name} {tx_id} {body}"):
            continue
        fields = ["type", "categoryId", "time", "sourceAccountId", "sourceAmount", "comment"]
        if body["type"] == TRANSFER:
            fields += ["destinationAccountId", "destinationAmount"]
        wrong = [f for f in fields if str(stored.get(f)) != str(body[f])]
        check(f"{label}: saved transaction keeps its values", not wrong,
              f"{user.name} {tx_id} {[(f, body[f], stored.get(f)) for f in wrong]}")

    typed = [t for t in txs if t.get("comment", "").startswith("teste ")]
    extra = [t["id"] for t in typed if t["id"] not in user.txs]
    check(f"{label}: no deleted or duplicated transaction came back", not extra, f"{user.name} {extra[:5]}")

    worth = user.api.get("/v1/finance/networth/summary.json")
    expected = sum(int(a["balance"]) for a in accounts.values())
    check(f"{label}: net worth is the sum of the balances", worth["netWorth"] == expected,
          f"{worth['netWorth']} != {expected}")
    return txs


def month_of(t):
    d = dt.datetime.fromtimestamp(t["time"], TZ)
    return d.year, d.month


def check_month_totals(user, txs, months, label):
    """The month totals of the statistics screens match the list."""
    for year, month in months:
        start = when(year, month, 1, 0)
        end = when(year + month // 12, month % 12 + 1, 1, 0) - 1
        res = user.api.get("/v1/transactions/amounts.json", query=f"m_{start}_{end}")["m"]["amounts"]
        got_in = sum(int(a["incomeAmount"]) for a in res)
        got_out = sum(int(a["expenseAmount"]) for a in res)
        want_in = sum(t["sourceAmount"] for t in txs if t["type"] == INCOME and month_of(t) == (year, month))
        want_out = sum(t["sourceAmount"] for t in txs if t["type"] == EXPENSE and month_of(t) == (year, month))
        check(f"{label}: income of {year}-{month:02d}", got_in == want_in, f"{got_in} != {want_in}")
        check(f"{label}: expense of {year}-{month:02d}", got_out == want_out, f"{got_out} != {want_out}")


def check_limits(user, txs, year, month, excluded_accounts=(), excluded_tags=(), label="limits"):
    status = user.api.get("/v1/finance/limits/status.json", year=year, month=month)
    for item in status["items"]:
        category = item["categoryId"]
        spent = sum(t["sourceAmount"] for t in txs
                    if t["type"] == EXPENSE and month_of(t) == (year, month)
                    and category in (t["categoryId"], user.parents.get(t["categoryId"]))
                    and t["sourceAccountId"] not in excluded_accounts
                    and not set(t.get("tagIds") or []) & set(excluded_tags))
        check(f"{label}: spent of limit {year}-{month:02d}", item["spent"] == spent,
              f"{user.name} {item['spent']} != {spent}")
        check(f"{label}: remaining of limit", item["remaining"] == item["limit"] - item["spent"], str(item))
    return status
