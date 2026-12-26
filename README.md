# onionwalk

Tor hidden service crawler walking .onion links through a SOCKS5 proxy for authorised darknet research (Go)

onionwalk is a single static Go binary with three modes: it walks onion sites
by following .onion links through a SOCKS5 proxy, it checks a list of onion
addresses for availability, and it extracts links from saved HTML offline.
It has zero third-party dependencies and ships an offline test suite.

## Scope

onionwalk is built for authorised security research. Crawl and probe only onion
services you own or have explicit permission to assess. You are responsible for
complying with the laws of your jurisdiction.

## How it works

- A minimal SOCKS5 client implements RFC 1928: it sends a greeting offering the
  no-authentication and username/password methods, performs the RFC 1929
  user/pass subnegotiation when the proxy picks it, then sends a CONNECT
  request with the target as a domain-name address and parses the reply.
- HTTP/1.1 requests are issued over that tunnel with the standard net/http
  stack. Onion services are plain HTTP; https URLs work too because TLS is
  layered on the same tunnel.
- Links are extracted from the response body with regular expressions over the
  `href` attribute of anchor tags, resolved against the page URL, deduplicated
  and filtered to `.onion` hosts for crawling.
- The walker runs a level-by-level breadth-first search that stays on .onion
  hosts, honours a page cap, a depth cap, a concurrency limit and a per request
  timeout.

A local Tor SOCKS5 endpoint (default `127.0.0.1:9050`) must be reachable for
the `walk` and `check` modes.

## Install

```bash
go install github.com/fecailabs/onionwalk@latest
```

Build from source:

```bash
git clone https://github.com/fecailabs/onionwalk
cd onionwalk
go build -o onionwalk .
```

## Modes

### walk

Breadth-first crawl starting at a seed onion URL. Only links to .onion hosts
are followed; external links are recorded as excluded. Pages are deduplicated
across the whole walk and the total page count is capped.

```console
$ onionwalk walk --url http://foo.onion/ --depth 2 --max 30 -c 4
http://foo.onion/
├── http://a.onion/
│   └── http://d.onion/
├── http://b.onion/
└── http://c.onion/

visited 5, failed 0, skipped 3 (depth 2, max 30)
```

### check

Reads a list file with one onion URL per line (blank lines and `#` comments
are skipped) and probes each address concurrently through the proxy. Any HTTP
response counts as online, including error statuses; transport and timeout
failures count as offline. Status code, page title and response time are
reported.

```console
$ onionwalk check -f list.txt -t 20s -c 8
online   http://good.onion/  200  812.4ms  Good Onion
offline  http://slow.onion/  -    20003.1ms  fetch http://slow.onion/: context deadline exceeded

checked 2, online 1, offline 1
```

### links

Offline extraction of links and title from a saved HTML file. Links are
deduplicated, `href` fragments and non-http schemes are dropped, and relative
links are resolved when `--url` provides the page address.

```console
$ onionwalk links -f page.html --url http://foo.onion/
title: Root Onion
http://a.onion/
http://foo.onion/local
http://b.onion/
```

## Flags

| Flag               | Applies to   | Meaning                                       |
| ------------------ | ------------ | --------------------------------------------- |
| `--url address`    | walk, links  | seed onion URL for walk, base URL for links   |
| `--depth n`        | walk         | maximum crawl depth (default 1)               |
| `--max n`          | walk         | maximum pages to fetch (default 25)           |
| `-f path`          | check, links | input file: URL list or saved HTML            |
| `-c n`             | walk, check  | concurrent fetches (default 4)                |
| `-t duration`      | walk, check  | per request timeout (default 30s)             |
| `--proxy addr`     | walk, check  | SOCKS5 proxy address (default 127.0.0.1:9050) |
| `--proxy-auth u:p` | walk, check  | SOCKS5 username/password authentication       |
| `--json`           | all          | print JSON instead of text                    |
| `-o path`          | all          | write output to a file instead of stdout      |
| `-q`               | all          | suppress progress output on stderr            |
| `-version`         | global       | print the onionwalk version                   |

## JSON output

Every mode emits machine-readable JSON with `--json` (or writes it to a file
with `-o`):

```json
{
  "root": "http://foo.onion/",
  "depth": 1,
  "max": 25,
  "pages": [
    {
      "url": "http://foo.onion/",
      "status": 200,
      "title": "Root Onion",
      "links": ["http://a.onion/", "http://b.onion/", "http://c.onion/"],
      "depth": 0,
      "elapsed_ms": 812.4
    }
  ],
  "visited": 4,
  "failed": 0,
  "skipped": 1,
  "truncated": false,
  "duration_ms": 980.1
}
```

`check` returns `checked`, `online`, `offline` and `results` entries with
`url`, `online`, `status`, `title`, `elapsed_ms` and `error`; `links` returns
`source`, `title`, `count` and `links`.

## Exit codes

- `0`: the requested mode completed
- `1`: runtime failure, for example an unreadable input file or a seed page
  that could not be fetched
- `2`: usage error, for example unknown flags, a missing `--url` or a seed
  that is not a valid `.onion` address

## Limitations

- Link extraction is regex based: there is no DOM parsing, no JavaScript
  execution, and only double- or single-quoted `href` attributes are matched.
- Onion services behind CAPTCHAs or logins are fetched unauthenticated.
- Tor circuit quality dominates the response times; timeouts are expected on
  large or slow services.
- `check` treats any HTTP response as online, including 404 and 500.
- The crawler keeps no cookie or session state between pages.

## Development

```bash
go test ./...
go vet ./...
gofmt -l .
```

The test suite is fully offline: it ships in-process fake SOCKS5 and HTTP
servers so no live Tor network or real onion service is ever contacted.

## License

MIT, see [LICENSE](LICENSE).
