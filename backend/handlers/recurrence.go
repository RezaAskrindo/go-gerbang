package handlers

// import (
// 	"fmt"
// 	"sort"
// 	"strconv"
// 	"strings"
// 	"time"

// 	"go-gerbang/models"
// )

// const maxPeriods = 6000

// func parseHHMM(v string) (int, int, error) {
// 	parts := strings.Split(v, ":")
// 	if len(parts) != 2 {
// 		return 0, 0, fmt.Errorf("run_local_time harus berformat HH:MM")
// 	}
// 	h, e1 := strconv.Atoi(parts[0])
// 	m, e2 := strconv.Atoi(parts[1])
// 	if e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
// 		return 0, 0, fmt.Errorf("run_local_time harus berformat HH:MM")
// 	}
// 	return h, m, nil
// }

// func daysIn(y int, m time.Month) int {
// 	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
// }

// func isoWeekday(t time.Time) int {
// 	wd := int(t.Weekday())
// 	if wd == 0 {
// 		wd = 7
// 	}
// 	return wd
// }

// func toInts(a []int64) []int {
// 	out := make([]int, len(a))
// 	for i, v := range a {
// 		out[i] = int(v)
// 	}
// 	return out
// }

// func dayCandidates(y int, m time.Month, days []int, policy string,
// 	at func(int, time.Month, int) time.Time) []time.Time {
// 	last := daysIn(y, m)
// 	var out []time.Time
// 	for _, d := range days {
// 		switch {
// 		case d == -1:
// 			out = append(out, at(y, m, last))
// 		case d > last:
// 			if policy == models.PolicyClamp {
// 				out = append(out, at(y, m, last))
// 			} // skip: bulan ini dilewati
// 		default:
// 			out = append(out, at(y, m, d))
// 		}
// 	}
// 	return out
// }

// // ComputeNext mengembalikan kemunculan pertama yang > after dan >= start_at (UTC).
// // nil berarti tidak ada kemunculan lagi.
// func ComputeNext(s *models.Schedule, after time.Time) (*time.Time, error) {
// 	loc, err := time.LoadLocation(s.Timezone)
// 	if err != nil {
// 		return nil, fmt.Errorf("timezone tidak valid: %w", err)
// 	}
// 	h, mi, err := parseHHMM(s.RunLocalTime)
// 	if err != nil {
// 		return nil, err
// 	}
// 	start := s.StartAt.In(loc)
// 	step := s.IntervalN
// 	if step < 1 {
// 		step = 1
// 	}
// 	at := func(y int, m time.Month, d int) time.Time {
// 		return time.Date(y, m, d, h, mi, 0, 0, loc) // time.Date menormalkan overflow hari
// 	}
// 	pick := func(c []time.Time) *time.Time {
// 		sort.Slice(c, func(i, j int) bool { return c[i].Before(c[j]) })
// 		for _, t := range c {
// 			if t.After(after) && !t.Before(s.StartAt) {
// 				u := t.UTC()
// 				return &u
// 			}
// 		}
// 		return nil
// 	}

// 	switch s.Freq {
// 	case models.FreqOnce:
// 		return pick([]time.Time{s.StartAt}), nil

// 	case models.FreqDaily:
// 		k := 0
// 		if after.After(start) {
// 			k = int(after.Sub(start).Hours()/24)/step - 1
// 			if k < 0 {
// 				k = 0
// 			}
// 		}
// 		for i := 0; i < maxPeriods; i, k = i+1, k+1 {
// 			c := at(start.Year(), start.Month(), start.Day()+k*step)
// 			if t := pick([]time.Time{c}); t != nil {
// 				return t, nil
// 			}
// 		}

// 	case models.FreqWeekly:
// 		wd := isoWeekday(start)
// 		days := toInts(s.ByWeekday)
// 		if len(days) == 0 {
// 			days = []int{wd}
// 		}
// 		for k := 0; k < maxPeriods; k++ {
// 			base := start.Day() - (wd - 1) + 7*k*step
// 			var c []time.Time
// 			for _, d := range days {
// 				c = append(c, at(start.Year(), start.Month(), base+d-1))
// 			}
// 			if t := pick(c); t != nil {
// 				return t, nil
// 			}
// 		}

// 	case models.FreqMonthly:
// 		days := toInts(s.ByMonthDay)
// 		if len(days) == 0 {
// 			days = []int{start.Day()}
// 		}
// 		for k := 0; k < maxPeriods; k++ {
// 			total := int(start.Month()) - 1 + k*step
// 			y := start.Year() + total/12
// 			m := time.Month(total%12 + 1)
// 			if t := pick(dayCandidates(y, m, days, s.MonthDayPolicy, at)); t != nil {
// 				return t, nil
// 			}
// 		}

// 	case models.FreqYearly:
// 		days := toInts(s.ByMonthDay)
// 		if len(days) == 0 {
// 			days = []int{start.Day()}
// 		}
// 		months := toInts(s.ByMonth)
// 		if len(months) == 0 {
// 			months = []int{int(start.Month())}
// 		}
// 		for k := 0; k < maxPeriods; k++ {
// 			y := start.Year() + k*step
// 			var c []time.Time
// 			for _, m := range months {
// 				c = append(c, dayCandidates(y, time.Month(m), days, s.MonthDayPolicy, at)...)
// 			}
// 			if t := pick(c); t != nil {
// 				return t, nil
// 			}
// 		}

// 	default:
// 		return nil, fmt.Errorf("freq tidak dikenal: %s", s.Freq)
// 	}
// 	return nil, nil
// }

// // NextAfter menerapkan batas end_at dan max_runs di atas ComputeNext.
// // runCountAfter = jumlah run setelah kemunculan saat ini dihitung.
// func (s *models.Schedule) NextAfter(after time.Time, runCountAfter int) (*time.Time, error) {
// 	if s.MaxRuns != nil && runCountAfter >= *s.MaxRuns {
// 		return nil, nil
// 	}
// 	n, err := ComputeNext(s, after)
// 	if err != nil || n == nil {
// 		return nil, err
// 	}
// 	if s.EndAt != nil && n.After(*s.EndAt) {
// 		return nil, nil
// 	}
// 	return n, nil
// }

// // firstNext: kemunculan pertama dari sekarang (tanpa backfill).
// func (s *Schedule) firstNext(now time.Time) (*time.Time, error) {
// 	after := s.StartAt.Add(-time.Nanosecond)
// 	if now.After(after) {
// 		after = now
// 	}
// 	return s.NextAfter(after, s.RunCount)
// }
