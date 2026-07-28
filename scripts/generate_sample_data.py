import random, csv
from datetime import date, timedelta
from faker import Faker

fake = Faker()
random.seed(42)

MERCHANTS = {
    "Whole Foods": "Groceries", "whole foods market": "Groceries",
    "Netflix": "Entertainment", "Shell Gas Station": "Transport",
    "Landlord Rent Payment": "Rent", "Chipotle": "Food",
    "Amazon.com": "Shopping", "Electric Company": "Utilities",
    "Gym Membership": "Health",
}
DATE_FORMATS = ["%Y-%m-%d", "%m/%d/%Y", "%d-%m-%Y"] 

def random_date(start, end):
    delta = (end - start).days
    return start + timedelta(days=random.randint(0, delta))

def make_row(start, end):
    merchant = random.choice(list(MERCHANTS.keys()))
    category = MERCHANTS[merchant]
    amount = -round(random.uniform(10, 150), 2)
    d = random_date(start, end)
    date_str = d.strftime(random.choice(DATE_FORMATS))
    return [date_str, merchant, amount]

def main():
    rows = [make_row(date(2025,1,1), date(2025,12,31)) for _ in range(1500)]
    with open("data/transactions_raw.csv", "w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["date", "description", "amount"])
        writer.writerows(rows)

if __name__ == "__main__":
    main()