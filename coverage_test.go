package uax

import "testing"

func TestOSCommentBranchesViaParseString(t *testing.T) {
	p, err := NewParser()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, comment, want, version string
	}{
		{"android version", "Linux; Android 14.2; Pixel 8", "Android", "14.2"},
		{"android no version", "Linux; Android; Pixel", "Android", ""},
		{"iphone", "iPhone; CPU iPhone OS 17_4 like Mac OS X", "iOS", "17.4"},
		{"ipad", "iPad; CPU OS 17_5 like Mac OS X", "iPadOS", "17.5"},
		{"windows nt 10", "Windows NT 10.0; Win64; x64", "Windows", "10"},
		{"windows nt unknown", "Windows NT 6.4; Win64; x64", "Windows", "6.4"},
		{"macos", "Macintosh; Intel Mac OS X 10_15_7", "macOS", "10.15.7"},
		{"chromeos", "X11; CrOS x86_64 14541.0.0", "ChromeOS", ""},
		{"harmony", "Linux; HarmonyOS 4", "HarmonyOS", ""},
		{"openharmony", "OpenHarmony", "HarmonyOS", ""},
		{"tizen", "Tizen 7.0", "Tizen", ""},
		{"kaios", "KaiOS 3.1", "KaiOS", ""},
		{"sailfish", "Sailfish; Mobile", "Sailfish", ""},
		{"firefox os", "Firefox OS 2.0", "Firefox OS", ""},
		{"fuchsia", "Fuchsia", "Fuchsia", ""},
		{"freebsd", "X11; FreeBSD amd64", "FreeBSD", ""},
		{"openbsd", "X11; OpenBSD amd64", "OpenBSD", ""},
		{"netbsd", "X11; NetBSD amd64", "NetBSD", ""},
		{"ubuntu", "X11; Ubuntu; Linux x86_64", "Ubuntu", ""},
		{"fedora", "X11; Fedora; Linux x86_64", "Fedora", ""},
		{"debian", "X11; Debian; Linux x86_64", "Debian", ""},
		{"suse", "X11; SUSE Linux", "SUSE", ""},
		{"opensuse", "X11; openSUSE Linux", "SUSE", ""},
		{"mint", "X11; Linux Mint", "Linux Mint", ""},
		{"arch", "X11; Arch Linux", "Arch Linux", ""},
		{"gentoo", "X11; Gentoo Linux", "Gentoo", ""},
		{"manjaro", "X11; Manjaro Linux", "Manjaro", ""},
		{"blackberry", "BlackBerry 10", "BlackBerry", ""},
		{"bb10", "BB10", "BlackBerry", ""},
		{"symbian", "SymbianOS", "Symbian", ""},
		{"windows phone", "Windows Phone 8.1", "Windows Phone", ""},
		{"windows ce", "Windows CE 6.0", "Windows CE", ""},
		{"windows mobile", "Windows Mobile 6.5", "Windows Mobile", ""},
		{"webos", "webOS/3.0", "webOS", ""},
		{"hpwos", "hpwOS/2.0", "webOS", ""},
		{"bada", "Bada/2.0", "Bada", ""},
		{"meego", "MeeGo", "MeeGo", ""},
		{"maemo", "Maemo", "Maemo", ""},
		{"watchos", "watchOS 10", "watchOS", ""},
		{"tvos", "tvOS 17", "tvOS", ""},
		{"linux fallback", "X11; Linux x86_64", "Linux", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := p.ParseString("Mozilla/5.0 (" + tt.comment + ") AppleWebKit/537.36 Chrome/123.0 Safari/537.36")
			if r.OS.Name != tt.want || r.OS.Version != tt.version {
				t.Errorf("OS = {%q %q}, want {%q %q}", r.OS.Name, r.OS.Version, tt.want, tt.version)
			}
		})
	}
}

