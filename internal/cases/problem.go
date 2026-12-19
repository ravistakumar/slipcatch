package cases

import "strconv"

// Problem codes. They are stable: scripts and tests may rely on them.
const (
	CodeSyntax     = "E-CASE-SYNTAX"      // a line that is not a header, key or comment
	CodeID         = "E-CASE-ID"          // a case ID that breaks the ID rule
	CodeDupID      = "E-CASE-DUP-ID"      // a case ID used twice
	CodeKey        = "E-CASE-KEY"         // an unknown key
	CodeOrphan     = "E-CASE-ORPHAN"      // a key before the first case
	CodeDupKey     = "E-CASE-DUP-KEY"     // a single-valued key written twice
	CodeMissing    = "E-CASE-MISSING"     // a required key left out
	CodeEmpty      = "E-CASE-EMPTY"       // an empty value
	CodeSpace      = "E-CASE-SPACE"       // white space at the end of a value
	CodeCRLF       = "E-CASE-CRLF"        // a carriage return in the file
	CodeUTF8       = "E-CASE-UTF8"        // bytes that are not UTF-8
	CodeTool       = "E-CASE-TOOL"        // a tool name that is not one lowercase word
	CodeArgv       = "E-CASE-ARGV"        // argv that is not a JSON list of strings
	CodeProgram    = "E-CASE-PROGRAM"     // argv[0] or a needs value that is not a bare program name
	CodeNeverRun   = "E-CASE-NEVER-RUN"   // a program or argv token on the never-run list
	CodeProtected  = "E-CASE-PROTECTED"   // a key that points a slip at a protected token
	CodeFiles      = "E-CASE-FILES"       // a files folder that is missing or outside cases/files/
	CodeSlipFile   = "E-CASE-SLIP-FILE"   // a slip-file that is missing or outside work/
	CodeExpect     = "E-CASE-EXPECT"      // an expect value that is not an exit status
	CodeStderr     = "E-CASE-STDERR"      // a control-stderr value other than empty or any
	CodeSubcommand = "E-CASE-SUBCOMMAND"  // a subcommand index that does not name a word in argv
	CodeTakesValue = "E-CASE-TAKES-VALUE" // a takes-value entry that is not an option in argv
	CodeKind       = "E-CASE-KIND"        // an unknown slip kind, or one that cannot apply
	CodeOS         = "E-CASE-OS"          // a bad os value
	CodeCare       = "E-CASE-CARE"        // a bad care value
	CodeVersion    = "E-CASE-VERSION"     // a version command that is not a JSON list for a declared program
	CodeEnv        = "E-CASE-ENV"         // an env line that is not NAME=VALUE, sets a name twice, or loosens a built-in
	CodeEnvValue   = "E-CASE-ENV-VALUE"   // an env value with $ other than $ROOT, a home or temp path, or a leading ~
)

// A Problem is one thing wrong with a case file. Msg starts with what to write instead.
type Problem struct {
	Code string `json:"code"`
	File string `json:"file"`
	Line int    `json:"line"`
	ID   string `json:"id,omitempty"` // empty when the problem is outside any case
	Msg  string `json:"message"`
}

// Error returns the problem as one line: file, line, case, then what to do, then the code.
func (p Problem) Error() string {
	where := p.File + ":" + strconv.Itoa(p.Line) + ": "
	if p.ID != "" {
		where += "case " + p.ID + ": "
	} else {
		where += "outside any case: "
	}
	return where + p.Msg + " [" + p.Code + "]"
}

// Codes returns the codes of problems, in order, for tests and summaries.
func Codes(problems []Problem) []string {
	out := make([]string, len(problems))
	for i, p := range problems {
		out[i] = p.Code
	}
	return out
}
