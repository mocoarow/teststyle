package nobranchbody

import "testing"

func Test_if(t *testing.T) {
	if t.Name() == "" { // want `test has if statement`
		t.Fail()
	} else if t.Failed() {
		t.Fail()
	}
}

func Test_for(t *testing.T) {
	for i := 0; i < 1; i++ { // want `test has for statement`
		_ = i
	}
}

func Test_range(t *testing.T) {
	for _, s := range []string{"a"} { // want `test has for statement`
		_ = s
	}
}

func Test_switch(t *testing.T) {
	switch t.Name() { // want `test has switch statement`
	case "":
	}
}

func Test_typeSwitch(t *testing.T) {
	var v any = t
	switch v.(type) { // want `test has switch statement`
	case *testing.T:
	}
}

func Test_select(t *testing.T) {
	c := make(chan int, 1)
	select { // want `test has select statement`
	case c <- 1:
	default:
	}
}
