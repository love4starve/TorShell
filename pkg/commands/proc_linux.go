//go:build linux

package commands

import (
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/user"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func cmdUname(args []string) (string, bool) {
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return fmt.Sprintf("uname: %v", err), false
	}
	s := strings.TrimSpace(string(data))
	for _, a := range args {
		if a == "-a" {
			return s, false
		}
	}
	parts := strings.Fields(s)
	if len(parts) > 0 {
		return parts[0], false
	}
	return s, false
}

func cmdUptime() (string, bool) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return fmt.Sprintf("uptime: %v", err), false
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return "uptime: could not parse /proc/uptime", false
	}
	secs, _ := strconv.ParseFloat(fields[0], 64)
	d := time.Duration(secs) * time.Second
	return fmt.Sprintf("up %d hours, %d minutes", int(d.Hours()), int(d.Minutes())%60), false
}

func cmdMeminfo() (string, bool) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return fmt.Sprintf("meminfo: %v", err), false
	}
	return strings.TrimRight(string(data), "\n"), false
}

func cmdCpuinfo() (string, bool) {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return fmt.Sprintf("cpuinfo: %v", err), false
	}
	return strings.TrimRight(string(data), "\n"), false
}

func cmdPs() (string, bool) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return fmt.Sprintf("ps: %v", err), false
	}
	type proc struct {
		pid  int
		user string
		cmd  string
	}
	var procs []proc
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		cmdlineData, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		cmdStr := strings.ReplaceAll(string(cmdlineData), "\x00", " ")
		cmdStr = strings.TrimSpace(cmdStr)
		if cmdStr == "" {
			commData, _ := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid))
			cmdStr = "[" + strings.TrimSpace(string(commData)) + "]"
		}
		userName := "?"
		statusData, _ := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		for _, line := range strings.Split(string(statusData), "\n") {
			if strings.HasPrefix(line, "Uid:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					u, err := user.LookupId(fields[1])
					if err == nil {
						userName = u.Username
					} else {
						userName = fields[1]
					}
				}
				break
			}
		}
		procs = append(procs, proc{pid, userName, cmdStr})
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].pid < procs[j].pid })
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%-8s %-16s %s\n", "PID", "USER", "CMD"))
	for _, p := range procs {
		cmd := p.cmd
		if len(cmd) > 60 {
			cmd = cmd[:60] + "..."
		}
		sb.WriteString(fmt.Sprintf("%-8d %-16s %s\n", p.pid, p.user, cmd))
	}
	return strings.TrimRight(sb.String(), "\n"), false
}

func cmdIfconfig() (string, bool) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return fmt.Sprintf("ifconfig: %v", err), false
	}
	var sb strings.Builder
	for _, iface := range ifaces {
		sb.WriteString(fmt.Sprintf("%s: flags=%d mtu=%d\n", iface.Name, iface.Flags, iface.MTU))
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			sb.WriteString(fmt.Sprintf("        inet %s\n", a.String()))
		}
		if len(iface.HardwareAddr) > 0 {
			sb.WriteString(fmt.Sprintf("        ether %s\n", iface.HardwareAddr.String()))
		}
		sb.WriteString("\n")
	}
	return strings.TrimRight(sb.String(), "\n"), false
}

func cmdNetstat() (string, bool) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%-6s %-24s %-24s %-12s\n", "Proto", "Local", "Foreign", "State"))
	parseProcNet(&sb, "/proc/net/tcp", "tcp")
	parseProcNet(&sb, "/proc/net/tcp6", "tcp6")
	parseProcNet(&sb, "/proc/net/udp", "udp")
	return strings.TrimRight(sb.String(), "\n"), false
}

func parseProcNet(sb *strings.Builder, path, proto string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	states := map[string]string{
		"01": "ESTABLISHED", "02": "SYN_SENT", "03": "SYN_RECV",
		"04": "FIN_WAIT1", "05": "FIN_WAIT2", "06": "TIME_WAIT",
		"07": "CLOSE", "08": "CLOSE_WAIT", "09": "LAST_ACK",
		"0A": "LISTEN", "0B": "CLOSING",
	}
	for _, line := range strings.Split(string(data), "\n")[1:] {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		local := hexToAddr(fields[1])
		foreign := hexToAddr(fields[2])
		state := states[strings.ToUpper(fields[3])]
		if state == "" {
			state = fields[3]
		}
		sb.WriteString(fmt.Sprintf("%-6s %-24s %-24s %-12s\n", proto, local, foreign, state))
	}
}

