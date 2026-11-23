// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

// Package plan provides pure data structures and interfaces for representing
// dry-run remediation plans and execution results decoupled from remote providers.
package plan

import (
	"time"
)

// FileActionType indicates the type of filesystem change.
type FileActionType string

const (
	// FileActionCreate represents creating a new file.
	FileActionCreate FileActionType = "CREATE"
	// FileActionModify represents modifying an existing file.
	FileActionModify FileActionType = "MODIFY"
	// FileActionDelete represents removing an existing file.
	FileActionDelete FileActionType = "DELETE"
)

// FileAction describes a concrete filesystem mutation plan.
type FileAction struct {
	Path    string         `json:"path"`
	Type    FileActionType `json:"type"`
	Mode    string         `json:"mode,omitempty"`
	Content []byte         `json:"content,omitempty"`
	Patch   string         `json:"patch,omitempty"`
}

// RestAction captures an API invocation planned for remediation (e.g., GitHub settings).
type RestAction struct {
	Endpoint string `json:"endpoint"`
	Method   string `json:"method"`
	Body     string `json:"body,omitempty"`
}

// RemediationPlan represents an immutable set of rendered mutations for an entity.
type RemediationPlan struct {
	RuleName    string       `json:"rule_name"`
	EntityName  string       `json:"entity_name"`
	CreatedAt   time.Time    `json:"created_at"`
	FileActions []FileAction `json:"file_actions,omitempty"`
	RestActions []RestAction `json:"rest_actions,omitempty"`
}

// HasMutations returns true if the plan contains any filesystem or REST mutations.
func (p *RemediationPlan) HasMutations() bool {
	return len(p.FileActions) > 0 || len(p.RestActions) > 0
}
