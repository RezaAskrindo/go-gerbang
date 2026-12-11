package services

// import (
// 	"context"
// 	"encoding/json"
// 	"errors"
// 	"fmt"
// 	"log"
// 	netmail "net/mail"
// 	"strings"
// 	"time"

// 	"github.com/google/uuid"
// 	"github.com/lib/pq"
// 	"gorm.io/datatypes"
// 	"gorm.io/gorm"
// 	"gorm.io/gorm/clause"
// )

// type ValidationError struct{ Msg string }

// func (e ValidationError) Error() string { return e.Msg }
// func invalid(f string, a ...any) error  { return ValidationError{Msg: fmt.Sprintf(f, a...)} }

// var errStale = errors.New("stale trigger")

// type Service struct {
// 	db    *gorm.DB
// 	armer *Armer
// }

// func NewService(db *gorm.DB, armer *Armer) *Service { return &Service{db: db, armer: armer} }

// // ---------- input ----------

// type CreateScheduleInput struct {
// 	TenantID       uuid.UUID       `json:"tenant_id"`
// 	Name           string          `json:"name"`
// 	Channel        string          `json:"channel"`
// 	AccountID      uuid.UUID       `json:"account_id"`
// 	Payload        json.RawMessage `json:"payload"`
// 	Timezone       string          `json:"timezone"`
// 	Freq           string          `json:"freq"`
// 	IntervalN      int             `json:"interval_n"`
// 	ByMonthDay     []int           `json:"by_month_day"`
// 	ByWeekday      []int           `json:"by_weekday"`
// 	ByMonth        []int           `json:"by_month"`
// 	RunLocalTime   string          `json:"run_local_time"`
// 	MonthDayPolicy string          `json:"month_day_policy"`
// 	StartAt        time.Time       `json:"start_at"`
// 	EndAt          *time.Time      `json:"end_at"`
// 	MaxRuns        *int            `json:"max_runs"`
// 	MisfirePolicy  string          `json:"misfire_policy"`
// }

// type UpdateScheduleInput struct {
// 	Name           *string         `json:"name"`
// 	AccountID      *uuid.UUID      `json:"account_id"`
// 	Payload        json.RawMessage `json:"payload"`
// 	Timezone       *string         `json:"timezone"`
// 	Freq           *string         `json:"freq"`
// 	IntervalN      *int            `json:"interval_n"`
// 	ByMonthDay     []int           `json:"by_month_day"`
// 	ByWeekday      []int           `json:"by_weekday"`
// 	ByMonth        []int           `json:"by_month"`
// 	RunLocalTime   *string         `json:"run_local_time"`
// 	MonthDayPolicy *string         `json:"month_day_policy"`
// 	StartAt        *time.Time      `json:"start_at"`
// 	EndAt          *time.Time      `json:"end_at"`
// 	MaxRuns        *int            `json:"max_runs"`
// 	MisfirePolicy  *string         `json:"misfire_policy"`
// }

// func (in UpdateScheduleInput) apply(sc *Schedule) {
// 	if in.Name != nil {
// 		sc.Name = *in.Name
// 	}
// 	if in.AccountID != nil {
// 		sc.AccountID = *in.AccountID
// 	}
// 	if len(in.Payload) > 0 {
// 		sc.Payload = datatypes.JSON(in.Payload)
// 	}
// 	if in.Timezone != nil {
// 		sc.Timezone = *in.Timezone
// 	}
// 	if in.Freq != nil {
// 		sc.Freq = *in.Freq
// 	}
// 	if in.IntervalN != nil {
// 		sc.IntervalN = *in.IntervalN
// 	}
// 	if in.ByMonthDay != nil {
// 		sc.ByMonthDay = toArr(in.ByMonthDay)
// 	}
// 	if in.ByWeekday != nil {
// 		sc.ByWeekday = toArr(in.ByWeekday)
// 	}
// 	if in.ByMonth != nil {
// 		sc.ByMonth = toArr(in.ByMonth)
// 	}
// 	if in.RunLocalTime != nil {
// 		sc.RunLocalTime = *in.RunLocalTime
// 	}
// 	if in.MonthDayPolicy != nil {
// 		sc.MonthDayPolicy = *in.MonthDayPolicy
// 	}
// 	if in.StartAt != nil {
// 		sc.StartAt = in.StartAt.UTC().Truncate(time.Second)
// 	}
// 	if in.EndAt != nil {
// 		e := in.EndAt.UTC()
// 		sc.EndAt = &e
// 	}
// 	if in.MaxRuns != nil {
// 		sc.MaxRuns = in.MaxRuns
// 	}
// 	if in.MisfirePolicy != nil {
// 		sc.MisfirePolicy = *in.MisfirePolicy
// 	}
// }

