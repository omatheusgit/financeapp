#!/usr/bin/env python3
"""Fill an ezBookkeeping/financeapp instance with ~4 months of FICTITIOUS data.

Purpose: let the owner judge the base with realistic volume (issue #9, section 2 test).
Every name and amount here is invented. Never point this at a database with real data.

Usage:
    python3 scripts/seed/seed_fake_data.py --url http://localhost:8080 \
        --user teste --password-file ~/teste-ezbk/credenciais.txt

The password file may hold just the password, or lines like "senha: <password>".
The script is idempotent: it stops if the account "Reserva (teste)" already exists.
Only the Python standard library is used.
"""

import argparse
import datetime as dt
import json
import random
import re
import sys
import urllib.error
import urllib.request

UTC_OFFSET_MIN = -180  # America/Sao_Paulo
TZ = dt.timezone(dt.timedelta(minutes=UTC_OFFSET_MIN))

# Transaction types (API) and category types
TX_INCOME, TX_EXPENSE, TX_TRANSFER = 2, 3, 4
CAT_INCOME, CAT_EXPENSE, CAT_TRANSFER = 1, 2, 3

MARKER_ACCOUNT = "Reserva (teste)"

ACCOUNTS = [
    # name, category (1 cash, 2 checking, 3 credit card, 8 savings), initial balance in centavos, statement day
    ("Corrente (teste)", 2, 450000, 0),
    ("Reserva (teste)", 8, 1200000, 0),
    ("Cartão A (teste)", 3, 0, 5),
    ("Cartão B (teste)", 3, 0, 20),
    ("Conta PJ (teste)", 2, 300000, 0),
]

CATEGORIES = {
    CAT_EXPENSE: {
        "Alimentação": ["Mercado", "Restaurante", "Delivery", "Padaria"],
        "Moradia": ["Aluguel", "Condomínio"],
        "Contas da casa": ["Luz", "Internet", "Celular", "Água"],
        "Transporte": ["Combustível", "Aplicativo", "Estacionamento"],
        "Saúde": ["Farmácia", "Consultas", "Academia"],
        "Assinaturas": ["Streaming", "Música", "Nuvem"],
        "Compras": ["Eletrodomésticos", "Eletrônicos", "Roupas", "Casa"],
        "Beleza": ["Cabelo"],
        "Lazer": ["Cinema", "Passeios"],
        "Viagens": ["Hospedagem", "Passagens"],
        "Educação": ["Cursos", "Livros"],
        "Presentes": ["Presentes"],
        "Pets": ["Ração", "Veterinário"],
        "Impostos e taxas": ["Tarifas", "IPVA"],
        "Imprevistos": ["Imprevistos"],
        "Empresa": ["DAS", "Ferramentas", "Fornecedores"],
    },
    CAT_INCOME: {
        "Salário": ["Salário"],
        "Receita da empresa": ["Serviços"],
        "Rendimentos": ["Reserva"],
    },
    CAT_TRANSFER: {
        "Transferências": ["Pagamento de fatura", "Aporte", "Pró-labore"],
    },
}

