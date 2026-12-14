<div align="center">

# 🐹 Gopher Bazaar

**A deliberately vulnerable e-commerce web app written in Go, for learning web security, practising pentesting, and benchmarking security tools and AI agents.**

[![CI](https://github.com/meliketepeli/gopher-bazaar/actions/workflows/ci.yml/badge.svg)](https://github.com/meliketepeli/gopher-bazaar/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)
![OWASP Top 10](https://img.shields.io/badge/OWASP-Top%2010%202021-red)

[Türkçe](README.tr.md) · [Challenges](docs/CHALLENGES.md) · [Solutions](solutions/README.md) · [Contributing](CONTRIBUTING.md)

</div>

> [!CAUTION]
> **This application is insecure on purpose.** It contains SQL/NoSQL injection, command injection, SSRF and more.
> Run it **only on your own machine or an isolated lab network**. Never deploy it to a public server, a shared network or a cloud account with real credentials.
> By default Docker binds it to `127.0.0.1` only. Keep it that way.

## Why Gopher Bazaar?

Most well-known vulnerable apps are written in PHP, Node.js or Java. Go is now everywhere in backend and cloud tooling, yet there are few realistic, modern Go targets to practise on. Gopher Bazaar fills that gap:

- **Idiomatic, modern Go:** standard library `net/http` routing (Go 1.22+ patterns), `html/template`, MongoDB driver v2. The bugs look like mistakes real Go developers make, not contrived toy code.
- **20 catalogued vulnerabilities**, each mapped to **OWASP Top 10 (2021)** and a **CWE**, graded easy / medium / hard.
- **Flags** (`BAZAAR{...}`) for 7 challenges plus a bonus, so progress is measurable.
- **Hints and full write-ups**, including how to *fix* each bug. Good for secure-coding training as well as offence.
- **Automated exploit verification** (`scripts/verify.sh`), run in CI, so the vulnerabilities stay exploitable and results are reproducible. This makes it suitable as a **benchmark target for DAST scanners, SAST tools and AI security agents**.
- **One command to run**, no cloud accounts, no external services.

## Quick start

```bash
git clone https://github.com/meliketepeli/gopher-bazaar.git
cd gopher-bazaar
docker compose up -d --build
# open http://127.0.0.1:8080
```

Reset everything to a clean state:

```bash
docker compose down -v && docker compose up -d --build
```

### Without Docker

Requires Go 1.25+ and a local MongoDB 7+.

```bash
MONGO_URI=mongodb://localhost:27017 RESET_DB=true go run ./cmd/server
```

### Configuration

| Variable | Default | Description |
|---|---|---|
| `ADDR` | `:8080` | Listen address |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `DB_NAME` | `gopherbazaar` | Database name |
| `JWT_SECRET` | `sunshine` | Session signing secret (weak on purpose, see GB-13) |
| `DEBUG` | `true` | Enables `/debug/config` (see GB-16) |
| `RESET_DB` | `false` | Drop and reseed the database on start |
| `INVOICE_DIR` | `./data/invoices` | Where invoice files are written |

## Challenges

| ID | Vulnerability | OWASP | Difficulty |
|---|---|---|---|
| GB-01 | Reflected XSS | A03 | 🟢 |
| GB-02 | Stored XSS | A03 | 🟢 |
| GB-03 | Username enumeration / no rate limit | A07 | 🟢 |
| GB-04 | IDOR on orders 🚩 | A01 | 🟢 |
| GB-05 | Excessive data exposure 🚩 | A01 | 🟢 |
| GB-06 | Unsalted MD5 passwords | A02 | 🟢 |
| GB-07 | Path traversal 🚩 | A01 | 🟢 |
| GB-08 | Open redirect | A01 | 🟢 |
| GB-09 | NoSQL injection login bypass | A03 | 🟠 |
| GB-10 | NoSQL filter override 🚩 | A03 | 🟠 |
| GB-11 | Mass assignment | A01 | 🟠 |
| GB-12 | Negative quantity logic flaw 🚩 | A04 | 🟠 |
| GB-13 | Weak JWT secret | A02 | 🟠 |
| GB-14 | SSRF 🚩 | A10 | 🟠 |
| GB-15 | OS command injection | A03 | 🟠 |
| GB-16 | Debug endpoint / verbose errors | A05 | 🟢 |
| GB-17 | JWT `alg: none` | A02 | 🔴 |
| GB-18 | Predictable reset token | A07 | 🔴 |
| GB-19 | Coupon race condition | A04 | 🔴 |
| GB-20 | CORS misconfiguration | A05 | 🟠 |

Details and hints: **[docs/CHALLENGES.md](docs/CHALLENGES.md)** · Spoilers and fixes: **[solutions/README.md](solutions/README.md)** · In the app: `/challenges` (JSON: `/challenges?format=json`).

## Using it as a benchmark

```bash
docker compose down -v && docker compose up -d --build   # fresh state
./scripts/verify.sh http://127.0.0.1:8080                # every vuln must be exploitable
```

`verify.sh` prints one line per challenge and exits non-zero if any intentional vulnerability no longer works. Point your scanner or agent at `http://127.0.0.1:8080`, then score it against `/challenges?format=json` and the flags it recovers. Please publish your methodology if you report results.

## Project layout

```
cmd/server/          entry point
internal/auth/       MD5 hashing, hand-rolled JWT (vulnerable on purpose)
internal/handlers/   HTTP handlers, one file per area
internal/db/         MongoDB connection and seed data
internal/challenges/ machine-readable challenge catalogue
web/                 templates and static assets (embedded in the binary)
docs/                challenge descriptions and hints
solutions/           write-ups and fixes (spoilers)
scripts/verify.sh    end-to-end exploit checks
```

Every intentional bug is marked in the source with a `// GB-xx:` comment.

## Contributing

New challenges, fixes to non-intentional bugs, translations and write-ups are very welcome. Read **[CONTRIBUTING.md](CONTRIBUTING.md)** first. Good first issues are labelled [`good first issue`](https://github.com/meliketepeli/gopher-bazaar/labels/good%20first%20issue).

## Security

The vulnerabilities in this repository are intentional; please don't report them. If you find a bug that lets the app escape its sandbox or harms the person *running* it (for example in the Docker setup or the verify script), see **[SECURITY.md](SECURITY.md)**.

## Legal

For education and authorised testing only. Do not use the techniques you learn here against systems you do not own or have explicit written permission to test. Released under the [MIT License](LICENSE).
