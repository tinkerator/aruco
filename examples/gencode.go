package main

import (
	"flag"
	"fmt"
	"log"

	"zappem.net/pub/graphics/aruco"
)

var (
	code   = flag.Int("code", -1, "code to encode")
	twists = flag.Int("twists", 0, "number of times to rotate code 90 deg counterclockwise")
)

func main() {
	flag.Parse()

	a, err := aruco.Encode(*code)
	if err != nil {
		log.Fatalf("Unable to encode %d: %v", *code, err)
	}
	for i := 0; i < *twists; i++ {
		a.Turn()
	}
	fmt.Printf("code %d (turned=%d):\n%v\n", *code, *twists, a)
	ans, turns, err := a.Decode()
	fmt.Printf("decoded to ans=%d (turns=%d): %v\n", ans, turns, err)
}
