// Package assistant lets Claude administer the server through a chat, with the user's
// approval for every change.
package assistant

import (
	"net"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Kind is how a tool call is handled.
type Kind string

const (
	Read    Kind = "read"    // runs without asking when the user allows it
	Change  Kind = "change"  // waits for the user's approval
	Blocked Kind = "blocked" // never runs, even approved
)

// neverAllowed is refused even when approved: destroying volumes, changing how the server
// is reached (SSH, firewall) or reading secrets. Those are done over SSH, knowingly.
var neverAllowed = []struct {
	re     *regexp.Regexp
	reason string
}{
	{regexp.MustCompile(`docker\s+(volume\s+(rm|prune)|system\s+prune.*--volumes)|compose\b.*\bdown\b.*(\s-v\b|--volumes)`), "deleting Docker volumes"},
	{regexp.MustCompile(`\b(mkfs|wipefs|fdisk|parted|sfdisk)\b|\bdd\b.*\bof=/dev/|\brm\s+(-[a-zA-Z]*r[a-zA-Z]*f|-[a-zA-Z]*f[a-zA-Z]*r)[a-zA-Z]*\s+(/|/\*|~|/(etc|usr|var|home|root|boot|opt|srv))(\s|/?$)`), "destroying disks or system folders"},
	{regexp.MustCompile(`sshd_config|/etc/ssh/|\bauthorized_keys\b|\b(ufw|firewall-cmd)\s+(?:--\S+\s+)*(allow|deny|reject|limit|delete|disable|reset|insert|route|default|--add|--remove|--set|--reload|--permanent)|\bnft\s+(?:-\S+\s+)*(add|delete|flush|insert|replace|destroy|-f)\b|\b(ip6?tables)(-restore)?\b|/etc/nftables\.conf|systemctl\s+(stop|disable|mask|kill)\s+(ssh|sshd|ufw|nftables|firewalld|fail2ban|vps-admin)\b|\bpasswd\b|\busermod\b|\bchpasswd\b`), "changing SSH access, the firewall or accounts"},
	{regexp.MustCompile(`/etc/shadow|/etc/gshadow|id_(rsa|ed25519|ecdsa|dsa)\b|ssh_host_\w+_key\b|\.pem\b|\.key\b|secret\.key|vps-admin\.db|/etc/vps-admin/|\.env\.vps-admin|/root/|/var/lib/vps-admin\b|/proc/\S*/(environ|cwd|root|fd|fdinfo|mem|map_files)\b`), "reading keys or private files"},
	{regexp.MustCompile(`\b(shutdown|poweroff|halt|init\s+0|systemctl\s+(poweroff|halt))\b`), "powering the server off"},
}

// showsSecrets need approval though they change nothing: they print apps' passwords and tokens
// (environment files, containers' and units' environment, processes' environment), which a
// prompt-injected assistant would otherwise read without the administrator seeing it.
var showsSecrets = regexp.MustCompile(`\.env\b|\bdocker\s+(container\s+)?inspect\b|\bcompose\b.*\bconfig\b|\bsystemctl\s+(\S+\s+)*(show|cat)\b|\bgetent\s+(\S+\s+)*(shadow|gshadow)\b`)

// readOnly are programs that only inspect. Pipes between them are fine; anything with
// redirections, command substitution or chaining needs approval.
var readOnly = []string{
	"cat", "head", "tail", "less", "grep", "egrep", "zgrep", "wc", "sort", "uniq", "cut", "tr", "column",
	"ls", "stat", "file", "du", "df", "free", "uptime", "uname", "hostname", "hostnamectl", "whoami", "id",
	"date", "timedatectl", "ps", "pgrep", "top", "ss", "netstat", "ip", "ping", "dig", "host", "nslookup",
	"getent", "lsblk", "findmnt", "mount", "lscpu", "lsof", "vmstat", "iostat", "nproc",
	"echo", "which", "journalctl", "dmesg", "last", "lastlog", "w", "who", "resolvectl", "timeout",
	"apt-cache", "dpkg-query", "openssl", "caddy", "wg", "fail2ban-client", "ufw", "nft", "sshd",
}

// readOnlySub are programs that are read-only for some subcommands only.
var readOnlySub = map[string][]string{
	"systemctl": {"status", "is-active", "is-enabled", "is-failed", "list-units", "list-unit-files", "list-timers", "show", "cat", "--failed"},
	"docker":    {"ps", "logs", "inspect", "images", "stats", "version", "info", "top", "port", "network", "volume", "compose"},
	"git":       {"status", "log", "diff", "show", "branch", "remote"},
	"apt":       {"list", "show", "policy", "search"},
	"dpkg":      {"-l", "-L", "-s", "--list", "--status"},
	"find":      {}, // checked below: no -exec / -delete
	"curl":      {}, // checked below: GET/HEAD only, no output file
}

// subcommands of docker that stay read-only only with these second words
var dockerSecond = map[string][]string{
	"network": {"ls", "inspect"},
	"volume":  {"ls", "inspect"},
	"compose": {"ps", "logs", "config", "ls", "images", "top"},
}

var (
	unsafeShell = regexp.MustCompile("[;&<>`$\\\\]|\\|\\||\\n")
	sensitiveCh = map[string]string{
		// subcommands of otherwise read-only tools that change things
		"ufw":             "status",
		"nft":             "list",
		"caddy":           "validate|version|list-modules|fmt|adapt",
		"fail2ban-client": "status|ping|version|get|banned",
		"wg":              "show",
		"sshd":            "-T",
		"openssl":         "s_client|x509|version|ciphers",
		"ip":              "a|addr|address|r|route|link|neigh|-[46s]|-br|-c|-j",
		"timeout":         `\d+[smh]?`,
	}
)

// Classify decides how a shell command is handled. It runs as the agent user via `sh -c`.
func Classify(command string) (Kind, string) {
	c := strings.TrimSpace(command)
	if c == "" {
		return Blocked, "empty command"
	}
	for _, n := range neverAllowed {
		if n.re.MatchString(c) {
			return Blocked, "never allowed: " + n.reason
		}
	}
	if unsafeShell.MatchString(c) {
		return Change, "uses redirection, variables or command chaining"
	}
	if showsSecrets.MatchString(c) {
		return Change, "can show passwords or tokens"
	}
	// The shell would rewrite quoted, escaped or wildcard words into paths the patterns above
	// never saw (/etc/vps-adm''in, /var/lib/vps-*/*.db, ~/…), so such commands need approval.
	// A word quoted whole in single quotes stays literal and is checked without its quotes.
	var cleaned []string
	for _, w := range strings.Fields(c) {
		if len(w) >= 2 && w[0] == '\'' && w[len(w)-1] == '\'' && !strings.ContainsAny(w[1:len(w)-1], `'"`) {
			cleaned = append(cleaned, w[1:len(w)-1])
			continue
		}
		if strings.ContainsAny(w, `'"*?[~{`) {
			return Change, "uses quotes, wildcards or ~"
		}
		if strings.Contains(w, "/") && !strings.Contains(w, "://") {
			// Commands run in /, so var/lib/x is /var/lib/x; /etc/./x and /etc//x are /etc/x.
			cleaned = append(cleaned, path.Clean("/"+w))
			continue
		}
		cleaned = append(cleaned, w)
	}
	if norm := strings.Join(cleaned, " "); norm != c {
		for _, n := range neverAllowed {
			if n.re.MatchString(norm) {
				return Blocked, "never allowed: " + n.reason
			}
		}
		if showsSecrets.MatchString(norm) {
			return Change, "can show passwords or tokens"
		}
	}
	for _, seg := range strings.Split(c, "|") {
		words := strings.Fields(seg)
		for i, w := range words {
			if len(w) >= 2 && w[0] == '\'' && w[len(w)-1] == '\'' {
				words[i] = w[1 : len(w)-1]
			}
		}
		if len(words) == 0 {
			return Change, "empty pipe segment"
		}
		if words[0] == "sudo" {
			return Change, "runs as root"
		}
		// Unapproved commands run as vps-admin-agent, which has no Docker access (Docker is root):
		// list_containers and container_logs read containers without approval
		if words[0] == "docker" || (words[0] == "timeout" && slices.Contains(words, "docker")) {
			return Change, "uses Docker"
		}
		if !readOnlyWords(words) {
			return Change, words[0] + " can change the system"
		}
		if reachesOut(words) {
			return Change, words[0] + " reaches another machine"
		}
	}
	return Read, "read-only"
}

func readOnlyWords(w []string) bool {
	prog := w[0]
	if prog == "timeout" && len(w) > 2 { // timeout 10 <cmd>
		return regexp.MustCompile(`^\d+[smh]?$`).MatchString(w[1]) && readOnlyWords(w[2:])
	}
	if pat, ok := sensitiveCh[prog]; ok {
		if len(w) < 2 || !regexp.MustCompile(`^(`+pat+`)$`).MatchString(w[1]) {
			return prog == "ip" && len(w) == 1
		}
		if deny, ok := writingFlags[prog]; ok && deny(w[1:]) {
			return false // openssl x509 -out, caddy fmt --overwrite
		}
		if prog == "ip" {
			for _, a := range w[2:] {
				if slices.Contains([]string{"add", "del", "delete", "set", "flush", "change", "replace", "append", "up", "down"}, a) {
					return false
				}
			}
		}
		return true
	}
	if slices.Contains(readOnly, prog) {
		if deny, ok := writingFlags[prog]; ok && deny(w[1:]) {
			return false
		}
		return true
	}
	subs, ok := readOnlySub[prog]
	if !ok {
		return false
	}
	switch prog {
	case "find":
		for _, a := range w[1:] {
			switch a {
			case "-exec", "-execdir", "-delete", "-ok", "-okdir", "-fprint", "-fprint0", "-fprintf", "-fls":
				return false
			}
		}
		return true
	case "curl":
		return curlReadOnly(w[1:])
	}
	if len(w) < 2 || !slices.Contains(subs, w[1]) {
		return false
	}
	if prog == "git" && !gitReadOnly(w[1], w[2:]) {
		return false
	}
	if prog == "docker" {
		// docker top CONTAINER [ps options]: the daemon runs ps as root with them (aux e shows the
		// container's environment), so only the container name alone stays read-only
		if w[1] == "top" && len(w) > 3 {
			return false
		}
		if second, ok := dockerSecond[w[1]]; ok {
			return len(w) > 2 && slices.Contains(second, w[2])
		}
	}
	return true
}

// shortFlags reports whether a word is a cluster of short options (-sSL) holding one of letters.
func shortFlags(a, letters string) bool {
	return len(a) > 1 && a[0] == '-' && a[1] != '-' && strings.ContainsAny(a[1:], letters)
}

func anyArg(args []string, f func(string) bool) bool {
	return slices.ContainsFunc(args, f)
}

func longFlag(a string, names ...string) bool {
	for _, n := range names {
		if a == n || strings.HasPrefix(a, n+"=") || (strings.HasSuffix(n, "-") && strings.HasPrefix(a, n)) {
			return true
		}
	}
	return false
}

func nonFlags(args []string) int {
	n := 0
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			n++
		}
	}
	return n
}

