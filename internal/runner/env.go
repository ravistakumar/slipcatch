package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/cases"
)

// SystemPath is put on the child's PATH after the folders of the case's programs.
var SystemPath = []string{"/usr/bin", "/bin"}

// Env returns the whole environment of a run whose root folder is rootDir and whose programs live
// in the folders dirs (SPEC section 6), then the case's own env lines with $ROOT replaced by
// rootDir. Nothing is inherited from this process. Env drops any case line that lint would refuse
// (cases.EnvLineProblem), so a case can never loosen the built-ins or point at a network host.
func Env(rootDir string, dirs []string, extra ...string) []string {
	env := []string{
		"PATH=" + strings.Join(childPath(dirs), ":"),
		"HOME=" + filepath.Join(rootDir, "home"),
		"TMPDIR=" + filepath.Join(rootDir, "tmp"),
		"LC_ALL=C",
		"LANG=C",
		"TERM=dumb",
		"NO_COLOR=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		// git looks for a repository from work/ up to the root, never above it (SPEC A13).
		// git resolves the .. (and links) itself, and the record keeps $ROOT/.. .
		"GIT_CEILING_DIRECTORIES=" + rootDir + "/..",
		// git reads a bare repository only when it is named (SPEC A18).
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=safe.bareRepository", "GIT_CONFIG_VALUE_0=explicit",
		"GOTOOLCHAIN=local",
		"GOPROXY=off",
		"CARGO_NET_OFFLINE=true",
		"npm_config_offline=true",
		"PIP_NO_INDEX=1",
		// Telemetry and update checks off: tools that phone home must not do it from a run.
		"DO_NOT_TRACK=1",
		"GH_TELEMETRY=false",
		"GH_NO_UPDATE_NOTIFIER=1",
		"NO_UPDATE_NOTIFIER=1",
		"npm_config_update_notifier=false",
		"npm_config_fund=false",
		"npm_config_audit=false",
		"NEXT_TELEMETRY_DISABLED=1",
		"DOTNET_CLI_TELEMETRY_OPTOUT=1",
		"HOMEBREW_NO_ANALYTICS=1",
	}
	for _, e := range extra {
		// The same rules as lint, on the line as written: a line that skipped lint and would
		// loosen a built-in, turn telemetry back on or reach a network host is dropped.
		if msg, _ := cases.EnvLineProblem(e); msg == "" {
			env = append(env, strings.ReplaceAll(e, "$ROOT", rootDir))
		}
	}
	// The wrapper shell never sees the variables that change how a shell starts (SPEC A11).
	return slices.DeleteFunc(env, func(e string) bool {
		name, _, _ := strings.Cut(e, "=")
		return slices.Contains(ShellStartVars, strings.ToUpper(name))
	})
}

// ShellStartVars are variables a shell reads as it starts, which could make the wrapper run
// commands or skip the program. The runner never passes them.
var ShellStartVars = []string{"SHELLOPTS", "BASHOPTS", "ENV", "BASH_ENV", "CDPATH", "IFS", "PS4"}

// childPath returns dirs and then SystemPath, each folder once, in that order.
func childPath(dirs []string) []string {
	var out []string
	for _, d := range append(slices.Clone(dirs), SystemPath...) {
		if !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}

// EnvHash returns "sha256:" and the hex SHA-256 of env, one variable per line in order.
func EnvHash(env []string) string {
	h := sha256.Sum256([]byte(strings.Join(env, "\n") + "\n"))
	return "sha256:" + hex.EncodeToString(h[:])
}
