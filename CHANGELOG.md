# Changelog

## 0.1.0 - 2026-12-26

Initial release.

### Added

- `walk` mode: breadth-first crawl of .onion links through a SOCKS5 proxy with
  depth, page cap, concurrency and per request timeout controls, tree output
  with visited/failed/skipped counts, and JSON support.
- `check` mode: concurrent availability probes for .onion URL lists reporting
  online/offline verdicts with status code, page title and response time.
- `links` mode: offline href and title extraction from saved HTML with
  dedupe, fragment stripping and relative link resolution.
- SOCKS5 client implementing the RFC 1928 greeting, CONNECT request and reply
  parsing plus the RFC 1929 username/password authentication method.
- Shared flags across modes: `--url`, `--depth`, `--max`, `-f`, `-c`, `-t`,
  `--proxy`, `--proxy-auth`, `--json`, `-o`, `-q`, `-version`.
- Offline test suite with in-process fake SOCKS5 and HTTP servers, including
  byte-level RFC 1928 handshake checks, proxy authentication cases, timeout
  handling and end-to-end CLI scenarios.
