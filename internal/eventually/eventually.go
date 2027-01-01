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

package eventually

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("eventually timed out")

// Run calls fn repeatedly, waiting interval between attempts, until
// fn returns nil or timeout elapses. fn receives a context that is canceled
// when the timeout is reached, so long-running attempts can stop early.
//
// On timeout it returns an error wrapping both ErrTimeout and the last error
// returned by fn. If the parent ctx is canceled first, ctx.Err() is wrapped.
func Run(
	ctx context.Context,
	timeout time.Duration,
	interval time.Duration,
	fn func(ctx context.Context) error,
) error {
	if interval <= 0 {
		return errors.New("eventually: interval must be > 0")
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var lastErr error
	attempts := 0
	for {
		attempts++
		if lastErr = fn(ctx); lastErr == nil {
			return nil
		}

		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return fmt.Errorf("%w after %s (%d attempts): %w", ErrTimeout, timeout, attempts, lastErr)
			}
			return fmt.Errorf("eventually: %w (last error: %w)", ctx.Err(), lastErr)
		case <-ticker.C:
		}
	}
}
