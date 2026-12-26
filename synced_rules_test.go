package uax

import "testing"

// This file pins behavior confirmed during a code review of the upstream
// rule sync (rules/*.yaml: bots 314->821, browsers 124->385, apps 59->368,
// engines 13->16). Each test documents a specific fixed point so that future
// rule edits cannot silently regress it.

// TestReclassificationGuards pins bot-class assignments for User-Agents that
// the review corrected: an AI-agent crawler that must not be classified as a
// generic bot, and a monitoring health-check probe that must not be
// classified as an AI agent.
func TestReclassificationGuards(t *testing.T) {
	p, _ := NewParser()
	tests := []struct {
		ua        string
		wantClass BotClass
	}{
		{"Mozilla/5.0 (compatible; GoogleAgent-Mariner/1.0; +http://www.google.com/bot.html)", BotAI},
		{"Cloudflare-Healthchecks/1.0", BotMonitor},
		{"Mozilla/5.0 (compatible; Kimi-User/1.0; +https://kimi.ai)", BotAI},
		{"Lightpanda/1.0", BotScraper},
		// Sits inside an otherwise normal Chrome UA with no URL, so without an
		// exact rule it is reported as a human Chrome user.
		{"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko; compatible; Claude-Agent/1.0) Chrome/154.0.0.0 Safari/537.36", BotAI},
		{"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko; compatible; Google-Agent)", BotAI},
		{"claude-code/2.1.107 (cli)", BotAI},
		{"HatchFeed/1.0 (+https://agent.meta.ai; link preview)", BotAI},
		{"Mozilla/5.0 (compatible; ibou-search/2.0; +https://ibou.com/crawlers.html)", BotSearch},
		{"Mozilla/5.0 (compatible; Fluxerbot/1.0; +https://fluxer.app)", BotSocial},
		{"DigitalOcean Uptime Probe 0.28.0 (https://digitalocean.com)", BotMonitor},
		{"ScanMySEO-Preview/1.0 (+https://www.scanmyseo.com/about/how-it-works)", BotSEO},
		{"Expanse, a Palo Alto Networks company, searches across the global IPv4 space", BotScraper},
		{"Deno/2.9.6", BotScraper},
		{"Bun/1.4.4", BotScraper},
	}
	for _, tt := range tests {
		t.Run(tt.ua, func(t *testing.T) {
			r := p.ParseString(tt.ua)
			if !r.IsBot {
				t.Fatalf("IsBot = false, want true\n  UA: %s", tt.ua)
			}
			if r.Bot.Class != tt.wantClass {
				t.Errorf("Bot.Class = %q, want %q\n  UA: %s", r.Bot.Class, tt.wantClass, tt.ua)
			}
		})
	}
}

// TestHijackGuards pins User-Agents that superficially resemble a rule
// pattern (an HTTP library that contains "Boto", a HarmonyOS in-app webview
// whose comment block must not swallow the real Chrome/Blink token, a
// synthetic UA crafted to collide with an app-name substring rule, and a
// feature-phone UA whose Java/Obigo tokens must not be mistaken for a
// browser) but must NOT trigger detection in the wrong category.
func TestHijackGuards(t *testing.T) {
	p, _ := NewParser()

	t.Run("boto3 http library is not a browser or bot", func(t *testing.T) {
		ua := "Boto3/1.9.0 Python/3.6.5 Linux/4.14 Botocore/1.12.0"
		r := p.ParseString(ua)
		if r.Browser.Name != "" {
			t.Errorf("Browser.Name = %q, want empty\n  UA: %s", r.Browser.Name, ua)
		}
		if r.IsBot {
			t.Errorf("IsBot = true, want false\n  UA: %s", ua)
		}
	})

	t.Run("OpenHarmony ArkWeb webview still resolves Chrome", func(t *testing.T) {
		ua := "Mozilla/5.0 (Phone; OpenHarmony 5.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36 ArkWeb/4.1.6.1 Mobile"
		r := p.ParseString(ua)
		if r.Browser.Name != "Chrome" {
			t.Errorf("Browser.Name = %q, want %q\n  UA: %s", r.Browser.Name, "Chrome", ua)
		}
	})

	t.Run("app-name substring collision does not produce a false app match", func(t *testing.T) {
		ua := "SomeApp AppName/HideX app_version/1.2"
		r := p.ParseString(ua)
		if r.App.Name != "" {
			t.Errorf("App.Name = %q, want empty\n  UA: %s", r.App.Name, ua)
		}
		if r.IsInApp {
			t.Errorf("IsInApp = true, want false\n  UA: %s", ua)
		}
	})

	t.Run("feature phone Obigo/Java tokens do not resolve a browser", func(t *testing.T) {
		ua := "LG-CU920 Obigo/Q05.1 MMS/LG-CU920 Java/ASVM/1.1"
		r := p.ParseString(ua)
		if r.Browser.Name != "" {
			t.Errorf("Browser.Name = %q, want empty\n  UA: %s", r.Browser.Name, ua)
		}
	})
}

