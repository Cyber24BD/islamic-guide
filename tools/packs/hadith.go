package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"islamic-guide/internal/kernel/packs"
	"islamic-guide/internal/kernel/textnorm"
)

type hadithSourceItem struct {
	HadithNumber json.Number     `json:"hadithnumber"`
	ArabicNumber json.RawMessage `json:"arabicnumber"`
	Text         string          `json:"text"`
	Grades       []struct {
		Grade string `json:"grade"`
	} `json:"grades"`
	Reference struct {
		Book   int `json:"book"`
		Hadith int `json:"hadith"`
	} `json:"reference"`
}

type hadithSource struct {
	Metadata struct {
		Name           string            `json:"name"`
		Sections       map[string]string `json:"sections"`
		SectionDetails map[string]struct {
			First float64 `json:"hadithnumber_first"`
			Last  float64 `json:"hadithnumber_last"`
		} `json:"section_details"`
	} `json:"metadata"`
	Hadiths []hadithSourceItem `json:"hadiths"`
}

type collectionRow struct {
	ID            string `json:"id"`
	NameBn        string `json:"name_bn"`
	NameAr        string `json:"name_ar"`
	AuthorBn      string `json:"author_bn"`
	DescriptionBn string `json:"description_bn"`
	HadithCount   int    `json:"hadith_count"`
	BookCount     int    `json:"book_count"`
}

type bookRow struct {
	CollectionID string `json:"collection_id"`
	BookNumber   int    `json:"book_number"`
	NameBn       string `json:"name_bn"`
	NameEn       string `json:"name_en"`
}

type hadithRow struct {
	CollectionID string `json:"collection_id"`
	HadithNumber string `json:"hadith_number"`
	ArabicNumber string `json:"arabic_number"`
	BookNumber   int    `json:"book_number"`
	TextAr       string `json:"text_ar"`
	TextBn       string `json:"text_bn"`
	TextBnNorm   string `json:"text_bn_norm"`
	Grade        string `json:"grade"`
	Reference    string `json:"reference"`
}

type hadithMeta struct {
	id, packKindTitle, nameBn, nameAr, author, description, sourceFileAr, sourceFileBn string
	bundled                                                                            bool
	requireBooks                                                                       bool
}

