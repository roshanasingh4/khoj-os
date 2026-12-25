// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package notify

import (
	"context"
	"strconv"

	"github.com/roshanasingh4/khoj-os/requests"
)

// RequestsNotifier is requests.Notifier for the parent dashboard: a new
// request becomes a push with each guardian's own Approve and Deny tokens,
// and a decided, cancelled or expired one replaces it everywhere
// (docs/contracts.md, "Guardian notifications").
type RequestsNotifier struct{ Svc *Service }

var _ requests.Notifier = RequestsNotifier{}

// RequestCreated implements requests.Notifier.
func (n RequestsNotifier) RequestCreated(_ context.Context, x requests.Notification) {
	r := x.Request
	app := r.AppName
	if app == "" {
		app = r.App
	}
	req := Request{ID: r.Key, Kind: string(r.Kind), Minutes: r.Minutes, App: app, ExpiresAt: r.ExpiresAt,
		Buttons: map[int64]Buttons{}}
	for _, t := range x.To {
		if id, err := strconv.ParseInt(t.Actor.ID, 10, 64); err == nil && t.Approve != "" && t.Deny != "" {
			req.Buttons[id] = Buttons{Approve: t.Approve, Deny: t.Deny}
		}
	}
	n.Svc.RequestCreated(r.DeviceID, req)
}

// RequestDecided implements requests.Notifier.
func (n RequestsNotifier) RequestDecided(_ context.Context, r requests.Request) {
	o := Outcome{State: string(r.State)}
	if r.State == requests.Approved {
		o.Minutes = r.Minutes
	}
	n.Svc.RequestClosed(r.DeviceID, Request{ID: r.Key, Kind: string(r.Kind)}, o)
}
