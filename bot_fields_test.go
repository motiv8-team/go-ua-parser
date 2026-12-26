package uax

import "testing"

// A User-Agent is only a claim, so no builtin rule may report a verified bot.
func TestBuiltinRulesNeverVerify(t *testing.T) {
	for i := range builtinBotRules {
		if builtinBotRules[i].botIsVerified {
			t.Errorf("builtin rule %q is marked verified", builtinBotRules[i].pattern)
		}
	}
	if b := Parse("Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)").Bot; !b.IsBot || b.IsVerified {
		t.Errorf("spoofable Googlebot string: got %+v, want an unverified bot", b)
	}
}

func TestCustomRuleCanVerify(t *testing.T) {
	p, err := NewParser(WithCustomBotRules([]BotRule{{Token: "InternalBot", Name: "Internal", Class: BotMonitor, Verified: true}}))
	if err != nil {
		t.Fatal(err)
	}
	if b := p.DetectBot("InternalBot/1.0"); !b.IsVerified {
		t.Errorf("got %+v, want verified", b)
	}
}

func TestBotConfidence(t *testing.T) {
	p, _ := NewParser()
	for _, tt := range []struct {
		ua   string
		want float64
	}{
		{"GPTBot/1.2", 1},
		{"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", 1},
		{"Sogou web spider/4.0", 1},
		{"SomeUnknownCrawler/1.0", 0.7},
		{"Thing/1.0 (+https://example.com)", 0.8},
		{"Mozilla/5.0 (X11; Linux x86_64; rv:124.0) Gecko/20100101 Firefox/124.0", 0},
	} {
		if got := p.DetectBot(tt.ua).Confidence; got != tt.want {
			t.Errorf("%s: confidence %v, want %v", tt.ua, got, tt.want)
		}
	}
}
