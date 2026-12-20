package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"islamic-guide/internal/app"
)

func startBenchRuntime(b *testing.B) *app.Runtime {
	b.Helper()
	rt, err := app.Start(app.Config{DataDir: b.TempDir(), DisableServer: true})
	if err != nil {
		b.Fatalf("start runtime: %v", err)
	}
	b.Cleanup(func() { _ = rt.Close() })
	return rt
}

func BenchmarkColdStart(b *testing.B) {
	for i := 0; i < b.N; i++ {
		dir := filepath.Join(b.TempDir(), fmt.Sprintf("cold-%d", i))
		rt, err := app.Start(app.Config{DataDir: dir, DisableServer: true})
		if err != nil {
			b.Fatal(err)
		}
		if i == 0 {
			if info, statErr := os.Stat(filepath.Join(dir, "islamic-guide.db")); statErr == nil {
				b.ReportMetric(float64(info.Size())/(1024*1024), "db_MB")
			}
		}
		if err := rt.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWarmStart(b *testing.B) {
	dir := filepath.Join(b.TempDir(), "warm")
	rt, err := app.Start(app.Config{DataDir: dir, DisableServer: true})
	if err != nil {
		b.Fatal(err)
	}
	if err := rt.Close(); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		again, err := app.Start(app.Config{DataDir: dir, DisableServer: true})
		if err != nil {
			b.Fatal(err)
		}
		if err := again.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkQuranSearch(b *testing.B) {
	rt := startBenchRuntime(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := rt.Quran.Search("আল্লাহ", "", 10, 0); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHadithSearch(b *testing.B) {
	rt := startBenchRuntime(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := rt.Hadith.Search("আল্লাহ", "bukhari", 10, 0); err != nil {
			b.Fatal(err)
		}
	}
}
