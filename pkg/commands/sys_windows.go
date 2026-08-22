//go:build windows

package commands

func getStatInfo(sys interface{}) (blocks int64, nlink, owner, group string) {
	return 0, "1", "?", "?"
}
