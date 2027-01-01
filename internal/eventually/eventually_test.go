// Control-plane components for chunks.cloud. A Minecraft PaaS provider.
// Copyright (C) 2027  Yannic Bastian Rieger
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package eventually_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/spacechunks/control-plane/internal/eventually"
)

func TestSucceedsEventually(t *testing.T) {
	calls := 0
	err := eventually.Run(context.Background(), time.Second, 10*time.Millisecond, func(context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("not yet")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("expected 3 calls, got %d", calls)
	}
}

func TestTimesOut(t *testing.T) {
	notReady := errors.New("not ready")
	start := time.Now()
	err := eventually.Run(context.Background(), 50*time.Millisecond, 10*time.Millisecond, func(context.Context) error {
		return notReady
	})
	if !errors.Is(err, eventually.ErrTimeout) || !errors.Is(err, notReady) {
		t.Fatalf("expected timeout wrapping last error, got %v", err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("took too long: %s", time.Since(start))
	}
}

func TestParentCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := eventually.Run(ctx, time.Second, 10*time.Millisecond, func(context.Context) error {
		return errors.New("nope")
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
