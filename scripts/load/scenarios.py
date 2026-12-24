"""What the fictitious users do. Every function checks its own result against the server."""

import concurrent.futures as cf
import time

from checks import check, check_ledger, check_limits, check_month_totals, month_of
from client import ApiError, INCOME, EXPENSE, PASSWORD, TRANSFER, UTC_OFFSET, when

MONTHS = ((2026, 10), (2026, 11), (2026, 12))


def refused(fn):
    """True when the server refuses the call."""
    try:
        fn()
    except ApiError as e:
        return 400 <= e.status < 500
    return False


def attempt(label, fn):
    """Runs a step that must work; a failure is recorded and the routine goes on."""
    try:
        return fn()
    except ApiError as e:
        check(label, False, str(e))
        return None


def random_routine(u, ops):
    for _ in range(ops):
        roll = u.rnd.random()
        if roll < 0.55 or len(u.txs) < 10:
            attempt("add transaction", u.add_tx)
        elif roll < 0.80:
            tx_id = u.rnd.choice(list(u.txs))
            body = dict(u.random_tx(), id=tx_id)
            # the type of a saved transaction is free to change, including transfer and back
            if attempt("edit transaction", lambda: u.api.post("/v1/transactions/modify.json", body)) is not None:
                u.txs[tx_id] = {k: v for k, v in body.items() if k != "id"}
        else:
            tx_id = u.rnd.choice(list(u.txs))
            if attempt("delete transaction", lambda: u.api.post("/v1/transactions/delete.json", {"id": tx_id})):
                del u.txs[tx_id]
    txs = check_ledger(u, "after random operations")
    check_month_totals(u, txs, MONTHS, "after random operations")


