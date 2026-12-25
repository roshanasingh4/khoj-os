// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"context"
	"errors"
	"time"
)

// Khoj OS device policies: computers running Khoj OS link to the dashboard
// with a QR code (a device claim), then fetch their device policy and send
// daily usage totals. A linked computer is an ordinary row in devices, with
// Platform PlatformKhojOS, plus the os_devices row that holds its policy.

// ErrConflict is returned when a conditional write finds a newer revision.
var ErrConflict = errors.New("changed since it was read")

// PlatformKhojOS is the devices.platform of a Khoj OS computer.
const PlatformKhojOS = "khoj-os"

// Device claim states.
const (
	ClaimWaiting  = "waiting"  // shown as a QR code, not yet decided
	ClaimApproved = "approved" // a guardian approved; the device has not collected its token
	ClaimDenied   = "denied"   // a guardian said it is not their computer
	ClaimUsed     = "used"     // the device collected its token
)

// ConsentNotice is the version of the guardian notice shown on the link
// page (compliance/CONSENT.md); Khoj OS setup shows the same version.
const ConsentNotice = "2026-12-v2"

// ErasedName replaces a computer's name in old audit entries when its
// data is erased.
const ErasedName = "erased computer"

// Retention of device policy data.
const (
	// DeviceClaimRetention is how long decided or expired claims are kept.
	DeviceClaimRetention = 24 * time.Hour
)

// DeviceClaim is a request from a computer to be linked. Neither of its
// secrets is stored: only the hash of the claim token (which the computer
// keeps, to ask for the result) and of the link code (which is in the QR
// code the guardian scans).
type DeviceClaim struct {
	ID         int64
	OSDeviceID string // the id the computer gave for itself
	DeviceName string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	State      string
	GroupID    int64  // set when approved
	Nickname   string // set when approved
	DecidedBy  string // email of the guardian who decided
	DeviceID   string // the dashboard device id, once the token is collected
}

// OSDevice is a linked Khoj OS computer with its policy.
type OSDevice struct {
	Device
	GroupName  string
	OSDeviceID string
	Policy     []byte // canonical policy JSON
	Revision   int64
	UpdatedBy  string // email of the guardian who saved the policy, "" for the default
	UpdatedAt  time.Time
	// LastSeenAt is the hour of the last policy fetch or poll (rounded
	// down, no history; zero if never). LiveAt is the exact time of the
	// last one, kept in memory only (zero after a restart), for "online".
	LastSeenAt time.Time
	LiveAt     time.Time

	// The guardian's consent, recorded when the link was approved: their
	// email, the time and the notice version. Empty for computers linked
	// before consent was recorded.
	ConsentBy     string
	ConsentAt     time.Time
	ConsentNotice string
}

// UsageDay is one day of computer time reported by a Khoj OS computer.
type UsageDay struct {
	Date         string // YYYY-MM-DD in the computer's time zone
	Minutes      int
	SafetyAlerts int // times the student asked for help that day
	ClockChanges int // times the computer's clock was changed that day
	// TimeOver is set when the daily limit was reached that day. It is
	// not stored: it only triggers the guardian's "time is over"
	// notification, once per computer and date.
	TimeOver bool
	// Practice is the day's maths practice totals; nil if the computer
	// did not report them. A day reported without them keeps what is held.
	Practice *Practice
	// Reading is the day's reading coach totals; nil if not reported. A
	// day reported without them keeps what is held.
	Reading  *Reading
}

// Reading is a day's reading coach totals: nothing but these three
// numbers (never speed or accuracy).
type Reading struct {
	Sessions int
	Minutes  int
	Words    int
}

// Practice is a day's maths practice totals, summed over everyone on the
// computer: nothing but these two numbers.
type Practice struct {
	Minutes        int
	SkillsMastered int
}

// AppUsage is one app's minutes on one day.
type AppUsage struct {
	Date    string // YYYY-MM-DD in the computer's time zone
	App     string
	Minutes int
}

// ProfileUsage is one family profile's minutes on one day: the profile's
// id, the name and kind the computer has for it, nothing else.
type ProfileUsage struct {
	Date      string // YYYY-MM-DD in the computer's time zone
	ProfileID string
	Name      string // as typed on the computer; may be empty
	Kind      string // student or parent
	Minutes   int
	Reading   *Reading // nil if the profile did not read that day
}

// Instant command types, sent from the dashboard to a computer.
const (
	CommandLock           = "lock"
	CommandUnlock         = "unlock"
	CommandAddTime        = "add_time"
	CommandPauseInternet  = "pause_internet"
	CommandResumeInternet = "resume_internet"
	// CommandSetPIN answers the computer's forgotten-PIN request with the
	// new PIN's hash, made in the parent's browser.
	CommandSetPIN = "set_pin"
)