# Category icon ids come from ALL_CATEGORY_ICONS in src/consts/icon.ts.
# Children inherit the parent's color; an icon of their own is optional.
CATEGORY_STYLE = {
    "Alimentação": ("1", "e67e22"),
    "Mercado": ("5102", None), "Restaurante": ("2", None), "Delivery": ("90100", None), "Padaria": ("13", None),
    "Moradia": ("200", "8d6e63"),
    "Aluguel": ("200", None), "Condomínio": ("290", None),
    "Contas da casa": ("231", "fbc02d"),
    "Luz": ("231", None), "Internet": ("440", None), "Celular": ("420", None), "Água": ("270", None),
    "Transporte": ("330", "1e88e5"),
    "Combustível": ("341", None), "Aplicativo": ("320", None), "Estacionamento": ("300", None),
    "Saúde": ("500", "e53935"),
    "Farmácia": ("862", None), "Consultas": ("840", None), "Academia": ("510", None),
    "Assinaturas": ("450", "8e24aa"),
    "Streaming": ("90300", None), "Música": ("553", None), "Nuvem": ("90600", None),
    "Compras": ("5100", "d81b60"),
    "Eletrodomésticos": ("230", None), "Eletrônicos": ("431", None), "Roupas": ("110", None), "Casa": ("220", None),
    "Beleza": ("190", "f06292"),
    "Cabelo": ("190", None),
    "Lazer": ("560", "43a047"),
    "Cinema": ("550", None), "Passeios": ("595", None),
    "Viagens": ("390", "00897b"),
    "Hospedagem": ("597", None), "Passagens": ("390", None),
    "Educação": ("640", "3949ab"),
    "Cursos": ("660", None), "Livros": ("611", None),
    "Presentes": ("710", "c2185b"),
    "Pets": ("580", "6d4c41"),
    "Ração": ("589", None), "Veterinário": ("840", None),
    "Impostos e taxas": ("970", "546e7a"),
    "Tarifas": ("920", None), "IPVA": ("330", None),
    "Imprevistos": ("211", "757575"),
    "Empresa": ("2000", "455a64"),
    "DAS": ("950", None), "Ferramentas": ("250", None), "Fornecedores": ("470", None),
    "Salário": ("2010", "2e7d32"),
    "Receita da empresa": ("2000", "388e3c"),
    "Serviços": ("1021", None),
    "Rendimentos": ("2101", "00796b"),
    "Reserva": ("981", None),
    "Transferências": ("4000", "607d8b"),
    "Pagamento de fatura": ("980", None), "Aporte": ("981", None), "Pró-labore": ("2010", None),
}

# Account icon ids come from ALL_ACCOUNT_ICONS in src/consts/icon.ts.
# 90000+ are brand icons (src/consts/brand_icon.ts): 90000 Nubank, 90001 Itau, 90006 Inter.
ACCOUNT_STYLE = {
    "Corrente (teste)": ("90000", "820ad1"),
    "Reserva (teste)": ("30", "2e7d32"),
    "Cartão A (teste)": ("90000", "820ad1"),
    "Cartão B (teste)": ("90001", "ec7000"),
    "Conta PJ (teste)": ("90006", "ff7a00"),
}


def category_style(name, parent=None):
    icon, color = CATEGORY_STYLE.get(name, ("1", None))
    if color is None:
        color = CATEGORY_STYLE.get(parent, ("1", "607d8b"))[1] or "607d8b"
    return icon, color


class Api:
    def __init__(self, base):
        self.base = base.rstrip("/")
        self.token = None

    def call(self, method, path, body=None):
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(self.base + path, data=data, method=method)
        req.add_header("Content-Type", "application/json")
        req.add_header("X-Timezone-Offset", str(UTC_OFFSET_MIN))
        if self.token:
            req.add_header("Authorization", "Bearer " + self.token)
        try:
            with urllib.request.urlopen(req) as r:
                out = json.loads(r.read())
        except urllib.error.HTTPError as e:
            out = json.loads(e.read() or b"{}")
        if not out.get("success"):
            raise RuntimeError(f"{method} {path}: {out.get('errorMessage') or out}")
        return out["result"]


def read_password(path):
    text = open(path, encoding="utf-8").read().strip()
    for line in text.splitlines():
        m = re.match(r"\s*(senha|password|pass)\s*[:=]\s*(\S+)", line, re.I)
        if m:
            return m.group(2)
    return text.splitlines()[-1].strip() if text else ""


def flatten_accounts(items):
    for a in items or []:
        yield a
        yield from flatten_accounts(a.get("subAccounts"))


def flatten_categories(result):
    items = []
    if isinstance(result, dict):
        for v in result.values():
            items.extend(v or [])
    else:
        items = result or []
    for c in items:
        yield c
        for s in c.get("subCategories") or []:
            yield s


