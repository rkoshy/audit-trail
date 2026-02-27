/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit

import (
	"reflect"
	"strings"
	"time"
)

func (d *Differ) diffStruct(path []string, a, b reflect.Value, parent interface{}) error {
	if AreType(a, b, reflect.TypeOf(time.Time{})) {
		return d.diffTime(path, a, b)
	}

	if a.Kind() == reflect.Invalid {
		if d.DisableStructValues {
			d.cl.Add(CREATE, path, auditMetadata{}, nil, exportInterface(b))
			return nil
		}
		return d.structValues(CREATE, path, b)
	}

	if b.Kind() == reflect.Invalid {
		if d.DisableStructValues {
			d.cl.Add(DELETE, path, auditMetadata{}, exportInterface(a), nil)
			return nil
		}
		return d.structValues(DELETE, path, a)
	}

	for i := 0; i < a.NumField(); i++ {
		field := a.Type().Field(i)

		// Check for audit tag first — if present, use it for everything.
		// If no audit tag, fall back to diff tag for basic field name/skip behavior.
		auditTag := field.Tag.Get("audit")
		hasAuditTag := auditTag != ""

		var info auditTagInfo
		if hasAuditTag {
			info = parseAuditTag("audit", field)
		} else {
			// Fall back to diff tag (r3labs compatibility)
			tname := tagName(d.TagName, field)
			if tname == "-" {
				continue
			}
			if hasTagOption(d.TagName, field, "immutable") {
				continue
			}
			if tname == "" {
				tname = field.Name
			}
			info = auditTagInfo{Name: tname}
		}

		if info.Skip || info.Immutable {
			continue
		}

		af := a.Field(i)
		bf := b.FieldByName(field.Name)

		fpath := path
		if !(d.FlattenEmbeddedStructs && field.Anonymous) {
			fpath = copyAppend(fpath, info.Name)
		}

		if d.Filter != nil && !d.Filter(fpath, a.Type(), field) {
			continue
		}

		// skip private fields
		if !a.CanInterface() {
			continue
		}

		// Store current changelog length to find changes added by this field
		beforeLen := len(d.cl)

		err := d.diff(fpath, af, bf, exportInterface(a))
		if err != nil {
			return err
		}

		// Annotate changes with audit metadata (only when audit tags present)
		if hasAuditTag {
			for j := beforeLen; j < len(d.cl); j++ {
				if d.cl[j].Label == "" {
					d.cl[j].Label = info.Label
				}
				if d.cl[j].RefEntityType == "" {
					d.cl[j].RefEntityType = info.RefEntityType
				}
				if d.cl[j].RefDisplayField == "" {
					d.cl[j].RefDisplayField = info.RefDisplayField
				}
			}
		}
	}

	return nil
}

func (d *Differ) structValues(t string, path []string, a reflect.Value) error {
	var nd Differ
	nd.Filter = d.Filter
	nd.customValueDiffers = d.customValueDiffers
	nd.TagName = d.TagName

	if t != CREATE && t != DELETE {
		return ErrInvalidChangeType
	}

	if a.Kind() == reflect.Ptr {
		a = reflect.Indirect(a)
	}

	if a.Kind() != reflect.Struct {
		return ErrTypeMismatch
	}

	x := reflect.New(a.Type()).Elem()

	for i := 0; i < a.NumField(); i++ {

		field := a.Type().Field(i)

		// Check audit tag first, fall back to diff tag
		var fieldName string
		auditTag := field.Tag.Get("audit")
		if auditTag != "" {
			info := parseAuditTag("audit", field)
			if info.Skip {
				continue
			}
			fieldName = info.Name
		} else {
			tname := tagName(d.TagName, field)
			if tname == "-" {
				continue
			}
			if tname == "" {
				tname = field.Name
			}
			fieldName = tname
		}

		af := a.Field(i)
		xf := x.FieldByName(field.Name)

		fpath := copyAppend(path, fieldName)

		if nd.Filter != nil && !nd.Filter(fpath, a.Type(), field) {
			continue
		}

		err := nd.diff(fpath, xf, af, exportInterface(a))
		if err != nil {
			return err
		}
	}

	for i := 0; i < len(nd.cl); i++ {
		(d.cl) = append(d.cl, swapChange(t, nd.cl[i]))
	}

	return nil
}

// auditTagInfo holds parsed audit tag information
type auditTagInfo struct {
	Name            string
	Skip            bool
	Immutable       bool
	Identity        bool
	Label           string
	RefEntityType   string
	RefDisplayField string
	IsEntityID      bool
	IsEntityName    bool
}

// parseAuditTag extracts audit metadata from struct field tags
func parseAuditTag(tag string, f reflect.StructField) auditTagInfo {
	t := f.Tag.Get(tag)
	if t == "" {
		return auditTagInfo{
			Name:  f.Name,
			Label: camelToWords(f.Name),
		}
	}

	parts := strings.Split(t, ",")
	info := auditTagInfo{Name: parts[0]}

	if info.Name == "-" {
		info.Skip = true
		return info
	}
	if info.Name == "" {
		info.Name = f.Name
	}

	for _, part := range parts[1:] {
		part = strings.TrimSpace(part)
		switch {
		case part == "identity":
			info.Identity = true
		case part == "immutable":
			info.Immutable = true
		case part == "entityId":
			info.IsEntityID = true
		case part == "entityName":
			info.IsEntityName = true
		case strings.HasPrefix(part, "label:"):
			info.Label = strings.TrimPrefix(part, "label:")
		case strings.HasPrefix(part, "ref:"):
			info.RefEntityType = strings.TrimPrefix(part, "ref:")
		case strings.HasPrefix(part, "display:"):
			info.RefDisplayField = strings.TrimPrefix(part, "display:")
		}
	}

	if info.Label == "" {
		info.Label = camelToWords(info.Name)
	}

	return info
}

// camelToWords converts "camelCase" or "CamelCase" to "Camel Case"
func camelToWords(s string) string {
	if s == "" {
		return s
	}
	var result []rune
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && isUpper(r) {
			// Add space before uppercase letter when:
			// - previous char is lowercase, OR
			// - next char is lowercase (handles "HTMLParser" -> "HTML Parser")
			prev := runes[i-1]
			if !isUpper(prev) {
				result = append(result, ' ')
			} else if i+1 < len(runes) && !isUpper(runes[i+1]) {
				result = append(result, ' ')
			}
		}
		if i == 0 {
			// Capitalize first letter
			if r >= 'a' && r <= 'z' {
				r = r - 'a' + 'A'
			}
		}
		result = append(result, r)
	}
	return string(result)
}

func isUpper(r rune) bool {
	return r >= 'A' && r <= 'Z'
}
