package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-environment-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "sample", Priority: 5},
		{ID: "secondary", Action: "sample", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Environmental operations: %v\n", result.Accepted)
}
