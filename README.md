# go-ua-parser

A high-performance, production-grade HTTP User-Agent parser for Go with first-class bot and AI crawler detection.

[![Go Reference](https://pkg.go.dev/badge/github.com/motiv8-team/go-ua-parser.svg)](https://pkg.go.dev/github.com/motiv8-team/go-ua-parser)
[![Go Report Card](https://goreportcard.com/badge/github.com/motiv8-team/go-ua-parser)](https://goreportcard.com/report/github.com/motiv8-team/go-ua-parser)
[![CI](https://github.com/motiv8-team/go-ua-parser/actions/workflows/ci.yaml/badge.svg)](https://github.com/motiv8-team/go-ua-parser/actions/workflows/ci.yaml)
[![Coverage](https://codecov.io/gh/motiv8-team/go-ua-parser/graph/badge.svg)](https://codecov.io/gh/motiv8-team/go-ua-parser)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![GitHub Issues](https://img.shields.io/github/issues/motiv8-team/go-ua-parser.svg)](https://github.com/motiv8-team/go-ua-parser/issues)
[![Share on X](https://img.shields.io/badge/share-000000?logo=x&logoColor=white)](https://x.com/intent/tweet?text=High-performance%20User-Agent%20parser%20for%20Go%20with%20bot%20%26%20AI%20crawler%20detection&url=https://github.com/motiv8-team/go-ua-parser&hashtags=golang,useragent,botdetection)
[![Share on Reddit](https://img.shields.io/badge/share-FF4500?logo=reddit&logoColor=white)](https://www.reddit.com/submit?url=https://github.com/motiv8-team/go-ua-parser&title=go-ua-parser%20%E2%80%94%20High-performance%20User-Agent%20parser%20for%20Go)

## Features

- **2,042 detection rules**: 394 browsers, 1,159 bots, 79 devices, 394 in-app browsers, 16 engines
- **35 OS types**: Windows (incl. Windows 11 via Client Hints), macOS, iOS, iPadOS, Android, ChromeOS, Linux distros (Ubuntu, Fedora, Debian, Arch, etc.), HarmonyOS, Tizen, KaiOS, FreeBSD, watchOS, tvOS, and more
- **First-class bot detection**: 1,159 bots across 7 classes — search engines, social bots, AI crawlers (GPTBot, ClaudeBot, DeepSeekBot, Bytespider), SEO tools, monitoring, scrapers, security scanners
- **14 heuristic patterns**: Catches unnamed bots via keywords (bot, crawler, spider, scraper, fetcher, archiver, validator, monitoring, etc.)
- **Client Hints support**: `Sec-CH-UA-*` headers for accurate modern browser detection, Windows 11 detection
- **Browser channel detection**: nightly, beta, dev, canary from version patterns
- **High performance**: ~500K parses/sec on one laptop core, no allocations for most User-Agents, under 1MB of memory
- **Concurrency-safe**: Immutable Parser, sharded LRU cache (16 shards)
- **Framework-ready**: Middleware examples for Gin, Echo, Chi, Fiber, Prometheus + `ParseRequest(*http.Request)`
- **Observability**: OpenTelemetry attribute helper (`contrib/otel`), Prometheus example, pre/post-parse hooks
- **Extensible**: Custom rules, pre/post-parse hooks
- **Pure Go**: Zero external runtime dependencies

## Quick Start

```go
package main

import (
    "fmt"
    uax "github.com/motiv8-team/go-ua-parser"
)

func main() {
    r := uax.Parse("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/123.0.6312.86 Safari/537.36")

    fmt.Println(r.Browser.Name)    // "Chrome"
    fmt.Println(r.Browser.Version) // "123.0.6312.86"
    fmt.Println(r.Browser.Major)   // "123"
    fmt.Println(r.Browser.Family)  // "Chromium"
    fmt.Println(r.Engine.Name)     // "Blink"
    fmt.Println(r.OS.Name)         // "Windows"
    fmt.Println(r.CPU.Architecture)// "x86_64"
    fmt.Println(r.DeviceClass())   // "desktop"
    fmt.Println(r.IsBot)           // false
    fmt.Println(r.IsMobile)        // false
}
```

## Installation

```bash
go get github.com/motiv8-team/go-ua-parser
```

Requires Go 1.22+. Zero external dependencies.

## API

### Parse Functions

```go
// Global one-liner (uses sync.Once default parser)
r := uax.Parse(ua)

// Reusable parser (recommended for servers)
parser, err := uax.NewParser()
r := parser.ParseString(ua)

// With Client Hints
r := parser.Parse(uax.Input{UAString: ua, ClientHints: ch})

// From *http.Request (auto-extracts UA + all Client Hints headers)
r := parser.ParseRequest(httpReq)

// Reuse a caller-owned Result
parser.ParseInto(input, &result)
parser.ParseRequestInto(httpReq, &result)

// Bot-only fast path
bot := parser.DetectBot(ua)
```

### Result Structure

```go
type Result struct {
    Browser   Browser  // Name, Version, Major, Family, Channel
    Engine    Engine   // Name, Version
    OS        OS       // Name, Version, Major, Minor, Patch
    CPU       CPU      // Architecture, Bits
    Device    Device   // Type, Vendor, Model, IsPhone, IsTablet, IsDesktop, IsTV, IsTouch
    App       App      // Name, Version, Kind (in-app browsers)
    Bot       Bot      // IsBot, Name, Class, Vendor, Version, IsVerified, Confidence

    IsMobile  bool     // Device is a phone
    IsDesktop bool     // Device is desktop/laptop
    IsTablet  bool     // Device is a tablet
    IsBot     bool     // Any kind of bot/crawler
    IsCrawler bool     // Specifically a search/SEO crawler
    IsInApp   bool     // In-app browser (Facebook, Instagram, etc.)
}

// Convenience methods
r.ShortBrowser() // "Chrome 123"
r.ShortOS()      // "Windows 10"
r.DeviceClass()  // "mobile", "desktop", "tablet", "smarttv", "console", "car", "wearable", "unknown"
```

### Bot Detection

```go
bot := parser.DetectBot(ua)
if bot.IsBot {
    fmt.Println(bot.Name)       // "GPTBot"
    fmt.Println(bot.Class)      // "ai"
    fmt.Println(bot.Vendor)     // "OpenAI"
    fmt.Println(bot.Confidence) // 1
}
```

`Confidence` is 1 for a named bot and 0.7–0.9 for one found by a heuristic. It says how sure the parser is that the string belongs to a bot, **not** that the bot is who it claims to be: anyone can send `Googlebot`. Check the client's IP address before you trust a bot. For the same reason `IsVerified` is always false for the builtin rules; it is true only for a custom rule on which you set `Verified`.

**Bot classes:** `search` | `social` | `ai` | `seo-tool` | `monitor` | `scraper` | `other`

**1,159 named bots** including:

| Class | Examples |
|-------|---------|
| Search | Googlebot, Bingbot, YandexBot, Baiduspider, DuckDuckBot, Applebot |
| Social | Twitterbot, facebookexternalhit, LinkedInBot, Slackbot, Discordbot, TelegramBot, WhatsApp |
| AI | GPTBot, ChatGPT-User, ClaudeBot, Claude-SearchBot, PerplexityBot, DeepSeekBot, Bytespider, CCBot, Amazonbot, Google-Extended, xAI-Bot |
| SEO | AhrefsBot, SemrushBot, MJ12bot, DotBot, Screaming Frog, SISTRIX, Seobility |
| Monitor | UptimeRobot, Pingdom, Datadog, NewRelic, Site24x7, GTmetrix, Uptime-Kuma, PRTG, Nagios |
| Scraper | curl, wget, python-requests, Scrapy, PhantomJS, HeadlessChrome, Playwright, Puppeteer, Shodan, Nmap |

Plus 14 heuristic keyword patterns that catch unnamed bots.

### Caching

```go
// Simple LRU cache (0 allocs on a hit)
cached := uax.NewCachedParser(parser, 10000)
r := cached.ParseString(ua)

// Sharded cache for high concurrency (0 allocs on a hit)
sharded := uax.NewShardedCache(parser, 16, 1000) // 16 shards x 1000 entries
r := sharded.ParseString(ua)

// Stats
stats := cached.Stats() // or sharded.Stats()
fmt.Println(stats.Hits, stats.Misses, stats.Size)
```

### Custom Rules

Override or extend builtin detection at parser creation time:

```go
parser, _ := uax.NewParser(
    uax.WithCustomBotRules([]uax.BotRule{
        {Token: "InternalBot", Name: "Our Bot", Class: uax.BotMonitor, Vendor: "Us", Match: "exact"},
    }),
    uax.WithCustomBrowserRules([]uax.BrowserRule{
        {Token: "MyApp", Name: "My App", Family: "Chromium", Engine: "Blink", Match: "exact"},
    }),
    uax.WithCustomDeviceRules([]uax.DeviceRule{
        {Token: "MyKiosk", Type: "embedded", Vendor: "Acme", Model: "Kiosk v2", Match: "exact"},
    }),
)
```

Custom rules are checked **before** builtins, so they can override default behavior.

### Hooks

```go
parser, _ := uax.NewParser(
    uax.WithPreParseHook(func(input uax.Input) {
        log.Println("Parsing:", input.UAString[:50])
    }),
    uax.WithPostParseHook(func(input uax.Input, result uax.Result, d time.Duration) {
        metrics.ParseDuration.Observe(d.Seconds())
        if result.IsBot {
            metrics.BotRequests.Inc()
        }
    }),
)
```

Hooks are nil-checked — zero cost when not configured.

### Client Hints

Modern Chromium browsers send reduced UA strings. Client Hints provide accurate detection:

```go
// Manual
r := parser.Parse(uax.Input{
    UAString: req.Header.Get("User-Agent"),
    ClientHints: uax.ClientHintsFromMap(map[string]string{
        "Sec-CH-UA":                  req.Header.Get("Sec-CH-UA"),
        "Sec-CH-UA-Platform":         req.Header.Get("Sec-CH-UA-Platform"),
        "Sec-CH-UA-Platform-Version": req.Header.Get("Sec-CH-UA-Platform-Version"),
        "Sec-CH-UA-Arch":             req.Header.Get("Sec-CH-UA-Arch"),
        "Sec-CH-UA-Model":            req.Header.Get("Sec-CH-UA-Model"),
        "Sec-CH-UA-Full-Version":     req.Header.Get("Sec-CH-UA-Full-Version"),
    }),
})

// Automatic (recommended)
r := parser.ParseRequest(req)
```

Client Hints fields override UA-derived values. Windows 11 is detected when `Sec-CH-UA-Platform-Version` >= 13.

### Browser Channel Detection

```go
r := parser.ParseString("Mozilla/5.0 ... Firefox/126.0a1")
r.Browser.Channel // "nightly"

r := parser.ParseString("Mozilla/5.0 ... Firefox/125.0b9")
r.Browser.Channel // "beta"
```

Detected channels: `nightly`, `beta`, `dev`, `canary` (from version patterns and Client Hints brands).

### Options

```go
parser, _ := uax.NewParser(
    uax.WithBotDetection(false),                    // disable bot detection
    uax.WithCustomBrowserRules([]uax.BrowserRule{}), // custom browser rules
    uax.WithCustomBotRules([]uax.BotRule{}),         // custom bot rules
    uax.WithCustomDeviceRules([]uax.DeviceRule{}),   // custom device rules
    uax.WithPreParseHook(fn),                        // pre-parse callback
    uax.WithPostParseHook(fn),                       // post-parse callback with timing
)
```

## Framework Middleware

Each framework example is a separate Go module (no framework deps in the main library).

### net/http (stdlib)

```go
func UAMiddleware(parser *uax.Parser) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            result := parser.ParseRequest(r)
            ctx := context.WithValue(r.Context(), uaKey, result)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

### Gin

```go
func UAMiddleware(parser *uax.Parser) gin.HandlerFunc {
    return func(c *gin.Context) {
        result := parser.ParseString(c.GetHeader("User-Agent"))
        c.Set("ua_result", result)
        c.Next()
    }
}
```

### Echo

```go
func UAMiddleware(parser *uax.Parser) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            result := parser.ParseString(c.Request().Header.Get("User-Agent"))
            c.Set("ua_result", result)
            return next(c)
        }
    }
}
```

### Chi

```go
func UAMiddleware(parser *uax.Parser) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            result := parser.ParseRequest(r)
            ctx := context.WithValue(r.Context(), ctxKey{}, result)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

### Fiber

```go
func UAMiddleware(parser *uax.Parser) fiber.Handler {
    return func(c *fiber.Ctx) error {
        result := parser.ParseString(c.Get("User-Agent"))
        c.Locals("ua_result", result)
        return c.Next()
    }
}
```

Complete working examples in `examples/gin/`, `examples/echo/`, `examples/chi/`, `examples/fiber/`.

## Performance

Measured on a laptop from 2016 (Intel Core i7-7500U, one core, no cache):

**Parse performance:**

| User-Agent Type | ns/op | B/op | allocs/op |
|----------------|------:|-----:|----------:|
| curl (short bot) | 202 | 0 | 0 |
| Googlebot | 1,492 | 0 | 0 |
| GPTBot (AI) | 1,666 | 0 | 0 |
| Edge Desktop | 2,051 | 0 | 0 |
| Firefox Desktop | 2,091 | 0 | 0 |
| Chrome Desktop | 2,200 | 0 | 0 |
| Android Chrome | 2,290 | 0 | 0 |
| Safari Mobile | 2,314 | 8 | 1 |
| Facebook In-App | 2,483 | 8 | 1 |
| Samsung TV | 2,568 | 0 | 0 |

The one allocation on iOS turns its version from `17_4` into `17.4`.

**Cache performance:**

| Cache Type | ns/op | allocs/op |
|------------|------:|----------:|
| LRU cache hit | 91 | 0 |
| Sharded cache hit | 159 | 0 |
| Sharded contended (parallel) | 159 | 0 |

**Internal components:**

| Component | ns/op | allocs/op |
|-----------|------:|----------:|
| Tokenizer | 127 | 0 |
| Rule lookup (1,159 bot rules) | 61 | 0 |

Run benchmarks:
```bash
go test -run '^$' -bench . -benchmem -count=3
```

### Compared with other Go parsers

Same laptop, no cache, December 2026. Speed is the average over the 100 most common browser strings. Crawlers is how many of the 2,162 sample strings in [crawler-user-agents](https://github.com/monperrus/crawler-user-agents) are reported as bots.

| Library | Time per parse | Allocations | Crawlers found |
|---------|---------------:|------------:|---------------:|
| [medama-io/go-useragent](https://github.com/medama-io/go-useragent) v1.2.5 | 0.5 µs | 0 | 532 |
| [mssola/useragent](https://github.com/mssola/useragent) v1.0.0 | 1.3 µs | 17 | 1,125 |
| **go-ua-parser** v0.6.0 | 2.0 µs | 0 | 1,935 |
| [mileusna/useragent](https://github.com/mileusna/useragent) v1.3.5 | 2.2 µs | 14 | 1,523 |
| [ua-parser/uap-go](https://github.com/ua-parser/uap-go) (its cache off) | 1,377 µs | 42 | 1,283 |

Read this with care: that crawler list is one of the sources for our own rules, so it favours this library. If you only need the browser, OS and device type, go-useragent is about four times faster.

## Architecture

Three-stage parsing pipeline:

```
UA String ──→ [Tokenizer] ──→ [Matcher] ──→ [Assembler] ──→ Result
                  │                │              │
            zero-alloc      hash index     Client Hints
            fixed buffer    + one scan     merge + derive
```

1. **Tokenize** (`tokenizer.go`): Zero-alloc scanner extracts product tokens (name/version) and comment blocks using a fixed `[24]token` buffer.
2. **Match** (`match_*.go`, `matcher.go`, `patternset.go`): Exact rules are found through a hash index. All contains rules are searched together in a single pass over the text (Aho-Corasick), so adding rules barely slows parsing down. The few prefix rules, and any custom regex rules, are tried one by one; custom regexes are validated in `NewParser`.
3. **Assemble** (`merge.go`): Merges Client Hints (CH takes precedence), computes convenience booleans.

Rules are defined in `rules/*.yaml` and compiled to Go source via `cmd/uagen`. Generated `rules_gen_*.go` files are committed — consumers never run the generator.

## Coverage

| Category | Count | Description |
|----------|------:|-------------|
| Browsers | 394 | Chrome, Firefox, Safari, Edge, Opera, Brave, Vivaldi, Samsung Internet, Arc, Whale, DuckDuckGo, 100+ more |
| Engines | 16 | Blink, WebKit, Gecko, Trident, Presto, EdgeHTML, Goanna, KHTML, Servo, NetSurf, and more |
| Bots | 1,159 | Search, social, AI, SEO, monitor, scraper, security scanners, HTTP libraries |
| Devices | 79 | iPhones, iPads, Samsung Galaxy, Pixel, Xiaomi, consoles (PS5, Xbox, Switch), TVs, Kindle, Tesla, Apple Watch |
| In-App | 394 | Facebook, Instagram, TikTok, WeChat, Telegram, Slack, Teams, Spotify, and 50+ more |
| OS | 35 | Windows (10/11), macOS, iOS, iPadOS, Android, ChromeOS, 15+ Linux distros, HarmonyOS, Tizen, KaiOS, BSD variants |
| Heuristics | 14 | bot, crawler, spider, scraper, fetcher, archiver, validator, monitoring, analyzer, and more |

## Code Generation

Rules are maintained in YAML and compiled to Go:

```bash
cd cmd/uagen && go run .
```

This reads `rules/*.yaml` and generates `rules_gen_*.go` in the repo root. Generated files are committed — library consumers never run the generator or need `gopkg.in/yaml.v3`.

To add a new rule, edit the appropriate YAML file and regenerate:

```yaml
# rules/bots.yaml
- token: "MyNewBot"
  name: "My New Bot"
  class: monitor
  vendor: "My Company"
  match: exact
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## OpenTelemetry

The `contrib/otel` module provides span attribute helpers:

```go
import uaxotel "github.com/motiv8-team/go-ua-parser/contrib/otel"

attrs := uaxotel.Attributes(result) // []attribute.KeyValue
span.SetAttributes(attrs...)
```

Only non-empty fields are emitted, using the `http.user_agent.*` attribute namespace.

## License

[MIT](LICENSE)
