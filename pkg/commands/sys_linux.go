//go:build linux

package commands

import (
	"os/user"
	"strconv"
	"syscall"
)

func getStatInfo(sys interface{}) (blocks int64, nlink, owner, group string) {
	nlink = "1"
	owner = "?"
	group = "?"
	if st, ok := sys.(*syscall.Stat_t); ok {
		blocks = st.Blocks
		nlink = strconv.FormatUint(uint64(st.Nlink), 10)
		if u, err := user.LookupId(strconv.Itoa(int(st.Uid))); err == nil {
			owner = u.Username
		} else {
			owner = strconv.Itoa(int(st.Uid))
		}
		if g, err := user.LookupGroupId(strconv.Itoa(int(st.Gid))); err == nil {
			group = g.Name
		} else {
			group = strconv.Itoa(int(st.Gid))
		}
	}
	return
}