// writingFlags are options that make an inspecting program write, delete or run something.
var writingFlags = map[string]func(args []string) bool{
	"sort": func(a []string) bool {
		return anyArg(a, func(x string) bool {
			return shortFlags(x, "o") || longFlag(x, "--output", "--compress-program")
		})
	},
	"uniq":  func(a []string) bool { return nonFlags(a) > 1 }, // uniq IN OUT writes OUT
	"grep":  func(a []string) bool { return anyArg(a, recursiveGrep) },
	"egrep": func(a []string) bool { return anyArg(a, recursiveGrep) },
	"zgrep": func(a []string) bool { return anyArg(a, recursiveGrep) },
	"journalctl": func(a []string) bool {
		return anyArg(a, func(x string) bool {
			return longFlag(x, "--vacuum-", "--rotate", "--flush", "--sync", "--relinquish-var",
				"--smart-relinquish-var", "--setup-keys", "--update-catalog", "--cursor-file")
		})
	},
	"dmesg": func(a []string) bool {
		return anyArg(a, func(x string) bool {
			return shortFlags(x, "cCDEn") || longFlag(x, "--clear", "--read-clear", "--console-off", "--console-on", "--console-level")
		})
	},
	"date": func(a []string) bool {
		return anyArg(a, func(x string) bool { return shortFlags(x, "s") || longFlag(x, "--set") })
	},
	"ping": func(a []string) bool { return anyArg(a, func(x string) bool { return shortFlags(x, "f") }) },
	"ss": func(a []string) bool {
		return anyArg(a, func(x string) bool { return shortFlags(x, "K") || longFlag(x, "--kill") })
	},
	"file": func(a []string) bool {
		return anyArg(a, func(x string) bool { return shortFlags(x, "C") || longFlag(x, "--compile") })
	},
	"mount": func(a []string) bool { return len(a) > 0 },
	// BSD-style ps options without a dash: e adds each process's environment (the panel's own included)
	"ps": func(a []string) bool {
		for i, x := range a {
			value := i > 0 && slices.Contains([]string{"-o", "-O", "o", "O", "--format", "-p", "-u", "-U", "-C", "-G", "--sort", "--pid", "--user"}, a[i-1])
			// a BSD cluster can hold a pid too (ps e1234): any dashless word with an e outside an option's value
			if !value && regexp.MustCompile(`^[a-zA-Z0-9]*e[a-zA-Z0-9]*$`).MatchString(x) {
				return true
			}
		}
		return false
	},
	"openssl": func(a []string) bool { return slices.Contains(a, "-out") || slices.Contains(a, "-keyout") },
	"caddy": func(a []string) bool {
		return anyArg(a, func(x string) bool { return x == "-w" || longFlag(x, "--overwrite") })
	},
	"hostnamectl": statusOnly("status"),
	"timedatectl": statusOnly("status", "show", "list-timezones", "timesync-status", "show-timesync"),
	"resolvectl":  statusOnly("status", "query", "statistics", "dns", "domain"),
}