// func toArr(v []int) pq.Int64Array {
// 	out := make(pq.Int64Array, len(v))
// 	for i, x := range v {
// 		out[i] = int64(x)
// 	}
// 	return out
// }

// func def(v, d string) string {
// 	if v == "" {
// 		return d
// 	}
// 	return v
// }

// func deref(p *string) string {
// 	if p == nil {
// 		return ""
// 	}
// 	return *p
// }

// // ---------- validasi ----------

// func (s *Service) validate(ctx context.Context, sc *Schedule) error {
// 	if strings.TrimSpace(sc.Name) == "" {
// 		return invalid("name wajib diisi")
// 	}
// 	if sc.TenantID == uuid.Nil || sc.AccountID == uuid.Nil {
// 		return invalid("tenant_id dan account_id wajib diisi")
// 	}
// 	switch sc.Freq {
// 	case FreqOnce, FreqDaily, FreqWeekly, FreqMonthly, FreqYearly:
// 	default:
// 		return invalid("freq harus once|daily|weekly|monthly|yearly")
// 	}
// 	if sc.IntervalN < 1 {
// 		return invalid("interval_n minimal 1")
// 	}
// 	if _, err := time.LoadLocation(sc.Timezone); err != nil {
// 		return invalid("timezone tidak valid (gunakan nama IANA, mis. Asia/Jakarta)")
// 	}
// 	if _, _, err := parseHHMM(sc.RunLocalTime); err != nil {
// 		return invalid("%v", err)
// 	}
// 	for _, d := range sc.ByMonthDay {
// 		if d != -1 && (d < 1 || d > 31) {
// 			return invalid("by_month_day harus 1..31 atau -1 (hari terakhir)")
// 		}
// 	}
// 	for _, d := range sc.ByWeekday {
// 		if d < 1 || d > 7 {
// 			return invalid("by_weekday harus 1..7 (1=Senin)")
// 		}
// 	}
// 	for _, m := range sc.ByMonth {
// 		if m < 1 || m > 12 {
// 			return invalid("by_month harus 1..12")
// 		}
// 	}
// 	if sc.MonthDayPolicy != PolicyClamp && sc.MonthDayPolicy != PolicySkip {
// 		return invalid("month_day_policy harus clamp|skip")
// 	}
// 	if sc.MisfirePolicy != MisfireFireOnce && sc.MisfirePolicy != MisfireSkip {
// 		return invalid("misfire_policy harus fire_once|skip")
// 	}
// 	if sc.StartAt.IsZero() {
// 		return invalid("start_at wajib diisi")
// 	}
// 	if sc.EndAt != nil && !sc.EndAt.After(sc.StartAt) {
// 		return invalid("end_at harus setelah start_at")
// 	}
// 	if sc.MaxRuns != nil && *sc.MaxRuns < 1 {
// 		return invalid("max_runs minimal 1")
// 	}
// 	return s.validateTarget(ctx, sc)
// }

// func (s *Service) validateTarget(ctx context.Context, sc *Schedule) error {
// 	switch sc.Channel {
// 	case ChannelEmail:
// 		var p EmailPayload
// 		if err := json.Unmarshal(sc.Payload, &p); err != nil {
// 			return invalid("payload email tidak valid: %v", err)
// 		}
// 		if len(p.To) == 0 || strings.TrimSpace(p.Subject) == "" {
// 			return invalid("payload email wajib punya to dan subject")
// 		}
// 		for _, a := range append(append([]string{}, p.To...), p.Cc...) {
// 			if _, err := netmail.ParseAddress(a); err != nil {
// 				return invalid("alamat email tidak valid: %s", a)
// 			}
// 		}
// 		var acc MailAccount
// 		err := s.db.WithContext(ctx).Where("id = ? AND tenant_id = ?", sc.AccountID, sc.TenantID).First(&acc).Error
// 		if errors.Is(err, gorm.ErrRecordNotFound) {
// 			return invalid("mail account tidak ditemukan untuk tenant ini")
// 		} else if err != nil {
// 			return err
// 		}
// 		if p.BodyHTML == "" && p.BodyText == "" && deref(acc.BodyHTML) == "" && deref(acc.BodyText) == "" {
// 			return invalid("body email kosong (isi di payload atau di mail account)")
// 		}
// 	case ChannelWhatsApp:
// 		var p WhatsAppPayload
// 		if err := json.Unmarshal(sc.Payload, &p); err != nil {
// 			return invalid("payload whatsapp tidak valid: %v", err)
// 		}
// 		if strings.TrimSpace(p.To) == "" || strings.TrimSpace(p.Message) == "" {
// 			return invalid("payload whatsapp wajib punya to dan message")
// 		}
// 		var n int64
// 		if err := s.db.WithContext(ctx).Model(&WhatsAppAccount{}).
// 			Where("id = ? AND tenant_id = ?", sc.AccountID, sc.TenantID).Count(&n).Error; err != nil {
// 			return err
// 		}
// 		if n == 0 {
// 			return invalid("whatsapp account tidak ditemukan untuk tenant ini")
// 		}
// 	default:
// 		return invalid("channel harus email|whatsapp")
// 	}
// 	return nil
// }

