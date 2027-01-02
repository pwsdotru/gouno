package gouno

import "testing"

func TestInit(t *testing.T) {
	uno := gouno.Init("localhost", 2002)
	if uno.remote.host != "localhost" {
		t.Errorf("Value got \"%s\" want \"%s\"", uno.remote.host, "localhost")
	}
}