def module_routine(u):
    api, acc = u.api, u.accounts
    expense = u.categories[EXPENSE]

    # monthly limits, on a group and on one item
    for category, amount in ((u.parents[expense[0]], 300000), (expense[2], 50000)):
        attempt("add limit", lambda: api.post("/v1/finance/limits/add.json", {
            "categoryId": category, "amount": amount, "validFromYear": 2026, "validFromMonth": 10}))

    # installment purchase on the card: the parts add up to the total, to the centavo
    total, count = 100000 + u.rnd.randint(0, 99), 3
    plan = attempt("add installment plan", lambda: api.post("/v1/finance/installments/add.json", {
        "description": "Compra parcelada", "totalAmount": total, "count": count, "alreadyPaid": 0,
        "accountId": acc["card"], "categoryId": expense[1], "nextDueYear": 2026, "nextDueMonth": 10,
        "dueDay": 10, "timezoneUtcOffset": UTC_OFFSET}))
    before = {t["id"] for t in u.server_txs()}
    attempt("generate installments", lambda: api.post("/v1/finance/installments/generate.json", {}))
    attempt("generate installments again", lambda: api.post("/v1/finance/installments/generate.json", {}))
    created = [t for t in u.server_txs() if t["id"] not in before]
    check("installments: one expense per due part", len(created) == count, f"{len(created)} expenses")
    check("installments: parts add up to the total", sum(t["sourceAmount"] for t in created) == total,
          f"{[t['sourceAmount'] for t in created]} != {total}")

    # recurring bill: paying creates one expense, undoing removes it
    bill = attempt("add bill", lambda: api.post("/v1/finance/bills/add.json", {
        "name": "Conta fixa", "expectedAmount": 15000, "dueDay": 10, "accountId": acc["checking"],
        "categoryId": expense[2], "startYear": 2026, "startMonth": 10, "active": True}))
    occurrence = api.get("/v1/finance/bills/occurrences.json", year=2026, month=12)[0]
    balance = int(u.server_accounts()[acc["checking"]]["balance"])
    pay = {"id": occurrence["id"], "paidAmount": 15990, "paidUnixTime": when(2026, 12, 10), "createExpense": True,
           "accountId": acc["checking"], "categoryId": expense[2]}
    attempt("pay bill", lambda: api.post("/v1/finance/bills/occurrences/mark_paid.json", pay))
    now = int(u.server_accounts()[acc["checking"]]["balance"])
    check("bills: paying takes the amount once", balance - now == 15990, f"{balance - now}")
    attempt("undo bill payment",
            lambda: api.post("/v1/finance/bills/occurrences/unmark_paid.json", {"id": occurrence["id"]}))
    now = int(u.server_accounts()[acc["checking"]]["balance"])
    check("bills: undoing gives the money back", now == balance, f"{now} != {balance}")
    attempt("pay bill again", lambda: api.post("/v1/finance/bills/occurrences/mark_paid.json", pay))

    # card statements against the purchases of the period, payment and its undo
    attempt("card days", lambda: api.post("/v1/finance/cards/settings/save.json", {
        "accountId": acc["card"], "closingDay": 5, "dueDay": 12}))
    txs = u.server_txs()
    statements = api.get("/v1/finance/cards/statements.json", accountId=acc["card"], fromYear=2026, fromMonth=10,
                         toYear=2027, toMonth=1)
    for s in statements:
        in_period = [t for t in txs if s["periodStartUnixTime"] <= t["time"] < s["periodStartUnixTime"] + 40 * 86400
                     and t["time"] < s["closingUnixTime"] + 86400]
        want = sum(t["sourceAmount"] for t in in_period if t["type"] == EXPENSE and t["sourceAccountId"] == acc["card"])
        want -= sum(t["sourceAmount"] for t in in_period if t["type"] == INCOME and t["sourceAccountId"] == acc["card"])
        check(f"cards: statement {s['year']}-{s['month']:02d} adds up its purchases", s["amount"] == want,
              f"{u.name} {s['amount']} != {want}")
    card_before = int(u.server_accounts()[acc["card"]]["balance"])
    payment = {"accountId": acc["card"], "year": 2026, "month": 11, "paidAmount": 12345,
               "paidUnixTime": when(2026, 11, 12), "createTransfer": True, "sourceAccountId": acc["checking"]}
    for i in (1, 2):
        attempt("pay statement", lambda: api.post("/v1/finance/cards/statement/mark_paid.json", payment))
    card_now = int(u.server_accounts()[acc["card"]]["balance"])
    check("cards: paying twice transfers once", card_now - card_before == 12345, f"{card_now - card_before}")
    attempt("undo statement payment", lambda: api.post("/v1/finance/cards/statement/unmark_paid.json",
                                                       {"accountId": acc["card"], "year": 2026, "month": 11}))
    card_now = int(u.server_accounts()[acc["card"]]["balance"])
    check("cards: undoing removes the transfer", card_now == card_before, f"{card_now} != {card_before}")

    # statement informed by its total only: later purchases come out of it
    attempt("card2 days", lambda: api.post("/v1/finance/cards/settings/save.json", {
        "accountId": acc["card2"], "closingDay": 20, "dueDay": 28}))

    def statement2():
        return api.get("/v1/finance/cards/statements.json", accountId=acc["card2"], fromYear=2027, fromMonth=1,
                       toYear=2027, toMonth=1)[0]

    had = statement2()["amount"]
    declared = had + 80000
    attempt("inform statement total", lambda: api.post("/v1/finance/cards/statement/set_total.json", {
        "accountId": acc["card2"], "year": 2027, "month": 1, "total": declared}))
    check("cards: informed total is the statement", statement2()["amount"] == declared,
          f"{statement2()['amount']} != {declared}")
    purchase = dict(u.random_tx(), type=EXPENSE, categoryId=expense[3], sourceAccountId=acc["card2"],
                    destinationAccountId="0", destinationAmount=0, sourceAmount=30000, time=when(2026, 12, 22))
    tx_id = u.add_tx(purchase)
    check("cards: a purchase detailed later comes out of the total", statement2()["amount"] == declared,
          f"{statement2()['amount']} != {declared}")
    api.post("/v1/transactions/delete.json", {"id": tx_id})
    del u.txs[tx_id]
    check("cards: deleting that purchase keeps the total", statement2()["amount"] == declared,
          f"{statement2()['amount']} != {declared}")

    # goal: saved = initial amount + contributions
    goal = attempt("add goal", lambda: api.post("/v1/finance/goals/add.json", {
        "name": "Meta", "targetAmount": 1000000, "initialAmount": 1000, "icon": "1", "color": "ff0000"}))
    parts = [api.post("/v1/finance/goals/contributions/add.json", {
        "goalId": goal["id"], "amount": u.rnd.randint(100, 9000), "accountId": acc["savings"]}) for _ in range(5)]
    api.post("/v1/finance/goals/contributions/delete.json", {"id": parts[0]["id"]})
    saved = api.get("/v1/finance/goals/get.json", id=goal["id"])
    saved = (saved.get("goal") or saved)["progress"]["saved"]
    check("goals: saved is the initial amount plus contributions",
          saved == 1000 + sum(p["amount"] for p in parts[1:]), f"{saved}")

    # savings box, trip and company account
    attempt("savings box", lambda: api.post("/v1/finance/savings/save.json", {
        "accountId": acc["savings"], "yieldKind": "cdi_percent", "yieldRateBp": 10000, "taxKind": "ir_regressive"}))
    box = api.get("/v1/finance/savings/list.json")[0]
    check("savings: box balance is the account balance",
          box["balance"] == int(u.server_accounts()[acc["savings"]]["balance"]),
          f"{box['balance']}")
    trip = attempt("add trip", lambda: api.post("/v1/finance/trips/add.json", {
        "name": "Viagem", "startDate": "2026-12-01", "endDate": "2026-12-10", "budget": 100000}))
    tagged = dict(u.random_tx(), type=EXPENSE, categoryId=expense[0], destinationAccountId="0",
                  destinationAmount=0, sourceAccountId=acc["checking"], sourceAmount=7777,
                  time=when(2026, 12, 3), tagIds=[trip["tagId"]])
    u.add_tx(tagged)
    spent = api.get("/v1/finance/trips/get.json", id=trip["id"])
    check("trips: spent is the tagged expense", spent.get("spent", spent.get("trip", {}).get("spent")) == 7777,
          str(spent)[:200])
    attempt("mark company account",
            lambda: api.post("/v1/finance/company/set.json", {"accountId": acc["company"], "company": True}))

    txs = check_ledger(u, "after finance modules")
    check_month_totals(u, txs, MONTHS, "after finance modules")
    for year, month in MONTHS:
        check_limits(u, txs, year, month, excluded_accounts=(acc["company"],), excluded_tags=(trip["tagId"],))


