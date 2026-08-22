//go:build windows

package commands

func cmdUname(args []string) (string, bool) {
	return "uname: not available on Windows", false
}

func cmdUptime() (string, bool) {
	return "uptime: not available on Windows", false
}

func cmdMeminfo() (string, bool) {
	return "meminfo: not available on Windows", false
}

func cmdCpuinfo() (string, bool) {
	return "cpuinfo: not available on Windows", false
}

func cmdPs() (string, bool) {
	return "ps: not available on Windows", false
}

func cmdIfconfig() (string, bool) {
	return "ifconfig: not available on Windows", false
}

func cmdNetstat() (string, bool) {
	return "netstat: not available on Windows", false
}

func cmdKill(args []string) (string, bool) {
	return "kill: not available on Windows", false
}

func cmdCurl(args []string) (string, bool) {
	return "curl: not available on Windows", false
}

func cmdNc(args []string) (string, bool) {
	return "nc: not available on Windows", false
}

func cmdChown(args []string) (string, bool) {
	return "chown: not available on Windows", false
}

func cmdId() (string, bool) {
	return "id: not available on Windows", false
}