// // ---------- arm / disarm ----------

// func (s *Service) arm(ctx context.Context, sc *Schedule) error {
// 	if sc.NextRunAt == nil || sc.Status != StatusActive {
// 		return nil
// 	}
// 	if err := s.armer.Arm(ctx, sc); err != nil {
// 		log.Printf("[scheduler] arm %s gagal: %v (reconciler akan mencoba lagi)", sc.ID, err)
// 		return err
// 	}
// 	return s.db.WithContext(ctx).Model(&Schedule{}).
// 		Where("id = ? AND version = ? AND next_run_at = ?", sc.ID, sc.Version, sc.NextRunAt).
// 		Updates(map[string]any{
// 			"nats_synced_run_at":  sc.NextRunAt,
// 			"nats_synced_version": sc.Version,
// 			"last_armed_at":       time.Now(),
// 		}).Error
// }

// func (s *Service) disarm(ctx context.Context, id uuid.UUID) {
// 	if err := s.armer.Disarm(ctx, id); err != nil {
// 		log.Printf("[scheduler] disarm %s: %v (aman: trigger basi akan di-drop oleh cek version)", id, err)
// 	}
// }

// // ---------- CRUD ----------

// func (s *Service) Create(ctx context.Context, in CreateScheduleInput) (*Schedule, error) {
// 	sc := &Schedule{
// 		ID:             uuid.New(),
// 		TenantID:       in.TenantID,
// 		Name:           in.Name,
// 		Channel:        in.Channel,
// 		AccountID:      in.AccountID,
// 		Payload:        datatypes.JSON(in.Payload),
// 		Timezone:       def(in.Timezone, "Asia/Jakarta"),
// 		Freq:           in.Freq,
// 		IntervalN:      max(in.IntervalN, 1),
// 		ByMonthDay:     toArr(in.ByMonthDay),
// 		ByWeekday:      toArr(in.ByWeekday),
// 		ByMonth:        toArr(in.ByMonth),
// 		RunLocalTime:   def(in.RunLocalTime, "09:00"),
// 		MonthDayPolicy: def(in.MonthDayPolicy, PolicyClamp),
// 		StartAt:        in.StartAt.UTC().Truncate(time.Second),
// 		EndAt:          in.EndAt,
// 		MaxRuns:        in.MaxRuns,
// 		MisfirePolicy:  def(in.MisfirePolicy, MisfireFireOnce),
// 		Status:         StatusActive,
// 		Version:        1,
// 	}
// 	if err := s.validate(ctx, sc); err != nil {
// 		return nil, err
// 	}
// 	next, err := sc.firstNext(time.Now())
// 	if err != nil {
// 		return nil, err
// 	}
// 	if next == nil {
// 		return nil, invalid("jadwal tidak punya kemunculan di masa depan")
// 	}
// 	sc.NextRunAt = next
// 	if err := s.db.WithContext(ctx).Create(sc).Error; err != nil {
// 		return nil, err
// 	}
// 	_ = s.arm(ctx, sc) // best effort; reconciler menjadi jaring pengaman
// 	return sc, nil
// }

// func lockSchedule(tx *gorm.DB, id uuid.UUID, tenant *uuid.UUID, out *Schedule) error {
// 	q := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id)
// 	if tenant != nil {
// 		q = q.Where("tenant_id = ?", *tenant)
// 	}
// 	return q.First(out).Error
// }

