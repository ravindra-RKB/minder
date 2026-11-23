// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package pull_request

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/go-git/go-billy/v5"
	"github.com/pmezard/go-difflib/difflib"
	"google.golang.org/protobuf/proto"

	"github.com/mindersec/minder/internal/engine/interfaces"
	pb "github.com/mindersec/minder/pkg/api/protobuf/go/minder/v1"
	"github.com/mindersec/minder/pkg/remediation/plan"
)

// GenerateLocalRemediationPlan renders file modifications against a target filesystem
// (such as a local repository worktree) and produces a pure RemediationPlan with unified diffs.
func GenerateLocalRemediationPlan(
	ctx context.Context,
	prCfg *pb.RuleType_Definition_Remediate_PullRequestRemediation,
	targetFs billy.Filesystem,
	ent proto.Message,
	params interfaces.ActionsParams,
) (*plan.RemediationPlan, error) {
	if prCfg == nil {
		return nil, fmt.Errorf("pull request remediation config is nil")
	}

	reg := newModificationRegistry()
	reg.registerBuiltIn()

	modifier, err := reg.getModification(getMethod(prCfg), &modificationConstructorParams{
		prCfg: prCfg,
		bfs:   targetFs,
		def:   params.GetRule().Def,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize fs modifier: %w", err)
	}

	if err := modifier.createFsModEntries(ctx, ent, params); err != nil {
		return nil, fmt.Errorf("failed to create fs modification entries: %w", err)
	}

	// Read entries from the modifier change set
	cs, ok := getChangeSetFromModifier(modifier)
	if !ok || cs == nil {
		return nil, fmt.Errorf("unable to extract change set from modifier")
	}

	ruleName := ""
	if params.GetRule() != nil {
		ruleName = params.GetRule().Name
	}

	remPlan := &plan.RemediationPlan{
		RuleName:    ruleName,
		FileActions: make([]plan.FileAction, 0, len(cs.entries)),
	}

	for _, entry := range cs.entries {
		actionType := plan.FileActionCreate
		var origContent string

		// Check if file already exists in targetFs
		f, err := targetFs.Open(entry.Path)
		if err == nil {
			actionType = plan.FileActionModify
			contentBytes, readErr := io.ReadAll(f)
			_ = f.Close()
			if readErr == nil {
				origContent = string(contentBytes)
			}
		}

		if entry.Delete {
			actionType = plan.FileActionDelete
		}

		diffText := ""
		if !entry.Delete {
			diff := difflib.UnifiedDiff{
				A:        difflib.SplitLines(origContent),
				B:        difflib.SplitLines(entry.Content),
				FromFile: "a/" + entry.Path,
				ToFile:   "b/" + entry.Path,
				Context:  3,
			}
			diffText, _ = difflib.GetUnifiedDiffString(diff)
		} else {
			diff := difflib.UnifiedDiff{
				A:        difflib.SplitLines(origContent),
				B:        []string{},
				FromFile: "a/" + entry.Path,
				ToFile:   "/dev/null",
				Context:  3,
			}
			diffText, _ = difflib.GetUnifiedDiffString(diff)
		}

		remPlan.FileActions = append(remPlan.FileActions, plan.FileAction{
			Path:    entry.Path,
			Type:    actionType,
			Mode:    entry.Mode,
			Content: []byte(entry.Content),
			Patch:   diffText,
		})
	}

	return remPlan, nil
}

// ApplyLocalRemediationPlan executes the rendered plan on the provided filesystem.
func ApplyLocalRemediationPlan(
	planObj *plan.RemediationPlan,
	targetFs billy.Filesystem,
) error {
	for _, action := range planObj.FileActions {
		if action.Type == plan.FileActionDelete {
			if err := targetFs.Remove(action.Path); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("failed to remove %s: %w", action.Path, err)
			}
			continue
		}

		entry := &fsEntry{
			Path:    action.Path,
			Content: string(action.Content),
			Mode:    action.Mode,
		}
		if entry.Mode == "" {
			entry.Mode = ghModeNonExecFile
		}
		if err := entry.write(targetFs); err != nil {
			return fmt.Errorf("failed to write %s: %w", action.Path, err)
		}
	}
	return nil
}

func getChangeSetFromModifier(m fsModifier) (*fsChangeSet, bool) {
	switch v := m.(type) {
	case *contentModification:
		return &v.fsChangeSet, true
	case *deleteModification:
		return &v.fsChangeSet, true
	case *yqExecute:
		return &v.fsChangeSet, true
	case *frizbeeTagResolveModification:
		return &v.fsChangeSet, true
	default:
		return nil, false
	}
}
