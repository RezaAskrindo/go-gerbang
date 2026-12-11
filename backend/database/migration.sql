CREATE TABLE schedules (
  id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  name VARCHAR(128) NOT NULL,
  channel VARCHAR(16) NOT NULL CHECK (channel IN ('email','whatsapp')),
  account_id UUID NOT NULL,                 -- mail_accounts.id / whatsapp_accounts.id
  payload JSONB NOT NULL DEFAULT '{}',

  timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta',
  freq VARCHAR(16) NOT NULL CHECK (freq IN ('once','daily','weekly','monthly','yearly')),
  interval_n INT NOT NULL DEFAULT 1 CHECK (interval_n >= 1),
  by_month_day INT[],                       -- {10}; -1 = hari terakhir
  by_weekday INT[],                         -- 1=Senin .. 7=Minggu
  by_month INT[],                           -- 1..12 (yearly)
  run_local_time VARCHAR(5) NOT NULL DEFAULT '09:00',
  month_day_policy VARCHAR(8) NOT NULL DEFAULT 'clamp' CHECK (month_day_policy IN ('clamp','skip')),
  start_at TIMESTAMPTZ NOT NULL,
  end_at TIMESTAMPTZ,
  max_runs INT,
  misfire_policy VARCHAR(16) NOT NULL DEFAULT 'fire_once' CHECK (misfire_policy IN ('fire_once','skip')),

  status VARCHAR(16) NOT NULL DEFAULT 'active'
         CHECK (status IN ('active','paused','completed','cancelled')),
  next_run_at TIMESTAMPTZ,
  last_run_at TIMESTAMPTZ,
  run_count INT NOT NULL DEFAULT 0,
  version INT NOT NULL DEFAULT 1,

  nats_synced_run_at TIMESTAMPTZ,
  nats_synced_version INT,
  last_armed_at TIMESTAMPTZ,

  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_schedules_tenant ON schedules (tenant_id);
CREATE INDEX idx_schedules_due ON schedules (next_run_at) WHERE status = 'active';

CREATE TABLE schedule_runs (
  id UUID PRIMARY KEY,
  schedule_id UUID NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
  tenant_id UUID NOT NULL,
  scheduled_for TIMESTAMPTZ NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'pending'
         CHECK (status IN ('pending','running','succeeded','failed','skipped')),
  attempt INT NOT NULL DEFAULT 0,
  started_at TIMESTAMPTZ,
  finished_at TIMESTAMPTZ,
  error TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (schedule_id, scheduled_for)
);

CREATE INDEX idx_runs_tenant_created ON schedule_runs (tenant_id, created_at DESC);
CREATE INDEX idx_runs_status ON schedule_runs (status);