def together(n, fn):
    """Calls fn(i) from n threads at once; returns how many calls the server accepted."""
    def one(i):
        try:
            fn(i)
            return 1
        except ApiError:
            return 0

    with cf.ThreadPoolExecutor(n) as pool:
        return sum(pool.map(one, range(n)))


def concurrent_routine(u):
    api, acc, n = u.api, u.accounts, 8
    expense = u.categories[EXPENSE]

    def new_since(before):
        return [t for t in u.server_txs() if t["id"] not in before]

    def ids():
        return {t["id"] for t in u.server_txs()}

    # many writes to the same account at once
    bodies = [dict(u.random_tx(), sourceAccountId=acc["checking"], type=EXPENSE, categoryId=expense[4],
                   destinationAccountId="0", destinationAmount=0) for _ in range(40)]
    ok = together(n, lambda i: [u.add_tx(b) for b in bodies[i::n]])
    check("concurrent: every write is accepted", ok == n, f"{n - ok} of {n} devices got an error")

    # both devices edit, then delete, the same transaction
    target = u.add_tx()
    versions = [dict(u.random_tx(), id=target) for _ in range(n)]
    together(n, lambda i: api.post("/v1/transactions/modify.json", versions[i]))
    stored = next(t for t in u.server_txs() if t["id"] == target)
    match = [v for v in versions + [u.txs[target]] if v["comment"] == stored["comment"]]
    check("concurrent: an edited transaction is one of the sent versions",
          match and stored["sourceAmount"] == match[0]["sourceAmount"], str(stored))
    u.txs[target] = {k: v for k, v in match[0].items() if k != "id"}
    check_ledger(u, "after concurrent edits")
    accepted = together(n, lambda i: api.post("/v1/transactions/delete.json", {"id": target}))
    check("concurrent: a transaction is deleted once", accepted == 1, f"{accepted} deletes accepted")
    del u.txs[target]

    # repeated taps with the same idempotency key
    before = ids()
    body = dict(u.random_tx(), type=EXPENSE, categoryId=expense[4], destinationAccountId="0", destinationAmount=0)
    together(n, lambda i: api.post("/v1/transactions/add.json", body, headers={"Idempotency-Key": "repeat-tx-0001"}))
    made = new_since(before)
    check("concurrent: same idempotency key saves once", len(made) == 1, f"{len(made)} saved")
    for t in made:
        u.txs[t["id"]] = body

    # installments generated by several requests at once
    before = ids()
    api.post("/v1/finance/installments/add.json", {
        "description": "Parcelado ao mesmo tempo", "totalAmount": 90001, "count": 3, "alreadyPaid": 0,
        "accountId": acc["card"], "categoryId": expense[1], "nextDueYear": 2026, "nextDueMonth": 10,
        "dueDay": 11, "timezoneUtcOffset": UTC_OFFSET})
    together(n, lambda i: api.post("/v1/finance/installments/generate.json", {}))
    made = new_since(before)
    check("concurrent: each installment is created once",
          len(made) == 3 and sum(t["sourceAmount"] for t in made) == 90001,
          f"{[t['sourceAmount'] for t in made]}")

    # the same bill paid from two devices
    occurrence = api.get("/v1/finance/bills/occurrences.json", year=2026, month=11)[0]
    before = ids()
    together(n, lambda i: api.post("/v1/finance/bills/occurrences/mark_paid.json", {
        "id": occurrence["id"], "paidAmount": 15000, "paidUnixTime": when(2026, 11, 10), "createExpense": True,
        "accountId": acc["checking"], "categoryId": expense[2]}))
    made = new_since(before)
    check("concurrent: paying a bill creates one expense", len(made) == 1, f"{u.name} {len(made)} expenses")

    # the same statement paid from two devices
    before = ids()
    together(n, lambda i: api.post("/v1/finance/cards/statement/mark_paid.json", {
        "accountId": acc["card"], "year": 2026, "month": 12, "paidAmount": 22222,
        "paidUnixTime": when(2026, 12, 12), "createTransfer": True, "sourceAccountId": acc["checking"]}))
    made = new_since(before)
    check("concurrent: paying a statement transfers once", len(made) == 1, f"{u.name} {len(made)} transfers")

    # the same total informed from two devices
    api.post("/v1/finance/cards/statement/set_total.json",
             {"accountId": acc["card2"], "year": 2027, "month": 2, "total": 0})
    before = ids()
    together(n, lambda i: api.post("/v1/finance/cards/statement/set_total.json", {
        "accountId": acc["card2"], "year": 2027, "month": 2, "total": 55555}))
    made = new_since(before)
    check("concurrent: informing a total creates one expense", len(made) == 1, f"{u.name} {len(made)} expenses")

    # the same limit and trip created twice
    together(n, lambda i: api.post("/v1/finance/limits/add.json", {
        "categoryId": expense[5], "amount": 1000 + i, "validFromYear": 2026, "validFromMonth": 12}))
    items = [x for x in api.get("/v1/finance/limits/status.json", year=2026, month=12)["items"]
             if x["categoryId"] == expense[5]]
    rows = [x for x in api.get("/v1/finance/limits/list.json") if x["categoryId"] == expense[5]]
    check("concurrent: one limit per category and month", len(items) == 1 and len(rows) == 1,
          f"{u.name} {len(items)} on screen, {len(rows)} saved")
    together(n, lambda i: api.post("/v1/finance/trips/add.json", {
        "name": "Mesma viagem", "startDate": "2026-12-01", "endDate": "2026-12-05", "budget": 5000}))
    same = [t for t in api.get("/v1/finance/trips/list.json") if t["name"] == "Mesma viagem"]
    check("concurrent: a trip name is used once", len(same) == 1, f"{u.name} {len(same)} trips")

    check_ledger(u, "after concurrent operations")


