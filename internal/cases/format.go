package cases

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Format writes c back as one case block in the case-file format, keys in the order SPEC section 3
// documents them. Keys left at their defaults are left out. Parse(Format(c)) gives c back (its
// File and Line aside), so a results folder can carry the exact case it ran and score can check
// it again with every lint rule before a rerun.
func Format(c *Case) string {
	var b strings.Builder
	line := func(key, value string) {
		b.WriteString(key + ": " + value + "\n")
	}
	list := func(l []string) string {
		items := make([]string, len(l))
		for i, s := range l {
			q, err := json.Marshal(s)
			if err != nil {
				panic(err) // a string always marshals
			}
			items[i] = string(q)
		}
		return "[" + strings.Join(items, ", ") + "]"
	}
	b.WriteString("== " + c.ID + "\n")
	line("tool", c.Tool)
	line("argv", list(c.Argv))
	if c.Files != "" {
		line("files", c.Files)
	}
	if c.SlipFile != "" {
		line("slip-file", c.SlipFile)
	}
	if c.Expect != 0 {
		line("expect", strconv.Itoa(c.Expect))
	}
	if c.ControlStderr != "" && c.ControlStderr != "empty" {
		line("control-stderr", c.ControlStderr)
	}
	if c.Subcommand != 0 {
		line("subcommand", strconv.Itoa(c.Subcommand))
	}
	if len(c.TakesValue) > 0 {
		line("takes-value", strings.Join(c.TakesValue, " "))
	}
	if len(c.Protect) > 0 {
		line("protect", strings.Join(c.Protect, " "))
	}
	if c.Slips != nil {
		line("slips", strings.Join(c.Slips, " "))
	}
	if len(c.MayTry) > 0 {
		line("may-try", strings.Join(c.MayTry, " "))
	}
	if len(c.Needs) > 0 {
		line("needs", strings.Join(c.Needs, " "))
	}
	if c.OS != "" && c.OS != "any" {
		line("os", c.OS)
	}
	if c.Care {
		line("care", "yes")
	}
	line("version", list(c.Version))
	for _, e := range c.Env {
		line("env", e)
	}
	return b.String()
}