func (b *builder) buildHadith(m hadithMeta) (packs.Manifest, map[string][]byte, bool, error) {
	arData, err := b.file(m.sourceFileAr)
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	bnData, err := b.file(m.sourceFileBn)
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	var ar, bn hadithSource
	if err := json.Unmarshal(arData, &ar); err != nil {
		return packs.Manifest{}, nil, false, fmt.Errorf("arabic source: %w", err)
	}
	if err := json.Unmarshal(bnData, &bn); err != nil {
		return packs.Manifest{}, nil, false, fmt.Errorf("bangla source: %w", err)
	}
	arByNum := map[string]hadithSourceItem{}
	for _, h := range ar.Hadiths {
		arByNum[h.HadithNumber.String()] = h
	}
	// Books from metadata.sections; key 0 is kept when it has a real name
	// (Sahih Muslim starts with an "Introduction" section numbered 0).
	type kv struct {
		n    int
		name string
	}
	var secs []kv
	for k, v := range bn.Metadata.Sections {
		n, err := strconv.Atoi(k)
		if err != nil || n < 0 || strings.TrimSpace(v) == "" {
			continue
		}
		secs = append(secs, kv{n: n, name: strings.TrimSpace(v)})
	}
	sort.Slice(secs, func(i, j int) bool { return secs[i].n < secs[j].n })
	books := make([]bookRow, 0, len(secs))
	for _, s := range secs {
		books = append(books, bookRow{CollectionID: m.id, BookNumber: s.n, NameBn: b.localizeBookName(s.name), NameEn: s.name})
	}
	type span struct {
		book        int
		first, last float64
	}
	var spans []span
	for k, d := range bn.Metadata.SectionDetails {
		n, err := strconv.Atoi(k)
		if err != nil || n < 0 || d.Last <= 0 {
			continue
		}
		spans = append(spans, span{book: n, first: d.First, last: d.Last})
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].first < spans[j].first })
	bookFor := func(num float64, fallback int) int {
		for _, s := range spans {
			if num >= s.first && num <= s.last {
				return s.book
			}
		}
		return fallback
	}
	rows := make([]hadithRow, 0, len(bn.Hadiths))
	for _, h := range bn.Hadiths {
		num := h.HadithNumber.String()
		numF, _ := h.HadithNumber.Float64()
		arRow, ok := arByNum[num]
		if !ok {
			continue
		}
		bookNum := bookFor(numF, h.Reference.Book)
		if bookNum == 0 && h.Reference.Book != 0 {
			bookNum = h.Reference.Book
		}
		if bookNum == 0 && arRow.Reference.Book != 0 {
			bookNum = arRow.Reference.Book
		}
		grades := make([]string, 0, len(h.Grades))
		for _, g := range h.Grades {
			if g.Grade != "" {
				grades = append(grades, g.Grade)
			}
		}
		if len(grades) == 0 {
			for _, g := range arRow.Grades {
				if g.Grade != "" {
					grades = append(grades, g.Grade)
				}
			}
		}
		textBn := strings.TrimSpace(h.Text)
		rows = append(rows, hadithRow{
			CollectionID: m.id, HadithNumber: num,
			ArabicNumber: cleanNumber(rawString(h.ArabicNumber), rawString(arRow.ArabicNumber)), BookNumber: bookNum,
			TextAr: strings.TrimSpace(arRow.Text), TextBn: textBn, TextBnNorm: textnorm.StripBangla(textBn),
			Grade:     strings.Join(dedupe(grades), "; "),
			Reference: fmt.Sprintf("%s %s", m.nameBn, num),
		})
	}
	if len(rows) == 0 {
		return packs.Manifest{}, nil, false, fmt.Errorf("no hadiths parsed")
	}
	if m.requireBooks && len(books) == 0 {
		books = append(books, bookRow{CollectionID: m.id, BookNumber: 1, NameBn: "সকল হাদিস", NameEn: "All"})
	}
	coll := []collectionRow{{
		ID: m.id, NameBn: m.nameBn, NameAr: m.nameAr, AuthorBn: m.author, DescriptionBn: m.description,
		HadithCount: len(rows), BookCount: len(books),
	}}
	fs1, d1, err := dataFile("hadith_collections", "collection.json", "json", coll, len(coll))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	fs2, d2, err := dataFile("hadith_books", "books.json", "json", books, len(books))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	fs3, d3, err := dataFile("hadiths", "hadiths.json", "json", rows, len(rows))
	if err != nil {
		return packs.Manifest{}, nil, false, err
	}
	man := packs.Manifest{
		ID: "hadith-" + m.id, Version: "1.0.0", Kind: packs.KindHadithCollection, Language: "ar+bn",
		Title: m.packKindTitle, Description: m.description, MinAppVersion: appVersion, RowCount: len(rows),
		Source:  "fawazahmed0/hadith-api@df57907 (ara-" + m.id + ", ben-" + m.id + ")",
		License: "Unlicense (data repo); আরবি মূল ও বাংলা অনুবাদ অপরিবর্তিত অবস্থায় পুনর্বিতরণ",
		Files:   []packs.FileSpec{fs1, fs2, fs3}, DataScope: &packs.DataScope{Column: "collection_id", Value: m.id},
	}
	return man, map[string][]byte{"collection.json": d1, "books.json": d2, "hadiths.json": d3}, m.bundled, nil
}

func rawString(r json.RawMessage) string {
	s := strings.TrimSpace(string(r))
	s = strings.Trim(s, `"`)
	if s == "null" {
		return ""
	}
	return s
}

func cleanNumber(ar, bn string) string {
	if ar != "" {
		return ar
	}
	return bn
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func (b *builder) buildBukhari() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "bukhari", packKindTitle: "সহিহ বুখারি", nameBn: "সহিহ বুখারি", nameAr: "صحيح البخاري",
		author: "ইমাম মুহাম্মদ ইবনু ইসমাইল আল-বুখারি", description: "সহিহ বুখারির আরবি মূল ও বাংলা অনুবাদ",
		sourceFileAr: "hadith-ar-bukhari.json", sourceFileBn: "hadith-bn-bukhari.json", bundled: true, requireBooks: true,
	})
}

