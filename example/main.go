package main

import (
	"flag"
	"fmt"

	"github.com/ninofelino12/fel-go/salam"
)

func main() {
	nama := flag.String("nama", "dunia", "nama yang akan disapa")
	flag.Parse()

	fmt.Println(salam.Halo(*nama))
}
