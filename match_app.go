package uax

import "strings"

func (p *Parser) matchApp(tokens []token, ua string, out *Result) {
	if matchFacebookApp(ua, out) {
		return
	}
	for i := len(tokens) - 1; i >= 0; i-- {
		tk := &tokens[i]
		if tk.name == "" {
			continue
		}
		if r, ok := p.apps.lookup(tk.name); ok {
			out.App.Name = r.appName
			out.App.Version = tk.version
			out.App.Kind = r.appKind
			out.IsInApp = true
			return
		}
	}
}

// matchFacebookApp detects the in-app browsers of Meta's apps, which append a
// tag list such as "[FBAN/FBIOS;FBAV/445.0.0.35.117;...]" (iOS) or
// "[FB_IAB/FB4A;FBAV/29.0.0.23.13;]" (Android). The list is not made of
// space-separated product tokens, so it is read from the raw UA string. It does
// not allocate.
func matchFacebookApp(ua string, out *Result) bool {
	app := facebookTag(ua, "FBAN/")
	if app == "" {
		app = facebookTag(ua, "FB_IAB/")
	}
	// Audience Network is an ad SDK inside third-party apps, not a Meta app.
	if app == "" || strings.HasPrefix(app, "AudienceNetwork") {
		return false
	}

	name, kind := "Facebook", "social"
	switch {
	case strings.HasPrefix(app, "MessengerLite"), app == "mLite":
		name, kind = "Facebook Messenger Lite", "messaging"
	case strings.HasPrefix(app, "Messenger"), app == "MESSENGER", strings.HasPrefix(app, "Orca"):
		name, kind = "Facebook Messenger", "messaging"
	case app == "EMA":
		name = "Facebook Lite"
	case strings.HasPrefix(app, "Groups"):
		name = "Facebook Groups"
	case strings.HasPrefix(app, "FBPageAdmin"):
		name, kind = "Meta Business Suite", "productivity"
	case strings.HasPrefix(app, "WhatsAppSMB"):
		name, kind = "WhatsApp Business", "messaging"
	case strings.HasPrefix(app, "Stella"):
		name = "Stella"
	}
	out.App = App{Name: name, Version: facebookTag(ua, "FBAV/"), Kind: kind}
	out.IsInApp = true
	return true
}

// facebookTag returns the value of a tag (given with its trailing slash) in a
// Meta tag list, or "" if the tag is absent.
func facebookTag(ua, tag string) string {
	i := strings.Index(ua, tag)
	if i < 0 {
		return ""
	}
	if i > 0 && ua[i-1] != '[' && ua[i-1] != ';' && ua[i-1] != ' ' {
		return ""
	}
	v := ua[i+len(tag):]
	if end := strings.IndexAny(v, ";] "); end >= 0 {
		v = v[:end]
	}
	return v
}