def undo_and_erase(u):
    """Deleting what other screens depend on: each of them has to follow."""
    api, acc = u.api, u.accounts
    expense = u.categories[EXPENSE]

    def one(second, tx_type, **more):
        return dict(u.random_tx(), type=tx_type, categoryId=u.categories[tx_type][0], time=second,
                    sourceAccountId=acc["checking"], destinationAccountId="0", destinationAmount=0, **more)

    # a transfer takes two places in its second; here only the first of the two is free
    second = when(2026, 11, 25, 9) + 1
    first = u.add_tx(one(second, EXPENSE))
    u.add_tx(one(second, EXPENSE))
    moved = one(second + 3600, EXPENSE)
    api.post("/v1/transactions/modify.json", dict(moved, id=first))
    u.txs[first] = moved
    transfer = dict(one(second, TRANSFER), destinationAccountId=acc["savings"])
    transfer["destinationAmount"] = transfer["sourceAmount"]
    attempt("transfer in a second with one free place", lambda: u.add_tx(transfer))

    # deleting the expense or transfer of a payment undoes the payment
    occurrence = api.get("/v1/finance/bills/occurrences.json", year=2026, month=10)[0]
    before = {t["id"] for t in u.server_txs()}
    api.post("/v1/finance/bills/occurrences/mark_paid.json", {
        "id": occurrence["id"], "paidAmount": 15000, "paidUnixTime": when(2026, 10, 10), "createExpense": True,
        "accountId": acc["checking"], "categoryId": expense[2]})
    paid = api.post("/v1/finance/cards/statement/mark_paid.json", {
        "accountId": acc["card"], "year": 2026, "month": 10, "paidAmount": 100,
        "paidUnixTime": when(2026, 10, 12), "createTransfer": True, "sourceAccountId": acc["checking"]})
    for t in u.server_txs():
        if t["id"] not in before:
            api.post("/v1/transactions/delete.json", {"id": t["id"]})
    bill = api.get("/v1/finance/bills/occurrences.json", year=2026, month=10)[0]
    check("bills: deleting the expense makes the bill unpaid", not bill["paid"], str(bill))
    statement = api.get("/v1/finance/cards/statements.json", accountId=acc["card"], fromYear=2026, fromMonth=10,
                        toYear=2026, toMonth=10)[0]
    check("cards: deleting the transfer makes the statement unpaid",
          statement["status"] != "paid" and statement["paidAmount"] == 0, f"{paid['status']} -> {statement}")

    # accounts and categories that a plan or bill still posts to stay
    spare = api.post("/v1/accounts/add.json", {
        "name": "reserva extra", "category": 2, "type": 1, "icon": "1", "color": "1e88e5", "currency": "BRL",
        "balance": "0"})["id"]
    group = api.post("/v1/transaction/categories/add.json", {
        "name": "Grupo extra", "type": 2, "parentId": "0", "icon": "1", "color": "607d8b"})["id"]
    item = api.post("/v1/transaction/categories/add.json", {
        "name": "Item extra", "type": 2, "parentId": group, "icon": "1", "color": "607d8b"})["id"]
    plan = api.post("/v1/finance/installments/add.json", {
        "description": "Parcelado futuro", "totalAmount": 1000, "count": 2, "accountId": spare, "categoryId": item,
        "nextDueYear": 2028, "nextDueMonth": 1, "dueDay": 1, "timezoneUtcOffset": UTC_OFFSET})["id"]
    check("accounts: one with parts still to post stays",
          refused(lambda: api.post("/v1/accounts/delete.json", {"id": spare})), "deleted")
    for label, category in (("category", item), ("group", group)):
        check(f"categories: a {label} with parts still to post stays",
              refused(lambda: api.post("/v1/transaction/categories/delete.json", {"id": category})), "deleted")
    api.post("/v1/finance/installments/delete.json", {"id": plan})
    attempt("delete the account after its plan", lambda: api.post("/v1/accounts/delete.json", {"id": spare}))
    attempt("delete the group after its plan",
            lambda: api.post("/v1/transaction/categories/delete.json", {"id": group}))
    check_ledger(u, "after undoing")

    # "clear all data" leaves nothing of the finance screens behind
    api.post("/v1/data/clear/all.json", {"password": PASSWORD})
    u.txs.clear()
    for path in ("goals/list", "limits/list", "installments/list", "bills/list", "trips/list", "savings/list"):
        left = api.get(f"/v1/finance/{path}.json")
        check(f"clear all: {path.split('/')[0]} are erased", not left, f"{len(left or [])} left")
    for year, month in MONTHS:
        check("clear all: no bill left in the month",
              not api.get("/v1/finance/bills/occurrences.json", year=year, month=month), f"{year}-{month}")
    check("clear all: no transaction left", not u.server_txs(), "transactions left")


