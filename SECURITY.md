# Security policy

RepoPilot is pre-release software. Its current API is intended only for a developer's own machine and binds to localhost by default. The Compose deployment also publishes only on localhost. Do not expose this version to a network or analyze sensitive repositories on a shared host.

To report a vulnerability, open a private security advisory on the repository hosting RepoPilot once that repository exists, or contact the maintainer privately. Do not publish exploit details until a fix can be prepared. No response SLA is promised yet.

Current controls include read-only scanning, path and symlink checks, file and byte limits, sensitive-file exclusions, no repository script execution, local binding, cross-origin checks for analysis creation, and source hash checks before preview. Remaining risks include symlink races, incomplete nested `.gitignore` handling, unauthenticated local API access, in-memory result retention, and lack of a worker sandbox. See [docs/THREAT_MODEL.md](docs/THREAT_MODEL.md).
