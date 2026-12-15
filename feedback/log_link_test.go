/*
 * Copyright (C) 2026 The "MysteriumNetwork/node" Authors.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 */

package feedback

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogLink(t *testing.T) {
	const base = "https://universe.mysterium.network/#/mmn/logs"

	tests := []struct {
		name   string
		logURL string
		want   string
	}{
		{
			name:   "key with upload date prefix",
			logURL: "https://s3.eu-central-1.amazonaws.com/node-user-reports/2026-12-09-834177de-9b85-4a49-a24b-11f38b587168-mysterium-node.zip3649936103",
			want:   base + "/2026-12-09-834177de-9b85-4a49-a24b-11f38b587168-mysterium-node.zip3649936103?day=2026-12-09",
		},
		{
			name:   "key without date prefix",
			logURL: "https://s3.eu-central-1.amazonaws.com/node-user-reports/mysterium-node.zip",
			want:   base + "/mysterium-node.zip",
		},
		{
			name:   "short key",
			logURL: "https://s3.eu-central-1.amazonaws.com/node-user-reports/a.zip",
			want:   base + "/a.zip",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := url.Parse(tt.logURL)
			assert.NoError(t, err)
			assert.Equal(t, tt.want, logLink(base, *u))
		})
	}
}