func (b *builder) buildMuslim() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "muslim", packKindTitle: "সহিহ মুসলিম", nameBn: "সহিহ মুসলিম", nameAr: "صحيح مسلم",
		author: "ইমাম মুসলিম ইবনুল হাজ্জাজ", description: "সহিহ মুসলিমের আরবি মূল ও বাংলা অনুবাদ",
		sourceFileAr: "hadith-ar-muslim.json", sourceFileBn: "hadith-bn-muslim.json", bundled: false, requireBooks: true,
	})
}

func (b *builder) buildNawawi() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "nawawi", packKindTitle: "ইমাম নববীর চল্লিশ হাদিস", nameBn: "ইমাম নববীর চল্লিশ হাদিস", nameAr: "الأربعون النووية",
		author: "ইমাম ইয়াহইয়া ইবনু শারাফ আন-নববী", description: "ইমাম নববীর বিখ্যাত চল্লিশ হাদিস সংকলন",
		sourceFileAr: "hadith-ar-nawawi.json", sourceFileBn: "hadith-bn-nawawi.json", bundled: false, requireBooks: false,
	})
}

func (b *builder) buildAbuDawud() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "abudawud", packKindTitle: "সুনানে আবু দাউদ", nameBn: "সুনানে আবু দাউদ", nameAr: "سنن أبي داود",
		author: "ইমাম আবু দাউদ সুলাইমান ইবনুল আশ'আস", description: "আহকাম ও ফিকহের হাদিসে সমৃদ্ধ বিখ্যাত সুনান গ্রন্থ; আরবি মূল ও বাংলা অনুবাদ",
		sourceFileAr: "hadith-ar-abudawud.json", sourceFileBn: "hadith-bn-abudawud.json", bundled: false, requireBooks: true,
	})
}

func (b *builder) buildTirmidhi() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "tirmidhi", packKindTitle: "জামি' আত-তিরমিজি", nameBn: "জামি' আত-তিরমিজি", nameAr: "جامع الترمذي",
		author: "ইমাম আবু ঈসা মুহাম্মদ আত-তিরমিজি", description: "হাদিসের পাশাপাশি মান ও ফিকহি মন্তব্যসহ তিরমিজির বিখ্যাত সংকলন",
		sourceFileAr: "hadith-ar-tirmidhi.json", sourceFileBn: "hadith-bn-tirmidhi.json", bundled: false, requireBooks: true,
	})
}

func (b *builder) buildNasai() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "nasai", packKindTitle: "সুনানে আন-নাসাই", nameBn: "সুনানে আন-নাসাই", nameAr: "سنن النسائي",
		author: "ইমাম আহমদ ইবনু শু'আইব আন-নাসাই", description: "ইমাম নাসাইয়ের বিখ্যাত সুনান; সহিহ হাদিসের সমৃদ্ধ সংকলন",
		sourceFileAr: "hadith-ar-nasai.json", sourceFileBn: "hadith-bn-nasai.json", bundled: false, requireBooks: true,
	})
}

func (b *builder) buildIbnMajah() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "ibnmajah", packKindTitle: "সুনানে ইবনে মাজাহ", nameBn: "সুনানে ইবনে মাজাহ", nameAr: "سنن ابن ماجه",
		author: "ইমাম ইবনু মাজাহ আল-কাজউইনি", description: "কুতুবুস সিত্তার অন্যতম; ইবনু মাজাহর সুনান সহ আরবি মূল ও বাংলা অনুবাদ",
		sourceFileAr: "hadith-ar-ibnmajah.json", sourceFileBn: "hadith-bn-ibnmajah.json", bundled: false, requireBooks: true,
	})
}

func (b *builder) buildMalik() (packs.Manifest, map[string][]byte, bool, error) {
	return b.buildHadith(hadithMeta{
		id: "malik", packKindTitle: "মুয়াত্তা ইমাম মালিক", nameBn: "মুয়াত্তা ইমাম মালিক", nameAr: "موطأ الإمام مالك",
		author: "ইমাম মালিক ইবনু আনাস", description: "ইমাম মালিকের মুয়াত্তা; মদিনার আমল ও হাদিসের প্রাচীন সংকলন",
		sourceFileAr: "hadith-ar-malik.json", sourceFileBn: "hadith-bn-malik.json", bundled: false, requireBooks: true,
	})
}
