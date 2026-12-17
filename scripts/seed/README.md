# Fictitious seed data

`seed_fake_data.py` fills a test instance with about four months (Sep to Dec 2026) of invented data, so the base can be judged with realistic volume. Issue #9.

- 5 accounts: checking, savings reserve, two credit cards, company (PJ) account.
- Category tree from the plan, plus "Empresa" (DAS, tools, suppliers), income categories and transfer categories ("Pagamento de fatura", "Aporte", "Pró-labore").
- About 160 transactions: salary, rent and bills, groceries, delivery, rides, fuel, subscriptions, three installment purchases in progress ("Geladeira 8/18" onward, no backfill), card bill payments as transfers, company revenue, DAS and pró-labore.
- Fixed random seed, so every run produces the same data. It stops without changes if "Reserva (teste)" already exists.

Every name and amount is invented. Never run it against an instance with real data.

```sh
python3 scripts/seed/seed_fake_data.py --url http://localhost:8080 --user teste \
  --password-file ~/teste-ezbk/credenciais.txt
```
