# Security Policy

## Intentional vulnerabilities

Gopher Bazaar is **deliberately vulnerable**. Everything listed in [`docs/CHALLENGES.md`](docs/CHALLENGES.md) and marked with a `// GB-xx:` comment in the source is intentional. **Please do not report these**, and please do not open pull requests that fix them. If you think a challenge is broken (no longer exploitable, or exploitable in an unintended easier way), open a normal issue using the *Challenge problem* template.

## What we do want to hear about

Report privately if you find something that puts **the person running Gopher Bazaar** at risk beyond what the documentation describes, for example:

- the default Docker setup exposing the app or database beyond `127.0.0.1`;
- a way for the app to harm the host outside its container;
- a vulnerability in `scripts/verify.sh` or the CI workflows;
- real secrets or credentials accidentally committed to the repository;
- a compromised or malicious dependency.

## How to report

Use GitHub's **private vulnerability reporting**: *Security* tab → *Report a vulnerability*. We aim to acknowledge reports within 7 days. Please do not disclose publicly until a fix is released.

## Supported versions

Only the latest release on the `main` branch is supported.

## Safe use

- Run only on localhost or an isolated lab network / VM.
- Never deploy to a public host or reuse real passwords in the app.
- Reset the environment (`docker compose down -v`) after each session.