def ensure_categories(api):
    existing = list(flatten_categories(api.call("GET", "/api/v1/transaction/categories/list.json")))
    by_key = {(c["type"], c.get("parentId", "0"), c["name"]): c["id"] for c in existing}
    ids = {}
    n = 0
    for ctype, tree in CATEGORIES.items():
        for parent, children in tree.items():
            pid = by_key.get((ctype, "0", parent))
            if not pid:
                icon, color = category_style(parent)
                pid = api.call("POST", "/api/v1/transaction/categories/add.json", {
                    "name": parent, "type": ctype, "parentId": "0", "icon": icon, "color": color,
                    "clientSessionId": f"seed-cat-{n}"})["id"]
                n += 1
            for child in children:
                cid = by_key.get((ctype, pid, child))
                if not cid:
                    icon, color = category_style(child, parent)
                    cid = api.call("POST", "/api/v1/transaction/categories/add.json", {
                        "name": child, "type": ctype, "parentId": pid, "icon": icon, "color": color,
                        "clientSessionId": f"seed-cat-{n}"})["id"]
                    n += 1
                ids[(parent, child)] = cid
    return ids


def ensure_accounts(api):
    existing = {a["name"]: a["id"] for a in flatten_accounts(api.call("GET", "/api/v1/accounts/list.json"))}
    if MARKER_ACCOUNT in existing:
        print(f"Already seeded: account '{MARKER_ACCOUNT}' exists. Nothing done.")
        sys.exit(0)
    start = int(dt.datetime(2026, 9, 1, 8, 0, tzinfo=TZ).timestamp())
    ids = {}
    for i, (name, cat, bal, stmt) in enumerate(ACCOUNTS):
        icon, color = ACCOUNT_STYLE.get(name, ("1", "1e88e5"))
        body = {"name": name, "category": cat, "type": 1, "icon": icon, "color": color, "currency": "BRL",
                "balance": str(bal), "balanceTime": start, "comment": "dados fictícios",
                "creditCardStatementDate": stmt, "clientSessionId": f"seed-acc-{i}"}
        ids[name] = api.call("POST", "/api/v1/accounts/add.json", body)["id"]
    return ids


def restyle(api):
    """Apply CATEGORY_STYLE and ACCOUNT_STYLE to data that was seeded before icons existed."""
    parents = {}
    cats = list(flatten_categories(api.call("GET", "/api/v1/transaction/categories/list.json")))
    for c in cats:
        parents[c["id"]] = c["name"]
    changed = 0
    for c in cats:
        if c["name"] not in CATEGORY_STYLE:
            continue
        icon, color = category_style(c["name"], parents.get(c.get("parentId", "0")))
        if str(c.get("icon")) == icon and c.get("color") == color:
            continue
        api.call("POST", "/api/v1/transaction/categories/modify.json", {
            "id": c["id"], "name": c["name"], "parentId": c.get("parentId", "0"), "icon": icon, "iconType": 0,
            "color": color, "comment": c.get("comment", ""), "hidden": c.get("hidden", False)})
        changed += 1
    for a in flatten_accounts(api.call("GET", "/api/v1/accounts/list.json")):
        if a["name"] not in ACCOUNT_STYLE:
            continue
        icon, color = ACCOUNT_STYLE[a["name"]]
        if str(a.get("icon")) == icon and a.get("color") == color:
            continue
        api.call("POST", "/api/v1/accounts/modify.json", {
            "id": a["id"], "name": a["name"], "category": a["category"], "icon": icon, "iconType": 0,
            "color": color, "comment": a.get("comment", ""), "hidden": a.get("hidden", False),
            "creditCardStatementDate": a.get("creditCardStatementDate", 0),
            "clientSessionId": f"seed-restyle-{a['id']}"})
        changed += 1
    print(f"Restyled {changed} categories and accounts.")


