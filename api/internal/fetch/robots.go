package fetch

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Robots holds the robots.txt rules that apply to one user agent. It
// implements the parts of RFC 9309 the fetcher needs: user-agent groups,
// Allow/Disallow prefix rules with the longest match winning (Allow wins a
// tie), "*" and "$" wildcards, and the non-standard Crawl-delay.
type Robots struct {
	rules      []robotsRule
	CrawlDelay time.Duration
}

type robotsRule struct {
	allow   bool
	pattern string
}

// AllowAll is the policy used when a site has no robots.txt.
var AllowAll = &Robots{}

// DisallowAll is the policy used when robots.txt cannot be fetched because
// of a server error: RFC 9309 says to assume complete disallow.
var DisallowAll = &Robots{rules: []robotsRule{{allow: false, pattern: "/"}}}

// ParseRobots reads a robots.txt body and returns the rules for the agent
// whose product token is agent (e.g. "marianmap-ingest"). Groups naming the
// agent take precedence over the "*" group.
func ParseRobots(r io.Reader, agent string) *Robots {
	agent = strings.ToLower(agent)
	type group struct {
		agents []string
		rules  []robotsRule
		delay  time.Duration
	}
	var groups []*group
	var cur *group
	lastWasAgent := false

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line, _, _ := strings.Cut(sc.Text(), "#")
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		switch key {
		case "user-agent":
			if !lastWasAgent || cur == nil {
				cur = &group{}
				groups = append(groups, cur)
			}
			cur.agents = append(cur.agents, strings.ToLower(value))
			lastWasAgent = true
			continue
		case "allow", "disallow":
			if cur != nil && value != "" {
				cur.rules = append(cur.rules, robotsRule{allow: key == "allow", pattern: value})
			}
		case "crawl-delay":
			if cur != nil {
				if secs, err := strconv.ParseFloat(value, 64); err == nil && secs > 0 {
					cur.delay = time.Duration(secs * float64(time.Second))
				}
			}
		}
		lastWasAgent = false
	}

	var specific, wildcard []*group
	for _, g := range groups {
		for _, a := range g.agents {
			switch {
			case a == "*":
				wildcard = append(wildcard, g)
			case a != "" && strings.Contains(agent, a):
				specific = append(specific, g)
			}
		}
	}
	chosen := specific
	if len(chosen) == 0 {
		chosen = wildcard
	}
	out := &Robots{}
	for _, g := range chosen {
		out.rules = append(out.rules, g.rules...)
		out.CrawlDelay = max(out.CrawlDelay, g.delay)
	}
	return out
}

// Allowed reports whether path (with any query string) may be fetched.
func (r *Robots) Allowed(path string) bool {
	if path == "" {
		path = "/"
	}
	best, allowed := -1, true
	for _, rule := range r.rules {
		if !matchPattern(rule.pattern, path) {
			continue
		}
		n := len(rule.pattern)
		if n > best || (n == best && rule.allow) {
			best, allowed = n, rule.allow
		}
	}
	return allowed
}

// matchPattern matches a robots.txt path pattern, where "*" matches any
// sequence and a trailing "$" anchors the end. Patterns are otherwise
// prefixes of the path.
func matchPattern(pattern, path string) bool {
	expr := regexp.QuoteMeta(strings.TrimSuffix(pattern, "$"))
	expr = "^" + strings.ReplaceAll(expr, `\*`, ".*")
	if strings.HasSuffix(pattern, "$") {
		expr += "$"
	}
	re, err := regexp.Compile(expr)
	return err == nil && re.MatchString(path)
}
