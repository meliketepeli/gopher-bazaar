# Contributing to Gopher Bazaar

Thanks for helping make Go security training better! 🐹

## Ways to help

- **New challenges.** A realistic Go mistake not yet covered (e.g. template injection, insecure gob/JSON handling, timing attacks, XXE via `encoding/xml`, HTTP request smuggling via reverse proxy, GraphQL issues…).
- **Fix unintended bugs.** Crashes, broken pages, a challenge that can't be solved, or one with an unintended shortcut.
- **Write-ups and translations.** Improve hints, solutions or add a new language next to `README.tr.md`.
- **Tooling.** Better verify scripts, scanner/agent benchmark harnesses, Helm/Kind setups for isolated labs.

Look for issues labelled [`good first issue`](https://github.com/meliketepeli/gopher-bazaar/labels/good%20first%20issue) and [`help wanted`](https://github.com/meliketepeli/gopher-bazaar/labels/help%20wanted).

## Development setup

```bash
docker compose up -d mongo            # or any local MongoDB
MONGO_URI=mongodb://localhost:27017 RESET_DB=true go run ./cmd/server
go vet ./... && go test ./...
./scripts/verify.sh                    # all challenges must pass
```

(If you start only the `mongo` service, publish its port temporarily, e.g. `docker run -p 127.0.0.1:27017:27017 mongo:7`.)

## Adding a challenge: checklist

1. Pick the next free ID `GB-xx`.
2. Implement it in the most natural place under `internal/` and mark the vulnerable line(s) with a `// GB-xx:` comment explaining the flaw.
3. Make it **realistic**: the kind of code a real developer could ship. Avoid `if input == "magic" { leak() }` style puzzles.
4. Add it to `internal/challenges/catalog.go` (OWASP 2021 category, CWE, difficulty).
5. Add a section with 1–2 progressive hints to `docs/CHALLENGES.md`.
6. Add an exploit **and a correct fix** to `solutions/README.md`.
7. Add an automated check to `scripts/verify.sh`.
8. Keep it safe for the person running it: nothing that reaches beyond the container or the local network by default.
9. All content must be original. Do not copy challenges, text or assets from other projects.

## Pull requests

- One topic per PR; keep diffs focused.
- `go vet`, `go test` and `scripts/verify.sh` must pass (CI runs all three).
- Format with `gofmt`.
- Describe *why*, not only *what*. For challenges, include the intended solution path.
- **Do not "fix" intentional vulnerabilities**: CI will fail on purpose.

## Commit messages

Short imperative subject (`Add GB-21 template injection in email preview`), optional body.

## Code of Conduct

By participating you agree to the [Code of Conduct](CODE_OF_CONDUCT.md).
