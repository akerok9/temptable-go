package main

import (
	"fmt"
	"io"
	"math"
	"text/tabwriter"
)

const maxRows = 10000

type Row struct {
	Celsius    int
	Fahrenheit float64
}

func ToFahrenheit(c int) float64 {
	return float64(c)*9/5 + 32
}

func Round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func BuildRows(from, to, step int) ([]Row, error) {
	if step <= 0 {
		return nil, fmt.Errorf("step must be greater than zero")
	}
	if from > to {
		return nil, fmt.Errorf("from must be less than or equal to to")
	}
	count := (to-from)/step + 1
	if count > maxRows {
		return nil, fmt.Errorf("table would contain %d rows; maximum is %d", count, maxRows)
	}
	rows := make([]Row, 0, count)
	for c := from; c <= to; c += step {
		rows = append(rows, Row{Celsius: c, Fahrenheit: Round1(ToFahrenheit(c))})
	}
	return rows, nil
}

func WriteTable(w io.Writer, rows []Row) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "Celsius\tFahrenheit"); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(tw, "-------\t----------"); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(tw, "%d\t%.1f\n", row.Celsius, row.Fahrenheit); err != nil {
			return err
		}
	}
	return tw.Flush()
}
