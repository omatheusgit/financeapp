"""Minimal API client and fictitious user setup for the load test. Standard library only."""

import datetime as dt
import http.client
import json
import random
import threading
import time
import urllib.parse

UTC_OFFSET = -180  # America/Sao_Paulo
TZ = dt.timezone(dt.timedelta(minutes=UTC_OFFSET))
PASSWORD = "senha-de-carga-1"

INCOME, EXPENSE, TRANSFER = 2, 3, 4

# name -> (milliseconds) for every request, filled by all threads
TIMINGS = {}
SERVER_ERRORS = []
_lock = threading.Lock()


class ApiError(Exception):
    def __init__(self, status, code, message):
        super().__init__(f"HTTP {status} {code}: {message}")
        self.status, self.code = status, code


class Api:
    def __init__(self, host, port, token=None):
        self.host, self.port, self.token = host, port, token
        self.local = threading.local()

    def call(self, method, path, body=None, query=None, headers=None, raw=False):
        url = "/api" + path + ("?" + urllib.parse.urlencode(query) if query else "")
        head = {"Content-Type": "application/json", "X-Timezone-Offset": str(UTC_OFFSET),
                "X-Timezone-Name": "America/Sao_Paulo"}
        if self.token:
            head["Authorization"] = "Bearer " + self.token
        head.update(headers or {})
        data = json.dumps(body).encode() if body is not None else None
        start = time.monotonic()
        for attempt in (1, 2):
            conn = getattr(self.local, "conn", None)
            if conn is None:
                conn = self.local.conn = http.client.HTTPConnection(self.host, self.port, timeout=120)
            try:
                conn.request(method, url, data, head)
                res = conn.getresponse()
                text = res.read()
                break
            except (http.client.RemoteDisconnected, BrokenPipeError, ConnectionResetError):
                # only an idle keep-alive connection is retried
                self.local.conn = None
                if attempt == 2 or method != "GET":
                    raise
        ms = (time.monotonic() - start) * 1000
        with _lock:
            TIMINGS.setdefault(f"{method} {path}", []).append(ms)
            # Two devices changing the type of the same entry at once: the base refuses one with
            # "system is busy" and saves nothing, which the consistency checks confirm.
            busy_edit = res.status == 503 and path == "/v1/transactions/modify.json"
            if res.status >= 500 and not busy_edit:
                SERVER_ERRORS.append(f"{method} {path} -> {res.status} {text[:200]!r}")
        if raw:
            return res.status, text
        try:
            out = json.loads(text)
        except ValueError:
            raise ApiError(res.status, 0, text[:200]) from None
        if not out.get("success"):
            raise ApiError(res.status, out.get("errorCode"), out.get("errorMessage"))
        return out.get("result")

    def get(self, path, **query):
        return self.call("GET", path, query=query or None)

    def post(self, path, body, headers=None):
        return self.call("POST", path, body, headers=headers)


def when(year, month, day, hour=12):
    return int(dt.datetime(year, month, day, hour, tzinfo=TZ).timestamp())


def flatten(items, child):
    for item in items or []:
        yield item
        yield from flatten(item.get(child), child)


class User:
    """One fictitious user with accounts and categories, plus what the test expects of them."""

    def __init__(self, host, port, name, seed):
        self.name = name
        self.rnd = random.Random(seed)
        anonymous = Api(host, port)
        res = anonymous.post("/register.json", {
            "username": name, "email": f"{name}@example.com", "nickname": name, "password": PASSWORD,
            "language": "pt-BR", "defaultCurrency": "BRL", "firstDayOfWeek": 0, "categories": []})
        self.api = Api(host, port, res["token"])
        self.lock = threading.Lock()
        self.accounts = {}    # key -> id
        self.initial = {}     # id -> opening balance in centavos
        self.categories = {}  # type -> [sub category ids]
        self.parents = {}     # sub category id -> parent id
        self.txs = {}         # id -> request body of every transaction the test knows about
        self._create_accounts()
        self._create_categories()

    def _create_accounts(self):
        start = when(2026, 9, 1, 8)
        for key, category, balance, closing in (("checking", 2, 500000, 0), ("savings", 8, 1000000, 0),
                                                ("card", 3, 0, 5), ("card2", 3, 0, 20),
                                                ("company", 2, 200000, 0)):
            res = self.api.post("/v1/accounts/add.json", {
                "name": f"{key} {self.name}", "category": category, "type": 1, "icon": "1", "color": "1e88e5",
                "currency": "BRL", "balance": str(balance), "balanceTime": start if balance else 0,
                "creditCardStatementDate": closing})
            self.accounts[key] = res["id"]
            self.initial[res["id"]] = balance

    def _create_categories(self):
        # API category types: 1 income, 2 expense, 3 transfer
        for tx_type, cat_type, parents in ((INCOME, 1, 2), (EXPENSE, 2, 5), (TRANSFER, 3, 1)):
            self.categories[tx_type] = []
            for p in range(parents):
                parent = self.api.post("/v1/transaction/categories/add.json", {
                    "name": f"Grupo {cat_type}-{p}", "type": cat_type, "parentId": "0", "icon": "1",
                    "color": "607d8b"})["id"]
                for c in range(2):
                    child = self.api.post("/v1/transaction/categories/add.json", {
                        "name": f"Item {cat_type}-{p}-{c}", "type": cat_type, "parentId": parent, "icon": "1",
                        "color": "607d8b"})["id"]
                    self.categories[tx_type].append(child)
                    self.parents[child] = parent

    def random_tx(self, months=((2026, 10), (2026, 11), (2026, 12))):
        r = self.rnd
        kind = r.choices((EXPENSE, INCOME, TRANSFER), (70, 15, 15))[0]
        src = r.choice(list(self.accounts.values()))
        dst = "0"
        if kind == TRANSFER:
            dst = r.choice([a for a in self.accounts.values() if a != src])
        year, month = r.choice(months)
        amount = r.randint(100, 90000)
        return {"type": kind, "categoryId": r.choice(self.categories[kind]),
                "time": when(year, month, r.randint(1, 20), r.randint(1, 22)), "utcOffset": UTC_OFFSET,
                "sourceAccountId": src, "sourceAmount": amount, "destinationAccountId": dst,
                "destinationAmount": amount if kind == TRANSFER else 0,
                "comment": f"teste {r.randint(1, 10 ** 9)}", "tagIds": [], "pictureIds": []}

    def add_tx(self, body=None):
        body = body or self.random_tx()
        tx_id = self.api.post("/v1/transactions/add.json", body)["id"]
        with self.lock:
            self.txs[tx_id] = body
        return tx_id

    # ---- what the server says ----

    def server_accounts(self):
        return {a["id"]: a for a in flatten(self.api.get("/v1/accounts/list.json"), "subAccounts")}

    def server_txs(self):
        return self.api.get("/v1/transactions/list/all.json", start_time=0, end_time=0,
                            trim_account="true", trim_category="true", trim_tag="true")
