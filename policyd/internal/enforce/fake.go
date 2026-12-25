// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"sync"
)

// Fake is an Enforcer that only records what it is asked, for tests.
type Fake struct {
	mu        sync.Mutex
	last      Desired
	applies   int
	active    bool
	powerOffs int
	updates   int
	ends      int
	err       error
	closed    []string
}

// CloseApp implements Enforcer.
func (f *Fake) CloseApp(_ context.Context, app string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = append(f.closed, app)
	return nil
}

// Closed returns the apps CloseApp was asked to close, in order.
func (f *Fake) Closed() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.closed...)
}

// EndSession implements Enforcer.
func (f *Fake) EndSession(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ends++
	return nil
}

// Ends returns how many times EndSession was called.
func (f *Fake) Ends() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ends
}

// NewFake returns a Fake whose session is active.
func NewFake() *Fake { return &Fake{active: true} }

// Apply implements Enforcer.
func (f *Fake) Apply(_ context.Context, d Desired) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.last = d
	f.applies++
	return f.err
}

// SessionActive implements Enforcer.
func (f *Fake) SessionActive(context.Context) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active
}

// PowerOff implements Enforcer.
func (f *Fake) PowerOff(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.powerOffs++
	return nil
}

// Last returns the last Desired state and how many times Apply was called.
func (f *Fake) Last() (Desired, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.last, f.applies
}

// StartUpdate implements Enforcer.
func (f *Fake) StartUpdate(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updates++
	return nil
}

// Updates returns how many update checks were started.
func (f *Fake) Updates() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.updates
}

// PowerOffs returns how many times PowerOff was called.
func (f *Fake) PowerOffs() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.powerOffs
}

// SetActive sets what SessionActive returns.
func (f *Fake) SetActive(a bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.active = a
}

// SetErr sets the error Apply returns.
func (f *Fake) SetErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}
