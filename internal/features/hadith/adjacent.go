package hadith

import (
	"database/sql"
	"errors"
	"strings"
)

// GetAdjacent returns the previous and next hadith numbers of a narration in
// the collection reading order (book number, numeric hadith number).
func (s *Service) GetAdjacent(collectionID, number string) (Adjacent, error) {
	collectionID = strings.TrimSpace(collectionID)
	number = strings.TrimSpace(number)
	var out Adjacent
	err := s.st.DB().QueryRow(`
		SELECT COALESCE(prev, ''), COALESCE(next, '') FROM (
			SELECT hadith_number,
				LAG(hadith_number) OVER (ORDER BY book_number, CAST(hadith_number AS REAL), hadith_number) AS prev,
				LEAD(hadith_number) OVER (ORDER BY book_number, CAST(hadith_number AS REAL), hadith_number) AS next
			FROM hadiths WHERE collection_id = ?
		) WHERE hadith_number = ?`, collectionID, number).Scan(&out.Prev, &out.Next)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	return out, err
}
