package greeter

import "testing"

func TestGreet(t *testing.T) {
	if got := Greet("world"); got != "Hello, world!" {
		t.Errorf("Greet(world) = %q", got)
	}
}

func TestShout(t *testing.T) {
	if got := Shout("world"); got != "HELLO, WORLD!" {
		t.Errorf("Shout(world) = %q", got)
	}
}

func TestGreeterMethod(t *testing.T) {
	g := Greeter{Salutation: "Hi"}
	if got := g.Greet("world"); got != "Hi, world!" {
		t.Errorf("Greeter.Greet(world) = %q", got)
	}
}
