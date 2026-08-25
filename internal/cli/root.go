package cli

import (
	"fmt"
	"os"

	"saastamoinen-z/internal/tropo"
)

func Run(args []string) int {
	if len(args) == 0 {
		return runServe([]string{})
	}
	switch args[0] {
	case "ztd":
		return runZTD(args[1:])
	case "slant":
		return runSlant(args[1:])
	case "example":
		return runExample(args[1:])
	case "serve":
		return runServe(args[1:])
	case "help", "-h", "--help":
		printHelp()
		return 0
	case "version":
		fmt.Println("saastamoinen-z 1.0.0")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		printHelp()
		return 2
	}
}

func printHelp() {
	fmt.Println(`saastamoinen-z: tropospheric zenith and slant delay calculator

Usage:
  saastamoinen-z                         start HTTP server on :8080
  saastamoinen-z ztd -phi 45 -H 0 -P 1013.25 -T 288.15 -e 10
  saastamoinen-z slant -phi 45 -H 0 -P 1013.25 -T 288.15 -e 10 -elev 30
  saastamoinen-z example -file example/sea-level.json
  saastamoinen-z serve -addr :8080

HTTP:
  POST /api/ztd    {"phi":45,"H":0,"P":1013.25,"T":288.15,"e_vap":10}
  POST /api/slant  {"phi":45,"H":0,"P":1013.25,"T":288.15,"e_vap":10,"elev_deg":30}`)
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "error:", err)
	return 1
}

func runZTD(args []string) int {
	fs := flagSet("ztd")
	phi := fs.Float64("phi", 45, "latitude deg")
	h := fs.Float64("H", 0, "height km")
	p := fs.Float64("P", 1013.25, "pressure hPa")
	t := fs.Float64("T", 288.15, "temperature K")
	e := fs.Float64("e", 10, "vapor pressure hPa")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	result, err := tropo.ZenithTotal(tropo.Params{Phi: *phi, H: *h, P: *p, T: *t, EVap: *e})
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runSlant(args []string) int {
	fs := flagSet("slant")
	phi := fs.Float64("phi", 45, "latitude deg")
	h := fs.Float64("H", 0, "height km")
	p := fs.Float64("P", 1013.25, "pressure hPa")
	t := fs.Float64("T", 288.15, "temperature K")
	e := fs.Float64("e", 10, "vapor pressure hPa")
	elev := fs.Float64("elev", 30, "elevation angle deg")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	result, err := tropo.Slant(tropo.Params{Phi: *phi, H: *h, P: *p, T: *t, EVap: *e, Elev: *elev})
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runExample(args []string) int {
	fs := flagSet("example")
	file := fs.String("file", "example/sea-level.json", "scenario JSON file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	params, err := tropo.LoadParams(*file)
	if err != nil {
		return fail(err)
	}
	result, err := tropo.ZenithTotal(params)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func loadExample(path string) (tropo.Params, error) {
	return tropo.LoadParams(path)
}

func ExamplePaths() []string {
	return []string{"example/sea-level.json"}
}
