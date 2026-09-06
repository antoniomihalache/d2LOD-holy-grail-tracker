// This generator writes a synthetic parser fixture, not a playable game save.
package main

import (
	"d2grail/internal/testfixture"
	"log"
	"os"
)

func main() {
	if e := os.MkdirAll("testdata", 0755); e != nil {
		log.Fatal(e)
	}
	b := testfixture.Stash("02", true, [][]byte{testfixture.SetShield(), testfixture.Rune("r01"), testfixture.Rune("r03")})
	if e := os.WriteFile("testdata/demo.sss", b, 0644); e != nil {
		log.Fatal(e)
	}
}
