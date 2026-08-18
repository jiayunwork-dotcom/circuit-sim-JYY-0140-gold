package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"circuit-sim/internal/api"
	"circuit-sim/internal/mna"
	"circuit-sim/internal/netlist"
	"circuit-sim/internal/transient"
)

//go:embed web/*
var webFS embed.FS

//go:embed example/*
var exampleFS embed.FS

func main() {
	httpAddr := flag.String("http", "", "serve web UI and API on this address, e.g. :8080")
	flag.Parse()
	if *httpAddr != "" {
		sub, err := fs.Sub(webFS, "web")
		if err != nil {
			log.Fatal(err)
		}
		examples, err := fs.Sub(exampleFS, "example")
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("circuit-sim listening on %s", *httpAddr)
		log.Fatal(http.ListenAndServe(*httpAddr, api.New(sub, examples)))
	}
	args := flag.Args()
	if len(args) == 0 {
		usage()
	}
	switch args[0] {
	case "dc":
		runDC(args[1:])
	case "tran":
		runTran(args[1:])
	default:
		fmt.Fprintln(os.Stderr, "unknown command "+args[0])
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: circuit-sim [-http :8080] dc <netlist> | tran <netlist> -dt <dt> -tstop <tstop>")
	os.Exit(2)
}

func runDC(args []string) {
	if len(args) < 1 {
		usage()
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		log.Fatal(err)
	}
	nl, err := netlist.Parse(data)
	if err != nil {
		log.Fatal(err)
	}
	sol, err := mna.SolveDC(nl)
	if err != nil {
		log.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, el := range nl.Elements {
		for _, n := range []string{el.A, el.B} {
			if seen[n] || n == nl.Ground || isGround(n) {
				continue
			}
			seen[n] = true
			if v, ok := sol.NodeVoltage(n); ok {
				fmt.Printf("V(%s) = %.6g V\n", n, v)
			}
		}
	}
	for name, cur := range sol.SourceCurrents {
		fmt.Printf("I(%s) = %.6g A\n", name, cur)
	}
}

func isGround(n string) bool {
	return n == "0" || n == "gnd" || n == "GND"
}

func runTran(args []string) {
	tfs := flag.NewFlagSet("tran", flag.ExitOnError)
	dt := tfs.Float64("dt", 1e-3, "time step in seconds")
	tstop := tfs.Float64("tstop", 1, "stop time in seconds")
	tfs.Parse(args)
	rest := tfs.Args()
	if len(rest) < 1 {
		usage()
	}
	data, err := os.ReadFile(rest[0])
	if err != nil {
		log.Fatal(err)
	}
	nl, err := netlist.Parse(data)
	if err != nil {
		log.Fatal(err)
	}
	res, err := transient.Run(nl, *dt, *tstop)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("points: %d, t from %g to %g\n", len(res.T), res.T[0], res.T[len(res.T)-1])
	for i, node := range res.Nodes {
		values := res.Values[i]
		fmt.Printf("V(%s): start %.6g, end %.6g\n", node, values[0], values[len(values)-1])
	}
}
