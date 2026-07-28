# Personal Spending Tracker & Insights Dashboard

Two containers, wired together with Docker Compose. No local installs of
Python, Go, or any library — only Docker is required on your machine.

```
spending-tracker/
├── Dockerfile               # Python container (pipeline + JupyterLab)
├── docker-compose.yml       # Runs both containers together
├── requirements.txt         # Python dependencies
├── data/                    # Shared volume: CSV/JSON files flow through here
├── scripts/
│   ├── generate_sample_data.py   # Step 1
│   ├── clean_data.py             # Step 2
│   ├── categorize.py             # Step 3
│   └── analyze.py                # Step 4
└── webapp/                  # Go container (Step 5: the website)
    ├── Dockerfile
    ├── go.mod
    ├── main.go
    └── templates/dashboard.html
```

## Run it

```bash
docker compose up --build
```

This builds and starts two containers:
- **pipeline** — Python + JupyterLab at http://localhost:8888
- **web** — Go dashboard at http://localhost:8080

## Generate and process the data

Run these one at a time (each depends on the previous step's output):

```bash
docker exec -it spending-pipeline python scripts/generate_sample_data.py
docker exec -it spending-pipeline python scripts/clean_data.py
docker exec -it spending-pipeline python scripts/categorize.py
docker exec -it spending-pipeline python scripts/analyze.py
```

## Verify it worked

1. **Check the files exist**: `ls data/` should show `transactions_raw.csv`,
   `transactions_clean.csv`, `transactions_categorized.csv`, `summary.json`.
2. **Check the Go API directly**: open `http://localhost:8080/api/summary`
   in your browser — you should see the same numbers as `data/summary.json`.
3. **Check the website**: open `http://localhost:8080` — you should see
   headline numbers, a category donut chart, a monthly trend line chart,
   top merchants, and recent transactions.
4. **Health check**: `http://localhost:8080/healthz` should return `ok`.

If the dashboard shows an error instead of your data, it almost always
means step 4 (`analyze.py`) hasn't been run yet inside the `pipeline`
container — the `web` container only reads files, it never generates them.

## Future steps

- Add a `/api/transactions?category=Food&month=2025-03` endpoint for
  interactive filtering
- Add month-over-month budget alerts (compare `mom_change_pct` to a
  threshold you set)
- Predict next month's spending with a simple linear regression in pandas
- Add authentication if you plan to host this somewhere public with real
  financial data
