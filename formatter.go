/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// TextFormatter formats audit diffs as plain text
type TextFormatter struct{}

func (f *TextFormatter) Format(diff AuditDiff) (string, error) {
	var sb strings.Builder

	if diff.EntityType != "" {
		sb.WriteString(fmt.Sprintf("Entity: %s", diff.EntityType))
		if diff.EntityID != nil {
			sb.WriteString(fmt.Sprintf(" (ID: %v)", diff.EntityID))
		}
		if diff.EntityName != "" {
			sb.WriteString(fmt.Sprintf(" - %s", diff.EntityName))
		}
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("Generated: %s\n", diff.GeneratedAt.Format(time.RFC3339)))
	if diff.GeneratedBy != "" {
		sb.WriteString(fmt.Sprintf("By: %s\n", diff.GeneratedBy))
	}
	sb.WriteString(fmt.Sprintf("Summary: %s\n\n", diff.Summary))

	if len(diff.Changes) == 0 {
		sb.WriteString("No changes\n")
		return sb.String(), nil
	}

	sb.WriteString("Changes:\n")
	for i, change := range diff.Changes {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, change.Description))
	}

	return sb.String(), nil
}

// JSONFormatter formats audit diffs as JSON
type JSONFormatter struct {
	Indent bool
}

func (f *JSONFormatter) Format(diff AuditDiff) (string, error) {
	var data []byte
	var err error

	if f.Indent {
		data, err = json.MarshalIndent(diff, "", "  ")
	} else {
		data, err = json.Marshal(diff)
	}

	if err != nil {
		return "", fmt.Errorf("JSON marshal failed: %w", err)
	}

	return string(data), nil
}

// MarkdownFormatter formats audit diffs as Markdown
type MarkdownFormatter struct{}

func (f *MarkdownFormatter) Format(diff AuditDiff) (string, error) {
	var sb strings.Builder

	if diff.EntityType != "" {
		sb.WriteString(fmt.Sprintf("# Audit Trail: %s", diff.EntityType))
		if diff.EntityID != nil {
			sb.WriteString(fmt.Sprintf(" `%v`", diff.EntityID))
		}
		sb.WriteString("\n\n")

		if diff.EntityName != "" {
			sb.WriteString(fmt.Sprintf("**Name:** %s\n\n", diff.EntityName))
		}
	} else {
		sb.WriteString("# Audit Trail\n\n")
	}

	sb.WriteString(fmt.Sprintf("**Generated:** %s\n\n", diff.GeneratedAt.Format(time.RFC3339)))
	if diff.GeneratedBy != "" {
		sb.WriteString(fmt.Sprintf("**By:** %s\n\n", diff.GeneratedBy))
	}

	sb.WriteString(fmt.Sprintf("**Summary:** %s\n\n", diff.Summary))

	if len(diff.Changes) == 0 {
		sb.WriteString("_No changes_\n")
		return sb.String(), nil
	}

	sb.WriteString("## Changes\n\n")
	for i, change := range diff.Changes {
		icon := ""
		switch change.Action {
		case ActionCreate:
			icon = "+"
		case ActionUpdate:
			icon = "~"
		case ActionDelete:
			icon = "-"
		}

		sb.WriteString(fmt.Sprintf("%d. [%s] %s\n", i+1, icon, change.Description))
	}

	return sb.String(), nil
}
