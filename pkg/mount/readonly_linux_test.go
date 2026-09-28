// Copyright 2026 the u-root Authors. All rights reserved
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mount

import "testing"

func TestReadOnlyData(t *testing.T) {
	for _, tt := range []struct {
		fsType, data, want string
	}{
		{"ext4", "", "noload"},
		{"ext3", "", "noload"},
		{"ext4", "errors=remount-ro", "errors=remount-ro,noload"},
		{"ext4", "noload", "noload"},
		{"f2fs", "", "norecovery"},
		{"xfs", "nouuid", "nouuid,norecovery"},
		{"btrfs", "", "rescue=nologreplay"},
		{"vfat", "utf8", "utf8"},
		{"ext2", "", ""},
		{"iso9660", "", ""},
	} {
		if got := readOnlyData(tt.fsType, tt.data); got != tt.want {
			t.Errorf("readOnlyData(%q, %q) = %q, want %q", tt.fsType, tt.data, got, tt.want)
		}
	}
}