func TestMapWindowsNT(t *testing.T) {
	for in, want := range map[string]string{"10.0": "10", "6.3": "8.1", "6.2": "8", "6.1": "7", "6.0": "Vista", "5.1": "XP", "5.2": "XP", "11.0": "11.0"} {
		if got := mapWindowsNT(in); got != want {
			t.Errorf("mapWindowsNT(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMergeClientHintsCoverage(t *testing.T) {
	tests := []struct {
		name, brands, fullVersion, wantName, wantVersion, wantChannel string
	}{
		{"brand", `"Not;A=Brand";v="99", "Microsoft Edge";v="124.1", "Chromium";v="124"`, "", "Microsoft Edge", "124.1", ""},
		{"beta", `"Chrome Beta";v="125.0"`, "", "Chrome Beta", "125.0", "beta"},
		{"dev", `"Chrome Dev";v="126.0"`, "", "Chrome Dev", "126.0", "dev"},
		{"canary", `"Chrome Canary";v="127.0"`, "", "Chrome Canary", "127.0", "canary"},
		{"nightly", `"Firefox Nightly";v="128.0"`, "", "Firefox Nightly", "128.0", "nightly"},
		{"google chrome only", `"Google Chrome";v="124.0"`, "", "Chrome", "124.0", ""},
		{"full version", `"Google Chrome";v="124.0"`, "124.0.6367.91", "Chrome", "124.0.6367.91", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := ClientHints{UA: tt.brands, FullVersion: tt.fullVersion, Platform: "Windows", PlatformVersion: "13.0.0", Arch: "arm", Model: "Surface"}
			out := Result{}
			mergeClientHints(&ch, &out)
			if out.Browser.Name != tt.wantName || out.Browser.Version != tt.wantVersion || out.Browser.Channel != tt.wantChannel {
				t.Errorf("browser = %+v, want name=%q version=%q channel=%q", out.Browser, tt.wantName, tt.wantVersion, tt.wantChannel)
			}
			if out.OS.Name != "Windows 11" || out.CPU.Architecture != "arm" || out.Device.Model != "Surface" {
				t.Errorf("merged platform fields = OS %+v CPU %+v Device %+v", out.OS, out.CPU, out.Device)
			}
		})
	}
}

func TestBotDetectionDisabledAndCachesParse(t *testing.T) {
	ua := "Mozilla/5.0 (compatible; GPTBot/1.2; +https://openai.com/gptbot)"
	p, err := NewParser(WithBotDetection(false))
	if err != nil {
		t.Fatal(err)
	}
	if b := p.DetectBot(ua); b.IsBot {
		t.Fatalf("disabled detection returned bot %+v", b)
	}
	if r := p.ParseString(ua); r.IsBot {
		t.Fatalf("disabled parser returned bot %+v", r.Bot)
	}

	p, err = NewParser()
	if err != nil {
		t.Fatal(err)
	}
	ch := ClientHints{Platform: "Windows", PlatformVersion: "13.0.0"}
	cached := NewCachedParser(p, 2)
	if a, b := cached.Parse(Input{UAString: ua}), cached.Parse(Input{UAString: ua}); a.Bot.Name != b.Bot.Name {
		t.Fatal("cached parse changed result")
	}
	if got := cached.Stats(); got.Hits != 1 || got.Misses != 1 {
		t.Fatalf("cached stats = %+v", got)
	}
	if r := cached.Parse(Input{UAString: ua, ClientHints: ch}); r.OS.Name != "Windows 11" {
		t.Fatalf("cached CH parse OS = %+v", r.OS)
	}
	if got := cached.Stats(); got.Hits != 1 || got.Misses != 1 {
		t.Fatalf("Client Hints changed cache stats: %+v", got)
	}

	sharded := NewShardedCache(p, 2, 2)
	if a, b := sharded.Parse(Input{UAString: ua}), sharded.Parse(Input{UAString: ua}); a.Bot.Name != b.Bot.Name {
		t.Fatal("sharded parse changed result")
	}
	if got := sharded.Stats(); got.Hits != 1 || got.Misses != 1 {
		t.Fatalf("sharded stats = %+v", got)
	}
	if r := sharded.Parse(Input{UAString: ua, ClientHints: ch}); r.OS.Name != "Windows 11" {
		t.Fatalf("sharded CH parse OS = %+v", r.OS)
	}
	if got := sharded.Stats(); got.Hits != 1 || got.Misses != 1 {
		t.Fatalf("Client Hints changed sharded stats: %+v", got)
	}

	if NewCachedParser(p, 0).maxSize != 1024 || NewCachedParser(p, -1).maxSize != 1024 {
		t.Fatal("cached parser default size is not 1024")
	}
	if c := NewShardedCache(p, 0, 0); len(c.shards) != 16 || c.shards[0].maxSize != 256 {
		t.Fatal("sharded cache defaults are not 16 x 256")
	}
}

func TestShortLabelsMissingParts(t *testing.T) {
	tests := []struct {
		result      Result
		browser, os string
	}{
		{Result{Browser: Browser{Name: "Chrome"}, OS: OS{Name: "Windows"}}, "Chrome", "Windows"},
		{Result{Browser: Browser{Major: "123"}, OS: OS{Major: "11"}}, "", ""},
		{Result{}, "", ""},
	}
	for _, tt := range tests {
		if got := tt.result.ShortBrowser(); got != tt.browser {
			t.Errorf("ShortBrowser() = %q, want %q", got, tt.browser)
		}
		if got := tt.result.ShortOS(); got != tt.os {
			t.Errorf("ShortOS() = %q, want %q", got, tt.os)
		}
	}
}

func TestCustomRuleInvalidMatchesAndRegexes(t *testing.T) {
	tests := []struct {
		name   string
		option Option
	}{
		{"browser match", WithCustomBrowserRules([]BrowserRule{{Token: "x", Match: "fuzzy"}})},
		{"bot match", WithCustomBotRules([]BotRule{{Token: "x", Match: "fuzzy"}})},
		{"device match", WithCustomDeviceRules([]DeviceRule{{Token: "x", Match: "fuzzy"}})},
		{"browser regex", WithCustomBrowserRules([]BrowserRule{{Token: "[", Match: "regex"}})},
		{"bot regex", WithCustomBotRules([]BotRule{{Token: "[", Match: "regex"}})},
		{"device regex", WithCustomDeviceRules([]DeviceRule{{Token: "[", Match: "regex"}})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if p, err := NewParser(tt.option); err == nil || p != nil {
				t.Fatalf("NewParser() = (%v, %v), want an error", p, err)
			}
		})
	}
}

func TestFacebookAppVariants(t *testing.T) {
	p, err := NewParser()
	if err != nil {
		t.Fatal(err)
	}
	base := "Mozilla/5.0 (Linux; Android 13; Pixel 7) AppleWebKit/537.36 Chrome/120.0 Mobile Safari/537.36 "
	tests := []struct {
		tag, wantName, wantKind string
		detected                bool
	}{
		{"FBAN/MessengerLite", "Facebook Messenger Lite", "messaging", true},
		{"FBAN/mLite", "Facebook Messenger Lite", "messaging", true},
		{"FBAN/Messenger", "Facebook Messenger", "messaging", true},
		{"FBAN/MESSENGER", "Facebook Messenger", "messaging", true},
		{"FBAN/Orca-Android", "Facebook Messenger", "messaging", true},
		{"FBAN/EMA", "Facebook Lite", "social", true},
		{"FBAN/Groups", "Facebook Groups", "social", true},
		{"FBAN/FBPageAdmin", "Meta Business Suite", "productivity", true},
		{"FBAN/WhatsAppSMB", "WhatsApp Business", "messaging", true},
		{"FBAN/Stella", "Stella", "social", true},
		{"FBAN/FB4A", "Facebook", "social", true},
		{"FBAN/AudienceNetwork", "", "", false},
		{"FBAN", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			r := p.ParseString(base + "[" + tt.tag + ";FBAV/1.2.3]")
			if r.IsInApp != tt.detected {
				t.Fatalf("IsInApp = %t, want %t", r.IsInApp, tt.detected)
			}
			if tt.detected && (r.App.Name != tt.wantName || r.App.Kind != tt.wantKind || r.App.Version != "1.2.3") {
				t.Errorf("App = %+v, want name=%q kind=%q version=1.2.3", r.App, tt.wantName, tt.wantKind)
			}
		})
	}
	bad := p.ParseString(base + "xFBAN/FB4A;FBAV/1.2.3")
	if bad.IsInApp {
		t.Fatalf("tag without a valid boundary detected: %+v", bad.App)
	}
}
