package greeter

// Farewell returns a farewell for name. This file exists only from fixture
// v2 onward — version-scoping tests assert its absence at the v1 pin.
func Farewell(name string) string {
	return "Goodbye, " + name + "!"
}
