-- Khoj school dashboard schema, version 1. Every row that belongs to a
-- school carries org_id, and every query is scoped by it.

CREATE TABLE orgs (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  udise TEXT NOT NULL DEFAULT '',
  district TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL DEFAULT '',
  tz TEXT NOT NULL DEFAULT 'Asia/Kolkata',
  parent_url TEXT NOT NULL DEFAULT '',
  open_ring INTEGER NOT NULL DEFAULT 3,
  photos INTEGER NOT NULL DEFAULT 0,
  canary INTEGER NOT NULL DEFAULT 0, -- the canary update channel is offered for labs (an advanced setting) -- student photos (compliance K1): off unless a school admin turns them on
  admin_pin_hash TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE users (
  id INTEGER PRIMARY KEY,
  email TEXT NOT NULL UNIQUE COLLATE NOCASE,
  name TEXT NOT NULL,
  pass_hash TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE members (
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (org_id, user_id)
) STRICT;

CREATE TABLE invites (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  role TEXT NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  code_hash TEXT NOT NULL UNIQUE,
  note TEXT NOT NULL DEFAULT '',
  created_by INTEGER,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  used_at INTEGER
) STRICT;

CREATE TABLE sessions (
  token_hash TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  org_id INTEGER NOT NULL DEFAULT 0,
  csrf TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
) STRICT;

CREATE TABLE magic (
  token_hash TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  otp_hash TEXT NOT NULL,
  expires_at INTEGER NOT NULL,
  tries INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE TABLE labs (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  room TEXT NOT NULL DEFAULT '',
  channel TEXT NOT NULL DEFAULT 'stable',
  updates_paused INTEGER NOT NULL DEFAULT 0,
  ring INTEGER NOT NULL DEFAULT 2,
  health_reports INTEGER NOT NULL DEFAULT 0,
  restore_on_reboot INTEGER NOT NULL DEFAULT 1,
  guest INTEGER NOT NULL DEFAULT 1,
  exam_until INTEGER NOT NULL DEFAULT 0,
  exam_sites TEXT NOT NULL DEFAULT '[]',
  pair_until INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE classes (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  grade INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE class_teachers (
  class_id INTEGER NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  PRIMARY KEY (class_id, user_id)
) STRICT;

CREATE TABLE students (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  class_id INTEGER NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  roll TEXT NOT NULL,
  pin_hash TEXT NOT NULL DEFAULT '',
  card_hash TEXT NOT NULL DEFAULT '',
  photo BLOB,
  photo_type TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL,
  UNIQUE (class_id, roll)
) STRICT;
CREATE INDEX students_card ON students(card_hash);

CREATE TABLE devices (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  lab_id INTEGER REFERENCES labs(id) ON DELETE SET NULL,
  hw_id TEXT NOT NULL,
  name TEXT NOT NULL,
  ownership TEXT NOT NULL DEFAULT 'school_lab',
  released INTEGER NOT NULL DEFAULT 0,
  student_id INTEGER REFERENCES students(id) ON DELETE SET NULL,
  token_hash TEXT NOT NULL UNIQUE,
  parent_hash TEXT NOT NULL DEFAULT '',
  os_version TEXT NOT NULL DEFAULT '',
  channel TEXT NOT NULL DEFAULT '',
  update_state TEXT NOT NULL DEFAULT '',
  staged_version TEXT NOT NULL DEFAULT '',
  update_checked INTEGER NOT NULL DEFAULT 0, -- when the computer last checked for updates (its report)
  reset_at INTEGER NOT NULL DEFAULT 0, -- the last factory reset it told us about (from its recovery menu)
  needs_enrol INTEGER NOT NULL DEFAULT 0, -- reset since: it must join again
  locked INTEGER NOT NULL DEFAULT 0,
  internet_paused INTEGER NOT NULL DEFAULT 0,
  state_at INTEGER NOT NULL DEFAULT 0,
  enrolled_at INTEGER NOT NULL,
  last_seen INTEGER NOT NULL DEFAULT 0,
  health_reports INTEGER NOT NULL DEFAULT -1, -- -1: as its lab, 0: off, 1: on
  UNIQUE (org_id, hw_id)
) STRICT;
CREATE INDEX devices_parent ON devices(parent_hash);

CREATE TABLE enrol_codes (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  lab_id INTEGER REFERENCES labs(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  code_hash TEXT NOT NULL UNIQUE,
  hint TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT '',
  ownership TEXT NOT NULL DEFAULT 'school_lab',
  max_uses INTEGER NOT NULL,
  uses INTEGER NOT NULL DEFAULT 0,
  expires_at INTEGER NOT NULL,
  revoked INTEGER NOT NULL DEFAULT 0,
  created_by INTEGER,
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE periods (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  start TEXT NOT NULL,
  stop TEXT NOT NULL,
  days TEXT NOT NULL
) STRICT;

CREATE TABLE bookings (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  lab_id INTEGER NOT NULL REFERENCES labs(id) ON DELETE CASCADE,
  class_id INTEGER NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
  period_id INTEGER NOT NULL REFERENCES periods(id) ON DELETE CASCADE,
  days TEXT NOT NULL,
  UNIQUE (lab_id, period_id, days)
) STRICT;

CREATE TABLE rules (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  level TEXT NOT NULL,
  scope_id INTEGER NOT NULL,
  period_id INTEGER NOT NULL DEFAULT 0,
  layer TEXT NOT NULL,
  updated_at INTEGER NOT NULL,
  updated_by INTEGER,
  UNIQUE (org_id, level, scope_id, period_id)
) STRICT;

CREATE TABLE commands (
  id INTEGER PRIMARY KEY,
  uid TEXT NOT NULL UNIQUE,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  args TEXT NOT NULL DEFAULT '{}',
  issued_by INTEGER,
  issued_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL,
  state TEXT NOT NULL DEFAULT 'pending',
  done_at INTEGER,
  error TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX commands_device ON commands(device_id, state);

CREATE TABLE usage (
  device_id INTEGER NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  date TEXT NOT NULL,
  minutes INTEGER NOT NULL,
  PRIMARY KEY (device_id, date)
) STRICT;

CREATE TABLE audit (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL,
  user_id INTEGER NOT NULL DEFAULT 0,
  at INTEGER NOT NULL,
  action TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE INDEX audit_org ON audit(org_id, at);

-- Pairing requests: a computer asks to join (QR pairing, or from the
-- school network), and staff approve it.
CREATE TABLE pairs (
  id INTEGER PRIMARY KEY,
  token_hash TEXT NOT NULL UNIQUE,
  link_hash TEXT NOT NULL UNIQUE,
  org_id INTEGER REFERENCES orgs(id) ON DELETE CASCADE,
  lab_id INTEGER REFERENCES labs(id) ON DELETE SET NULL,
  hw_id TEXT NOT NULL,
  name TEXT NOT NULL,
  ownership TEXT NOT NULL,
  match TEXT NOT NULL,
  source TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'waiting',
  device_token TEXT NOT NULL DEFAULT '',
  device_row INTEGER,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL
) STRICT;
CREATE INDEX pairs_org ON pairs(org_id, state);

-- What happened to a lab's computers, for the lab's history (factory resets).
-- Nothing about students. Kept as long as the audit log.
CREATE TABLE device_events (
  id INTEGER PRIMARY KEY,
  org_id INTEGER NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  lab_id INTEGER REFERENCES labs(id) ON DELETE SET NULL,
  device_id INTEGER REFERENCES devices(id) ON DELETE SET NULL,
  device_name TEXT NOT NULL,
  kind TEXT NOT NULL,
  at INTEGER NOT NULL
) STRICT;
CREATE INDEX device_events_lab ON device_events(org_id, lab_id, at);