def isolation(victim, attacker):
    """The attacker tries the ids of the victim on every endpoint that takes one."""
    v, a = victim.api, attacker.api
    tx_id = next(i for i, b in victim.txs.items() if b["type"] == EXPENSE)
    own = next(i for i, b in attacker.txs.items() if b["type"] == EXPENSE)
    mine, theirs = attacker.accounts["checking"], victim.accounts["checking"]
    category = victim.categories[EXPENSE][0]
    goal = v.get("/v1/finance/goals/list.json")[0]["id"]
    plan = v.get("/v1/finance/installments/list.json")[0]["id"]
    bill = v.get("/v1/finance/bills/list.json")[0]["id"]
    occurrence = v.get("/v1/finance/bills/occurrences.json", year=2026, month=10)[0]["id"]
    limit = v.get("/v1/finance/limits/list.json")[0]["id"]
    trip = v.get("/v1/finance/trips/list.json")[0]["id"]
    tag = v.get("/v1/finance/trips/list.json")[0]["tagId"]
    contribution = v.get("/v1/finance/goals/contributions/list.json", id=goal)[0]["id"]

    def snapshot():
        paths = ("/v1/finance/goals/list.json", "/v1/finance/installments/list.json", "/v1/finance/bills/list.json",
                 "/v1/finance/limits/list.json", "/v1/finance/trips/list.json", "/v1/finance/savings/list.json",
                 "/v1/finance/company/accounts.json", "/v1/transaction/categories/list.json",
                 "/v1/transaction/tags/list.json", "/v1/accounts/list.json")
        state = [v.get(p) for p in paths] + [victim.server_txs()]
        state.append(v.get("/v1/finance/bills/occurrences.json", year=2026, month=10))
        state.append(v.get("/v1/finance/cards/statements.json", fromYear=2026, fromMonth=10, toYear=2027, toMonth=2))
        return state

    before = snapshot()
    mine_before = attacker.server_txs()
    base = dict(attacker.random_tx(), type=EXPENSE, categoryId=attacker.categories[EXPENSE][0],
                sourceAccountId=mine, destinationAccountId="0", destinationAmount=0)
    month = {"year": 2026, "month": 12}
    attacks = [
        ("read transaction", lambda: a.get("/v1/transactions/get.json", id=tx_id)),
        ("edit transaction", lambda: a.post("/v1/transactions/modify.json", dict(base, id=tx_id))),
        ("delete transaction", lambda: a.post("/v1/transactions/delete.json", {"id": tx_id})),
        ("add to their account", lambda: a.post("/v1/transactions/add.json", dict(base, sourceAccountId=theirs))),
        ("transfer into their account", lambda: a.post("/v1/transactions/add.json", dict(
            base, type=TRANSFER, categoryId=attacker.categories[TRANSFER][0], destinationAccountId=theirs,
            destinationAmount=base["sourceAmount"]))),
        ("use their category", lambda: a.post("/v1/transactions/add.json", dict(base, categoryId=category))),
        ("use their tag", lambda: a.post("/v1/transactions/add.json", dict(base, tagIds=[tag]))),
        ("move own transaction there", lambda: a.post("/v1/transactions/modify.json",
                                                      dict(base, id=own, sourceAccountId=theirs))),
        ("read account", lambda: a.get("/v1/accounts/get.json", id=theirs)),
        ("delete account", lambda: a.post("/v1/accounts/delete.json", {"id": theirs})),
        ("read goal", lambda: a.get("/v1/finance/goals/get.json", id=goal)),
        ("delete goal", lambda: a.post("/v1/finance/goals/delete.json", {"id": goal})),
        ("read contributions", lambda: a.get("/v1/finance/goals/contributions/list.json", id=goal)),
        ("contribute to goal", lambda: a.post("/v1/finance/goals/contributions/add.json",
                                              {"goalId": goal, "amount": 1, "accountId": mine})),
        ("delete contribution", lambda: a.post("/v1/finance/goals/contributions/delete.json", {"id": contribution})),
        ("delete plan", lambda: a.post("/v1/finance/installments/delete.json", {"id": plan})),
        ("plan on their account", lambda: a.post("/v1/finance/installments/add.json", {
            "description": "x", "totalAmount": 100, "count": 1, "accountId": theirs,
            "categoryId": attacker.categories[EXPENSE][0], "nextDueYear": 2026, "nextDueMonth": 10, "dueDay": 1,
            "timezoneUtcOffset": UTC_OFFSET})),
        ("delete bill", lambda: a.post("/v1/finance/bills/delete.json", {"id": bill})),
        ("bill on their account", lambda: a.post("/v1/finance/bills/add.json", {
            "name": "x", "dueDay": 1, "accountId": theirs, "startYear": 2026, "startMonth": 10, "active": True})),
        ("pay their bill", lambda: a.post("/v1/finance/bills/occurrences/mark_paid.json",
                                          {"id": occurrence, "paidAmount": 1, "paidUnixTime": when(2026, 10, 1)})),
        ("undo their payment", lambda: a.post("/v1/finance/bills/occurrences/unmark_paid.json", {"id": occurrence})),
        ("delete limit", lambda: a.post("/v1/finance/limits/delete.json", {"id": limit})),
        ("limit on their category", lambda: a.post("/v1/finance/limits/add.json", {
            "categoryId": category, "amount": 1, "validFromYear": 2026, "validFromMonth": 12})),
        ("card days of their card", lambda: a.post("/v1/finance/cards/settings/save.json", {
            "accountId": victim.accounts["card"], "closingDay": 1, "dueDay": 2})),
        ("pay their statement", lambda: a.post("/v1/finance/cards/statement/mark_paid.json", dict(
            month, accountId=victim.accounts["card"], paidAmount=1, paidUnixTime=when(2026, 12, 1)))),
        ("total of their statement", lambda: a.post("/v1/finance/cards/statement/set_total.json", dict(
            month, accountId=victim.accounts["card2"], total=1))),
        ("savings box on their account", lambda: a.post("/v1/finance/savings/save.json",
                                                        {"accountId": victim.accounts["savings"]})),
        ("read their box", lambda: a.get("/v1/finance/savings/get.json", accountId=victim.accounts["savings"])),
        ("read trip", lambda: a.get("/v1/finance/trips/get.json", id=trip)),
        ("delete trip", lambda: a.post("/v1/finance/trips/delete.json", {"id": trip})),
        ("mark their account as company", lambda: a.post("/v1/finance/company/set.json",
                                                         {"accountId": theirs, "company": True})),
    ]
    for label, attack in attacks:
        check(f"isolation: {label} is refused", refused(attack), "accepted")

    check("isolation: nothing of the victim changed", snapshot() == before, "state differs")
    check("isolation: refused writes leave nothing behind", attacker.server_txs() == mine_before,
          "attacker ledger changed")
    victim_ids = {t["id"] for t in before[10]} | set(victim.accounts.values())
    seen = str(a.get("/v1/transactions/list/all.json", start_time=0, end_time=0))
    check("isolation: lists never show another user", not any(i in seen for i in victim_ids), "leak")
    for path in ("/v1/data/export.csv",):
        status, body = a.call("GET", path, raw=True)
        check("isolation: export has only own data", victim.name.encode() not in body, "leak")


