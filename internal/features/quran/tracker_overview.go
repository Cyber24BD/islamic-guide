package quran

// GetTrackerDashboard returns current cycles, goals, this/previous month,
// this/previous year, lifetime totals and a monthly breakdown for selectedYear.
// Pass year/month <= 0 for the current period.
func (s *Service) GetTrackerDashboard(year, month int) (TrackerOverview, error) {
	loc := s.trackerLocation()
	now := s.clock().In(loc)
	curYear, curMonth := now.Year(), int(now.Month())
	if year < 2000 || year > 2200 {
		year = curYear
	}
	if month < 1 || month > 12 {
		month = curMonth
	}
	settings, err := loadTrackerSettingsRow(s.st.DB())
	if err != nil {
		return TrackerOverview{}, err
	}
	reading, err := s.currentTrackerCycle(TrackerModeReading, settings.KhatmTargetDays)
	if err != nil {
		return TrackerOverview{}, err
	}
	listening, err := s.currentTrackerCycle(TrackerModeListening, settings.KhatmTargetDays)
	if err != nil {
		return TrackerOverview{}, err
	}

	prevYear, prevMonth := curYear, curMonth-1
	if prevMonth < 1 {
		prevMonth = 12
		prevYear--
	}
	out := TrackerOverview{
		Today:         now.Format("2006-01-02"),
		Settings:      settings,
		Current:       TrackerCurrent{Reading: reading, Listening: listening},
		SelectedYear:  year,
		SelectedMonth: month,
		Months:        make([]MonthStats, 12),
	}
	if out.ThisMonth, err = s.periodStats(curYear, curMonth); err != nil {
		return TrackerOverview{}, err
	}
	if out.PreviousMonth, err = s.periodStats(prevYear, prevMonth); err != nil {
		return TrackerOverview{}, err
	}
	if out.ThisYear, err = s.periodStats(curYear, 0); err != nil {
		return TrackerOverview{}, err
	}
	if out.PreviousYear, err = s.periodStats(curYear-1, 0); err != nil {
		return TrackerOverview{}, err
	}
	if out.SelectedStats, err = s.periodStats(year, month); err != nil {
		return TrackerOverview{}, err
	}
	if err := s.fillYearMonths(&out, year); err != nil {
		return TrackerOverview{}, err
	}
	if out.Lifetime, err = s.lifetimeStats(); err != nil {
		return TrackerOverview{}, err
	}
	if out.Years, err = s.completionYears(curYear); err != nil {
		return TrackerOverview{}, err
	}
	if out.Recent, err = s.recentCompletions(12); err != nil {
		return TrackerOverview{}, err
	}
	return out, nil
}

func (s *Service) periodStats(year, month int) (PeriodStats, error) {
	out := PeriodStats{Year: year, Month: month}
	query := `SELECT mode, COUNT(*), COALESCE(SUM(duration_days), 0) FROM quran_khatm_completions
		WHERE year=? AND month=? GROUP BY mode`
	args := []any{year, month}
	if month == 0 {
		query = `SELECT mode, COUNT(*), COALESCE(SUM(duration_days), 0) FROM quran_khatm_completions
			WHERE year=? GROUP BY mode`
		args = []any{year}
	}
	rows, err := s.st.DB().Query(query, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var mode string
		var count, days int
		if err := rows.Scan(&mode, &count, &days); err != nil {
			return out, err
		}
		switch mode {
		case TrackerModeReading:
			out.Reading = count
			out.ReadingDays = days
		case TrackerModeListening:
			out.Listening = count
			out.ListeningDays = days
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	out.Total = out.Reading + out.Listening
	return out, nil
}

func (s *Service) fillYearMonths(out *TrackerOverview, year int) error {
	rows, err := s.st.DB().Query(`SELECT month, mode, COUNT(*), COALESCE(SUM(duration_days), 0)
		FROM quran_khatm_completions WHERE year=? GROUP BY month, mode ORDER BY month`, year)
	if err != nil {
		return err
	}
	byMonth := map[int]*MonthStats{}
	for rows.Next() {
		var m, count, days int
		var mode string
		if err := rows.Scan(&m, &mode, &count, &days); err != nil {
			_ = rows.Close()
			return err
		}
		if m < 1 || m > 12 {
			continue
		}
		ms := byMonth[m]
		if ms == nil {
			ms = &MonthStats{Month: m}
			byMonth[m] = ms
		}
		switch mode {
		case TrackerModeReading:
			ms.Reading = count
			ms.ReadingDays = days
		case TrackerModeListening:
			ms.Listening = count
			ms.ListeningDays = days
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for i := 0; i < 12; i++ {
		if ms := byMonth[i+1]; ms != nil {
			out.Months[i] = *ms
		} else {
			out.Months[i] = MonthStats{Month: i + 1}
		}
	}
	return nil
}

func (s *Service) lifetimeStats() (LifetimeStats, error) {
	var out LifetimeStats
	rows, err := s.st.DB().Query(`SELECT mode, COUNT(*), COALESCE(SUM(duration_days), 0),
		COALESCE(MIN(completed_at), ''), COALESCE(MAX(completed_at), '')
		FROM quran_khatm_completions GROUP BY mode`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	var firstAt, lastAt string
	for rows.Next() {
		var mode string
		var count, days int
		var minAt, maxAt string
		if err := rows.Scan(&mode, &count, &days, &minAt, &maxAt); err != nil {
			return out, err
		}
		if minAt != "" && (firstAt == "" || minAt < firstAt) {
			firstAt = minAt
		}
		if maxAt != "" && (lastAt == "" || maxAt > lastAt) {
			lastAt = maxAt
		}
		switch mode {
		case TrackerModeReading:
			out.Reading = count
			out.ReadingDays = days
		case TrackerModeListening:
			out.Listening = count
			out.ListeningDays = days
		}
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	out.Total = out.Reading + out.Listening
	out.FirstAt = firstAt
	out.LastAt = lastAt
	return out, nil
}

func (s *Service) completionYears(currentYear int) ([]int, error) {
	rows, err := s.st.DB().Query(`SELECT DISTINCT year FROM quran_khatm_completions ORDER BY year DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[int]bool{}
	years := []int{}
	for rows.Next() {
		var y int
		if err := rows.Scan(&y); err != nil {
			return nil, err
		}
		if !seen[y] {
			seen[y] = true
			years = append(years, y)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !seen[currentYear] {
		years = append([]int{currentYear}, years...)
	}
	return years, nil
}

func (s *Service) recentCompletions(limit int) ([]KhatmCompletion, error) {
	if limit <= 0 {
		limit = 12
	}
	rows, err := s.st.DB().Query(`SELECT id, mode, cycle_id, started_at, completed_at, duration_days
		FROM quran_khatm_completions ORDER BY completed_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []KhatmCompletion{}
	for rows.Next() {
		var c KhatmCompletion
		if err := rows.Scan(&c.ID, &c.Mode, &c.CycleID, &c.StartedAt, &c.CompletedAt, &c.DurationDays); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
