package prompts

import (
	_ "embed"
	"strings"
)

// DisclaimerBn is shown under the AI composer and included in prompt output.
const DisclaimerBn = "AI-এর উত্তর ভুল হতে পারে। দ্বীনি মাসআলায় নির্ভরযোগ্য আলেমের পরামর্শ নিন।"

//go:embed system_bn.md
var systemTemplate string

// SystemTemplate returns the raw Bangla system prompt template.
func SystemTemplate() string { return systemTemplate }

// Context carries dynamic values injected into the system prompt.
type Context struct {
	Date          string
	Time          string
	Timezone      string
	HijriDate     string
	UserName      string
	ScreenContext string
}

// BuildSystem renders the Bangla system prompt with the given context.
func BuildSystem(c Context) string {
	replacements := map[string]string{
		"{{date}}":           fallback(c.Date, "অজানা"),
		"{{time}}":           fallback(c.Time, "অজানা"),
		"{{timezone}}":       fallback(c.Timezone, "Asia/Dhaka"),
		"{{hijri_date}}":     fallback(c.HijriDate, "অজানা"),
		"{{user_name}}":      fallback(c.UserName, "ব্যবহারকারী"),
		"{{screen_context}}": fallback(c.ScreenContext, "হোম"),
	}
	out := systemTemplate
	for k, v := range replacements {
		out = strings.ReplaceAll(out, k, v)
	}
	return strings.TrimSpace(out)
}

func fallback(v, def string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}
