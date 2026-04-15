# Netrix - Matrix-themed Network TUI

## Build & Run
```bash
go build -o netrix .
sudo ./netrix <host>    # sudo needed for ICMP raw sockets
```

## Architecture
- `internal/ping/` - ICMP ping engine w/ stats (min/max/avg/jitter/loss)
- `internal/traceroute/` - concurrent TTL-incrementing traceroute
- `internal/rain/` - Matrix digital rain animation (katakana + latin chars)
- `internal/tui/` - Bubble Tea TUI model (Elm architecture)

## Keys
- `q`/`Esc` - quit
- `r` - re-run traceroute