// func (s *Service) Update(ctx context.Context, id uuid.UUID, tenant *uuid.UUID, in UpdateScheduleInput) (*Schedule, error) {
// 	var sc Schedule
// 	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
// 		if err := lockSchedule(tx, id, tenant, &sc); err != nil {
// 			return err
// 		}
// 		if sc.Status == StatusCompleted || sc.Status == StatusCancelled {
// 			return invalid("schedule berstatus %s tidak bisa diubah", sc.Status)
// 		}
// 		in.apply(&sc)
// 		if err := s.validate(ctx, &sc); err != nil {
// 			return err
// 		}
// 		if sc.Status == StatusActive {
// 			next, err := sc.firstNext(time.Now())
// 			if err != nil {
// 				return err
// 			}
// 			sc.NextRunAt = next
// 			if next == nil {
// 				sc.Status = StatusCompleted
// 			}
// 		}
// 		sc.Version++
// 		sc.NatsSyncedRunAt = nil
// 		return tx.Save(&sc).Error
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
// 	if sc.Status == StatusActive {
// 		_ = s.arm(ctx, &sc)
// 	} else if sc.Status == StatusCompleted {
// 		s.disarm(ctx, sc.ID)
// 	}
// 	return &sc, nil
// }

// func (s *Service) Pause(ctx context.Context, id uuid.UUID, t *uuid.UUID) (*Schedule, error) {
// 	return s.transition(ctx, id, t, "pause")
// }
// func (s *Service) Resume(ctx context.Context, id uuid.UUID, t *uuid.UUID) (*Schedule, error) {
// 	return s.transition(ctx, id, t, "resume")
// }
// func (s *Service) Cancel(ctx context.Context, id uuid.UUID, t *uuid.UUID) (*Schedule, error) {
// 	return s.transition(ctx, id, t, "cancel")
// }

// func (s *Service) transition(ctx context.Context, id uuid.UUID, tenant *uuid.UUID, action string) (*Schedule, error) {
// 	var sc Schedule
// 	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
// 		if err := lockSchedule(tx, id, tenant, &sc); err != nil {
// 			return err
// 		}
// 		switch action {
// 		case "pause":
// 			if sc.Status != StatusActive {
// 				return invalid("hanya schedule aktif yang bisa di-pause")
// 			}
// 			sc.Status = StatusPaused
// 		case "resume":
// 			if sc.Status != StatusPaused {
// 				return invalid("hanya schedule paused yang bisa di-resume")
// 			}
// 			next, err := sc.firstNext(time.Now())
// 			if err != nil {
// 				return err
// 			}
// 			sc.NextRunAt = next
// 			sc.Status = StatusActive
// 			if next == nil {
// 				sc.Status = StatusCompleted
// 			}
// 			sc.NatsSyncedRunAt = nil
// 		case "cancel":
// 			if sc.Status == StatusCancelled {
// 				return nil
// 			}
// 			sc.Status = StatusCancelled
// 			sc.NextRunAt = nil
// 		}
// 		sc.Version++
// 		return tx.Save(&sc).Error
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
// 	if sc.Status == StatusActive {
// 		_ = s.arm(ctx, &sc)
// 	} else {
// 		s.disarm(ctx, sc.ID)
// 	}
// 	return &sc, nil
// }

// func (s *Service) Get(ctx context.Context, id uuid.UUID, tenant *uuid.UUID) (*Schedule, error) {
// 	var sc Schedule
// 	q := s.db.WithContext(ctx).Where("id = ?", id)
// 	if tenant != nil {
// 		q = q.Where("tenant_id = ?", *tenant)
// 	}
// 	if err := q.First(&sc).Error; err != nil {
// 		return nil, err
// 	}
// 	sc.Health = sc.computeHealth(time.Now())
// 	return &sc, nil
// }

// // ---------- monitoring ----------

// const whereUnsynced = `status = 'active' AND next_run_at IS NOT NULL AND
//  (nats_synced_run_at IS DISTINCT FROM next_run_at OR nats_synced_version IS DISTINCT FROM version)`

// type ListFilter struct {
// 	TenantID *uuid.UUID
// 	Status   string
// 	Channel  string
// 	Health   string // overdue | unsynced
// 	Search   string
// 	Page     int
// 	Limit    int
// }

