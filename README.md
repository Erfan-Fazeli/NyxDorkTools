<div align="center">

```text
      _   _               ____             _        _____           _
     | \ | |_   ___  __  |  _ \  ___  _ __| | __   |_   _|__   ___ | |
     |  \| | | | \ \/ /  | | | |/ _ \| '__| |/ /     | |/ _ \ / _ \| |
     | |\  | |_| |>  <   | |_| | (_) | |  |   <      | | (_) | (_) | |
     |_| \_|\__, /_/\_\  |____/ \___/|_|  |_|\_\     |_|\___/ \___/|_|
            |___/
```

### ⚡ Fast Multi-Engine Automated Dork Scanner in Go

[![Go Version](https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Version](https://img.shields.io/badge/Version-v0.0.6-FF6B00?style=for-the-badge)](https://github.com/Erfan-Fazeli/NyxDorkTools/releases)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20Windows%20%7C%20macOS-1F6FEB?style=for-the-badge)](#%EF%B8%8F-building-binaries)

**Nyx Dork Tool** is a multi-engine dork scanner written in Go. It runs queries concurrently across **five search APIs**, handles rate limits and retries automatically, filters out off-target URLs, and saves unique hits in real time.

[✨ Features](#-features) • [🔌 Engines](#-supported-engines) • [🚀 Installation](#-installation--quick-start) • [⚙️ Configuration](#%EF%B8%8F-configuration) • [📁 Project Structure](#-project-structure)

</div>

---

## ✨ Features

| Feature | Details |
| :--- | :--- |
| 🚀 **Multi-Engine Scanning** | Runs queries in parallel across **Google, Bing, Brave, Linkup, and LangSearch**, each with its own worker pool. |
| 🛡️ **Rate-Limit & Retry Handling** | Enforces per-engine request delays, respects `Retry-After` headers on `429` responses, and retries `5xx` / network errors with exponential backoff. |
| 🎯 **Domain & Path Filtering** | Verifies every result against the target domain (including subdomains) and `inurl:` path keyword, unwraps Google redirects, and removes duplicate hits across all engines. |
| 💾 **Real-Time Saving & Clean Exit** | Flushes and syncs every new hit immediately to `hits/MMDD_HHMMSS.txt`, so progress is preserved even if you stop early with `Ctrl+C`. |
| 📊 **Per-Engine Tracking** | Tracks live progress, rate-limit pauses, errors, and prints a per-engine hit breakdown when the scan finishes. |

---

## 🔌 Supported Engines

Any engine with an API key set in `.env` is enabled automatically. Missing keys are skipped with a warning.

| Engine | Provider | Query Format | Default Workers | Default Delay |
| :--- | :--- | :--- | :---: | :---: |
| 🔎 **Google** | [Serper.dev](https://serper.dev/) | `site:<domain>/<path>` | `SERP_WORKERS` (`6`) | `250 ms` |
| 🔵 **Bing** | [Bright Data SERP API](https://brightdata.com/) | `<domain> <path>` (`cc=US&setLang=en`) | `SERP_WORKERS` (`6`) | Auto |
| 🦁 **Brave** | [Brave Search API](https://brave.com/search/api/) | `site:<domain> inurl:<path>` (`count=20`) | `1` | `2200 ms` |
| 🔗 **Linkup** | [Linkup AI Search](https://www.linkup.so/) | `inurl:/<path>` + `includeDomains` | `SERP_WORKERS` (`6`) | `350 ms` |
| 🌐 **LangSearch** | [LangSearch Web API](https://langsearch.com/) | `inurl:<path>` + `includeDomains` (`count=20`) | `SERP_WORKERS` (`6`) | `350 ms` |

---

## 🚀 Installation & Quick Start

### Option A: Download Pre-Built Binaries (Recommended)

Ready-to-run binaries for **Linux** and **Windows** are available on the [GitHub Releases](https://github.com/Erfan-Fazeli/NyxDorkTools/releases) page — no Go installation required.

1. Download the binary for your OS from the latest release:
   - **Windows:** `nyx-dork-windows.exe`
   - **Linux:** `nyx-dork-linux`
2. Place the binary in a folder alongside your `.env` file and `inputs/` directory (`inputs/urls.txt` and `inputs/path.txt`).
3. Run it:
   - **Windows:** Simply **double-click** `nyx-dork-windows.exe` — it opens automatically in a terminal window and waits before closing so you can review the results.
   - **Linux:**
     ```bash
     chmod +x nyx-dork-linux
     ./nyx-dork-linux
     ```

---

### Option B: Run or Build from Source

#### 1. Requirements

- **Go 1.24+** ([download](https://go.dev/dl/))
- At least one API key from the supported engines above

#### 2. Clone the Repository

```bash
git clone https://github.com/Erfan-Fazeli/NyxDorkTools.git
cd NyxDorkTools
```

#### 3. Create a `.env` File

Create `.env` in the project root and add the API keys for the engines you want to use:

```env
# API Keys (leave empty to disable an engine)
SERPER_API_KEY=your_serper_api_key
BRIGHTDATA_API_KEY=your_brightdata_api_key
BRIGHTDATA_ZONE=serp_api1
BRAVE_API_KEY=your_brave_api_key
LINKUP_API_KEY=your_linkup_api_key
LANGSEARCH_API_KEY=your_langsearch_api_key

# Input & Output Files (optional)
URLS_FILE=inputs/urls.txt
PATHS_FILE=inputs/path.txt
DORKS_FILE=dorks.txt

# Workers & Rate Limits (optional)
SERP_WORKERS=6
GOOGLE_WORKERS=10
BING_WORKERS=6
BRAVE_WORKERS=1
LINKUP_WORKERS=12
LANGSEARCH_WORKERS=6

GOOGLE_MIN_INTERVAL_MS=250
BRAVE_MIN_INTERVAL_MS=2200
LINKUP_MIN_INTERVAL_MS=350
LANGSEARCH_MIN_INTERVAL_MS=350

HTTP_TIMEOUT_SEC=60
MAX_RETRIES=5
```

#### 4. Add Your Targets & Paths

Blank lines, `#` comments, UTF-8 BOMs, and duplicate entries are cleaned up automatically.

**`inputs/urls.txt`**
```text
example.com
target.org
app.company.io
```

**`inputs/path.txt`**
```text
admin
login
api/v1
config
```

#### 5. Run

```bash
go run .
```

> 💡 `go run main.go` also works out of the box.

---

## 🛠️ Building Binaries

Build standalone executables for Linux, Windows, or macOS:

```bash
# Linux (amd64)
go build -ldflags="-s -w" -o bin/nyx-dork-linux .

# Windows (amd64)
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/nyx-dork-windows.exe .

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/nyx-dork-darwin-arm64 .
```

---

## ⚙️ Configuration

All options can be set in `.env` or as regular environment variables (OS environment variables take priority over `.env`).

### 🔑 API Keys & Endpoints

| Variable | Default | Description |
| :--- | :--- | :--- |
| `SERPER_API_KEY` | `""` | API key for Google (Serper.dev) |
| `SERPER_ENDPOINT` | `https://google.serper.dev/search` | Custom Serper endpoint |
| `BRIGHTDATA_API_KEY` | `""` | API key for Bing (Bright Data) |
| `BRIGHTDATA_ZONE` | `serp_api1` | Bright Data SERP zone name |
| `BRIGHTDATA_ENDPOINT` | `https://ub.api.brightdata.com/request` | Custom Bright Data endpoint |
| `BRAVE_API_KEY` | `""` | API token for Brave Search |
| `BRAVE_ENDPOINT` | `https://api.search.brave.com/res/v1/web/search` | Custom Brave endpoint |
| `LINKUP_API_KEY` | `""` | API key for Linkup Search |
| `LINKUP_ENDPOINT` | `https://api.linkup.so/v1/search` | Custom Linkup endpoint |
| `LANGSEARCH_API_KEY` | `""` | API key for LangSearch |
| `LANGSEARCH_ENDPOINT` | `https://api.langsearch.com/v1/web-search` | Custom LangSearch endpoint |

### 📂 Paths, Workers & Timeouts

| Variable | Default | Description |
| :--- | :--- | :--- |
| `URLS_FILE` | `inputs/urls.txt` | Input file containing target domains |
| `PATHS_FILE` | `inputs/path.txt` | Input file containing URL paths/keywords |
| `DORKS_FILE` | `dorks.txt` | File where generated dorks are written |
| `SERP_WORKERS` | `6` | Default worker count for engines |
| `GOOGLE_WORKERS` | `SERP_WORKERS` | Worker count for Google |
| `BING_WORKERS` | `SERP_WORKERS` | Worker count for Bing |
| `BRAVE_WORKERS` | `1` | Worker count for Brave (`1` avoids free-tier `429` limits) |
| `LINKUP_WORKERS` | `SERP_WORKERS` | Worker count for Linkup |
| `LANGSEARCH_WORKERS` | `SERP_WORKERS` | Worker count for LangSearch |
| `GOOGLE_MIN_INTERVAL_MS` | `250` | Minimum delay (ms) between Google requests |
| `BRAVE_MIN_INTERVAL_MS` | `2200` | Minimum delay (ms) between Brave requests |
| `LINKUP_MIN_INTERVAL_MS` | `350` | Minimum delay (ms) between Linkup requests |
| `LANGSEARCH_MIN_INTERVAL_MS` | `350` | Minimum delay (ms) between LangSearch requests |
| `HTTP_TIMEOUT_SEC` | `60` | HTTP request timeout in seconds (Bing uses `45s`) |
| `MAX_RETRIES` | `5` | Max retries on `429`, `5xx`, or network errors |

---

## 📁 Project Structure

```text
NyxDorkTools/
├── main.go                       # Entry point & signal handling
├── go.mod                        # Go module file (no external dependencies)
├── .env                          # Local config & API keys (keep out of git)
├── inputs/
│   ├── urls.txt                  # Target domains
│   └── path.txt                  # Target paths
├── hits/
│   └── MMDD_HHMMSS.txt           # Saved unique hits per run
├── dorks.txt                     # Generated dork list
└── internal/
    ├── config/
    │   └── config.go             # .env loader & config defaults
    ├── dork/
    │   └── dork.go               # Deduplication, dork builder & URL filtering
    ├── ratelimit/
    │   └── limiter.go            # Per-engine pacing & 429 cooldown logic
    ├── engine/
    │   ├── engine.go             # Engine interface, Stats & retry backoff
    │   ├── google.go             # Google (Serper.dev)
    │   ├── bing.go               # Bing (Bright Data)
    │   ├── brave.go              # Brave Search
    │   ├── linkup.go             # Linkup AI
    │   └── langsearch.go         # LangSearch AI
    ├── scanner/
    │   └── scanner.go            # Worker pools, hit saving & scan runner
    └── tui/
        ├── colors.go             # ANSI colors, engine icons & banner
        ├── console_unix.go       # Unix terminal size detection
        ├── console_windows.go    # Windows ANSI/UTF-8 init & double-click pause
        ├── term.go               # Terminal helpers, Unicode width & formatting
        ├── dashboard.go          # Live terminal UI
        └── summary.go            # Final run summary & comparison table
```

---

## 🔄 How It Works

1. **Load Inputs** — Reads `inputs/urls.txt` and `inputs/path.txt`, removing duplicates, comments, and extra slashes.
2. **Generate Dorks** — Combines domains and paths into `site:<domain> inurl:<path>` queries and saves them to `dorks.txt`.
3. **Run Scan** — Sends queries across all enabled engines in parallel with per-engine rate limiting and retries.
4. **Filter & Save** — Keeps only URLs matching the target domain and path, removes duplicates globally, and writes hits immediately to `hits/MMDD_HHMMSS.txt`.
5. **Summary** — Exits the live TUI cleanly and prints a full breakdown for each engine.

---

## ⚠️ Disclaimer

> This tool is intended for **authorized security testing and research only**. Make sure you have permission before scanning any domain you do not own.
