package emit

import (
	"go/types"
	"strings"
)

// advice says why page code can't use something from Go's library, or what it uses in its
// place. It is the end of a message.
func advice(o types.Object) string {
	if o.Pkg() == nil {
		return ""
	}
	const (
		noFiles = ": a page has no files. Browser.Fetch gets one from the server, and go:embed puts one into the page"
		noInput = ": a page has no standard input. What a visitor types comes with an Event"
	)
	switch name := o.Name(); o.Pkg().Path() {
	case "fmt":
		if strings.HasPrefix(name, "Scan") {
			return noInput
		}
		return ": packages strconv and strings take texts apart"
	case "log/slog":
		return ": the browser's console names the place of each line"
	case "time":
		if name == "LoadLocation" {
			return " with a name that isn't constant: what Go knows about a time zone becomes part of the page"
		}
		return ": use Browser.After"
	case "net/http":
		return ": use Browser.Fetch or Browser.Put"
	case "net", "crypto/tls", "net/rpc", "net/smtp":
		return ": a page has no connections of its own. Browser.Fetch and Browser.Put ask the server"
	case "os":
		switch name {
		case "Stdin":
			return noInput
		case "Hostname", "Executable", "UserHomeDir", "UserCacheDir", "UserConfigDir", "TempDir", "Getwd", "Chdir", "Getpagesize",
			"Getpid", "Getppid", "Getuid", "Geteuid", "Getgid", "Getegid", "Getgroups", "FindProcess", "StartProcess",
			"Process", "ProcAttr", "ProcessState", "Signal", "Interrupt", "Kill", "ErrProcessDone", "ErrNoHandle":
			return ": a page has no way to ask the visitor's computer for this"
		}
		return noFiles
	case "path/filepath", "io/ioutil":
		return noFiles
	}
	return ""
}