// func (s *Service) List(ctx context.Context, f ListFilter) ([]Schedule, int64, error) {
// 	now := time.Now()
// 	q := s.db.WithContext(ctx).Model(&Schedule{})
// 	if f.TenantID != nil {
// 		q = q.Where("tenant_id = ?", *f.TenantID)
// 	}
// 	if f.Status != "" {
// 		q = q.Where("status = ?", f.Status)
// 	}
// 	if f.Channel != "" {
// 		q = q.Where("channel = ?", f.Channel)
// 	}
// 	switch f.Health {
// 	case "overdue":
// 		q = q.Where("status = 'active' AND next_run_at < ?", now.Add(-overdueGrace))
// 	case "unsynced":
// 		q = q.Where(whereUnsynced)
// 	}
// 	if f.Search != "" {
// 		q = q.Where("name ILIKE ?", "%"+f.Search+"%")
// 	}
// 	var total int64
// 	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
// 		return nil, 0, err
// 	}
// 	var out []Schedule
// 	err := q.Order("next_run_at ASC NULLS LAST, created_at DESC").
// 		Limit(f.Limit).Offset((f.Page - 1) * f.Limit).Find(&out).Error
// 	for i := range out {
// 		out[i].Health = out[i].computeHealth(now)
// 	}
// 	return out, total, err
// }

// type RunFilter struct {
// 	TenantID   *uuid.UUID
// 	ScheduleID *uuid.UUID
// 	Status     string
// 	Page       int
// 	Limit      int
// }

// func (s *Service) ListRuns(ctx context.Context, f RunFilter) ([]ScheduleRun, int64, error) {
// 	q := s.db.WithContext(ctx).Model(&ScheduleRun{})
// 	if f.TenantID != nil {
// 		q = q.Where("tenant_id = ?", *f.TenantID)
// 	}
// 	if f.ScheduleID != nil {
// 		q = q.Where("schedule_id = ?", *f.ScheduleID)
// 	}
// 	if f.Status != "" {
// 		q = q.Where("status = ?", f.Status)
// 	}
// 	var total int64
// 	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
// 		return nil, 0, err
// 	}
// 	var out []ScheduleRun
// 	err := q.Order("scheduled_for DESC").Limit(f.Limit).Offset((f.Page - 1) * f.Limit).Find(&out).Error
// 	return out, total, err
// }

// type Stats struct {
// 	SchedulesByStatus  map[string]int64 `json:"schedules_by_status"`
// 	SchedulesByChannel map[string]int64 `json:"schedules_by_channel"`
// 	Overdue            int64            `json:"overdue"`
// 	Unsynced           int64            `json:"unsynced"`
// 	RunsLast24h        map[string]int64 `json:"runs_last_24h"`
// }

// func (s *Service) Stats(ctx context.Context, tenant *uuid.UUID) (*Stats, error) {
// 	type kv struct {
// 		K string
// 		N int64
// 	}
// 	scope := func(q *gorm.DB) *gorm.DB {
// 		if tenant != nil {
// 			return q.Where("tenant_id = ?", *tenant)
// 		}
// 		return q
// 	}
// 	group := func(model any, col string, extra string, args ...any) (map[string]int64, error) {
// 		var rows []kv
// 		q := scope(s.db.WithContext(ctx).Model(model))
// 		if extra != "" {
// 			q = q.Where(extra, args...)
// 		}
// 		if err := q.Select(col + " AS k, COUNT(*) AS n").Group(col).Scan(&rows).Error; err != nil {
// 			return nil, err
// 		}
// 		m := map[string]int64{}
// 		for _, r := range rows {
// 			m[r.K] = r.N
// 		}
// 		return m, nil
// 	}

// 	st := &Stats{}
// 	var err error
// 	if st.SchedulesByStatus, err = group(&Schedule{}, "status", ""); err != nil {
// 		return nil, err
// 	}
// 	if st.SchedulesByChannel, err = group(&Schedule{}, "channel", "status = 'active'"); err != nil {
// 		return nil, err
// 	}
// 	if st.RunsLast24h, err = group(&ScheduleRun{}, "status", "created_at > ?", time.Now().Add(-24*time.Hour)); err != nil {
// 		return nil, err
// 	}
// 	if err = scope(s.db.WithContext(ctx).Model(&Schedule{})).
// 		Where("status = 'active' AND next_run_at < ?", time.Now().Add(-overdueGrace)).Count(&st.Overdue).Error; err != nil {
// 		return nil, err
// 	}
// 	err = scope(s.db.WithContext(ctx).Model(&Schedule{})).Where(whereUnsynced).Count(&st.Unsynced).Error
// 	return st, err
// }

// // ResyncAll: paksa reconciler memasang ulang semua pemicu (mis. setelah storage JetStream hilang).
// func (s *Service) ResyncAll(ctx context.Context) (int64, error) {
// 	res := s.db.WithContext(ctx).Model(&Schedule{}).Where("status = ?", StatusActive).
// 		Updates(map[string]any{"nats_synced_run_at": nil})
// 	return res.RowsAffected, res.Error
// }
