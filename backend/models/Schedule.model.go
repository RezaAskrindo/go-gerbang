package models

// import (
// 	"time"

// 	"github.com/google/uuid"
// 	"gorm.io/datatypes"
// )

// const (
// 	ChannelEmail    = "email"
// 	ChannelWhatsApp = "whatsapp"

// 	FreqOnce    = "once"
// 	FreqDaily   = "daily"
// 	FreqWeekly  = "weekly"
// 	FreqMonthly = "monthly"
// 	FreqYearly  = "yearly"

// 	PolicyClamp = "clamp"
// 	PolicySkip  = "skip"

// 	MisfireFireOnce = "fire_once"
// 	MisfireSkip     = "skip"

// 	StatusActive    = "active"
// 	StatusPaused    = "paused"
// 	StatusCompleted = "completed"
// 	StatusCancelled = "cancelled"

// 	RunPending   = "pending"
// 	RunRunning   = "running"
// 	RunSucceeded = "succeeded"
// 	RunFailed    = "failed"
// 	RunSkipped   = "skipped"

// 	MaxAttempts  = 5
// 	overdueGrace = 2 * time.Minute
// 	rearmAfter   = 5 * time.Minute
// 	staleRunning = 5 * time.Minute
// )

// type Int64Array []int64

// type Schedule struct {
// 	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
// 	TenantID  uuid.UUID      `gorm:"type:uuid;not null" json:"tenant_id"`
// 	Name      string         `json:"name"`
// 	Channel   string         `json:"channel"`
// 	AccountID uuid.UUID      `gorm:"type:uuid;not null" json:"account_id"`
// 	Payload   datatypes.JSON `gorm:"type:jsonb" json:"payload"`

// 	Timezone       string     `json:"timezone"`
// 	Freq           string     `json:"freq"`
// 	IntervalN      int        `json:"interval_n"`
// 	ByMonthDay     Int64Array `gorm:"type:int[]" json:"by_month_day"`
// 	ByWeekday      Int64Array `gorm:"type:int[]" json:"by_weekday"`
// 	ByMonth        Int64Array `gorm:"type:int[]" json:"by_month"`
// 	RunLocalTime   string     `json:"run_local_time"`
// 	MonthDayPolicy string     `json:"month_day_policy"`
// 	StartAt        time.Time  `json:"start_at"`
// 	EndAt          *time.Time `json:"end_at"`
// 	MaxRuns        *int       `json:"max_runs"`
// 	MisfirePolicy  string     `json:"misfire_policy"`

// 	Status    string     `json:"status"`
// 	NextRunAt *time.Time `json:"next_run_at"`
// 	LastRunAt *time.Time `json:"last_run_at"`
// 	RunCount  int        `json:"run_count"`
// 	Version   int        `json:"version"`

// 	NatsSyncedRunAt   *time.Time `json:"nats_synced_run_at"`
// 	NatsSyncedVersion *int       `json:"nats_synced_version"`
// 	LastArmedAt       *time.Time `json:"last_armed_at"`

// 	CreatedAt time.Time `json:"created_at"`
// 	UpdatedAt time.Time `json:"updated_at"`

// 	Health string `gorm:"-" json:"health"` // ok | overdue | unsynced | paused | completed | cancelled
// }

// func (Schedule) TableName() string { return "schedules" }

// func (s *Schedule) synced() bool {
// 	return s.NextRunAt != nil &&
// 		s.NatsSyncedRunAt != nil && s.NatsSyncedRunAt.Equal(*s.NextRunAt) &&
// 		s.NatsSyncedVersion != nil && *s.NatsSyncedVersion == s.Version
// }

// func (s *Schedule) computeHealth(now time.Time) string {
// 	if s.Status != StatusActive {
// 		return s.Status
// 	}
// 	if s.NextRunAt != nil && s.NextRunAt.Before(now.Add(-overdueGrace)) {
// 		return "overdue"
// 	}
// 	if !s.synced() {
// 		return "unsynced"
// 	}
// 	return "ok"
// }

// type ScheduleRun struct {
// 	ID           uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
// 	ScheduleID   uuid.UUID  `gorm:"type:uuid;not null" json:"schedule_id"`
// 	TenantID     uuid.UUID  `gorm:"type:uuid;not null" json:"tenant_id"`
// 	ScheduledFor time.Time  `json:"scheduled_for"`
// 	Status       string     `json:"status"`
// 	Attempt      int        `json:"attempt"`
// 	StartedAt    *time.Time `json:"started_at"`
// 	FinishedAt   *time.Time `json:"finished_at"`
// 	Error        *string    `json:"error"`
// 	CreatedAt    time.Time  `json:"created_at"`
// }

// func (ScheduleRun) TableName() string { return "schedule_runs" }

// // // ---- tabel milik modul lain (read-only di sini) ----

// // type MailAccount struct {
// // 	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
// // 	TenantID     uuid.UUID
// // 	Name         string
// // 	FromName     *string
// // 	FromEmail    string
// // 	SMTPHost     string
// // 	SMTPPort     int
// // 	SMTPUser     string
// // 	SMTPPassword string
// // 	UseSSL       bool
// // 	Status       string
// // 	BodyHTML     *string
// // 	BodyText     *string
// // }

// // func (MailAccount) TableName() string { return "mail_accounts" }

// // type WhatsAppAccount struct {
// // 	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
// // 	TenantID uuid.UUID
// // 	Phone    *string
// // 	JID      *string
// // 	Status   string
// // }

// // func (WhatsAppAccount) TableName() string { return "whatsapp_accounts" }

// // // ---- payload per channel ----

// // type EmailPayload struct {
// // 	To       []string `json:"to"`
// // 	Cc       []string `json:"cc,omitempty"`
// // 	Subject  string   `json:"subject"`
// // 	BodyHTML string   `json:"body_html,omitempty"` // kosong => pakai body_html milik mail_accounts
// // 	BodyText string   `json:"body_text,omitempty"`
// // }

// // type WhatsAppPayload struct {
// // 	To      string `json:"to"`
// // 	Message string `json:"message"`
// // }
