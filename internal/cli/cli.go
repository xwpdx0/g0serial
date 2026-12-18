// cli
package cli

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"g0serial/internal/formatter"
	"g0serial/internal/gadget"
	"g0serial/internal/plugin"
	"g0serial/internal/spec"
	"g0serial/internal/ui"
)

// color
var useColor bool

// opciones
type Config struct {
	Gadget           string
	Formatter        string
	Command          string
	Output           string
	OutputPath       string
	RawCmd           bool
	Stdin            bool
	Test             bool
	Minify           bool
	UseSimpleType    bool
	Help             bool
	FullHelp         bool
	Plugin           string
	SearchFormatter  string
	RunAllFormatters bool
	Variant          int
	PluginArgs       []string
	NoBanner         bool
	NoColor          bool
}

// separar plugin
func splitPluginArgs(args []string) (global []string, name string, pluginArgs []string) {
	global = []string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-p" || a == "--plugin" {
			if i+1 < len(args) {
				name = args[i+1]
				pluginArgs = append([]string{}, args[i+2:]...)
			}
			return global, name, pluginArgs
		}
		if strings.HasPrefix(a, "--plugin=") {
			name = strings.TrimPrefix(a, "--plugin=")
			pluginArgs = append([]string{}, args[i+1:]...)
			return global, name, pluginArgs
		}
		global = append(global, a)
	}
	return global, "", nil
}

// parsear
func Parse(args []string) (*Config, error) {
	fs := flag.NewFlagSet("g0serial", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	c := &Config{}
	globalArgs, pluginName, pluginArgs := splitPluginArgs(args)
	c.Plugin = pluginName
	c.PluginArgs = pluginArgs
	args = globalArgs
	var gShort, fShort, oShort, cShort, pShort, outPathLong string
	var rawCmd, stdin, test, minify, ust, help, fullHelp bool
	var minifyLong, ustLong, rawCmdLong, stdinLong, testLong, helpLong bool

	fs.StringVar(&gShort, "g", "", "gadget chain")
	fs.StringVar(&fShort, "f", "", "formatter")
	fs.StringVar(&oShort, "o", "raw", "output format: raw|base64|hex")
	fs.StringVar(&cShort, "c", "", "command to execute")
	fs.StringVar(&pShort, "p", "", "plugin (not implemented yet)")
	fs.StringVar(&outPathLong, "outputpath", "", "write payload to file")
	fs.BoolVar(&rawCmd, "rawcmd", false, "do not split the command")
	fs.BoolVar(&stdin, "s", false, "read command from stdin")
	fs.BoolVar(&test, "t", false, "test mode (no-op in the native build)")
	fs.BoolVar(&minify, "minify", false, "minify the payload")
	fs.BoolVar(&ust, "ust", false, "use simple type names")

	fs.StringVar(&c.Gadget, "gadget", "", "gadget chain")
	fs.StringVar(&c.Formatter, "formatter", "", "formatter")
	fs.StringVar(&c.Output, "output", "raw", "output format")
	fs.StringVar(&c.Command, "command", "", "command to execute")
	fs.IntVar(&c.Variant, "var", 1, "gadget variant")
	fs.IntVar(&c.Variant, "variant", 1, "gadget variant")
	fs.StringVar(&c.SearchFormatter, "sf", "", "search gadgets by formatter")
	fs.StringVar(&c.SearchFormatter, "searchformatter", "", "search gadgets by formatter")
	fs.BoolVar(&c.RunAllFormatters, "raf", false, "run every gadget for the given formatter")
	fs.BoolVar(&c.RunAllFormatters, "runallformatters", false, "run every gadget for the given formatter")
	fs.BoolVar(&c.NoBanner, "no-banner", false, "do not print the banner")
	fs.BoolVar(&c.NoBanner, "q", false, "do not print the banner")
	fs.BoolVar(&c.NoColor, "no-color", false, "disable ANSI colors")
	fs.StringVar(&c.OutputPath, "output-path", "", "write payload to file")
	fs.BoolVar(&rawCmdLong, "rawcmd-long", false, "")
	fs.BoolVar(&stdinLong, "stdin", false, "read command from stdin")
	fs.BoolVar(&testLong, "test", false, "test mode")
	fs.BoolVar(&minifyLong, "min", false, "")
	fs.BoolVar(&ustLong, "usesimpletype", false, "")
	fs.BoolVar(&help, "h", false, "help")
	fs.BoolVar(&fullHelp, "fullhelp", false, "full help")

	// alias
	fs.BoolVar(&helpLong, "help", false, "help")
	fs.BoolVar(&minifyLong, "minify-long", false, "")
	fs.BoolVar(&rawCmdLong, "raw", false, "")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	if c.Gadget == "" {
		c.Gadget = gShort
	}
	if c.Formatter == "" {
		c.Formatter = fShort
	}
	if c.Command == "" {
		c.Command = cShort
	}
	if c.Plugin == "" {
		c.Plugin = pShort
	}
	if c.Output == "raw" && oShort != "raw" {
		c.Output = oShort
	}
	if c.OutputPath == "" {
		c.OutputPath = outPathLong
	}
	c.RawCmd = rawCmd || rawCmdLong
	c.Stdin = stdin || stdinLong
	c.Test = test || testLong
	c.Minify = minify || minifyLong
	c.UseSimpleType = ust || ustLong
	c.Help = help || helpLong
	c.FullHelp = fullHelp

	// minusculas
	c.Output = strings.ToLower(strings.TrimSpace(c.Output))
	if c.Output != "raw" && c.Output != "base64" && c.Output != "hex" {
		return nil, fmt.Errorf("unknown output format %q (use raw, base64 or hex)", c.Output)
	}
	return c, nil
}

// run
func Run(args []string, stdout, stderr io.Writer) int {
	c, err := Parse(args)
	noBanner, noColor := false, false
	if c != nil {
		noBanner = c.NoBanner
		noColor = c.NoColor
	}
	useColor = ui.IsTerminal(os.Stderr) && !noColor
	if !noBanner {
		ui.PrintBanner(stderr, useColor)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		fmt.Fprint(stderr, usage())
		return 2
	}
	if c.Help || c.FullHelp {
		fmt.Fprint(stdout, usage())
		return 0
	}
	if c.SearchFormatter != "" {
		return searchFormatter(stdout, c.SearchFormatter)
	}
	if c.RunAllFormatters {
		return runAllFormatters(c, stdout, stderr)
	}
	if c.Plugin != "" {
		return runPlugin(c, stdout, stderr)
	}
	if c.Gadget == "" && c.Formatter == "" {
		fmt.Fprint(stdout, usage())
		return 0
	}
	if c.Gadget == "" || c.Formatter == "" {
		fmt.Fprintln(stderr, "error: both --gadget and --formatter are required")
		return 2
	}
	if c.Test {
		fmt.Fprintln(stderr, "warning: --test is a no-op in the native build (no local .NET runtime)")
	}

	g, err := gadget.MustGet(c.Gadget)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if !gadget.Supports(g, c.Formatter) {
		fmt.Fprintf(stderr, "error: gadget %q does not support formatter %q\n", g.Name(), c.Formatter)
		fmt.Fprintf(stderr, "supported: %s\n", strings.Join(g.SupportedFormatters(), ", "))
		return 2
	}
	f, err := formatter.MustGet(c.Formatter)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}

	command, ok := readCommand(c, stderr)
	if !ok {
		return 2
	}

	opts := spec.Options{Minify: c.Minify, UseSimpleType: c.UseSimpleType, Output: c.Output, Variant: c.Variant}
	node, err := g.Build(f.Name(), spec.SplitCommand(command, c.RawCmd), opts)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	payload, err := f.Serialize(node, opts)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}

	out, err := encode(payload, c.Output)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if c.OutputPath != "" {
		if err := os.WriteFile(c.OutputPath, out, 0o644); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		return 0
	}
	_, _ = stdout.Write(out)
	return 0
}

