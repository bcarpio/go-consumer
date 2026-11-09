// Package app consumes go-shared across the repo boundary.
package app

import "github.com/bcarpio/go-shared/mathx"

// Compute calls mathx.Add and mathx.Multiply from the go-shared PRODUCER repo.
func Compute(x, y, z int) int {
	return mathx.Add(mathx.Multiply(x, y), z)
}
