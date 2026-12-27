package uax

import "strings"

func (p *Parser) matchBot(tokens []token, ua string, out *Result) {
	if !p.cfg.enableBotDetection {
		return
	}
	// Try ruleTable first (exact name match against tokens)
	for i := range tokens {
		tk := &tokens[i]
		if tk.name != "" {
			if r, ok := p.bots.lookup(tk.name); ok {
				out.setBot(r, tk.version)
				return
			}
		}
	}
	// Also check comments for bot names (e.g. "compatible; Googlebot/2.1; ...")
	for i := range tokens {
		rest := tokens[i].comment
		for rest != "" {
			part := rest
			if semi := strings.IndexByte(rest, ';'); semi >= 0 {
				part, rest = rest[:semi], rest[semi+1:]
			} else {
				rest = ""
			}
			// Extract name/version from part
			name, ver := strings.TrimSpace(part), ""
			if slash := strings.IndexByte(name, '/'); slash >= 0 {
				name, ver = name[:slash], name[slash+1:]
			}
			if name == "" {
				continue
			}
			if r, ok := p.bots.lookup(name); ok {
				out.setBot(r, ver)
				return
			}
		}
	}
	// Heuristic fallback
	bot := detectBotHeuristic(ua)
	if bot.IsBot {
		out.Bot = bot
		out.IsBot = true
	}
}

// setBot records a match against a named bot rule.
func (out *Result) setBot(r *rule, version string) {
	out.Bot = Bot{
		IsBot:      true,
		Name:       r.botName,
		Class:      r.botClass,
		Vendor:     r.botVendor,
		IsVerified: r.botIsVerified,
		Version:    version,
		Confidence: 1,
	}
	out.IsBot = true
}

// containsFold checks if s contains substr (case-insensitive) without allocating.
func containsFold(s, substr string) bool {
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if hasPrefixFold(s[i:], substr) {
			return true
		}
	}
	return false
}

func hasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		a, b := s[i], prefix[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

// botWords are common bot indicators (matched case-insensitively).
// "bot/" must stay first: see detectBotHeuristic.
var botWords = newWordSet(
	"bot/", "bot;", "bot ", "crawler", "spider", "scraper",
	"archiver", "transcoder", "fetcher", "validator",
	"checker", "extractor", "monitoring", "analyzer",
)

// cliTools are HTTP clients recognised by prefix (matched case-insensitively).
var cliTools = [...]string{
	"curl/", "wget/", "python-requests/", "httpie/", "java/",
	"go-http-client/", "node-fetch/", "axios/", "libwww-perl/", "php/",
}

// androidDetails returns the bounds of the part of an Android platform comment
// that follows the word "Android", up to the closing parenthesis. It holds the
// device model, which may look like a bot name ("CUBOT X30", "Spider 8").
func androidDetails(ua string) (start, end int) {
	i := strings.Index(ua, "Android ")
	if i < 0 || strings.LastIndexByte(ua[:i], '(') <= strings.LastIndexByte(ua[:i], ')') {
		return len(ua), len(ua)
	}
	depth := 1
	for j := i; j < len(ua); j++ {
		switch ua[j] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i, j
			}
		}
	}
	return i, len(ua)
}

func detectBotHeuristic(ua string) Bot {
	// Sogou names its crawlers "Sogou web spider/4.0", "Sogou-Test-Spider/4.0"
	// and so on. "Sogou" alone is not enough: it also makes browsers.
	if strings.Contains(ua, "Sogou") && containsFold(ua, "spider") {
		return Bot{IsBot: true, Name: "Sogou Spider", Class: BotSearch, Vendor: "Sogou", Confidence: 1}
	}

	start, end := androidDetails(ua)
	if botWords.match(ua[:start]) != noPattern || botWords.match(ua[end:]) != noPattern ||
		botWords.match(ua[start:end]) == 0 { // only "bot/" counts in a device model
		return Bot{IsBot: true, Class: BotOther, Confidence: 0.7}
	}

	// Bots that send nothing but their name, e.g. "AudistoBot".
	if len(ua) >= 3 && hasPrefixFold(ua[len(ua)-3:], "bot") {
		return Bot{IsBot: true, Class: BotOther, Confidence: 0.7}
	}

	// URL in UA is a strong bot signal
	if strings.Contains(ua, "+http://") || strings.Contains(ua, "+https://") {
		return Bot{IsBot: true, Class: BotOther, Confidence: 0.8}
	}

	// Known CLI tools (case-insensitive prefix check)
	for _, tool := range cliTools {
		if hasPrefixFold(ua, tool) {
			name := ua[:strings.IndexByte(ua, '/')]
			return Bot{IsBot: true, Class: BotOther, Name: name, Confidence: 0.9}
		}
	}

	return Bot{}
}
