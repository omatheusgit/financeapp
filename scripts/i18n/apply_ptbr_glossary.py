#!/usr/bin/env python3
"""Apply financeapp's plain-language glossary to the pt-BR locale.

The upstream pt-BR translation uses accounting terms (Receita, Despesa,
Transação). financeapp uses everyday words instead (Entrada, Saída,
Movimentação). All replacements keep the grammatical gender (feminine),
so surrounding articles and adjectives stay correct.

It also fills strings that upstream left in English, using
scripts/i18n/ptbr_missing.json. A string is filled only while its pt-BR value
is still identical to the English key, so upstream translations win.

Only translation values are changed, never keys. The script is idempotent,
so it can be re-run after every upstream sync:

    python3 scripts/i18n/apply_ptbr_glossary.py
"""

import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
LOCALE = HERE.parents[1] / "src" / "locales" / "pt_BR.json"
MISSING = HERE / "ptbr_missing.json"

# Order matters: plurals before singulars.
GLOSSARY = [
    ("Receitas", "Entradas"),
    ("Receita", "Entrada"),
    ("receitas", "entradas"),
    ("receita", "entrada"),
    ("Despesas", "Saídas"),
    ("Despesa", "Saída"),
    ("despesas", "saídas"),
    ("despesa", "saída"),
    ("Transações", "Movimentações"),
    ("Transação", "Movimentação"),
    ("transações", "movimentações"),
    ("transação", "movimentação"),
]

PATTERNS = [(re.compile(r"(?<!\w)" + re.escape(src) + r"(?!\w)"), dst) for src, dst in GLOSSARY]


def apply(text: str) -> str:
    for pattern, dst in PATTERNS:
        text = pattern.sub(dst, text)
    return text


def walk(node, missing):
    if isinstance(node, dict):
        result = {}
        for key, value in node.items():
            if isinstance(value, str) and value == key and key in missing:
                value = missing[key]
            result[key] = walk(value, missing)
        return result
    if isinstance(node, list):
        return [walk(value, missing) for value in node]
    if isinstance(node, str):
        return apply(node)
    return node


def main() -> int:
    original = LOCALE.read_text(encoding="utf-8")
    data = json.loads(original)
    missing = json.loads(MISSING.read_text(encoding="utf-8"))
    updated = json.dumps(walk(data, missing), ensure_ascii=False, indent=4) + "\n"
    if updated == original:
        print("pt_BR.json already up to date")
        return 0
    LOCALE.write_text(updated, encoding="utf-8")
    print("pt_BR.json updated")
    return 0


if __name__ == "__main__":
    sys.exit(main())
