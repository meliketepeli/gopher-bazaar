# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/gopher-bazaar ./cmd/server

FROM alpine:3.25
# BusyBox in the base image provides ping (used by the vulnerable admin diagnostics page).
RUN adduser -D -H bazaar
WORKDIR /app
COPY --from=build /out/gopher-bazaar /app/gopher-bazaar
COPY data /app/data
RUN chown -R bazaar /app/data
USER bazaar
ENV ADDR=:8080 INVOICE_DIR=/app/data/invoices
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/gopher-bazaar"]
