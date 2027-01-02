package gouno

import "testing"

func TestInit(t *testing.T) {
	uno := Init("localhost", 2002)
	if uno.remote.host != "localhost" {
		t.Errorf("Param host got \"%s\" want \"%s\"", uno.remote.host, "localhost")
	}
	if uno.remote.port != 2002 {
		t.Errorf("Param port got \"%d\" want \"%d\"", uno.remote.port, 2002)
	}
}