func encode(b []byte, format string) ([]byte, error) {
	switch format {
	case "raw":
		return b, nil
	case "base64":
		return []byte(base64.StdEncoding.EncodeToString(b)), nil
	case "hex":
		return []byte(hex.EncodeToString(b)), nil
	default:
		return nil, errors.New("unsupported output format")
	}
}

// filtrar globales
func filterPluginGlobals(args []string) []string {
	out := []string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "-o", "--output", "--outputpath", "--output-path", "--var", "--variant", "-s", "--stdin", "-t", "--test", "--ust", "--usesimpletype", "--raf", "--sf", "--searchformatter", "--debugmode", "--no-banner", "-q", "--no-color":
			if strings.Contains(a, "output") || a == "-o" || a == "--var" || a == "--variant" {
				if i+1 < len(args) {
					i++
				}
			}
			continue
		}
		if strings.HasPrefix(a, "--output=") || strings.HasPrefix(a, "--variant=") || strings.HasPrefix(a, "--var=") ||
			strings.HasPrefix(a, "--outputpath=") || strings.HasPrefix(a, "--sf=") {
			continue
		}
		out = append(out, a)
	}
	return out
}

func runPlugin(c *Config, stdout, stderr io.Writer) int {
	p, err := plugin.MustGet(c.Plugin)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if len(c.PluginArgs) == 1 && (c.PluginArgs[0] == "-h" || c.PluginArgs[0] == "--help") {
		fmt.Fprint(stdout, p.Help())
		return 0
	}
	opts := spec.Options{Minify: c.Minify, UseSimpleType: c.UseSimpleType, Output: outputFromPluginArgs(c.PluginArgs, c.Output), Variant: c.Variant}
	out, err := p.Build(filterPluginGlobals(c.PluginArgs), opts)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	encoded, err := encode(out, opts.Output)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	_, _ = stdout.Write(encoded)
	return 0
}

