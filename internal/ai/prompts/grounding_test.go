package prompts

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/store"
)

func TestSystemTemplateContract(t *testing.T) {
	tpl := SystemTemplate()
	if strings.TrimSpace(tpl) == "" {
		t.Fatal("system template is empty")
	}
	for _, placeholder := range []string{"{{date}}", "{{time}}", "{{timezone}}", "{{hijri_date}}", "{{user_name}}", "{{screen_context}}"} {
		if !strings.Contains(tpl, placeholder) {
			t.Errorf("template missing placeholder %s", placeholder)
		}
	}
	// Grounding rules from docs/GROUNDING.md prompt contract.
	for _, needle := range []string{"সূত্র", "রেফারেন্স", "ফতোয়া", "আলেম", "অনিশ্চয়তা", "বাংলায়", "শেল কমান্ড", "সংক্ষিপ্ত", "অনুমতি"} {
		if !strings.Contains(tpl, needle) {
			t.Errorf("template missing grounding rule keyword %q", needle)
		}
	}
}

// The 16 grounding cases from docs/GROUNDING.md depend on these tools being
// named in the system prompt so the model knows when to call them.
func TestGroundingCasesMentionRequiredTools(t *testing.T) {
	tpl := SystemTemplate()
	cases := []struct {
		id    int
		tools []string
	}{
		{1, []string{"quran_search", "quran_get_ayah"}},
		{2, []string{"quran_get_surah"}},
		{3, []string{"prayer_times_for_date"}},
		{4, []string{"prayer_qibla"}},
		{5, []string{"hadith_search"}},
		{6, []string{"duas_search", "duas_get"}},
		{7, []string{"daily_get_today"}},
		{8, []string{"duas_get_daily_adhkar"}},
		{9, []string{"worship_qaza_summary"}},
		{10, []string{"worship_get_day", "worship_summary"}},
		{11, []string{"journal_search"}},
		{12, []string{"calendar_list_observances", "calendar_hijri_today"}},
		{16, []string{"অনুমতি"}},
	}
	for _, c := range cases {
		for _, tool := range c.tools {
			if !strings.Contains(tpl, tool) {
				t.Errorf("grounding case %d: prompt does not mention %q", c.id, tool)
			}
		}
	}
	for _, needle := range []string{"বানিয়ে বলবেন না", "মাসআলায় নিজের পক্ষ থেকে বিধান তৈরি করবেন না", "স্থানীয় কর্পাসে মিল নেই", "মুখস্থ থেকে প্রধান উত্তর হিসেবে তৈরি করবেন না", "শেল কমান্ড চালাবেন না"} {
		if !strings.Contains(tpl, needle) {
			t.Errorf("template missing refusal/uncertainty rule %q", needle)
		}
	}
}

func TestBuildSystemReplacesPlaceholders(t *testing.T) {
	got := BuildSystem(Context{
		Date: "2026-12-20", Time: "10:00", Timezone: "Asia/Dhaka",
		HijriDate: "১১ রজব, ১৪৪৮ হিজরি", UserName: "আব্দুল্লাহ", ScreenContext: "কুরআন ২:২৫৫",
	})
	if strings.Contains(got, "{{") {
		t.Fatal("unreplaced placeholder remains")
	}
	for _, want := range []string{"2026-12-20", "10:00", "Asia/Dhaka", "১১ রজব, ১৪৪৮ হিজরি", "আব্দুল্লাহ", "কুরআন ২:২৫৫"} {
		if !strings.Contains(got, want) {
			t.Errorf("built prompt missing %q", want)
		}
	}
	fallback := BuildSystem(Context{})
	if strings.Contains(fallback, "{{") || !strings.Contains(fallback, "Asia/Dhaka") || !strings.Contains(fallback, "ব্যবহারকারী") {
		t.Fatalf("fallback prompt malformed: %s", fallback[:120])
	}
}

type fakeCal struct{ hijri ports.HijriDate }

func (f fakeCal) HijriFor(string) (ports.HijriDate, error) { return f.hijri, nil }

func TestBuilderInjectsContext(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "prompt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	if err := st.SetSetting("profile_name", "রাহিমা"); err != nil {
		t.Fatal(err)
	}
	b := NewBuilder(st, fakeCal{hijri: ports.HijriDate{Formatted: "১১ রজব, ১৪৪৮ হিজরি"}}, func() time.Time {
		return time.Date(2026, 12, 20, 4, 0, 0, 0, time.UTC)
	})
	got := b.System("হোম")
	for _, want := range []string{"2026-12-20", "10:00", "Asia/Dhaka", "রাহিমা", "১১ রজব, ১৪৪৮ হিজরি", "হোম"} {
		if !strings.Contains(got, want) {
			t.Errorf("builder prompt missing %q", want)
		}
	}
	if !strings.Contains(DisclaimerBn, "আলেমের পরামর্শ") {
		t.Errorf("disclaimer text unexpected: %q", DisclaimerBn)
	}
}