// PinResetTTL is how long a computer's forgotten-PIN request waits, from
// when the dashboard got it.
const PinResetTTL = 24 * time.Hour

// PinReset is a computer's waiting forgotten-PIN request.
type PinReset struct {
	RequestedAt string    // the computer's own RFC 3339 text, echoed in set_pin
	ReceivedAt  time.Time // the dashboard's clock
	CommandID   string    // the newest set_pin sent for it, "" if none
}

// Command results, as the computer acknowledges them.
const (
	ResultDone    = "done"
	ResultFailed  = "failed"
	ResultExpired = "expired"
)

// CommandRetention is how long commands are kept after they were issued.
const CommandRetention = 7 * 24 * time.Hour

// OSCommand is an instant command for a Khoj OS computer.
type OSCommand struct {
	ID        string
	DeviceID  string
	CreatedBy int64  // the guardian's account id
	RequestID string // the guardian's own id for the request, "" if none
	Type      string
	Minutes   int // add_time only
	// WarningSeconds is for lock: the child is warned to save their work
	// this long before the computer locks; 0 locks at once.
	WarningSeconds int
	IssuedAt       time.Time
	ExpiresAt      time.Time
	DeliveredAt    time.Time // first sent to the computer; zero if never
	AckedAt        time.Time // zero until acknowledged
	Result         string    // done, failed or expired once acknowledged
	Error          string
	// PinHash and RequestedAt are for set_pin. The hash is cleared once
	// the computer acknowledges the command.
	PinHash     string
	RequestedAt string
}

// RemoteState is what the computer last said about itself on a command
// poll or acknowledgement.
type RemoteState struct {
	Locked         bool
	InternetPaused bool
	At             time.Time // zero if never reported
}

// UpdateStatus is the computer's last report of its OS version and update
// state (docs/contracts.md, "Update status on the dashboard"). Nothing else:
// no error text, no network details.
type UpdateStatus struct {
	Channel       string // canary, beta or stable
	Version       string // "" if the computer did not say
	Commit        string
	State         string    // status.json's state
	StagedVersion string    // "" if none
	UpdatedAt     time.Time // the computer's own time of the status
	ReceivedAt    time.Time // the dashboard's clock; zero if never reported

	// CheckedAt is when the computer last finished an update check; zero
	// if it did not say.
	CheckedAt time.Time
}

