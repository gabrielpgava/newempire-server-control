//go:build linux

package servicehelper

import (
	"encoding/binary"
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func readAccessACL(f *os.File) ([]byte, error) {
	data := make([]byte, 4096)
	n, err := unix.Fgetxattr(int(f.Fd()), "system.posix_acl_access", data)
	if errors.Is(err, unix.ENODATA) || errors.Is(err, unix.EOPNOTSUPP) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("cannot validate instance access ACL within its 4 KiB limit")
	}
	data = data[:n]
	if len(data) < 4 || len(data)%8 != 4 || binary.LittleEndian.Uint32(data) != 2 {
		return nil, errors.New("unsupported instance access ACL")
	}
	return data, nil
}

type aclPermissionSet struct {
	namedUser    uint32
	groups       uint32
	mask         uint32
	other        uint32
	hasNamedUser bool
	hasGroup     bool
}

func (permissions aclPermissionSet) allows(want uint32) bool {
	if permissions.hasNamedUser {
		return permissions.namedUser&permissions.mask&want == want
	}
	if permissions.hasGroup {
		return permissions.groups&permissions.mask&want == want
	}
	return permissions.other&want == want
}

func (permissions *aclPermissionSet) addEntry(st *unix.Stat_t, actor account, entry []byte) {
	tag := binary.LittleEndian.Uint16(entry)
	perm := uint32(binary.LittleEndian.Uint16(entry[2:]))
	id := binary.LittleEndian.Uint32(entry[4:])
	switch tag {
	case 2:
		if id == actor.uid {
			permissions.hasNamedUser = true
			permissions.namedUser = perm
		}
	case 4:
		if actor.groups[st.Gid] {
			permissions.hasGroup = true
			permissions.groups |= perm
		}
	case 8:
		if actor.groups[id] {
			permissions.hasGroup = true
			permissions.groups |= perm
		}
	case 16:
		permissions.mask = perm
	case 32:
		permissions.other = perm
	}
}

func aclPermissionsFor(st *unix.Stat_t, data []byte, actor account) aclPermissionSet {
	permissions := aclPermissionSet{mask: 7, other: uint32(st.Mode & 7)}
	for offset := 4; offset+8 <= len(data); offset += 8 {
		permissions.addEntry(st, actor, data[offset:])
	}
	return permissions
}

func canAccessACL(st *unix.Stat_t, data []byte, a account, want uint32) bool {
	if len(data) == 0 || a.uid == st.Uid {
		return canAccess(st.Mode, st.Uid, st.Gid, a, want)
	}
	return aclPermissionsFor(st, data, a).allows(want)
}
