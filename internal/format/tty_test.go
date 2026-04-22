package format

import (
	"os"
	"testing"
)

func TestUseInteractiveListLayout_NoColorFalse(t *testing.T) {
	if UseInteractiveListLayout(os.Stdout, true) {
		t.Fatal("NO_COLOR must force non-interactive layout")
	}
}

func TestUseInteractiveListLayout_NilStdout(t *testing.T) {
	if UseInteractiveListLayout(nil, false) {
		t.Fatal("nil stdout must not select interactive layout")
	}
}
