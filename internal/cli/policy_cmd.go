package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/BTF-Kabir-2020/pomra/internal/history"
	"github.com/BTF-Kabir-2020/pomra/internal/netpolicy"
	"github.com/BTF-Kabir-2020/pomra/internal/validate"
)

func cmdPolicy(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: pomra policy list|show|allow|deny|ignore|unlock|remove|set-scheme|check …")
		return 1
	}
	f := parseFlags(args[1:])
	path := defaultStr(f["policy-file"], netpolicy.DefaultPath())
	p, err := netpolicy.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	switch args[0] {
	case "list", "show":
		b, _ := json.MarshalIndent(p, "", "  ")
		fmt.Println(string(b))
		fmt.Fprintln(os.Stderr, "file:", path)
		return 0
	case "allow", "whitelist":
		return policyMutate(path, p, "allow", args[1:], f)
	case "deny", "ban", "block", "blacklist":
		return policyMutate(path, p, "deny", args[1:], f)
	case "ignore":
		return policyMutate(path, p, "ignore", args[1:], f)
	case "unlock", "unban":
		host := firstPositional(args[1:])
		if host == "" {
			host = f["host"]
		}
		if host == "" {
			fmt.Fprintln(os.Stderr, "policy unlock requires HOST")
			return 1
		}
		p.Unlock(host)
		if err := netpolicy.Save(path, p); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("unlocked", host)
		return 0
	case "remove", "rm":
		pos := positionals(args[1:])
		list, host := "", ""
		if len(pos) >= 2 {
			list, host = pos[0], pos[1]
		} else if len(pos) == 1 {
			list = pos[0]
			host = f["host"]
		}
		if list == "" || host == "" {
			fmt.Fprintln(os.Stderr, "usage: pomra policy remove allow|deny|ignore HOST")
			return 1
		}
		if err := p.Remove(list, host); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := netpolicy.Save(path, p); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("removed", host, "from", list)
		return 0
	case "set-scheme":
		sch := firstPositional(args[1:])
		if sch == "" {
			sch = f["url-scheme"]
		}
		m, err := validate.ParseSchemeMode(sch)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		p.Scheme = m
		if err := netpolicy.Save(path, p); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("url_scheme", m)
		return 0
	case "check":
		u := firstPositional(args[1:])
		if u == "" {
			u = f["url"]
		}
		if u == "" {
			fmt.Fprintln(os.Stderr, "policy check requires URL")
			return 1
		}
		if err := validate.HTTPURL(u, p.URLPolicy()); err != nil {
			fmt.Printf("DENY validate: %v\n", err)
			return 2
		}
		d, reason := p.Evaluate(u)
		fmt.Printf("%s %s\n", d, reason)
		if d == netpolicy.Deny {
			return 2
		}
		if d == netpolicy.Ignore {
			return 3
		}
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown policy subcommand %q\n", args[0])
		return 1
	}
}

func policyMutate(path string, p netpolicy.Policy, kind string, args []string, f map[string]string) int {
	pos := positionals(args)
	op := "add"
	host := ""
	if len(pos) >= 1 {
		switch pos[0] {
		case "add", "remove", "rm":
			op = pos[0]
			if len(pos) >= 2 {
				host = pos[1]
			}
		default:
			host = pos[0]
		}
	}
	if host == "" {
		host = f["host"]
	}
	if host == "" {
		fmt.Fprintf(os.Stderr, "policy %s add requires HOST\n", kind)
		return 1
	}
	switch op {
	case "add":
		switch kind {
		case "allow":
			p.AllowAdd(host)
		case "deny":
			p.DenyAdd(host)
		case "ignore":
			p.IgnoreAdd(host)
		}
	case "remove", "rm":
		_ = p.Remove(kind, host)
	default:
		fmt.Fprintf(os.Stderr, "usage: pomra policy %s add HOST\n", kind)
		return 1
	}
	if err := netpolicy.Save(path, p); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(kind, op, host)
	return 0
}

func cmdHistory(args []string) int {
	sub := ""
	rest := args
	if len(args) > 0 && !isFlagTok(args[0]) {
		sub = args[0]
		rest = args[1:]
	}
	f := parseFlags(rest)
	path := f["history-file"]
	if path == "" || path == "true" {
		path = history.DefaultPath()
	}
	if sub == "clear" {
		if err := history.Clear(path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("cleared", path)
		return 0
	}
	limit := 50
	if v := f["limit"]; v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	recs, err := history.List(path, limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if len(recs) == 0 {
		fmt.Println("[]")
		fmt.Fprintln(os.Stderr, "history empty — enable with --history-file or POMRA_HISTORY_FILE")
		return 0
	}
	b, _ := json.MarshalIndent(recs, "", "  ")
	fmt.Println(string(b))
	return 0
}

func positionals(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "" {
			continue
		}
		if isFlagTok(a) {
			// skip flag value if present
			if i+1 < len(args) && !isFlagTok(args[i+1]) {
				i++
			}
			continue
		}
		out = append(out, a)
	}
	return out
}

func firstPositional(args []string) string {
	pos := positionals(args)
	if len(pos) == 0 {
		return ""
	}
	return pos[0]
}

func isFlagTok(a string) bool {
	return len(a) > 1 && a[0] == '-'
}

// buildLivePolicy loads optional policy file + CLI overlays for a scan.
func buildLivePolicy(f map[string]string) (netpolicy.Policy, error) {
	path := f["policy-file"]
	p, err := netpolicy.Load(path) // empty path → DefaultPath(); missing → Default()
	if err != nil {
		return p, err
	}
	allow := netpolicy.SplitCSV(f["allow-host"])
	deny := netpolicy.SplitCSV(f["deny-host"])
	ignore := netpolicy.SplitCSV(f["ignore-host"])
	p, err = p.MergeFlags(allow, deny, ignore, f["url-scheme"], f["allow-private"] == "true")
	if err != nil {
		return p, err
	}
	if f["tls-insecure"] == "true" {
		p.TLSInsecure = true
	}
	if ca := f["tls-ca"]; ca != "" && ca != "true" {
		p.TLSCAFile = ca
	}
	if f["allow-loopback"] == "false" {
		p.AllowLoopback = false
	}
	return p, nil
}

func checkTargetURL(raw string, p netpolicy.Policy) (netpolicy.Decision, error) {
	if err := validate.HTTPURL(raw, p.URLPolicy()); err != nil {
		return netpolicy.Deny, err
	}
	d, reason := p.Evaluate(raw)
	if d != netpolicy.Allow {
		return d, fmt.Errorf("%s: %s", d, reason)
	}
	return netpolicy.Allow, nil
}

func resolveHistoryPath(f map[string]string) string {
	if v, ok := f["history-file"]; ok {
		if v == "" || v == "true" {
			return history.DefaultPath()
		}
		return v
	}
	return os.Getenv("POMRA_HISTORY_FILE")
}

func recordHistory(f map[string]string, command, scenario, overall string, exit int, webhook, witness, note string) {
	path := resolveHistoryPath(f)
	if path == "" {
		return
	}
	_ = history.Append(path, history.Record{
		Command:  command,
		Scenario: scenario,
		Overall:  overall,
		ExitCode: exit,
		Webhook:  webhook,
		Witness:  witness,
		Note:     note,
	})
}
