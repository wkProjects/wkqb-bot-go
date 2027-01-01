# 02 · Structs, pointers, methods

**Go:** value semantics, pointers, methods and receivers, struct tags, comparison
**Your code:** `config`, `chatURL`, `credentials`, `json.Unmarshal(data, &cfg)`, the test tables
**Bot milestone:** step 6, chat URL and credentials · **Lab:** `go run ./m02` (`copies`, `rangecopy`, `receiver`, `compare`, `nilrecv`, `size`)

## Warm-up

From memory, in the journal.

1. What is the zero value of `config`? Of `*config`? Of `[]string`?
2. An `err` exists in a function. Inside an `if` block you write `x, err := f()`. What happens to the outer `err`?
3. Why does `n * time.Second` not compile when `n` is an `int` variable, although `30 * time.Second` does?
4. A struct field `botID` has the tag `json:"bot_id"`. Is it filled by `json.Unmarshal`? Who tells you?
5. What is the type of `unicode.IsSpace` when you pass it to `strings.ContainsFunc`?

## Predict, then run

Six experiments in `lab/m02/main.go`. `rangecopy` and `compare` each have a commented line: would it compile?
In `nilrecv`, predict the exact line where the crash happens.

## Concepts

### A struct is a value

You asked what makes a struct special compared with a class. The short answer: **a struct variable is the data
itself, not a reference to it.** Everything else follows from that.

Lab `copies`: `b := a` copies every field; changing `b` leaves `a` alone. Only `p := &a` creates something
that refers to `a`.

| | Go struct | Java object | PHP object | Python object |
| --- | --- | --- | --- | --- |
| A variable holds | the fields themselves | a reference | a handle | a reference |
| Assignment, passing | copies all fields | copies the reference | copies the handle | copies the reference |
| `==` | field by field | same object? | `==` fields, `===` same object | `__eq__`, `is` |
| Identity | none | yes | yes | yes |
| Can be null | no (a pointer to it can) | yes | yes | `None` |
| Constructor | none | required | `__construct` | `__init__` |
| Inheritance | none | `extends` | `extends` | yes |
| Hidden per-object memory | none: two `int` fields are 16 bytes | a header of 12 to 16 bytes | more | much more |
| Methods | declared outside, on any named type | inside the class | inside | inside |
| Encapsulation | the package | the class | the class | convention |

The closest thing you already know is a **PHP array**: it is copied on assignment and has no identity. A Go
struct is a PHP array with a fixed set of typed keys. In Java the nearest relatives are records, and the value
classes that have been in the works for years.

Structs are stored inline. A `[]player` is one block of memory with the players side by side, not a list of
references, and a struct inside a struct is part of it. Lab `size` shows the bytes, including the padding the
compiler adds for alignment (it rarely matters; know that it exists). The empty struct `struct{}` takes no
memory at all, which makes `map[string]struct{}` a set and `chan struct{}` a pure signal.

### What copying does to you

Lab `rangecopy`. `for _, p := range players` gives you a **copy** of each element, so `p.points++` changes
nothing. Index instead: `players[i].points++`.

A map of structs is stricter: `byName["anna"].points++` doesn't compile, because map elements have no address.
Either copy out, change and store back, or make it a `map[string]*player`. You will meet this with the bot's
`seen` map and the running games.

One caution: a copy is shallow. A struct that contains a slice or a map copies the small header, and both
copies then look at the same underlying data. That is module 03.

### Pointers

`&x` is the address of `x`, `*p` is what `p` points to, and the zero value is `nil`. There is no pointer
arithmetic. `p.field` and `p.method()` dereference for you.

Go passes everything by value, always. The only question is what the value is: for a struct, all its data;
for a pointer, an address. So `json.Unmarshal(data, &cfg)` needs the address, or it would fill a copy that is
thrown away. Java passes references by value and gives you no choice. Go lets you choose per variable.

Use a pointer when
- the callee must change your value (`Unmarshal`),
- there must be exactly one instance that several places share, like the bot's state,
- "absent" must be expressible (`nil`),
- the struct holds something that must not be copied, such as a mutex (module 13).

Otherwise use values. `chatURL` and `credentials` are small and never change: values.

You may return `&config{...}` from a function. The compiler notices that the value outlives the call and puts
it on the heap ("escape analysis"). Where a value lives is the compiler's business, not a keyword's; `new` and
`&` don't mean heap. Module 15 lets you watch it decide.

### Methods

```go
func (c chatURL) URL() string { return c.server + "/" + c.cid }
```

A method is a function with a **receiver**, declared outside the type, anywhere in the same package. The
receiver is an ordinary parameter with a special position. There is no hidden `this`. By convention its name is
one or two letters of the type (`c` for `chatURL`), kept the same across all its methods—never `this` or `self`.

Methods can be attached to any type you define, not only structs. The Python bot's `Level` enum has a `label`
property; in Go that is `type level int` with `func (l level) label() string`.

**Value or pointer receiver.** Lab `receiver`: `incValue` works on a copy and its change is lost; `incPointer`
changes the original. The rules people follow:

