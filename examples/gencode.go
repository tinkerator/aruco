package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"zappem.net/pub/graphics/aruco"
)

var (
	code   = flag.Int("code", -1, "code to encode")
	twists = flag.Int("twists", 0, "number of times to rotate code 90 deg counterclockwise")
	edge   = flag.Float64("edge", 30.0, "mm square into which we will --svg render an aruco marker")
	dest   = flag.String("svg", "", "supply output SVG filename or \"-\" (for stdout)")
)

func main() {
	flag.Parse()

	a, err := aruco.Encode(*code)
	if err != nil {
		log.Fatalf("Unable to encode %d: %v", *code, err)
	}
	if *dest != "" {
		out := os.Stdout
		if *dest != "-" {
			out, err = os.Create(*dest)
			if err != nil {
				log.Fatalf("unable to write --svg=%q: %v", *dest, err)
			}
			defer out.Close()
		}
		a.SVG(out, *edge)
		return
	}
	for i := 0; i < *twists; i++ {
		a.Turn()
	}
	fmt.Printf("code %d (turned=%d):\n%v\n", *code, *twists, a)
	ans, turns, err := a.Decode()
	fmt.Printf("decoded to ans=%d (turns=%d): %v\n", ans, turns, err)
}
