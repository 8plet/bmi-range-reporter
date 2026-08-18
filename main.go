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
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	weight, err := selectWeight(*kg, *lb)
	if err != nil {
		return err
	}
	height, err := selectHeight(*cm, *in)
	if err != nil {
		return err
	}
	result, err := CalculateBMI(weight, height)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, result.String())
	return nil
}

func selectWeight(kilograms, pounds float64) (float64, error) {
	hasMetric := kilograms != 0
	hasImperial := pounds != 0
	switch {
	case hasMetric && hasImperial:
		return 0, fmt.Errorf("use either --kg or --lb, not both")
	case hasMetric:
		if kilograms < 0 {
			return 0, ErrInvalidWeight
		}
		return kilograms, nil
	case hasImperial:
		return PoundsToKilograms(pounds)
	default:
		return 0, fmt.Errorf("missing weight: provide --kg or --lb")
	}
}

func selectHeight(centimetres, inches float64) (float64, error) {
	hasMetric := centimetres != 0
	hasImperial := inches != 0
	switch {
	case hasMetric && hasImperial:
		return 0, fmt.Errorf("use either --cm or --in, not both")
	case hasMetric:
		if centimetres < 0 {
			return 0, ErrInvalidHeight
		}
		return centimetres / 100, nil
	case hasImperial:
		return InchesToMeters(inches)
	default:
		return 0, fmt.Errorf("missing height: provide --cm or --in")
	}
}