def build_transactions(acc, cat, today):
    rnd = random.Random(20261217)
    txs = []

    def at(day, hour=12, minute=0):
        return day.replace(hour=hour, minute=minute)

    def add(kind, when, src, amount, category, comment, dst=None):
        if when.date() > today:
            return
        txs.append({"kind": kind, "when": when, "src": acc[src], "dst": acc[dst] if dst else None,
                    "amount": amount, "category": cat[category], "comment": comment})

    card_spend = {}  # (card, year, month) -> centavos, for bill payments

    def card(card_name, when, amount, category, comment):
        add(TX_EXPENSE, when, card_name, amount, category, comment)
        if when.date() <= today:
            key = (card_name, when.year, when.month)
            card_spend[key] = card_spend.get(key, 0) + amount

    installments = [
        # description, card, total, count, first number paid in Sept 2026, day
        ("Geladeira", "Cartão A (teste)", 359900, 18, 8, 10, ("Compras", "Eletrodomésticos")),
        ("Notebook", "Cartão B (teste)", 420000, 10, 3, 15, ("Compras", "Eletrônicos")),
        ("Sofá", "Cartão A (teste)", 240000, 12, 1, 18, ("Compras", "Casa")),
    ]

    for month in (9, 10, 11, 12):
        def d(day):
            return dt.datetime(2026, month, day, tzinfo=TZ)

        # Income and fixed bills on the checking account
        add(TX_INCOME, at(d(5), 9), "Corrente (teste)", 650000, ("Salário", "Salário"), "Salário")
        add(TX_EXPENSE, at(d(10), 9), "Corrente (teste)", 180000, ("Moradia", "Aluguel"), "Aluguel")
        add(TX_EXPENSE, at(d(10), 9, 5), "Corrente (teste)", 45000, ("Moradia", "Condomínio"), "Condomínio")
        add(TX_EXPENSE, at(d(15), 9), "Corrente (teste)", rnd.randint(17000, 26000), ("Contas da casa", "Luz"), "Conta de luz")
        add(TX_EXPENSE, at(d(12), 9), "Corrente (teste)", 11990, ("Contas da casa", "Internet"), "Internet")
        add(TX_EXPENSE, at(d(12), 9, 5), "Corrente (teste)", 5990, ("Contas da casa", "Celular"), "Plano do celular")
        add(TX_EXPENSE, at(d(16), 9), "Corrente (teste)", rnd.randint(6000, 9000), ("Contas da casa", "Água"), "Água")
        add(TX_TRANSFER, at(d(6), 10), "Corrente (teste)", 50000, ("Transferências", "Aporte"), "Aporte na reserva", "Reserva (teste)")
        add(TX_INCOME, at(d(28), 8), "Reserva (teste)", rnd.randint(9000, 11000), ("Rendimentos", "Reserva"), "Rendimento")

        # Company (Simples Nacional), same login, separate account and categories
        add(TX_INCOME, at(d(8), 11), "Conta PJ (teste)", rnd.choice([300000, 380000, 450000, 520000]), ("Receita da empresa", "Serviços"), "NF serviço")
        add(TX_EXPENSE, at(d(20), 9), "Conta PJ (teste)", 7690, ("Empresa", "DAS"), "DAS")
        add(TX_EXPENSE, at(d(3), 9), "Conta PJ (teste)", 8900, ("Empresa", "Ferramentas"), "Software")
        add(TX_TRANSFER, at(d(22), 9), "Conta PJ (teste)", 150000, ("Transferências", "Pró-labore"), "Pró-labore", "Corrente (teste)")

        # Card A: everyday spending
        for day in (2, 9, 16, 23, 30):
            card("Cartão A (teste)", at(d(day), 18), rnd.randint(15000, 42000), ("Alimentação", "Mercado"), "Mercado")
        for day in rnd.sample(range(1, 28), 3):
            card("Cartão A (teste)", at(d(day), 20), rnd.randint(4500, 9500), ("Alimentação", "Delivery"), "Delivery")
        for day in rnd.sample(range(1, 28), 2):
            card("Cartão A (teste)", at(d(day), 13), rnd.randint(6000, 16000), ("Alimentação", "Restaurante"), "Restaurante")
        for day in rnd.sample(range(1, 28), 6):
            card("Cartão A (teste)", at(d(day), 8, 30), rnd.randint(1500, 4500), ("Transporte", "Aplicativo"), "Corrida de app")
        for day in rnd.sample(range(1, 28), 2):
            card("Cartão A (teste)", at(d(day), 17), rnd.randint(2500, 9000), ("Saúde", "Farmácia"), "Farmácia")
        card("Cartão A (teste)", at(d(7), 7), 4490, ("Assinaturas", "Streaming"), "Streaming")
        card("Cartão A (teste)", at(d(7), 7, 5), 2190, ("Assinaturas", "Música"), "Música")
        card("Cartão A (teste)", at(d(1), 7), 9990, ("Saúde", "Academia"), "Academia")

        # Card B: fuel and occasional purchases
        for day in (4, 19):
            card("Cartão B (teste)", at(d(day), 19), rnd.randint(15000, 22000), ("Transporte", "Combustível"), "Gasolina")
        card("Cartão B (teste)", at(d(14), 15), rnd.randint(8000, 25000), ("Compras", "Roupas"), "Roupas")

        # Installments in progress (only the months shown, no backfill)
        for desc, card_name, total, count, first_no, day, category in installments:
            number = first_no + (month - 9)
            if number <= count:
                base, rest = divmod(total, count)
                amount = base + (1 if number <= rest else 0)
                card(card_name, at(d(day), 10), amount, category, f"{desc} {number}/{count}")

    # One-off events
    card("Cartão A (teste)", dt.datetime(2026, 10, 11, 14, tzinfo=TZ), 68000, ("Viagens", "Hospedagem"), "Pousada fim de semana")
    card("Cartão B (teste)", dt.datetime(2026, 11, 3, 16, tzinfo=TZ), 35000, ("Imprevistos", "Imprevistos"), "Conserto do carro")
    card("Cartão A (teste)", dt.datetime(2026, 12, 13, 11, tzinfo=TZ), 18000, ("Presentes", "Presentes"), "Presente de Natal")
    card("Cartão A (teste)", dt.datetime(2026, 11, 21, 15, tzinfo=TZ), 9000, ("Beleza", "Cabelo"), "Cabeleireiro")
    card("Cartão B (teste)", dt.datetime(2026, 10, 25, 20, tzinfo=TZ), 6400, ("Lazer", "Cinema"), "Cinema")
    card("Cartão A (teste)", dt.datetime(2026, 9, 27, 10, tzinfo=TZ), 12000, ("Pets", "Ração"), "Ração")

    # Bill payments: each month pays the previous month's card spending (simplified)
    for card_name, pay_day in (("Cartão A (teste)", 12), ("Cartão B (teste)", 27)):
        for month in (10, 11, 12):
            total = card_spend.get((card_name, 2026, month - 1), 0)
            if total:
                add(TX_TRANSFER, dt.datetime(2026, month, pay_day, 9, 30, tzinfo=TZ), "Corrente (teste)", total,
                    ("Transferências", "Pagamento de fatura"), f"Fatura {card_name.split(' (')[0]}", card_name)

    txs.sort(key=lambda t: t["when"])
    return txs


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--url", default="http://localhost:8080")
    ap.add_argument("--user", default="teste")
    ap.add_argument("--password-file", required=True)
    ap.add_argument("--today", default=None, help="YYYY-MM-DD; transactions after it are skipped")
    ap.add_argument("--restyle", action="store_true",
                    help="only update icons and colors of already seeded categories and accounts")
    args = ap.parse_args()

    today = dt.date.fromisoformat(args.today) if args.today else dt.datetime.now(TZ).date()
    api = Api(args.url)
    api.token = api.call("POST", "/api/authorize.json", {
        "loginName": args.user, "password": read_password(args.password_file)})["token"]

    if args.restyle:
        restyle(api)
        return

    acc = ensure_accounts(api)
    cat = ensure_categories(api)
    txs = build_transactions(acc, cat, today)

    for i, t in enumerate(txs):
        body = {"type": t["kind"], "categoryId": t["category"], "time": int(t["when"].timestamp()),
                "utcOffset": UTC_OFFSET_MIN, "sourceAccountId": t["src"], "sourceAmount": t["amount"],
                "destinationAccountId": t["dst"] or "0", "destinationAmount": t["amount"] if t["dst"] else 0,
                "comment": t["comment"], "tagIds": [], "pictureIds": [], "clientSessionId": f"seed-tx-{i}"}
        api.call("POST", "/api/v1/transactions/add.json", body)

    print(f"Seeded {len(acc)} accounts, {len(cat)} categories and {len(txs)} transactions up to {today}.")


if __name__ == "__main__":
    main()
