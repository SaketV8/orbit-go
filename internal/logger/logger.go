package logger

import (
	stdlog "log"
	"os"
)

const (
	Reset  = "\033[0m"
	Gray   = "\033[90m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
)

func NewLog(prefix string) *stdlog.Logger {
	// if prefix == "" {
	// 	prefix = "[Orbit Go]"
	// }
	// var log = stdlog.New(os.Stdout, "[Orbit Go] ", stdlog.LstdFlags|stdlog.Lshortfile)

	// var log = stdlog.New(os.Stdout, prefix+" ", stdlog.LstdFlags|stdlog.Lshortfile)
	// return log
	//

	// return stdlog.New(os.Stdout, Cyan+prefix+" "+Reset, stdlog.LstdFlags|stdlog.Lshortfile)

	if prefix == "" {
		return stdlog.New(os.Stdout, "", stdlog.LstdFlags|stdlog.Lshortfile)
	}

	return stdlog.New(os.Stdout, Green+prefix+" "+Reset, stdlog.LstdFlags|stdlog.Lshortfile)
}
