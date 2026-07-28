import json 
import pandas as  pd

def main():
    df = pd.read_csv("data/transactions_categorized.csv", parse_dates=["date"])
    spend_df = df[df["amount"] < 0].copy()
    spend_df["amount"] = spend_df["amount"].abs()
    
    by_category = spend_df.groupby("category")["amount"].sum().round(2)
    by_month = spend_df.groupby("year_month")["amount"].sum().sort_index().round(2)
    top_merchants = spend_df.groupby("description")["amount"].sum().sort_values(ascending=False).head(10).round(2)
    mom_change = (by_month.pct_change().round(4) * 100).fillna(0)
    
    summary = {
        "total_spent": round(spend_df["amount"].sum(), 2),
        "total_income": round(df[df["amount"] > 0]["amount"].sum(), 2),
        "avg_monthly_spend": round(by_month.mean(), 2),
        "by_category": by_category.to_dict(),
        "by_month": by_month.to_dict(),
        "mom_change_pct": mom_change.to_dict(),
        "top_merchants": top_merchants.to_dict(),
    }
    with open("data/summary.json", "w") as f:
        json.dump(summary, f, indent=2)