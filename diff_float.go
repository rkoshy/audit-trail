/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit

import (
	"reflect"
)

func (d *Differ) diffFloat(path []string, a, b reflect.Value, parent interface{}) error {
	if a.Kind() == reflect.Invalid {
		d.cl.Add(CREATE, path, auditMetadata{}, nil, exportInterface(b))
		return nil
	}

	if b.Kind() == reflect.Invalid {
		d.cl.Add(DELETE, path, auditMetadata{}, exportInterface(a), nil)
		return nil
	}

	if a.Kind() != b.Kind() {
		return ErrTypeMismatch
	}

	if a.Float() != b.Float() {
		if a.CanInterface() {
			d.cl.Add(UPDATE, path, auditMetadata{}, exportInterface(a), exportInterface(b), parent)
		} else {
			d.cl.Add(UPDATE, path, auditMetadata{}, a.Float(), b.Float(), parent)
		}
	}

	return nil
}
