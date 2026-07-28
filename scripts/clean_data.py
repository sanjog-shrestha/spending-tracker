import pandas as pd

def clean_dates(df):
    df["date"] = pd.to_datetime(df["date"], format="mixed")
    return df 

def clean_descriptions(df):
    df["description"] = df["description"].fillna("UNKNOWN")
    df["description"] = df["description"].str.strip()
    df["description_clean"] = df["description"].str.lower()
    return df

def add_time_columns(df):
    df["year"] = df["date"].dt.year
    df["month"] = df["date"].dt.month
    df["year_month"] = df["date"].dt.to_period("M").astype(str)
    return df 

def main():
    df = pd.read_csv("data/transactions_raw.csv")
    df = clean_dates(df)
    df = clean_descriptions(df)
    df = add_time_columns(df)
    df = df.sort_values("date").reset_index(drop=True)
    df.to_csv("data/transactions_clean.csv", index=False)