// DevicePolicyStore is the storage for Khoj OS device policies.
type DevicePolicyStore interface {
	// CreateDeviceClaim stores a waiting claim.
	CreateDeviceClaim(ctx context.Context, claimHash, linkHash []byte, osDeviceID, deviceName string, now, expires time.Time) error
	// DeviceClaimByLink returns the claim whose link code hashes to
	// linkHash, in any state, or ErrNotFound. Expired waiting claims are
	// returned too; callers compare ExpiresAt with the time.
	DeviceClaimByLink(ctx context.Context, linkHash []byte) (DeviceClaim, error)
	// DeviceClaimByClaim is DeviceClaimByLink for the claim token.
	DeviceClaimByClaim(ctx context.Context, claimHash []byte) (DeviceClaim, error)
	// ApproveDeviceClaim moves a waiting, unexpired claim to approved, for
	// groupID with nickname, and lets the device collect its token until
	// collectBy. ErrNotFound if the claim is not waiting or has expired.
	ApproveDeviceClaim(ctx context.Context, linkHash []byte, groupID int64, nickname, by string, now, collectBy time.Time) error
	// DenyDeviceClaim moves a waiting, unexpired claim to denied.
	DenyDeviceClaim(ctx context.Context, linkHash []byte, by string, now time.Time) error
	// CollectDeviceClaim marks an approved, unexpired claim used and links
	// the computer in one transaction: always as a new device with id
	// newID, never by taking over an existing one (security review D1).
	// If the claim's group already has a Khoj OS device with the same
	// OSDeviceID, the new device starts with that device's policy, else
	// with defaultPolicy; the old device is left as it is. ErrNotFound if the claim is not
	// approved or has expired, so each claim gives out one token only.
	CollectDeviceClaim(ctx context.Context, claimHash, tokenHash []byte, newID string, defaultPolicy []byte, now time.Time) (OSDevice, error)

	// OSDevice returns a Khoj OS computer, or ErrNotFound (also for a
	// device of another platform).
	OSDevice(ctx context.Context, id string) (OSDevice, error)
	// ListOSDevices returns the Khoj OS computers of every group (userID
	// 0) or of the groups userID belongs to.
	ListOSDevices(ctx context.Context, userID int64) ([]OSDevice, error)
	// SaveDevicePolicy stores a new policy and returns its revision. If
	// ifRevision is not 0 and the stored revision differs, it returns
	// ErrConflict and changes nothing.
	SaveDevicePolicy(ctx context.Context, deviceID string, policy []byte, ifRevision int64, by string, now time.Time) (int64, error)
	// TouchOSDevice records a policy fetch or poll: the hour in the
	// database, the exact time in memory.
	TouchOSDevice(ctx context.Context, deviceID string, now time.Time) error
	// ReplaceUsage stores each day, replacing what is held for that device
	// and date, and records the report time.
	ReplaceUsage(ctx context.Context, deviceID string, days []UsageDay, now time.Time) error
	// Usage returns the device's days from from to to (inclusive), oldest
	// first. Days with no report are left out.
	Usage(ctx context.Context, deviceID, from, to string) ([]UsageDay, error)
	// EraseOSDevice deletes a Khoj OS computer and everything held about
	// it: the device and, by cascade, its policy, usage and consent
	// record; every claim for it; and its names in old audit entries,
	// replaced with ErasedName. ErrNotFound if there is no such computer.
	EraseOSDevice(ctx context.Context, id string) error
	// PurgeOSDevices deletes usage (and per-app usage) older than
	// retentionDays, claims that ended more than DeviceClaimRetention ago
	// and commands issued more than CommandRetention ago.
	PurgeOSDevices(ctx context.Context, now time.Time, retentionDays int) (claims, usage int64, err error)

	// ReplaceAppUsage stores per-app minutes: for each date in days, the
	// apps given replace what is held for that device and date.
	ReplaceAppUsage(ctx context.Context, deviceID string, days map[string][]AppUsage) error
	// AppUsage returns the device's per-app minutes from from to to
	// (inclusive), by date then app.
	AppUsage(ctx context.Context, deviceID, from, to string) ([]AppUsage, error)
	// ReplaceProfileUsage stores per-profile minutes: for each date in
	// dates, the rows given replace what is held for that device and date.
	ReplaceProfileUsage(ctx context.Context, deviceID string, dates []string, rows []ProfileUsage) error
	// ProfileUsage returns the device's per-profile minutes from from to to
	// (inclusive), by date then profile.
	ProfileUsage(ctx context.Context, deviceID, from, to string) ([]ProfileUsage, error)
	// CreateOSCommand stores c. If c.RequestID is not empty and the same
	// guardian already made a command with it for the device, that command
	// is returned with created false and nothing is stored.
	CreateOSCommand(ctx context.Context, c OSCommand) (out OSCommand, created bool, err error)
	// OSCommand returns one of the device's commands, or ErrNotFound.
	OSCommand(ctx context.Context, deviceID, id string) (OSCommand, error)
	// DeliverOSCommands returns the device's commands that are not
	// acknowledged and have not expired at now, oldest first, and records
	// the first delivery of each.
	DeliverOSCommands(ctx context.Context, deviceID string, now time.Time) ([]OSCommand, error)
	// AckOSCommand records the first acknowledgement of a command and
	// returns the command as stored (with the first result if it was
	// already acknowledged). ErrNotFound for another device's command.
	AckOSCommand(ctx context.Context, deviceID, id, result, errCode string, now time.Time) (OSCommand, error)
	// SaveRemoteState stores what the computer said about itself.
	SaveRemoteState(ctx context.Context, deviceID string, st RemoteState) error
	// RemoteState returns what the computer last said about itself.
	RemoteState(ctx context.Context, deviceID string) (RemoteState, error)
	// SaveUpdateStatus stores the computer's last update report.
	SaveUpdateStatus(ctx context.Context, deviceID string, st UpdateStatus) error
	// UpdateStatus returns the last update report (zero ReceivedAt if none).
	UpdateStatus(ctx context.Context, deviceID string) (UpdateStatus, error)
	// SavePinReset records the computer's waiting forgotten-PIN request.
	// The same requestedAt again keeps the first ReceivedAt.
	SavePinReset(ctx context.Context, deviceID, requestedAt string, now time.Time) error
	// PinReset returns the waiting request, or ErrNotFound.
	PinReset(ctx context.Context, deviceID string) (PinReset, error)
	// SetPinResetCommand records the set_pin sent for the request, if it
	// is still requestedAt.
	SetPinResetCommand(ctx context.Context, deviceID, requestedAt, commandID string) error
	// ClearPinReset deletes the request if it is still requestedAt.
	ClearPinReset(ctx context.Context, deviceID, requestedAt string) error
}
