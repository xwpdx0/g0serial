// banner y colores
package ui

import (
	"fmt"
	"io"
	"os"
)

// el arte
const banner = `  ___   ___   ___  ____  ____  ____    __    __   
 / __) / _ \ / __)( ___)(  _ \(_  _)  /__\  (  )  
( (_-.( (_) )\__ \ )__)  )   / _)(_  /(__)\  )(__ 
 \___/ \___/ (___/(____)(_)\_)(____)(__)(__)(____)`

// colores
const (
	reset  = "\x1b[0m"
	cyan   = "\x1b[1;36m"
	green  = "\x1b[1;32m"
	yellow = "\x1b[1;33m"
	red    = "\x1b[1;31m"
	dim    = "\x1b[2m"
)

// si es terminal
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// banner a stderr
func PrintBanner(w io.Writer, color bool) {
	if color {
		fmt.Fprintf(w, "%s%s%s\n", cyan, banner, reset)
		fmt.Fprintf(w, "%s             G0Serial%s  %s::%s  %sby xwpd%s\n", green, reset, dim, reset, yellow, reset)
		fmt.Fprintf(w, "%s%s%s\n\n", dim, "  native .NET deserialization payload forge", reset)
		return
	}
	fmt.Fprintln(w, banner)
	fmt.Fprintln(w, "             G0Serial  ::  by xwpd")
	fmt.Fprintln(w, "  native .NET deserialization payload forge")
	fmt.Fprintln(w)
}

// color
func Color(s, name string, enabled bool) string {
	if !enabled {
		return s
	}
	var code string
	switch name {
	case "cyan":
		code = cyan
	case "green":
		code = green
	case "yellow":
		code = yellow
	case "red":
		code = red
	case "dim":
		code = dim
	default:
		return s
	}
	return code + s + reset
}
