package uax_test

import (
	"fmt"
	"net/http/httptest"

	uax "github.com/motiv8-team/go-ua-parser"
)

func Example() {
	r := uax.Parse("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/123.0.6312.86 Safari/537.36")
	fmt.Printf("%s, %s, %s\n", r.Browser.Name, r.OS.Name, r.DeviceClass())
	// Output: Chrome, Windows, desktop
}

func ExampleParser_ParseString() {
	p, _ := uax.NewParser()
	r := p.ParseString("Mozilla/5.0 (X11; Linux x86_64; rv:126.0) Gecko/20100101 Firefox/126.0")
	fmt.Println(r.ShortBrowser())
	// Output: Firefox 126
}

func ExampleParser_DetectBot() {
	p, _ := uax.NewParser()
	b := p.DetectBot("Mozilla/5.0 (compatible; GPTBot/1.2; +https://openai.com/gptbot)")
	fmt.Printf("%s, %s, %s\n", b.Name, b.Class, b.Vendor)
	// Output: GPTBot, ai, OpenAI
}

func ExampleParser_ParseRequest() {
	p, _ := uax.NewParser()
	req := httptest.NewRequest("GET", "https://example.com", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/123.0.0.0 Safari/537.36")
	req.Header.Set("Sec-CH-UA-Platform", `"Windows"`)
	req.Header.Set("Sec-CH-UA-Platform-Version", `"13.0.0"`)
	r := p.ParseRequest(req)
	fmt.Println(r.OS.Name)
	// Output: Windows 11
}

func ExampleNewCachedParser() {
	p, _ := uax.NewParser()
	c := uax.NewCachedParser(p, 8)
	ua := "curl/8.4.0"
	c.ParseString(ua)
	c.ParseString(ua)
	s := c.Stats()
	fmt.Printf("hits=%d misses=%d\n", s.Hits, s.Misses)
	// Output: hits=1 misses=1
}

func ExampleNewShardedCache() {
	p, _ := uax.NewParser()
	c := uax.NewShardedCache(p, 4, 8)
	r := c.ParseString("curl/8.4.0")
	fmt.Printf("%s: %t\n", r.Bot.Name, r.IsBot)
	// Output: curl: true
}

func ExampleWithCustomBotRules() {
	p, _ := uax.NewParser(uax.WithCustomBotRules([]uax.BotRule{
		{Token: "InternalMonitor", Name: "Internal Monitor", Class: uax.BotMonitor, Vendor: "Example", Match: "exact"},
	}))
	b := p.DetectBot("InternalMonitor/1.0")
	fmt.Printf("%s, %s, %s\n", b.Name, b.Class, b.Vendor)
	// Output: Internal Monitor, monitor, Example
}
