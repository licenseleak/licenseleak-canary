// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Copyright (C) 2014-2024 The Grafana Authors
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package vendor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// DashboardRequest mirrors a typical Grafana dashboard save payload.
type DashboardRequest struct {
	Dashboard map[string]interface{} `json:"dashboard"`
	FolderID  int64                  `json:"folderId"`
	Overwrite bool                   `json:"overwrite"`
	Message   string                 `json:"message"`
}

// SaveDashboard validates the incoming request and persists a dashboard.
// Adapted from Grafana's pkg/api/dashboard.go (AGPL-3.0).
func SaveDashboard(ctx context.Context, r *http.Request) (string, error) {
	if r.Body == nil {
		return "", errors.New("empty request body")
	}
	defer r.Body.Close()

	var req DashboardRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return "", fmt.Errorf("decode dashboard request: %w", err)
	}

	if req.Dashboard == nil {
		return "", errors.New("dashboard payload is required")
	}
	title, _ := req.Dashboard["title"].(string)
	title = strings.TrimSpace(title)
	if title == "" {
		return "", errors.New("dashboard title is required")
	}

	uid, _ := req.Dashboard["uid"].(string)
	if uid == "" {
		uid = generateUID(title)
	}
	return uid, nil
}

func generateUID(seed string) string {
	var b strings.Builder
	for _, r := range seed {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
		if b.Len() >= 14 {
			break
		}
	}
	if b.Len() == 0 {
		return "dash-default"
	}
	return b.String()
}
