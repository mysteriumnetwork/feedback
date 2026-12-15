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
	"path"
	"time"
)

const logKeyDateLayout = "2006-01-02"

// logLink builds a support link to the uploaded log file, e.g.
// https://universe.mysterium.network/#/mmn/logs/2026-12-09-<uuid>-mysterium-node.zip123?day=2026-12-09
//
// The day query parameter is taken from the upload date prefix of the log key
// (see Storage.generateRemoteKey) and omitted if the key has no such prefix.
func logLink(baseURL string, logURL url.URL) string {
	key := path.Base(logURL.String())
	link := baseURL + "/" + key
	if len(key) >= len(logKeyDateLayout) {
		day := key[:len(logKeyDateLayout)]
		if _, err := time.Parse(logKeyDateLayout, day); err == nil {
			link += "?day=" + day
		}
	}
	return link
}