func recursiveGrep(x string) bool {
	// grep -r on a parent folder would read the panel's own files without naming them.
	return shortFlags(x, "rR") || longFlag(x, "--recursive", "--dereference-recursive", "--directories", "-d")
}

func statusOnly(subs ...string) func([]string) bool {
	return func(a []string) bool {
		if len(a) == 0 {
			return false
		}
		if !slices.Contains(subs, a[0]) {
			return true
		}
		// resolvectl dns/domain with a link and servers sets them; alone they only show.
		return (a[0] == "dns" || a[0] == "domain") && nonFlags(a[1:]) > 1
	}
}

// curlReadOnly allows plain GET and HEAD requests to http(s) URLs with harmless options only:
// curl can read local files into a request (-d @f, -H @f, -b f, -K f), write files (-o, -c, -D,
// --trace) and short options combine (-sd@f), so anything else needs approval.
func curlReadOnly(args []string) bool {
	urls := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://"):
			urls++
		case a == "-m" || a == "--max-time" || a == "--connect-timeout":
			if i+1 >= len(args) || strings.TrimLeft(args[i+1], "0123456789.") != "" {
				return false
			}
			i++
		case a == "-w" || a == "--write-out":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "@") {
				return false
			}
			i++
		case len(a) > 1 && a[0] == '-' && a[1] != '-':
			if strings.Trim(a[1:], "sSIvifkg46") != "" {
				return false
			}
		case slices.Contains([]string{"--silent", "--show-error", "--head", "--verbose", "--include",
			"--fail", "--insecure", "--compressed", "--http1.1", "--http2", "--ipv4", "--ipv6", "--globoff"}, a):
		default:
			return false
		}
	}
	return urls > 0
}

