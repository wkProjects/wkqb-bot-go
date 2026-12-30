// Module 06: go run ./m06 <experiment>
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing/iotest"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"typednil":   typednil,
		"embed":      embed,
		"stringer":   stringer,
		"methodset":  methodset,
		"readers":    readers,
		"typeswitch": typeswitch,
	})
}

type parseError struct{ line int }

func (e *parseError) Error() string { return fmt.Sprintf("line %d", e.line) }

func validate(ok bool) error {
	var err *parseError
	if !ok {
		err = &parseError{3}
	}
	return err
}

// typednil: validate(true) found no problem. Is its result nil?
func typednil() {
	err := validate(true)
	fmt.Println(err == nil)
	fmt.Printf("%T %v\n", err, err == (*parseError)(nil))

	var none error
	fmt.Printf("%T %v\n", none, none == nil)
}

type game struct{ deadline int }

func (g *game) timeout() string { return "game: nothing to do" }

func (g *game) tick(now int) string {
	if now >= g.deadline {
		return g.timeout()
	}
	return ""
}

type hangman struct {
	game
	word string
}

func (h *hangman) timeout() string { return "hangman: the word was " + h.word }

// embed: hangman "overrides" timeout. In Java, Python and PHP the last line would print the hangman text.
func embed() {
	h := &hangman{game{deadline: 60}, "kaffee"}
	fmt.Println(h.deadline, h.game.deadline)
	fmt.Println(h.timeout())
	fmt.Println(h.tick(61))
}

type credentials struct{ username, password string }

type safeCredentials struct{ username, password string }

func (c safeCredentials) String() string { return c.username + ":<redacted>" }

func (c safeCredentials) LogValue() slog.Value {
	return slog.GroupValue(slog.String("username", c.username))
}

// stringer: nobody calls String or LogValue here. Where does the password show?
func stringer() {
	c := credentials{"wkQB", "geheim123"}
	s := safeCredentials{"wkQB", "geheim123"}
	fmt.Println(c)
	fmt.Println(s)
	fmt.Printf("%v | %+v | %s | %#v\n", s, s, s, s)

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))
	logger.Info("login", "plain", c, "safe", s)
}

type buffer struct{ data []byte }

func (b *buffer) Write(p []byte) (int, error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

// methodset: would the commented line compile?
func methodset() {
	var w io.Writer
	w = &buffer{}
	// w = buffer{}
	fmt.Fprint(w, "hello")
	fmt.Println(string(w.(*buffer).data))

	_, isStringer := w.(fmt.Stringer)
	_, isCloser := w.(io.Closer)
	fmt.Println(isStringer, isCloser)
}

// readers: the stream arrives one byte at a time, so every multi-byte character is split.
func readers() {
	stream := "<!-- update //-->\r\nGrüße 👋\nlast line, no newline"
	lines := bufio.NewScanner(iotest.OneByteReader(strings.NewReader(stream)))
	for lines.Scan() {
		fmt.Printf("%q\n", lines.Text())
	}
	fmt.Println(lines.Err())

	var zipped bytes.Buffer
	zw := gzip.NewWriter(&zipped)
	io.WriteString(zw, stream)
	zw.Close()
	fmt.Println(len(stream), zipped.Len())

	unzipped, _ := gzip.NewReader(&zipped)
	n, err := io.Copy(io.Discard, io.LimitReader(unzipped, 20))
	fmt.Println(n, err)
}

type event interface{ isEvent() }

type userEvent struct {
	user  string
	guest bool
}

type message struct {
	userEvent
	text string
}

type login struct{ userEvent }

type keepAlive struct{}

func (message) isEvent()   {}
func (login) isEvent()     {}
func (keepAlive) isEvent() {}

func describe(e event) string {
	switch e := e.(type) {
	case message:
		return e.user + " says " + e.text
	case login:
		return e.user + " came in"
	case nil:
		return "no event"
	default:
		return fmt.Sprintf("unhandled %T", e)
	}
}

// typeswitch: a closed set of event types without inheritance.
func typeswitch() {
	events := []event{
		message{userEvent{"anna", false}, "hi"},
		login{userEvent{"bert", true}},
		keepAlive{},
		nil,
	}
	for _, e := range events {
		fmt.Println(describe(e))
	}
	fmt.Println(events[0] == message{userEvent{"anna", false}, "hi"})
}
