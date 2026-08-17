// Package greeter is fixture content for SemSource git-submodule ingestion
// tests. Symbols here are asserted by name in graph queries; rename with care.
package greeter

import "strings"

// Greeter greets with a fixed salutation.
type Greeter struct {
	Salutation string
}

// Greet returns the Greeter's salutation applied to name.
func (g Greeter) Greet(name string) string {
	return g.Salutation + ", " + name + "!"
}

// Greet returns a greeting for name.
func Greet(name string) string {
	return "Hello, " + name + "!"
}

// Shout returns an uppercase greeting. It calls Greet so the fixture
// produces at least one intra-package call edge.
func Shout(name string) string {
	return strings.ToUpper(Greet(name))
}
