package line

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/ncruces/go-sqlite3"
)

// Card is what a card message (a flex message, or a picture with links) says
// beyond its alt text.
type Card struct {
	Text  string        `json:"text,omitempty"`
	Links []LinkPreview `json:"links,omitempty"`
}

// flexNode is one component of a flex message: a carousel of bubbles, a
// bubble's parts, boxes of components, and the text and buttons in them.
type flexNode struct {
	Type, Layout, Text         string
	Contents                   []flexNode
	Header, Hero, Body, Footer *flexNode
	Action                     struct{ Label, URI string }
}

// parseCard reads the card of a flex message or rich image; nil when it says
// nothing more than alt, the text LINE shows where it cannot show the card.
func parseCard(meta map[string]any, alt string) *Card {
	c := &Card{}
	if s := metaString(meta, "FLEX_JSON"); s != "" {
		var n flexNode
		// A value of another type is skipped; the rest is still read.
		_ = json.Unmarshal([]byte(s), &n)
		c.Text = c.read(&n)
	}
	if s := metaString(meta, "MARKUP_JSON"); s != "" {
		var m struct {
			Actions map[string]struct {
				Text   string
				Params struct{ LinkURI string }
			}
		}
		_ = json.Unmarshal([]byte(s), &m)
		for _, k := range sortedKeys(m.Actions) {
			c.link(m.Actions[k].Params.LinkURI, m.Actions[k].Text)
		}
	}
	if c.Text == strings.TrimSpace(alt) {
		c.Text = ""
	}
	if c.Text == "" && c.Links == nil {
		return nil
	}
	return c
}

// read returns the text n shows, one line per row, and collects its links.
func (c *Card) read(n *flexNode) string {
	if n == nil {
		return ""
	}
	var parts []string
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}
	text := n.Text
	if n.Type == "text" {
		for _, span := range n.Contents {
			text += span.Text
		}
		add(strings.TrimSpace(text))
	} else {
		for _, p := range []*flexNode{n.Header, n.Hero, n.Body, n.Footer} {
			add(c.read(p))
		}
		for i := range n.Contents {
			add(c.read(&n.Contents[i]))
		}
	}
	if n.Action.URI != "" {
		c.link(n.Action.URI, orElse(n.Action.Label, text))
	} else if n.Type == "button" {
		add(n.Action.Label)
	}
	sep := "\n"
	if (n.Layout == "horizontal" || n.Layout == "baseline") && !slices.ContainsFunc(parts, func(s string) bool { return strings.Contains(s, "\n") }) {
		sep = " "
	}
	return strings.Join(parts, sep)
}

func (c *Card) link(url, title string) {
	if url == "" {
		return
	}
	title = strings.TrimSpace(title)
	if i := slices.IndexFunc(c.Links, func(l LinkPreview) bool { return l.URL == url }); i >= 0 {
		c.Links[i].Title = orElse(c.Links[i].Title, title)
		return
	}
	c.Links = append(c.Links, LinkPreview{URL: url, Title: title})
}

// registerCard defines linecli_card(metadata) on conn: what read shows of a
// card message, for search to match.
func registerCard(conn *sqlite3.Conn) error {
	return conn.CreateFunction("linecli_card", 1, sqlite3.DETERMINISTIC|sqlite3.INNOCUOUS, func(ctx sqlite3.Context, arg ...sqlite3.Value) {
		meta := parseMeta(arg[0].Text())
		lines := []string{metaString(meta, "ALT_TEXT")}
		if c := parseCard(meta, ""); c != nil {
			lines = append(lines, c.Text)
			for _, l := range c.Links {
				lines = append(lines, l.Title)
			}
		}
		ctx.ResultText(strings.Join(lines, "\n"))
	})
}
