package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "bmi: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("bmi", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kg := fs.Float64("kg", 0, "weight in kilograms")
	cm := fs.Float64("cm", 0, "height in centimetres")
	lb := fs.Float64("lb", 0, "weight in pounds")
	in := fs.Float64("in", 0, "height in inches")
	if err := fs.Parse(args); err != nil {
		return err
	}

	weight := *kg
	if *lb != 0 {
		weight = *lb * 0.45359237
	}
	height := *cm / 100
	if *in != 0 {
		height = *in * 0.0254
	}

	result, err := CalculateBMI(weight, height)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, result.String())
	return nil
}
