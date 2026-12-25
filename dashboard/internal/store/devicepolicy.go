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
const ConsentNotice = "2026-12-v1"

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
	LastSeenAt time.Time // last policy fetch; zero if never

	// The guardian's consent, recorded when the link was approved: their
	// email, the time and the notice version. Empty for computers linked
	// before consent was recorded.
	ConsentBy     string
	ConsentAt     time.Time
	ConsentNotice string
}

// UsageDay is one day of computer time reported by a Khoj OS computer.
type UsageDay struct {
	Date    string // YYYY-MM-DD in the computer's time zone
	Minutes int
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
	// the computer in one transaction. If the claim's group already has a
	// Khoj OS device with the same OSDeviceID, that device gets the new
	// token and keeps its policy; otherwise a new device is created with
	// id newID and policy defaultPolicy. ErrNotFound if the claim is not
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
	// TouchOSDevice records a policy fetch.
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
	// PurgeOSDevices deletes usage older than retentionDays and claims
	// that ended more than DeviceClaimRetention ago.
	PurgeOSDevices(ctx context.Context, now time.Time, retentionDays int) (claims, usage int64, err error)
}