func hexToAddr(hexAddr string) string {
	parts := strings.Split(hexAddr, ":")
	if len(parts) != 2 {
		return hexAddr
	}
	port, _ := strconv.ParseUint(parts[1], 16, 16)
	ipHex := parts[0]
	if len(ipHex) == 8 {
		ipInt, _ := strconv.ParseUint(ipHex, 16, 32)
		ip := net.IP{byte(ipInt), byte(ipInt >> 8), byte(ipInt >> 16), byte(ipInt >> 24)}
		return fmt.Sprintf("%s:%d", ip.String(), port)
	}
	if len(ipHex) == 32 {
		raw, _ := hex.DecodeString(ipHex)
		for i := 0; i < len(raw); i += 4 {
			raw[i], raw[i+3] = raw[i+3], raw[i]
			raw[i+1], raw[i+2] = raw[i+2], raw[i+1]
		}
		return fmt.Sprintf("[%s]:%d", net.IP(raw).String(), port)
	}
	return hexAddr
}

func cmdKill(args []string) (string, bool) {
	if len(args) == 0 {
		return "kill: missing pid", false
	}
	sig := syscall.SIGTERM
	pidArgs := args
	if strings.HasPrefix(args[0], "-") {
		switch strings.ToUpper(args[0][1:]) {
		case "9", "KILL":
			sig = syscall.SIGKILL
		case "15", "TERM":
			sig = syscall.SIGTERM
		case "1", "HUP":
			sig = syscall.SIGHUP
		case "2", "INT":
			sig = syscall.SIGINT
		}
		pidArgs = args[1:]
	}
	var sb strings.Builder
	for _, p := range pidArgs {
		pid, err := strconv.Atoi(p)
		if err != nil {
			sb.WriteString(fmt.Sprintf("kill: invalid pid '%s'\n", p))
			continue
		}
		if err := syscall.Kill(pid, sig); err != nil {
			sb.WriteString(fmt.Sprintf("kill: (%d): %v\n", pid, err))
		}
	}
	return strings.TrimRight(sb.String(), "\n"), false
}

func cmdCurl(args []string) (string, bool) {
	url := ""
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			url = a
			break
		}
	}
	if url == "" {
		return "curl: missing URL", false
	}
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Sprintf("curl: %v", err), false
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Sprintf("curl: %v", err), false
	}
	return strings.TrimRight(string(body), "\n"), false
}

func cmdNc(args []string) (string, bool) {
	if len(args) < 2 {
		return "nc: usage: nc <host> <port>", false
	}
	addr := net.JoinHostPort(args[0], args[1])
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return fmt.Sprintf("nc: %v", err), false
	}
	conn.Close()
	return fmt.Sprintf("nc: connection to %s succeeded", addr), false
}

func cmdChown(args []string) (string, bool) {
	if len(args) < 2 {
		return "chown: missing operand", false
	}
	parts := strings.SplitN(args[0], ":", 2)
	uid, gid := -1, -1
	u, err := user.LookupId(parts[0])
	if err != nil {
		u, err = user.Lookup(parts[0])
	}
	if err == nil {
		uid, _ = strconv.Atoi(u.Uid)
		gid, _ = strconv.Atoi(u.Gid)
	}
	if len(parts) == 2 && parts[1] != "" {
		g, err := user.LookupGroupId(parts[1])
		if err != nil {
			g, err = user.LookupGroup(parts[1])
		}
		if err == nil {
			gid, _ = strconv.Atoi(g.Gid)
		}
	}
	var sb strings.Builder
	for _, p := range args[1:] {
		if err := os.Chown(p, uid, gid); err != nil {
			sb.WriteString(fmt.Sprintf("chown: %v\n", err))
		}
	}
	return strings.TrimRight(sb.String(), "\n"), false
}

func cmdId() (string, bool) {
	u, err := user.Current()
	if err != nil {
		return fmt.Sprintf("id: %v", err), false
	}
	uid := syscall.Getuid()
	gid := syscall.Getgid()
	primaryGroup, _ := user.LookupGroupId(strconv.Itoa(gid))
	primaryGroupName := strconv.Itoa(gid)
	if primaryGroup != nil {
		primaryGroupName = primaryGroup.Name
	}
	gids, _ := u.GroupIds()
	var groupParts []string
	for _, gidStr := range gids {
		g, err := user.LookupGroupId(gidStr)
		if err == nil {
			groupParts = append(groupParts, fmt.Sprintf("%s(%s)", gidStr, g.Name))
		} else {
			groupParts = append(groupParts, gidStr)
		}
	}
	return fmt.Sprintf("uid=%d(%s) gid=%d(%s) groups=%s",
		uid, u.Username, gid, primaryGroupName, strings.Join(groupParts, ",")), false
}
