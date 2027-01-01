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

package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"regexp"
)

var ErrNoMatch = fmt.Errorf("log stream ended without a match")

type LogWatcher struct {
	reader io.Reader
	regex  *regexp.Regexp
}

func NewLogWatcher(r io.Reader, regex *regexp.Regexp) *LogWatcher {
	return &LogWatcher{
		reader: r,
		regex:  regex,
	}
}

func (w *LogWatcher) Run(ctx context.Context) error {
	result := make(chan error)

	go func() {
		sc := bufio.NewScanner(w.reader)
		for sc.Scan() {
			if w.regex.Match(sc.Bytes()) {
				result <- nil
				return
			}
		}
		if err := sc.Err(); err != nil {
			result <- err
			return
		}
		result <- ErrNoMatch
	}()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
