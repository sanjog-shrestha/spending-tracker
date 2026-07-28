import pandas as pd

KEYWORD_MAP = {
    "whole foods": "Groceries", "netflix": "Entertainment",
    "shell": "Transport", "uber": "Transport", "rent": "Rent",
    "chipotle": "Food", "starbucks": "Food", "amazon": "Shopping",
    "electric": "Utilities", "gym": "Health", "payroll": "Income",
}

def categorize_row(description_clean):
    if not isinstance(description_clean, str):
        return "Uncategorized"
    for keyword, category in KEYWORD_MAP.items():
        if keyword in description_clean:
            return category
    return "Uncategorized"

def main():
    df = pd.read_csv("data/transactions_clean.csv")
    df["category"] = df["description_clean"].apply(categorize_row)
    df.to_csv("data/transactions_categorized.csv", index=False)