def volume(u, extra):
    """One user with years of data: everything still adds up and the screens answer quickly."""
    months = [(2026, m) for m in (10, 11, 12)] + [(y, m) for y in (2027, 2028) for m in range(1, 13)]  # after the opening balances
    bodies = [u.random_tx(months) for _ in range(extra)]
    with cf.ThreadPoolExecutor(4) as pool:
        list(pool.map(lambda b: attempt("volume: add transaction", lambda: u.add_tx(b)), bodies))
    txs = check_ledger(u, "with volume")
    check_month_totals(u, txs, MONTHS, "with volume")

    api = u.api
    screens = [
        ("home: accounts", "/v1/accounts/list.json", {}),
        ("home: month totals", "/v1/transactions/amounts.json",
         {"query": f"m_{when(2026, 12, 1, 0)}_{when(2026, 12, 31, 23)}"}),
        ("list: month", "/v1/transactions/list/by_month.json", {"year": 2026, "month": 12}),
        ("list: search", "/v1/transactions/list.json", {"count": 50, "keyword": "teste 12", "max_time": 0}),
        ("statistics: all time", "/v1/transactions/statistics.json", {}),
        ("trends", "/v1/transactions/statistics/trends.json", {}),
        ("limits", "/v1/finance/limits/status.json", {"year": 2026, "month": 12}),
        ("cards", "/v1/finance/cards/list.json", {"year": 2026, "month": 12}),
        ("safe to spend", "/v1/finance/forecast/safe-to-spend.json", {}),
        ("upcoming", "/v1/finance/forecast/upcoming.json", {}),
        ("net worth", "/v1/finance/networth/summary.json", {}),
        ("tip of the day", "/v1/finance/insights/daily.json", {}),
        ("subscriptions", "/v1/finance/recurring/detect.json", {}),
        ("cash vs accrual", "/v1/finance/cashbasis/compare.json", {"year": 2026, "month": 12}),
        ("suggest frequent", "/v1/finance/suggest/frequent.json", {"type": EXPENSE}),
        ("export csv", "/v1/data/export.csv", {}),
    ]
    print(f"\nheavy user: {len(txs)} transactions\n{'ms':>8}  screen (median of 3, no other load)")
    for label, path, query in screens:
        times = []
        for _ in range(3):
            start = time.monotonic()
            try:
                status, body = api.call("GET", path, query=query or None, raw=True)
            except ApiError as e:
                status, body = e.status, str(e).encode()
            times.append((time.monotonic() - start) * 1000)
        check(f"volume: {label} answers", status == 200, f"HTTP {status} {body[:150]!r}")
        if label == "export csv":
            rows = len(body.decode().strip().splitlines()) - 1
            check("volume: export has one row per transaction", rows == len(txs), f"{rows} != {len(txs)}")
        print(f"{sorted(times)[1]:8.0f}  {label}")
