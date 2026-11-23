// SPDX-FileCopyrightText: Copyright 2026 The Minder Authors
// SPDX-License-Identifier: Apache-2.0

package pull_request

import (
	"context"
	"io"
	"testing"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mindersec/minder/internal/engine/interfaces"
	pb "github.com/mindersec/minder/pkg/api/protobuf/go/minder/v1"
	"github.com/mindersec/minder/pkg/profiles/models"
	"github.com/mindersec/minder/pkg/remediation/plan"
)

func TestLocalRemediationPlan_Content(t *testing.T) {
	t.Parallel()

	fs := memfs.New()
	ctx := context.Background()

	// Initial file in filesystem
	initialFile, err := fs.Create("SECURITY.md")
	require.NoError(t, err)
	_, err = initialFile.Write([]byte("# Security\nContact: old@example.com\n"))
	require.NoError(t, err)
	require.NoError(t, initialFile.Close())

	prCfg := &pb.RuleType_Definition_Remediate_PullRequestRemediation{
		Method: minderContentModification,
		Contents: []*pb.RuleType_Definition_Remediate_PullRequestRemediation_Content{
			{
				Path:    "SECURITY.md",
				Content: "# Security\nContact: security@example.com\n",
			},
			{
				Path:    ".github/workflows/codeql.yml",
				Content: "name: CodeQL\non: [push]\n",
			},
		},
	}

	repoEnt := &pb.Repository{
		Owner: "mindersec",
		Name:  "test-repo",
	}

	ruleInst := &models.RuleInstance{
		Name: "security_and_codeql_rule",
		Def:  map[string]any{},
	}
	params := &interfaces.EvalStatusParams{
		Rule: ruleInst,
	}

	// 1. Generate local plan (dry-run)
	p, err := GenerateLocalRemediationPlan(ctx, prCfg, fs, repoEnt, params)
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "security_and_codeql_rule", p.RuleName)
	require.Len(t, p.FileActions, 2)

	// SECURITY.md should be MODIFY with diff
	assert.Equal(t, "SECURITY.md", p.FileActions[0].Path)
	assert.Equal(t, plan.FileActionModify, p.FileActions[0].Type)
	assert.Contains(t, p.FileActions[0].Patch, "-Contact: old@example.com")
	assert.Contains(t, p.FileActions[0].Patch, "+Contact: security@example.com")

	// CodeQL should be CREATE with diff
	assert.Equal(t, ".github/workflows/codeql.yml", p.FileActions[1].Path)
	assert.Equal(t, plan.FileActionCreate, p.FileActions[1].Type)
	assert.Contains(t, p.FileActions[1].Patch, "+name: CodeQL")

	// 2. Apply plan to filesystem
	err = ApplyLocalRemediationPlan(p, fs)
	require.NoError(t, err)

	// Verify updated SECURITY.md on filesystem
	f, err := fs.Open("SECURITY.md")
	require.NoError(t, err)
	content, err := io.ReadAll(f)
	require.NoError(t, err)
	_ = f.Close()
	assert.Equal(t, "# Security\nContact: security@example.com\n", string(content))

	// Verify created CodeQL workflow on filesystem
	wf, err := fs.Open(".github/workflows/codeql.yml")
	require.NoError(t, err)
	wfContent, err := io.ReadAll(wf)
	require.NoError(t, err)
	_ = wf.Close()
	assert.Equal(t, "name: CodeQL\non: [push]\n", string(wfContent))
}
