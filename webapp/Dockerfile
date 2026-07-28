FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY . .
RUN test -f templates/dashboard.html || (echo "ERROR: templates/dashboard.html not found in build context" && exit 1)
RUN CGO_ENABLED=0 go build -o /dashboard .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /dashboard /app/dashboard
EXPOSE 8080
ENV SUMMARY_PATH=/data/summary.json
ENV TRANSACTIONS_PATH=/data/transactions_categorized.csv
ENV PORT=8080
CMD ["/app/dashboard"]