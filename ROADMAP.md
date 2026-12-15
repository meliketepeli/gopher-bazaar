# Roadmap

Ideas are tracked as GitHub issues with the `challenge` or `enhancement` label. Contributions to any item are welcome.

## v0.2: more Go-specific bugs
- [ ] GB-26 Server-side template injection (`text/template` in e-mail preview)
- [ ] GB-27 XXE / billion laughs via `encoding/xml` supplier import
- [ ] GB-28 Timing attack on API key comparison (`==` instead of `subtle.ConstantTimeCompare`)
- [ ] GB-29 GraphQL introspection and batching abuse
- [ ] GB-30 Zip slip in product image bulk upload

## AI / LLM track (started in v0.2 with Gophy, GB-21 … GB-25)
- [ ] LLM10:2026 Improper Output Handling: render Gophy's answers as HTML/Markdown (XSS and data exfiltration through image links)
- [ ] LLM08:2026 Hidden Context Exposure: a RAG "help centre" whose vector store mixes public and staff-only documents
- [ ] LLM06:2026 Unbounded Consumption: no rate or token limits on the chat API
- [ ] Secure-mode Gophy: tools that check authorisation in code, human confirmation for refunds, untrusted data clearly fenced

## v0.3: learn by diffing
- [ ] `SECURE=true` mode: each handler has a fixed counterpart, so the same request can be compared against both versions
- [ ] `docs/` page per challenge showing the vulnerable and fixed code side by side

## v0.4: benchmark and labs
- [ ] Built-in scoreboard with flag submission
- [ ] Benchmark harness: run a scanner or AI agent, score results as JSON and SARIF
- [ ] Helm chart and Kind setup for isolated multi-user labs
- [ ] Prebuilt multi-arch images on GHCR

## Ongoing
- [ ] More languages (contributions welcome next to `README.tr.md`)
- [ ] Video walkthroughs for easy challenges
