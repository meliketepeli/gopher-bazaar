# Changelog

All notable changes are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [0.1.0] - 2026-12-14

### Added
- Initial release: Go 1.25 web shop with MongoDB, Docker Compose setup bound to localhost.
- 20 intentional vulnerabilities (GB-01 … GB-20) mapped to OWASP Top 10 2021 and CWE, 7 flags plus an admin bonus flag.
- Challenge catalogue (`/challenges`, `/challenges?format=json`, `docs/CHALLENGES.md`), hints and full write-ups with fixes.
- `scripts/verify.sh` end-to-end exploit verification, run in CI.
