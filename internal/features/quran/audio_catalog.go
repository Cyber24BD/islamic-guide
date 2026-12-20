package quran

import (
	"fmt"
	"strings"
)

// Quran recitation sources. Audio is streamed from these free, public CDNs and
// may be cached per surah for offline listening (see audio.go).
const (
	audioSourceAlQuranCloud = "Al Quran Cloud"
	audioSourceMP3Quran     = "mp3quran.net"

	// DefaultReciterID is the reciter used when the user has not chosen one.
	DefaultReciterID = "alafasy"
)

// Reciter is one available Quran recitation voice for surah listening.
type Reciter struct {
	ID          string `json:"id"`
	NameBn      string `json:"nameBn"`
	NameEn      string `json:"nameEn"`
	NameAr      string `json:"nameAr"`
	Style       string `json:"style"` // "murattal" or "mujawwad"
	NoteBn      string `json:"noteBn"`
	Source      string `json:"source"`
	BitrateKbps int    `json:"bitrateKbps"`

	// template is a fmt format string with one integer surah placeholder.
	template string
}

// surahURL returns the remote MP3 URL for a surah (1-114).
func (r Reciter) surahURL(surah int) string {
	return fmt.Sprintf(r.template, surah)
}

// reciterCatalog is the curated set of recitations offered in the app. Every
// entry was checked against its CDN and serves all 114 surahs.
var reciterCatalog = []Reciter{
	{
		ID: "alafasy", NameBn: "মিশারি রাশিদ আল-আফাসি", NameEn: "Mishary Rashid Alafasy", NameAr: "مشاري راشد العفاسي",
		Style: "murattal", NoteBn: "কুয়েতের প্রখ্যাত কারি; স্পষ্ট ও মধুর তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.misharyrashidalafasy/%d.mp3",
	},
	{
		ID: "sudais", NameBn: "আব্দুর রহমান আস-সুদাইস", NameEn: "Abdulrahman As-Sudais", NameAr: "عبد الرحمن السديس",
		Style: "murattal", NoteBn: "মক্কার মসজিদুল হারামের ইমাম; প্রাণবন্ত তিলাওয়াত", Source: audioSourceMP3Quran, BitrateKbps: 128,
		template: "https://cdn.mp3quran.net/audio/abdulrahman-sudais/r1/%03d.mp3",
	},
	{
		ID: "abdulbasit-murattal", NameBn: "আব্দুল বাসিত আব্দুস সামাদ (মুরাত্তাল)", NameEn: "Abdul Basit Abdus Samad (Murattal)", NameAr: "عبد الباسط عبد الصمد",
		Style: "murattal", NoteBn: "মিসরের কিংবদন্তি কারি; ধীর ও স্পষ্ট তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.abdulbasitmurattal/%d.mp3",
	},
	{
		ID: "abdulbasit-mujawwad", NameBn: "আব্দুল বাসিত (মুজাওয়াদ)", NameEn: "Abdul Basit (Mujawwad)", NameAr: "عبد الباسط عبد الصمد (مجود)",
		Style: "mujawwad", NoteBn: "কিংবদন্তি সুরেলা মুজাওয়াদ তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.abdulbasitmujawwad/%d.mp3",
	},
	{
		ID: "maher-muaiqly", NameBn: "মাহের আল-মুআইকিলি", NameEn: "Maher Al Muaiqly", NameAr: "ماهر المعيقلي",
		Style: "murattal", NoteBn: "মক্কার মসজিদুল হারামের ইমাম; স্পষ্ট ও মধুর তিলাওয়াত", Source: audioSourceMP3Quran, BitrateKbps: 128,
		template: "https://cdn.mp3quran.net/audio/maher-muaiqly/r1/%03d.mp3",
	},
	{
		ID: "minshawi-mujawwad", NameBn: "মুহাম্মাদ সিদ্দিক আল-মিনশাবি (মুজাওয়াদ)", NameEn: "Muhammad Siddiq Al-Minshawi (Mujawwad)", NameAr: "محمد صديق المنشاوي (مجود)",
		Style: "mujawwad", NoteBn: "মিসরের হৃদয়স্পর্শী মুজাওয়াদ তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.muhammadsiddiqalminshawimujawwad/%d.mp3",
	},
	{
		ID: "husary", NameBn: "মাহমুদ খলিল আল-হুসারি", NameEn: "Mahmoud Khalil Al-Husary", NameAr: "محمود خليل الحصري",
		Style: "murattal", NoteBn: "মিসরের প্রখ্যাত কারি; শেখার জন্য স্পষ্ট তিলাওয়াত", Source: audioSourceMP3Quran, BitrateKbps: 128,
		template: "https://cdn.mp3quran.net/audio/mahmoud-husary/r1/%03d.mp3",
	},
	{
		ID: "shuraim", NameBn: "সৌদ আশ-শুরাইম", NameEn: "Saud Ash-Shuraim", NameAr: "سعود الشريم",
		Style: "murattal", NoteBn: "মক্কার মসজিদুল হারামের ইমাম; স্পষ্ট তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.saudalshuraim/%d.mp3",
	},
	{
		ID: "yasser-dosari", NameBn: "ইয়াসির আদ-দুসারি", NameEn: "Yasser Ad-Dossari", NameAr: "ياسر الدوسري",
		Style: "murattal", NoteBn: "মক্কার মসজিদুল হারামের ইমাম; সুরেলা তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.yasseraldossari/%d.mp3",
	},
	{
		ID: "muhammad-ayyub", NameBn: "মুহাম্মাদ আইয়ুব", NameEn: "Muhammad Ayyub", NameAr: "محمد أيوب",
		Style: "murattal", NoteBn: "মদিনার মসজিদে নববীর সাবেক ইমাম; কোমল তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.muhammadayyub/%d.mp3",
	},
	{
		ID: "fares-abbad", NameBn: "ফারিস আব্বাদ", NameEn: "Fares Abbad", NameAr: "فارس عباد",
		Style: "murattal", NoteBn: "প্রখ্যাত কারি; হৃদয়গ্রাহী তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.faresabbad/%d.mp3",
	},
	{
		ID: "ahmed-ajmi", NameBn: "আহমাদ আল-আজমি", NameEn: "Ahmed Al-Ajmi", NameAr: "أحمد بن علي العجمي",
		Style: "murattal", NoteBn: "সৌদি আরবের প্রখ্যাত কারি; স্পষ্ট তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.ahmedalajmi/%d.mp3",
	},
	{
		ID: "juhani", NameBn: "আবদুল্লাহ আওয়াদ আল-জুহানি", NameEn: "Abdullah Awad Al-Juhani", NameAr: "عبدالله عواد الجهني",
		Style: "murattal", NoteBn: "মক্কার মসজিদুল হারামের ইমাম; সুরেলা তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.abdullahawadaljuhani/%d.mp3",
	},
	{
		ID: "tablawi", NameBn: "মোহাম্মাদ আত-তাবলাওয়ি", NameEn: "Mohamed At-Tablawi", NameAr: "محمد الطبلاوي",
		Style: "murattal", NoteBn: "মিসরের প্রখ্যাত কারি; শক্তিশালী ও সুরেলা তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.mohamedtablawi/%d.mp3",
	},
	{
		ID: "mahmoud-banna", NameBn: "মাহমুদ আলি আল-বান্না", NameEn: "Mahmoud Ali Al-Banna", NameAr: "محمود علي البنا",
		Style: "murattal", NoteBn: "মিসরের প্রখ্যাত কারি; কোমল ও সুরেলা তিলাওয়াত", Source: audioSourceAlQuranCloud, BitrateKbps: 128,
		template: "https://cdn.islamic.network/quran/audio-surah/128/ar.mahmoudalialbanna/%d.mp3",
	},
}

func findReciter(id string) (Reciter, bool) {
	id = strings.TrimSpace(id)
	for _, r := range reciterCatalog {
		if r.ID == id {
			return r, true
		}
	}
	return Reciter{}, false
}

// ListReciters returns the curated recitation voices in display order.
func (s *Service) ListReciters() []Reciter {
	out := make([]Reciter, len(reciterCatalog))
	copy(out, reciterCatalog)
	return out
}

// GetReciter returns one reciter by id.
func (s *Service) GetReciter(id string) (Reciter, bool) {
	return findReciter(id)
}
