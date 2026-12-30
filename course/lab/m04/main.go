// Module 04: go run ./m04 <experiment>
package main

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"lab/pick"
)

func main() {
	pick.Run(map[string]func(){
		"runes":   runes,
		"fold":    fold,
		"escape":  escape,
		"classes": classes,
		"syntax":  syntax,
		"linear":  linear,
		"groups":  groups,
	})
}

// runes: bytes, runes and what an index means.
func runes() {
	s := "Grüße 👋"
	fmt.Println(len(s), utf8.RuneCountInString(s), len([]rune(s)))

	for i, r := range "aß👋" {
		fmt.Print(i, ":", string(r), " ")
	}
	fmt.Println()

	fmt.Println(s[2], s[2:4], utf8.ValidString(s[:3]))
	fmt.Println(string(rune(65)), strconv.Itoa(65))

	b := []byte(s)
	b[0] = 'g'
	fmt.Println(s, string(b))
}

// fold: Python's "straße".upper() is "STRASSE" and "Straße".casefold() == "strasse".
func fold() {
	fmt.Println(strings.ToUpper("straße"), strings.ToLower("STRASSE"))
	fmt.Println(strings.EqualFold("Anna", "ANNA"), strings.EqualFold("straße", "STRASSE"))
	fmt.Println("anna" < "Bert", "ä" < "z")
}

// escape: Python's html.escape gives &lt;b&gt;&quot;Tom&quot; &amp; &#x27;Jerry&#x27;&lt;/b&gt;
func escape() {
	s := `<b>"Tom" & 'Jerry'</b>`
	e := html.EscapeString(s)
	fmt.Println(e)
	fmt.Println(html.UnescapeString(e) == s, html.UnescapeString("&#x27;&quot;&auml;&#47;"))
}

// classes: Python 3's \w, \b and re.IGNORECASE know Unicode. Does Go's regexp?
func classes() {
	fmt.Println(regexp.MustCompile(`^\w+$`).MatchString("gruss"), regexp.MustCompile(`^\w+$`).MatchString("grüße"))
	fmt.Println(regexp.MustCompile(`^[\p{L}\p{N}_]+$`).MatchString("grüße"))
	fmt.Println(regexp.MustCompile(`(?i)ärger`).MatchString("ÄRGER"), regexp.MustCompile(`(?i)straße`).MatchString("STRASSE"))
	fmt.Println(regexp.MustCompile(`\bbot\b`).FindAllStringIndex("bot robot öbot", -1))
	fmt.Println(regexp.MustCompile(`a.c`).MatchString("a\nc"), regexp.MustCompile(`(?s)a.c`).MatchString("a\nc"))
}

// syntax: which of these patterns does Go accept?
func syntax() {
	patterns := []string{
		`(?P<name>\w+)`,
		`(?<name>\w+)`,
		`.*?</span>`,
		`(?<!\w)bot(?!\w)`,
		`(a)\1`,
		`\p{Lu}\d{2,}`,
		`(?i:hallo) Welt`,
	}
	for _, p := range patterns {
		_, err := regexp.Compile(p)
		fmt.Printf("%-20s %v\n", p, err)
	}
}

// linear: a backtracking engine (Python's re, Java, PCRE) roughly doubles its time with every two more characters here. And Go on 100,000?
func linear() {
	evil := regexp.MustCompile(`(a|aa)+$`)
	for _, n := range []int{40, 100_000} {
		text := strings.Repeat("a", n) + "!"
		start := time.Now()
		matched := evil.MatchString(text)
		fmt.Println(n, matched, time.Since(start) < time.Second)
	}
}

// groups: named groups, and what "leftmost-first" picks.
func groups() {
	whisper := regexp.MustCompile(`fluester\('(?P<user>[^']*)'\)">(?P<shown>.*?)</span>`)
	line := `<span onclick="fluester('anna')"><b>anna</b></span>, <span onclick="fluester('bert')">bert</span>`
	m := whisper.FindStringSubmatch(line)
	fmt.Printf("%q\n", m)
	fmt.Println(whisper.SubexpNames(), m[whisper.SubexpIndex("user")])
	for _, m := range whisper.FindAllStringSubmatch(line, -1) {
		fmt.Print(m[1], "=", m[2], " ")
	}
	fmt.Println()
	fmt.Println(regexp.MustCompile(`a|ab`).FindString("ab"), regexp.MustCompile(`\$(\d)`).ReplaceAllString("$1 und $2", "<${1}>"))
}
