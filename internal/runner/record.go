package runner

import (
	"encoding/base64"
	"encoding/json"
	"unicode/utf8"

	"github.com/ravistakumar/slipcatch/internal/slip"
)

// Run statuses.
const (
	StatusRan          = "ran"            // the program ran; the captures are in the record
	StatusCouldNotTell = "could-not-tell" // nothing ran, or the slip has no score (see Reason)
)

// Roles of a record.
const (
	RoleControl = "control" // the case unchanged
	RoleSlip    = "slip"    // the case with one slip
)

// Reasons a record could not tell. They are stable: scripts and tests may rely on them.
const (
	ReasonCare     = "E-RUN-CARE"      // care: yes without --allow-care
	ReasonNetns    = "E-RUN-NETNS"     // care: yes on Linux where the kernel refused a network namespace
	ReasonNotFound = "E-RUN-NOT-FOUND" // argv[0] or a needs program is not on PATH
	ReasonNeverRun = "E-RUN-NEVER-RUN" // the argv to run is on the never-run list
	ReasonProtect  = "E-RUN-PROTECTED" // the slip would remove, edit or move a protected token
	ReasonControl  = "E-RUN-CONTROL"   // the control run did not give what the case expects
	ReasonSetup    = "E-RUN-SETUP"     // the root, a fixture, the program or the run's limits could not be set up
	ReasonLimit    = "E-RUN-LIMIT"     // the run's root folder grew past WorkLimit
)

// A Record is one line of runs.jsonl: one control run or one slip, with both captures.
type Record struct {
	Lab         string `json:"lab"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Date        string `json:"date"` // UTC day the run started, YYYY-MM-DD; the same in every record of a run
	Case        string `json:"case"`
	CaseFile    string `json:"case_file"`
	Tool        string `json:"tool"`
	Role        string `json:"role"`
	Seed        uint64 `json:"seed"`
	Max         int    `json:"max"`
	Fingerprint string `json:"fingerprint"`

	Slip   *slip.Slip `json:"slip,omitempty"`
	Status string     `json:"status"`
	Reason string     `json:"reason,omitempty"`
	Detail string     `json:"detail,omitempty"`

	Argv          []string `json:"argv"`
	Expect        int      `json:"expect"`
	ControlStderr string   `json:"control_stderr"`
	FileSHA256    string   `json:"file_sha256,omitempty"` // the case's slip-file, before the slip

	Env           []string `json:"env,omitempty"` // the child's whole environment, root as $ROOT
	EnvHash       string   `json:"env_hash,omitempty"`
	Sandbox       string   `json:"sandbox,omitempty"` // "netns" or "none"
	ToolPath      string   `json:"tool_path,omitempty"`
	ToolSHA256    string   `json:"tool_sha256,omitempty"`
	VersionOutput Text     `json:"version_output,omitempty"`
	VersionExit   *int     `json:"version_exit,omitempty"`

	Separate *Separate `json:"separate,omitempty"` // stdout and stderr on their own pipes
	Agent    *Agent    `json:"agent,omitempty"`    // both on one pipe: the agent view

	Nondeterministic bool `json:"nondeterministic,omitempty"`
	Head             Text `json:"head,omitempty"`

	// For control records: whether the control gave what the case expects, and if not, why.
	ControlOK      *bool  `json:"control_ok,omitempty"`
	ControlProblem string `json:"control_problem,omitempty"`

	// For control records that ran: the case as written (one case-file block) and its fixture, so
	// that score can check the case again and rerun a fix without the case files.
	CaseText string        `json:"case_text,omitempty"`
	Fixture  []FixtureFile `json:"fixture,omitempty"`
}

// A FixtureFile is one plain file of a case's fixture folder.
type FixtureFile struct {
	Path string `json:"path"` // slash path inside the fixture folder
	Mode uint32 `json:"mode"` // permission bits
	Data Text   `json:"data"`
}

// Separate is the run with stdout and stderr on separate pipes.
type Separate struct {
	Exit        int    `json:"exit"` // -1 when killed by a signal
	Signal      string `json:"signal,omitempty"`
	TimedOut    bool   `json:"timed_out"`
	Stdout      Text   `json:"stdout"`
	Stderr      Text   `json:"stderr"`
	StdoutCut   bool   `json:"stdout_cut"`
	StderrCut   bool   `json:"stderr_cut"`
	StdoutBytes int    `json:"stdout_bytes"` // before the cut
	StderrBytes int    `json:"stderr_bytes"`
	DurationMS  int64  `json:"duration_ms"`
}

// Agent is the run with stdout and stderr on one pipe, as a harness that merges them shows it.
type Agent struct {
	Exit       int    `json:"exit"`
	Signal     string `json:"signal,omitempty"`
	TimedOut   bool   `json:"timed_out"`
	View       Text   `json:"view"`
	Cut        bool   `json:"cut"`
	Bytes      int    `json:"bytes"`
	DurationMS int64  `json:"duration_ms"`
}

// Text is captured bytes. It is written to JSON as a string when it is valid UTF-8, else as
// {"base64": "..."}, so that the stored runs keep every byte for rescoring.
type Text []byte

// MarshalJSON writes t as a string or as {"base64": ...}.
func (t Text) MarshalJSON() ([]byte, error) {
	if utf8.Valid(t) {
		return json.Marshal(string(t))
	}
	return json.Marshal(struct {
		Base64 string `json:"base64"`
	}{base64.StdEncoding.EncodeToString(t)})
}

// UnmarshalJSON reads either form MarshalJSON writes.
func (t *Text) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*t = Text(s)
		return nil
	}
	var v struct {
		Base64 string `json:"base64"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(v.Base64)
	if err != nil {
		return err
	}
	*t = raw
	return nil
}
