/* This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at http://mozilla.org/MPL/2.0/. */

package audit

// FlattenEmbeddedStructs determines whether fields of embedded structs should behave as if they are directly under the parent
func FlattenEmbeddedStructs() func(d *Differ) error {
	return func(d *Differ) error {
		d.FlattenEmbeddedStructs = true
		return nil
	}
}

// SliceOrdering determines whether the ordering of items in a slice results in a change
func SliceOrdering(enabled bool) func(d *Differ) error {
	return func(d *Differ) error {
		d.SliceOrdering = enabled
		return nil
	}
}

// TagName sets the tag name to use when getting field names and options
func TagName(tag string) func(d *Differ) error {
	return func(d *Differ) error {
		d.TagName = tag
		return nil
	}
}

// DisableStructValues disables populating a separate change for each item in a struct,
// where the struct is being compared to a nil value
func DisableStructValues() func(d *Differ) error {
	return func(d *Differ) error {
		d.DisableStructValues = true
		return nil
	}
}

// CustomValueDiffers allows you to register custom differs for specific types
func CustomValueDiffers(vd ...ValueDiffer) func(d *Differ) error {
	return func(d *Differ) error {
		d.customValueDiffers = append(d.customValueDiffers, vd...)
		for k := range d.customValueDiffers {
			d.customValueDiffers[k].InsertParentDiffer(d.diff)
		}
		return nil
	}
}

// AllowTypeMismatch changed behaviour to report value as "updated" when its type has changed instead of error
func AllowTypeMismatch(enabled bool) func(d *Differ) error {
	return func(d *Differ) error {
		d.AllowTypeMismatch = enabled
		return nil
	}
}

// StructMapKeySupport enables structured object values for maps with complex keys
func StructMapKeySupport() func(d *Differ) error {
	return func(d *Differ) error {
		d.StructMapKeys = true
		return nil
	}
}

// ConvertCompatibleTypes enables values that are convertible to the target type to be converted when patching
func ConvertCompatibleTypes() func(d *Differ) error {
	return func(d *Differ) error {
		d.ConvertCompatibleTypes = true
		return nil
	}
}

// DiscardComplexOrigin disables keeping the complex struct associated with a create entry
func DiscardComplexOrigin() func(d *Differ) error {
	return func(d *Differ) error {
		d.DiscardParent = true
		return nil
	}
}

// Filter allows you to determine which fields the differ descends into
func Filter(f FilterFunc) func(d *Differ) error {
	return func(d *Differ) error {
		d.Filter = f
		return nil
	}
}
