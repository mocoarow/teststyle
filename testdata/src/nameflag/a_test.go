package nameflag

import "testing"

func TestFoo(t *testing.T) {}

func Test_foo(t *testing.T) {} // want `test name "Test_foo" does not match`
