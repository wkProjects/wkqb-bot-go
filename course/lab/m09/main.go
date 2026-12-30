// Module 09: go run ./m09 <experiment>
package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"time"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"tolerant": tolerant,
		"optional": optional,
		"custom":   custom,
		"dynamic":  dynamic,
		"v2":       v2,
		"enum":     enum,
	})
}

type settings struct {
	BotID       string   `json:"bot_id"`
	CommandSign string   `json:"command_sign"`
	Admins      []string `json:"admins"`
}

var inputs = []string{
	`{"bot_id": "a", "unknown": true}`,
	`{"BOT_ID": "a", "Command_Sign": "?"}`,
	`{"bot_id": 42, "admins": ["x"]}`,
	`{"bot_id": null, "admins": null}`,
	`{"admins": ["x", 1, "y"]}`,
	`{"bot_id": "a"} trailing`,
	`["a"]`,
}

// tolerant: every struct starts with CommandSign "!". What is in it afterwards, and which inputs are errors?
func tolerant() {
	for _, input := range inputs {
		s := settings{CommandSign: "!"}
		err := json.Unmarshal([]byte(input), &s)
		fmt.Printf("%-38s %+v\n%38s err: %v\n", input, s, "", err)
	}
}

type pattern struct {
	Whisper  bool  `json:"whisper"`
	Optional *bool `json:"optional"`
}

// optional: "not set" and "false" look the same in a bool. Three ways out.
func optional() {
	for _, input := range []string{`{}`, `{"whisper": false, "optional": false}`} {
		var zero pattern
		json.Unmarshal([]byte(input), &zero)

		preset := pattern{Whisper: true}
		json.Unmarshal([]byte(input), &preset)

		var raw map[string]json.RawMessage
		json.Unmarshal([]byte(input), &raw)
		_, present := raw["whisper"]

		fmt.Println(input)
		fmt.Println("  zero value:", zero.Whisper, "| preset:", preset.Whisper, "| pointer is nil:", zero.Optional == nil, "| key present:", present)
	}
}

// pause is a duration that is written as "2.5s" in JSON.
type pause time.Duration

func (p *pause) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return fmt.Errorf("pause: %w", err)
	}
	d, err := time.ParseDuration(text)
	if err != nil {
		return fmt.Errorf("pause: %w", err)
	}
	*p = pause(d)
	return nil
}

func (p pause) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(p).String())
}

type outbox struct {
	Interval pause         `json:"interval"`
	MaxAge   time.Duration `json:"max_age"`
}

// custom: a type decides for itself how it looks in JSON.
func custom() {
	var o outbox
	err := json.Unmarshal([]byte(`{"interval": "2.5s", "max_age": 60}`), &o)
	fmt.Println(time.Duration(o.Interval), o.MaxAge, err)

	out, _ := json.Marshal(o)
	fmt.Println(string(out))

	err = json.Unmarshal([]byte(`{"interval": 2.5}`), &o)
	fmt.Println(err)
}

// dynamic: JSON without a struct, and what encoding does with empty values.
func dynamic() {
	var v any
	json.Unmarshal([]byte(`{"n": 1, "big": 12345678901234567890, "list": [1, "a", null], "obj": {}}`), &v)
	m := v.(map[string]any)
	fmt.Printf("%T | %T %v | %T | %T\n", v, m["n"], m["big"], m["list"], m["obj"])

	type out struct {
		A []string  `json:"a"`
		B []string  `json:"b"`
		C []string  `json:"c,omitempty"`
		D *int      `json:"d"`
		E time.Time `json:"e,omitzero"`
		f string
	}
	b, _ := json.Marshal(out{B: []string{}, f: "hidden"})
	fmt.Println(string(b))
}

// v2: the same inputs as in "tolerant", with encoding/json/v2.
func v2() {
	for _, input := range inputs {
		s := settings{CommandSign: "!"}
		err := jsonv2.Unmarshal([]byte(input), &s)
		fmt.Printf("%-38s %+v\n%38s err: %v\n", input, s, "", err)
	}
	b, _ := jsonv2.Marshal(settings{})
	fmt.Println(string(b))
}

type light int

const (
	red light = iota
	amber
	green
)

func (l light) String() string {
	switch l {
	case red:
		return "red"
	case amber:
		return "amber"
	case green:
		return "green"
	}
	return fmt.Sprintf("light(%d)", int(l))
}

// enum: Go has no enum type. What does this give you, and what doesn't it?
func enum() {
	var l light
	fmt.Println(l, amber, green > amber)
	fmt.Printf("%v %d %s\n", green, green, light(7))

	n := 2
	// l = n
	l = light(n)
	l = 99
	fmt.Println(l, l == green)
}
