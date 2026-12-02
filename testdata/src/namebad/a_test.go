package namebad

import "testing"

func Test_foo_returnsX(t *testing.T) {} // want `test name "Test_foo_returnsX" does not match`

func TestFoo(t *testing.T) {} // want `test name "TestFoo" does not match`

func Test_Foo_shouldX_notY(t *testing.T) {} // want `test name "Test_Foo_shouldX_notY" does not match`

func Test_A_B_C_shouldX(t *testing.T) {} // want `test name "Test_A_B_C_shouldX" does not match`