- Pointer receiver if the method changes the receiver, or the type must not be copied, or it is large.
- Value receiver for small values that never change, like `time.Time` or your `chatURL`.
- Keep a type's own methods consistent: if one needs a pointer receiver, give the others pointer receivers too.
  (Modules 06 and 09 show the one common exception: standard interfaces like `String()` or `MarshalJSON()` on a
  type that also implements `UnmarshalJSON()`.)

`c.incPointer()` compiles although `c` isn't a pointer: Go takes the address for you when the variable has one.
Map elements and function results don't, so `byName["anna"].incPointer()` is an error.

Lab `nilrecv`: calling a method on a nil pointer is legal. The receiver is just a parameter that happens to be
nil, and `length` even makes use of that. The crash comes inside, at the first field access. A Java
`NullPointerException` happens at the call; here it happens one frame deeper, which you'll see in the stack trace.

**Methods as values.** `c.incPointer` without parentheses is a *method value*: a `func()` that remembers `c`.
`(*counter).incPointer` is a *method expression*: a `func(*counter)` where the receiver is the first
parameter. The Python bot keeps its commands in a dict of `Bot._ping`, `Bot._quit` and so on. Module 11a builds
the same table from method expressions.

### No constructors

A struct is built with a **composite literal**. `config{CommandSign: defaultCommandSign}` names its fields;
every field left out is zero. `config{}` is the zero value. That is why your error returns say `config{}`: a
struct can't be `nil`, so you return an empty one that nobody should look at.

Your test tables use the positional form, `{"!", "!greet Frank", "greet", ...}`. It is fine for a small table
next to its struct definition and fragile everywhere else, because adding a field breaks or silently shifts it.

When a value needs checking before it may exist, the convention is a function: `parseChatURL(input) (chatURL,
error)`. Nothing stops code in the same package from writing `chatURL{}` directly. So design types whose zero
value is either useful or obviously empty. The standard library sets the example: a zero `sync.Mutex`,
`bytes.Buffer` or `strings.Builder` is ready to use.

There is also no `final` or `readonly`. Python's `frozen=True` becomes a habit in Go: unexported fields, no
methods that change them, and passing by value, so the callee only ever has a copy.

### Comparison

Lab `compare`: `==` on structs compares field by field, so two separately built `chat` values are equal and
count as the same map key. Two pointers are equal only if they point to the same variable.

A struct with a slice, map or function field can't be compared with `==` at all; it's a compile error. Your
`config` will get slices soon. From then on, tests compare field by field, or with `reflect.DeepEqual`.

### Tags and anonymous structs

A tag like `` `json:"bot_id"` `` is a string attached to a field. The compiler ignores it. Libraries read it
through reflection. Unlike Java annotations or PHP attributes, tags are untyped: `jsn:"bot_id"` is a silent
typo. `go vet` checks the format of the well-known ones.

`[]struct{ sign, text string; ... }{ ... }` in your tests is a slice of an anonymous struct type: a type
without a name, used once.

## Spot the bug

Read without running. Find the three bugs and the three style issues a Go reviewer would flag:

```go
type BotAccount struct {
	userId string `json:"user_id"`
	Active bool   `json:"active"`
}

func (this BotAccount) GetUserId() string { return this.userId }
func (this BotAccount) Deactivate()       { this.Active = false }

func deactivateAll(accounts []BotAccount) {
	for _, acc := range accounts {
		acc.Deactivate()
	}
}
```

## Build

**Step 6** as written in `../AGENTS.md`: `parseChatURL`, `URL()`, `fromEnv`, with their tests.

Decide and be able to defend, before you write:

- Does `URL()` get a value or a pointer receiver? Does `parseChatURL` return `chatURL` or `*chatURL`?
- `chatURL` holds `server` and `cid`. Is its zero value harmful if someone uses it by accident? What would
  `URL()` return?
- `fromEnv` reads the process environment, which is global state. The Python version takes the environment as
  a parameter. `os.Getenv` is itself a value of type `func(string) string`. What would a `fromEnv(getenv
  func(string) string)` buy and cost, compared with `t.Setenv` in the tests? (There is a plan for this step
  already; the question is whether you can argue both sides.)

Park one thing in the journal: what does `fmt.Println(creds)` print? Python's `Credentials` hides the password
from its `repr`. The fix needs module 06.

## Read

- Effective Go: [Methods, pointers vs. values](https://go.dev/doc/effective_go#pointers_vs_values).
- Go FAQ: [Should I define methods on values or pointers?](https://go.dev/doc/faq#methods_on_values_or_pointers)
- Source: `go doc -src time.Time`. Three fields and a long comment about why it is used as a value.

## Check yourself

1. Explain "a struct is not a class" to a Spring developer in five sentences, without the word "reference"
   until the last one.
2. Why does `for _, p := range players { p.points++ }` do nothing, and what are two fixes?
3. When do you choose a pointer receiver? Give the three reasons.
4. `json.Unmarshal(data, cfg)` without the `&`: what happens, and when do you find out?
5. Why can `chatURL` be a map key, while a struct that holds a `[]string` field cannot?
