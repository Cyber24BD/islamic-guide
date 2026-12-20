package hadith

import (
	"errors"
	"path/filepath"
	"testing"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

func TestGetAdjacentInReadingOrder(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	m := NewModule(st, events.NewBus())
	if _, err := st.Migrate(m.Migrations()); err != nil {
		t.Fatal(err)
	}
	rows := []struct {
		num  string
		book int
	}{
		{"2", 1}, {"10", 1}, {"1", 2}, {"3.5", 2},
	}
	for _, r := range rows {
		if _, err := st.DB().Exec(`INSERT INTO hadiths(collection_id, hadith_number, book_number, text_ar, text_bn, text_bn_norm) VALUES('bukhari',?,?,'ar','bn','bn')`, r.num, r.book); err != nil {
			t.Fatal(err)
		}
	}
	svc := m.Service()
	adj, err := svc.GetAdjacent("bukhari", "10")
	if err != nil {
		t.Fatal(err)
	}
	if adj.Prev != "2" || adj.Next != "1" {
		t.Fatalf("adjacent(10) = %+v, want prev=2 next=1", adj)
	}
	adj, err = svc.GetAdjacent("bukhari", "2")
	if err != nil || adj.Prev != "" || adj.Next != "10" {
		t.Fatalf("adjacent(2) = %+v err=%v", adj, err)
	}
	adj, err = svc.GetAdjacent("bukhari", "3.5")
	if err != nil || adj.Prev != "1" || adj.Next != "" {
		t.Fatalf("adjacent(3.5) = %+v err=%v", adj, err)
	}
	if _, err := svc.GetAdjacent("bukhari", "999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v", err)
	}
}
