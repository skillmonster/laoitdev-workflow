package errors

import "testing"

// Loading the package has already checked every registered code. This checks the check.
func TestRegisterRefuses(t *testing.T) {
	for name, c := range map[string]Code{
		"taken number":     {"4010001", "ANOTHER_NAME", "x"},
		"taken name":       {"4019901", "INVALID_CREDENTIALS", "x"},
		"6 digits":         {"401990", "SIX_DIGITS", "x"},
		"letters":          {"4O19901", "LETTER_O", "x"},
		"no such status":   {"4999901", "NO_SUCH_STATUS", "x"},
		"a redirect":       {"3029900", "REDIRECT", "x"},
		"a success":        {"2009900", "SUCCESS", "x"},
		"a sentence":       {"4009901", "not a name", "x"},
		"no detail":        {"4009901", "NO_DETAIL", ""},
		"empty everything": {},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v was accepted", c)
				}
			}()
			register(c.number, c.name, c.detail)
		})
	}
}

func TestError(t *testing.T) {
	if e := New(TooManyLogins).WithDetail("Try again in %d minutes.", 5); e.Status() != 429 || e.Code() != "4290001" || e.Detail() != "Try again in 5 minutes." {
		t.Errorf("%+v", e)
	}
	if New(TooManyLogins).Detail() != TooManyLogins.Detail() {
		t.Error("WithDetail changed the registry")
	}
	if e := Internal().WithDetail("dial tcp 10.0.0.5"); e.Detail() != InternalError.Detail() {
		t.Errorf("a 500 took another sentence: %s", e.Detail())
	}
	if e := New(Code{}); e.Status() != 500 {
		t.Errorf("the zero code: %+v", e)
	}
	for status, want := range map[int]string{404: "4040000", 415: "4150000", 503: "5030000", 200: "5000000", 0: "5000000", 999: "5000000"} {
		if e := OfStatus(status); e.Code() != want || e.Name() == "" || e.Detail() == "" {
			t.Errorf("OfStatus(%d) = %+v, want %s", status, e, want)
		}
	}
}
