package broker

// import (
// 	"context"
// 	"encoding/json"
// 	"time"

// 	"go-gerbang/models"

// 	"github.com/google/uuid"
// 	"github.com/nats-io/nats.go"
// 	"github.com/nats-io/nats.go/jetstream"
// )

// const (
// 	StreamName    = "SCHEDULER"
// 	TriggerPrefix = "sched.trigger." // schedule message (@at)
// 	FirePrefix    = "sched.fire."    // hasil schedule, dikonsumsi worker
// 	ConsumerName  = "scheduler-worker"
// )

// type FirePayload struct {
// 	ScheduleID   uuid.UUID `json:"schedule_id"`
// 	ScheduledFor time.Time `json:"scheduled_for"`
// 	Version      int       `json:"version"`
// }

// func EnsureStream(ctx context.Context, js jetstream.JetStream) (jetstream.Stream, error) {
// 	return js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
// 		Name:              StreamName,
// 		Subjects:          []string{TriggerPrefix + ">", FirePrefix + ">"},
// 		Storage:           jetstream.FileStorage,
// 		AllowMsgSchedules: true, // butuh server 2.12+
// 		AllowMsgTTL:       true, // untuk Nats-Schedule-TTL
// 		// MaxAge sengaja tidak diisi: delay schedule tidak boleh melebihi max_age stream
// 	})
// }

// type Armer struct{ js jetstream.JetStream }

// func NewArmer(js jetstream.JetStream) *Armer { return &Armer{js: js} }

// func (a *Armer) Arm(ctx context.Context, s *models.Schedule) error {
// 	if s.NextRunAt == nil {
// 		return nil
// 	}
// 	runAt := s.NextRunAt.UTC().Truncate(time.Second)
// 	data, err := json.Marshal(FirePayload{ScheduleID: s.ID, ScheduledFor: runAt, Version: s.Version})
// 	if err != nil {
// 		return err
// 	}

// 	// Sudah (hampir) jatuh tempo: langsung kirim ke subject fire, tanpa schedule.
// 	if runAt.Before(time.Now().Add(2 * time.Second)) {
// 		_, err = a.js.Publish(ctx, FirePrefix+s.ID.String(), data)
// 		return err
// 	}

// 	msg := nats.NewMsg(TriggerPrefix + s.ID.String())
// 	msg.Data = data
// 	msg.Header.Set("Nats-Schedule", "@at "+runAt.Format(time.RFC3339))
// 	msg.Header.Set("Nats-Schedule-Target", FirePrefix+s.ID.String())
// 	msg.Header.Set("Nats-Schedule-TTL", "24h") // pesan hasil fire kedaluwarsa otomatis
// 	_, err = a.js.PublishMsg(ctx, msg)
// 	return err
// }

// func (a *Armer) Disarm(ctx context.Context, id uuid.UUID) error {
// 	st, err := a.js.Stream(ctx, StreamName)
// 	if err != nil {
// 		return err
// 	}
// 	return st.Purge(ctx, jetstream.WithPurgeSubject(TriggerPrefix+id.String()))
// }
