#!/usr/bin/env python3
"""Load and consistency test with FICTITIOUS users. See docs/runbooks/carga.md."""

import argparse
import concurrent.futures as cf
import sys
import time
import urllib.parse

import checks
import scenarios
from client import TIMINGS, SERVER_ERRORS, User


def timing_table(limit=14):
    rows = []
    for path, values in TIMINGS.items():
        values = sorted(values)
        p95 = values[min(len(values) - 1, int(len(values) * 0.95))]
        rows.append((p95, values[-1], len(values), path))
    rows.sort(reverse=True)
    print(f"\n{'p95 ms':>8} {'max ms':>8} {'calls':>7}  slowest endpoints (under load)")
    for p95, worst, count, path in rows[:limit]:
        print(f"{p95:8.0f} {worst:8.0f} {count:7d}  {path}")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--url", default="http://127.0.0.1:18090", help="a throwaway instance with an empty database")
    ap.add_argument("--users", type=int, default=8)
    ap.add_argument("--ops", type=int, default=150, help="random add/edit/delete operations per user")
    ap.add_argument("--volume", type=int, default=5000, help="extra transactions of the heavy user")
    ap.add_argument("--seed", type=int, default=1)
    args = ap.parse_args()

    url = urllib.parse.urlparse(args.url)
    if url.hostname not in ("127.0.0.1", "localhost"):
        sys.exit("The load test writes and deletes a lot: run it only against a local throwaway instance.")

    started = time.monotonic()
    stamp = format(int(time.time()) % 10 ** 7, "d")

    def new_user(i):
        return User(url.hostname, url.port, f"carga{stamp}u{i}", args.seed * 1000 + i)

    with cf.ThreadPoolExecutor(args.users) as pool:
        users = list(pool.map(new_user, range(args.users)))

        def step(label, fn):
            t0, before = time.monotonic(), len(checks.FAILURES)
            list(pool.map(fn, users))
            print(f"{label}: {time.monotonic() - t0:.0f}s, {len(checks.FAILURES) - before} failures", flush=True)

        step("random add, edit and delete", lambda u: scenarios.random_routine(u, args.ops))
        step("finance modules", scenarios.module_routine)
        step("same user on two devices", scenarios.concurrent_routine)

    scenarios.isolation(users[0], users[1])
    print("isolation between users done", flush=True)
    scenarios.volume(users[0], args.volume)
    print("volume done", flush=True)
    scenarios.undo_and_erase(users[-1])
    print("undo and erase done", flush=True)

    timing_table()
    for error in SERVER_ERRORS[:20]:
        checks.check("server error", False, error)
    print(f"\n{checks.PASSED[0]} checks passed, {len(checks.FAILURES)} failed, "
          f"{len(SERVER_ERRORS)} HTTP 5xx, {time.monotonic() - started:.0f}s")
    for failure in checks.FAILURES[:60]:
        print("FAIL", failure)
    sys.exit(1 if checks.FAILURES else 0)


if __name__ == "__main__":
    main()