// TestSyncedBotAndAppDetections pins a sample of new detections introduced by
// the upstream sync: an AI crawler, an in-app browser wrapper, matched by
// name, class and (where applicable) vendor.
func TestSyncedBotAndAppDetections(t *testing.T) {
	p, _ := NewParser()

	botTests := []struct {
		name       string
		ua         string
		wantName   string
		wantClass  BotClass
		wantVendor string
	}{
		{
			name:       "ClaudeBot",
			ua:         "Mozilla/5.0 (compatible; ClaudeBot/1.0; +claudebot@anthropic.com)",
			wantName:   "ClaudeBot",
			wantClass:  BotAI,
			wantVendor: "Anthropic",
		},
		{
			name:       "PerplexityBot",
			ua:         "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; PerplexityBot/1.0; +https://perplexity.ai/perplexitybot)",
			wantName:   "PerplexityBot",
			wantClass:  BotAI,
			wantVendor: "Perplexity",
		},
		{
			name:       "Bytespider",
			ua:         "Mozilla/5.0 (compatible; Bytespider; spider-feedback@bytedance.com)",
			wantName:   "Bytespider",
			wantClass:  BotAI,
			wantVendor: "ByteDance",
		},
		{
			name:       "DoubaoBot (ai.robots.txt)",
			ua:         "Mozilla/5.0 (compatible; DoubaoBot/1.0; +https://www.doubao.com)",
			wantName:   "DoubaoBot",
			wantClass:  BotAI,
			wantVendor: "ByteDance",
		},
		{
			name:       "Googlebot-Mobile (arcjet)",
			ua:         "DoCoMo/2.0 N905i(c100;TB;W24H16) (compatible; Googlebot-Mobile/2.1; +http://www.google.com/bot.html)",
			wantName:   "Googlebot-Mobile",
			wantClass:  BotSearch,
			wantVendor: "Google",
		},
		{
			name:       "Meta-ExternalHit (arcjet)",
			ua:         "Mozilla/5.0 (compatible; Meta-ExternalHit/1.1; +http://www.facebook.com/externalhit_uatext.php)",
			wantName:   "Meta-ExternalHit",
			wantClass:  BotSocial,
			wantVendor: "Meta",
		},
		{
			name:      "synthetic-monitoring-agent (arcjet)",
			ua:        "synthetic-monitoring-agent/v0.41.3 (linux amd64; 1522bdcd162c24088daf19d0aa6667773e69825a; 2025-09-02T13:45:18Z; +https://github.com/grafana/synthetic-monitoring-agent)",
			wantName:  "synthetic-monitoring-agent",
			wantClass: BotMonitor,
		},
	}
	for _, tt := range botTests {
		t.Run(tt.name, func(t *testing.T) {
			r := p.ParseString(tt.ua)
			if !r.IsBot {
				t.Fatalf("IsBot = false, want true\n  UA: %s", tt.ua)
			}
			if r.Bot.Name != tt.wantName {
				t.Errorf("Bot.Name = %q, want %q", r.Bot.Name, tt.wantName)
			}
			if r.Bot.Class != tt.wantClass {
				t.Errorf("Bot.Class = %q, want %q", r.Bot.Class, tt.wantClass)
			}
			if r.Bot.Vendor != tt.wantVendor {
				t.Errorf("Bot.Vendor = %q, want %q", r.Bot.Vendor, tt.wantVendor)
			}
		})
	}

	t.Run("ChatGPT in-app browser", func(t *testing.T) {
		ua := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) ChatGPT/1.2024.100"
		r := p.ParseString(ua)
		if r.App.Name != "ChatGPT" {
			t.Errorf("App.Name = %q, want %q\n  UA: %s", r.App.Name, "ChatGPT", ua)
		}
		if r.App.Version != "1.2024.100" {
			t.Errorf("App.Version = %q, want %q\n  UA: %s", r.App.Version, "1.2024.100", ua)
		}
		if !r.IsInApp {
			t.Errorf("IsInApp = false, want true\n  UA: %s", ua)
		}
		if r.IsBot {
			t.Errorf("IsBot = true, want false (app, not a bot)\n  UA: %s", ua)
		}
	})
}

// TestBotVersionSeparator pins the version of bots that put their details
// outside the parenthesized comment, where the ";" separator directly follows
// the version.
func TestBotVersionSeparator(t *testing.T) {
	p, _ := NewParser()
	r := p.ParseString("Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko); compatible; GPTBot/1.3; +https://openai.com/gptbot")
	if r.Bot.Name != "GPTBot" || r.Bot.Version != "1.3" {
		t.Errorf("Bot = %q %q, want GPTBot 1.3", r.Bot.Name, r.Bot.Version)
	}
}

// TestSyncedClientRules pins browser, app and device rules from the December
// 2026 sync.
func TestSyncedClientRules(t *testing.T) {
	p, _ := NewParser()
	if r := p.ParseString("OperaGX/3.3.2 (iPhone; iOS 27.0.1; Scale/3.00)"); r.Browser.Name != "Opera GX" {
		t.Errorf("Browser.Name = %q, want Opera GX", r.Browser.Name)
	}
	if r := p.ParseString("Mozilla/5.0 (Linux; Android 12; AC2001; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/156.0.8078.47 Mobile Safari/537.36 GoogleApp/17.69.20.ve.arm64 GoogleLens"); r.App.Name != "Google Lens" || r.Browser.Name != "Chrome" || r.IsBot {
		t.Errorf("App = %q, Browser = %q, IsBot = %v, want Google Lens, Chrome, false", r.App.Name, r.Browser.Name, r.IsBot)
	}
	if r := p.ParseString("Mozilla/5.0 (PlayStation Vita 3.01) AppleWebKit/536.26 (KHTML, like Gecko) Silk/3.2"); r.Device.Type != "console" || r.Device.Vendor != "Sony" {
		t.Errorf("Device = %+v, want Sony console", r.Device)
	}
	if r := p.ParseString("Mozilla/5.0 (X11; Linux armv7l) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Safari/605.1.15 HZN/5.29 (MN=DCX960;PC=EOSSTB;)"); r.Device.Type != "smarttv" {
		t.Errorf("Device.Type = %q, want smarttv", r.Device.Type)
	}
}
