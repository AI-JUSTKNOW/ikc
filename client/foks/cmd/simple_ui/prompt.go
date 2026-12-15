package simple_ui

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// Disable echo before displaying the prompt, even for the first keystroke.
// The line editor handles echo for visible fields and restores normal input
// before a menu or another program takes control of the terminal.
func prepareInput() (func(), error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return func() {}, nil
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		return nil, err
	}
	return func() { _ = term.Restore(fd, old) }, nil
}

func newScreen(in io.Reader, out io.Writer, label string) *term.Terminal {
	return term.NewTerminal(struct {
		io.Reader
		io.Writer
	}{in, out}, label)
}

type textPrompt struct {
	label    string
	hidden   bool
	validate func(string) error
}

// Keep input, validation and display on one goroutine. In particular, do
// not let a background prompt redraw the screen after the next field starts.
func (p textPrompt) read() (string, error) {
	restore, err := prepareInput()
	if err != nil {
		return "", err
	}
	defer restore()
	screen := newScreen(os.Stdin, os.Stdout, p.label)
	for {
		var value string
		if p.hidden {
			value, err = screen.ReadPassword(p.label)
		} else {
			value, err = screen.ReadLine()
		}
		if err != nil {
			return "", err
		}
		err = p.validate(value)
		if err == nil {
			return value, nil
		}
		// A validator can quote a rejected word in its error.
		if p.hidden {
			fmt.Fprint(os.Stdout, "Invalid phrase. Try again.\r\n")
		} else {
			fmt.Fprintf(os.Stdout, "%s. Try again.\r\n", err)
		}
	}
}
