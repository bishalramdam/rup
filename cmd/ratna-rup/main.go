// ratna-rup runs a रत्न program that uses the रूप UI framework, in a window
// on this computer:
//
//	go run ./cmd/ratna-rup examples/गन्ती.ra
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"rup"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "प्रयोग: ratna-rup एप.ra")
		os.Exit(2)
	}
	path := os.Args[1]
	src, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ फाइल खोल्न सकिएन: %s\n", path)
		os.Exit(1)
	}
	rup.AppName = strings.TrimSuffix(filepath.Base(path), ".ra") // its folder for भण्डार
	rup.Register()
	rup.Main(func() int { return rup.Run(string(src), filepath.Dir(path)) })
}