// output del plugin
func outputFromPluginArgs(args []string, fallback string) string {
	for i, a := range args {
		if (a == "-o" || a == "--output") && i+1 < len(args) {
			return strings.ToLower(args[i+1])
		}
		if strings.HasPrefix(a, "--output=") {
			return strings.ToLower(strings.TrimPrefix(a, "--output="))
		}
	}
	return fallback
}

func readCommand(c *Config, stderr io.Writer) (string, bool) {
	command := c.Command
	if c.Stdin {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(stderr, "error: reading stdin: %v\n", err)
			return "", false
		}
		command = strings.TrimRight(string(data), "\r\n")
	}
	if command == "" {
		fmt.Fprintln(stderr, "error: --command is required (or pipe one with --stdin)")
		return "", false
	}
	return command, true
}

func searchFormatter(out io.Writer, name string) int {
	f, err := formatter.MustGet(name)
	if err != nil {
		fmt.Fprintf(out, "error: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "Gadgets supporting %s:\n", f.Name())
	for _, gn := range gadget.Names() {
		g, _ := gadget.Get(gn)
		if gadget.Supports(g, f.Name()) {
			fmt.Fprintf(out, "  %-32s %s\n", g.Name(), strings.Join(g.SupportedFormatters(), ", "))
		}
	}
	return 0
}

func runAllFormatters(c *Config, stdout, stderr io.Writer) int {
	if c.Formatter == "" {
		fmt.Fprintln(stderr, "error: --runallformatters needs --formatter")
		return 2
	}
	f, err := formatter.MustGet(c.Formatter)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	command, ok := readCommand(c, stderr)
	if !ok {
		return 2
	}
	opts := spec.Options{Minify: c.Minify, UseSimpleType: c.UseSimpleType, Variant: c.Variant}
	for _, gn := range gadget.Names() {
		g, _ := gadget.Get(gn)
		if !gadget.Supports(g, f.Name()) {
			continue
		}
		node, err := g.Build(f.Name(), spec.SplitCommand(command, c.RawCmd), opts)
		if err != nil {
			fmt.Fprintf(stderr, "warning: %s: %v\n", g.Name(), err)
			continue
		}
		payload, err := f.Serialize(node, opts)
		if err != nil {
			fmt.Fprintf(stderr, "warning: %s: %v\n", g.Name(), err)
			continue
		}
		fmt.Fprintf(stdout, "=== %s (%d bytes) ===\n", g.Name(), len(payload))
		_, _ = stdout.Write(payload)
		fmt.Fprintln(stdout)
	}
	return 0
}

func usage() string {
	var b strings.Builder
	b.WriteString(`Usage: g0serial [options]

Options:
  -g, --gadget=NAME        gadget chain to use
  -f, --formatter=NAME     formatter to use
  -c, --command=CMD        command to execute in the target
      --rawcmd             treat the whole command as the executable name
  -s, --stdin              read the command from standard input
  -o, --output=FORMAT      raw | base64 | hex (default: raw)
      --outputpath=PATH    write the payload to a file
      --var, --variant=N   gadget variant (default: 1)
      --minify             minify the generated payload
      --ust                use simple type names (--ust in ysoserial.net)
      --sf, --searchformatter=NAME   list gadgets supporting a formatter
      --raf, --runallformatters      run every gadget for the given formatter
      --no-banner, -q                do not print the banner
      --no-color                     disable ANSI colors
  -p, --plugin=NAME        run a plugin (use -p NAME --help for its options)
  -t, --test               no-op in the native build
  -h, --help               show this help
      --fullhelp           show this help plus the compatibility matrix

`)
	b.WriteString(ui.Color("GADGETS", "cyan", useColor) + "\n")
	for _, name := range gadget.Names() {
		g, _ := gadget.Get(name)
		fmt.Fprintf(&b, "  %-32s %s\n", name, strings.Join(g.SupportedFormatters(), ", "))
	}
	b.WriteString("\n" + ui.Color("PLUGINS", "cyan", useColor) + "\n")
	for _, name := range plugin.Names() {
		p, _ := plugin.Get(name)
		fmt.Fprintf(&b, "  %-24s %s\n", name, p.Description())
	}
	b.WriteString("\n" + ui.Color("FORMATTERS", "cyan", useColor) + "\n")
	names := formatter.Names()
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(&b, "  %s\n", name)
	}
	b.WriteString(`
Example:
  g0serial -g ObjectDataProvider -f Json.NET -c "cmd /c calc" -o base64

Disclaimer: for authorized security testing and defensive research only.
`)
	return b.String()
}
