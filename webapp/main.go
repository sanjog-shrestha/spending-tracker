package main

import (
	"embed"
	"encoding/csv"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
)

//go:embed templates/*.html
var templateFS embed.FS

var (
	summaryPath = getEnv("SUMMARY_PATH", "/data/summary.json")
	txPath      = getEnv("TRANSACTIONS_PATH", "/data/transactions_categorized.csv")
	tmpl        = mustLoadTemplates()
)

func mustLoadTemplates() *template.Template {
	t, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		log.Println("FATAL: failed to load templates:", err)
		log.Println("Files actually embedded in this binary:")
		count := 0
		fs.WalkDir(templateFS, ".", func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				log.Println("  -", path)
				count++
			}
			return nil
		})
		if count == 0 {
			log.Println("  (none — templates/ was empty or missing at build time.")
			log.Println("   Rebuild with: docker compose build --no-cache web)")
		}
		log.Fatal("cannot start without a valid template")
	}
	return t
}

type Summary struct {
	TotalSpent      float64            `json:"total_spent"`
	TotalIncome     float64            `json:"total_income"`
	AvgMonthlySpend float64            `json:"avg_monthly_spend"`
	ByCategory      map[string]float64 `json:"by_category"`
	ByMonth         map[string]float64 `json:"by_month"`
	MomChangePct    map[string]float64 `json:"mom_change_pct"`
	TopMerchants    map[string]float64 `json:"top_merchants"`
}

type KV struct {
	Key   string
	Value float64
}

type Transaction struct {
	Date, Description, Category string
	Amount                      float64
}

type PageData struct {
	TotalSpent, TotalIncome, AvgMonthlySpend, NetSavings float64
	ByCategory, ByMonth, TopMerchants                    []KV
	RecentTx                                             []Transaction
	CategoryJSON, MonthJSON                              template.JS
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadSummary() (Summary, error) {
	var s Summary
	b, err := os.ReadFile(summaryPath)
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, &s)
}

func loadTransactions(limit int) ([]Transaction, error) {
	f, err := os.Open(txPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil || len(records) < 2 {
		return nil, err
	}
	header := records[0]
	col := func(name string) int {
		for i, h := range header {
			if h == name {
				return i
			}
		}
		return -1
	}
	dateIdx, descIdx, amtIdx, catIdx := col("date"), col("description"), col("amount"), col("category")
	rows := records[1:]
	start := 0
	if len(rows) > limit {
		start = len(rows) - limit
	}
	var out []Transaction
	for _, row := range rows[start:] {
		amt, _ := strconv.ParseFloat(row[amtIdx], 64)
		out = append(out, Transaction{row[dateIdx], row[descIdx], row[catIdx], amt})
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func sortedByValueDesc(m map[string]float64) []KV {
	out := make([]KV, 0, len(m))
	for k, v := range m {
		out = append(out, KV{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Value > out[j].Value })
	return out
}

func sortedByKey(m map[string]float64) []KV {
	out := make([]KV, 0, len(m))
	for k, v := range m {
		out = append(out, KV{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	summary, err := loadSummary()
	if err != nil {
		http.Error(w, "could not load summary.json — has the pipeline run yet? ("+err.Error()+")", 500)
		return
	}
	txs, _ := loadTransactions(25)
	byCategory := sortedByValueDesc(summary.ByCategory)
	byMonth := sortedByKey(summary.ByMonth)
	catJSON, _ := json.Marshal(byCategory)
	monthJSON, _ := json.Marshal(byMonth)

	data := PageData{
		TotalSpent: summary.TotalSpent, TotalIncome: summary.TotalIncome,
		AvgMonthlySpend: summary.AvgMonthlySpend,
		NetSavings:      summary.TotalIncome - summary.TotalSpent,
		ByCategory:      byCategory, ByMonth: byMonth,
		TopMerchants: sortedByValueDesc(summary.TopMerchants),
		RecentTx:     txs,
		CategoryJSON: template.JS(catJSON), MonthJSON: template.JS(monthJSON),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl.ExecuteTemplate(w, "dashboard.html", data)
}

func apiSummaryHandler(w http.ResponseWriter, r *http.Request) {
	b, err := os.ReadFile(summaryPath)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

func healthHandler(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", dashboardHandler)
	mux.HandleFunc("/api/summary", apiSummaryHandler)
	mux.HandleFunc("/healthz", healthHandler)
	port := getEnv("PORT", "8080")
	log.Printf("Spending dashboard listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
