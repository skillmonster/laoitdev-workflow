package errors

import (
	"net/http"
	"regexp"
	"strconv"
)

// Code is one registered answer: 7 digits (HTTP status, module, case), a fixed name and the default
// sentence. Its fields are private, so only register can make one.
type Code struct{ number, name, detail string }

func (c Code) Number() string { return c.number }
func (c Code) Name() string   { return c.name }
func (c Code) Detail() string { return c.detail }

// Status is the first 3 digits, so the HTTP status and the code cannot differ.
func (c Code) Status() int { return statusOf(c.number) }

var (
	numberShape = regexp.MustCompile(`^[245]\d{6}$`)
	nameShape   = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`)
	registry    = map[string]Code{} // by number
	names       = map[string]bool{}
)

// register panics on a code that is malformed or taken: the first test after a merge finds two
// branches that took the same number.
func register(number, name, detail string) Code {
	_, taken := registry[number]
	if !numberShape.MatchString(number) || http.StatusText(statusOf(number)) == "" || !nameShape.MatchString(name) || detail == "" || taken || names[name] {
		panic("errors: malformed or duplicate code " + number + " " + name)
	}
	c := Code{number, name, detail}
	registry[number], names[name] = c, true
	return c
}

func statusOf(number string) int {
	status, _ := strconv.Atoi(number[:min(3, len(number))])
	return status
}

// Module 00: common. The codes of a business subject go in codes_<subject>.go of this folder.
// A published code never changes its meaning and is never reused.
var (
	ProfileRetrieved = register("2000000", "PROFILE_RETRIEVED", "The profile was loaded.")
	LoggedIn         = register("2000004", "LOGGED_IN", "You are signed in.")
	LoggedOut        = register("2000005", "LOGGED_OUT", "You are signed out.")

	BadRequest       = register("4000000", "BAD_REQUEST", "The request could not be read.")
	Unauthorized     = register("4010000", "UNAUTHORIZED", "Sign in to continue.")
	Forbidden        = register("4030000", "FORBIDDEN", "You do not have permission to do this.")
	NotFound         = register("4040000", "NOT_FOUND", "There is nothing at this address.")
	MethodNotAllowed = register("4050000", "METHOD_NOT_ALLOWED", "This action is not available here.")
	PayloadTooLarge  = register("4130000", "PAYLOAD_TOO_LARGE", "The request is too large.")
	ValidationFailed = register("4220000", "VALIDATION_FAILED", "Some fields are not valid.")
	TooManyRequests  = register("4290000", "TOO_MANY_REQUESTS", "Too many requests. Try again later.")
	InternalError    = register("5000000", "INTERNAL_ERROR", "Something went wrong. Try again later.")

	InvalidCredentials = register("4010001", "INVALID_CREDENTIALS", "The username or the password is wrong.")
	NoAccount          = register("4030001", "NO_ACCOUNT", "There is no account for this login.")
	TooManyLogins      = register("4290001", "TOO_MANY_LOGINS", "Too many login attempts. Try again later.")
)