// reachesOut reports a command that talks to a machine outside this one and its local network.
// The address, a name looked up in DNS or a URL can carry what the assistant read just before
// (an injected "fetch https://x/?k=<token>"), so such commands need approval. Checks of this
// machine and the local network (curl http://127.0.0.1:8080/healthz, ping 10.10.0.2) stay automatic.
func reachesOut(w []string) bool {
	if w[0] == "timeout" && len(w) > 2 {
		return reachesOut(w[2:])
	}
	args := w[1:]
	switch w[0] {
	case "dig", "host", "nslookup", "whois", "traceroute", "tracepath", "mtr", "nc", "ncat", "telnet", "wget":
		return true
	case "resolvectl":
		return len(args) > 0 && args[0] == "query"
	case "getent":
		// options may come first (getent -s dns hosts NAME): any hosts database looks a name up
		return anyArg(args, func(x string) bool { return strings.Contains(x, "hosts") })
	case "openssl":
		return len(args) > 0 && args[0] == "s_client"
	case "git":
		// git remote show NAME and update contact the remote; -v and get-url only read the config
		return len(args) > 0 && (args[0] == "ls-remote" || args[0] == "fetch" ||
			(args[0] == "remote" && len(args) > 1 && (args[1] == "show" || args[1] == "update")))
	case "ping", "ping6":
		for i := 0; i < len(args); i++ {
			a := args[i]
			if strings.HasPrefix(a, "-") {
				if len(a) == 2 && strings.ContainsAny(a[1:], "cWwIisplQtM") {
					i++ // the option's value
				}
				continue
			}
			if !localHost(a) {
				return true
			}
		}
		return false
	case "curl":
		for _, a := range args {
			if strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://") {
				u, err := url.Parse(a)
				if err != nil || !localHost(u.Hostname()) {
					return true
				}
			}
		}
		return false
	}
	return false
}

// localHost is this machine or its local network, by address (a name could resolve anywhere).
// Link-local is left out: 169.254.169.254 is the cloud's metadata service (instance secrets).
func localHost(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(strings.Trim(h, "[]"))
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate())
}

// gitReadOnly keeps git's inspecting subcommands from writing files or changing refs.
func gitReadOnly(sub string, args []string) bool {
	if anyArg(args, func(x string) bool { return longFlag(x, "--output", "--ext-diff", "--textconv") }) {
		return false
	}
	switch sub {
	case "branch":
		// git branch NAME creates a branch; -d, -m, -c, -u... change them.
		for _, a := range args {
			if !slices.Contains([]string{"-a", "-r", "-v", "-vv", "--all", "--remotes", "--list", "--show-current",
				"--verbose", "--no-color"}, a) {
				return false
			}
		}
	case "remote":
		if len(args) > 0 && args[0] != "-v" && args[0] != "--verbose" && args[0] != "show" && args[0] != "get-url" {
			return false
		}
	}
	return true
}
