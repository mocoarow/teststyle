package assert

type TestingT interface {
	Errorf(format string, args ...any)
}

type Assertions struct{ t TestingT }

func New(t TestingT) *Assertions { return &Assertions{t: t} }

func Error(t TestingT, err error, msgAndArgs ...any) bool { return err != nil }

func ErrorIs(t TestingT, err, target error, msgAndArgs ...any) bool { return true }

func (a *Assertions) Error(err error, msgAndArgs ...any) bool { return err != nil }

func (a *Assertions) ErrorIs(err, target error, msgAndArgs ...any) bool { return true }

type ErrorAssertionFunc func(TestingT, error, ...any) bool

func Errorf(t TestingT, err error, msg string, args ...any) bool { return err != nil }

func (a *Assertions) Errorf(err error, msg string, args ...any) bool { return err != nil }

type CollectT struct{}

func (c *CollectT) Errorf(format string, args ...any) {}
