# Journal

Yours. Nobody grades it, and it works only if it is honest. Write in whatever language you think in.

It has three jobs:

- **Predictions.** What you expected an experiment to print, before running it. Wrong predictions are the most
  useful entries here; don't tidy them up afterwards.
- **Explain-backs.** Your answers to each module's "Check yourself", in your own words.
- **The missed list.** Whatever you couldn't recall after it was taught (in a warm-up, an explain-back, or a bug caught in review). Don't add wrong pre-lesson lab predictions here—missing a prediction before reading the rules is normal, and the next module's warm-up tests it anyway. Graduate each item across three **expanding** intervals, noting the date each time: `[1]` next session, `[2]` ~1 week later, `[x]` ~3–4 weeks later.

## Missed list

*(From module 01's baseline check on pre-course code; four of these overlap module 02's warm-up, so answering module 02's warm-up counts as `[1]` for those.)*

- [ ] Why can a method read a lower-case field?
- [1] Why does 30 * time.Second compile, but not seconds * time.Second?
- [ ] Why can't result := parseCommand(...) work, when it does in Python?
- [1] When does := reuse a variable, and when does it create one?
- [ ] Why is var f float64 = 1 / 2 zero?
- [1] Which kinds of types can be nil, and what can you do with a nil slice or map?
- [1] What does json.Unmarshal do with a lower-case field?"
- [ ] What are the three ways to say 'no value', and when do you need the pointer?
- [ ] What is the type of a function value like unicode.IsSpace (why not just "func")?
- [ ] When do you choose a pointer receiver? Give the three reasons.
- [ ] json.Unmarshal(data, cfg) without the &: what happens, and when do you find out?

## Decisions that changed the course

When a design decision makes a later module wrong, note it here and fix the module.

## Sessions

### Module 01, 2026-12-30

**Warm-up** (from memory)

1. 

**Predictions**

| Experiment | I expected | It printed | Why I was wrong |
| --- | --- | --- | --- | 
| `shadow` | prints 1 and the conversion error for b, one err for the whole function. | `1 <nil>`| Because the if block is a separate scope, which got its own err. The print outside of it can't see it|
| `constants` | first: 30000000000 30000000000 true. both are a duration<br>second: 90 1500000000<br>third: $2^{100}$ divided by 2 98 times should be, like, 8? i'd hope that it compiles, although the value is certainly bigger than a 64bit int. but if `1<<100` compiles, it should be printable<br>fourth: 0.5 0.5 | `30s 30s true`<br>`90ns 1.5s`<br>`4`<br>`0 0.5` | Durations get printed in a readable form (via `String()`), I was off on 8 vs 4; $2^{100} / 2^{98} = 2^{(100 - 98)} = 2^2 = 4$. The float conversion happens too late, so what happens is integer division, and that cuts of the decimal digits. `big` cant be printed, because its an untyped integer constant, and becomes an `int` (which can't hold 2^100) for `fmt.Println()`. I can calculate with it here, because thats done by the compiler, not the runtime. `fmt.Println(float64(big))` would have worked. |
| `zero` | i is 0, s is "", b is false, p is 0, sl is an empty slice, m is an empty map, st is the struct with name "" and n 0, e is nil, f is nil, d is 0ns, t I don't know. Either nil or the lowest possible timestamp, I'd guess.<br>the last line.. len(sl) is 0, len(m) should also be, m["x"] is 0, t.IsZero() should be true, so yeah, it should print. | `0 \| "" \| false \| (*int)(nil) \| []int(nil) \| map[string]int(nil)`<br>`struct { name string; n int }{name:"", n:0} \| <nil> \| true \| 0s \| 0001-01-01 00:00:00 +0000 UTC`<br>`0 0 0 true` | sl is nil, m is nil - both are still readable, so `m["x"]` still works. p (the pointer) is nil, not 0.|
| `jsonexport` | The first line should print something like exported{BotID: "abc"} `<nil>`. The second would be exported{BotID: ""} $SOME_ERROR, with the error mentioning that botID cant be found or not set, I don't know which exactly. | `{BotID:abc} <nil>`<br>`{botID:} <nil>` | `botId` is empty because `json.Unmarshal` can't see the field, because it's not exported. There was no error because unknown fields get ignored by default.|

**Explain-back**

1. Go uses an upper or lower case first letter of the variable name to decide visibility. Upper case means public, lower means package-private. An advantage of this is that you can see on every read, assignment or whatever, whether it is exported or not
2. `string == ""` -> Deliberately empty string can't be told apart from "unset", `value, ok := someCheck(string)` -> Second variable necessary, `var p *string; p == nil` -> Needs nil checks everywhere it's used
3. `type cid string` defines a type `cid` that is internally stored as a `string`. `type cid = string` means the types `cid` and `string` are aliases and can be used interchangably. Accidentally swapping method parameters cant happen if they are different types
4. It creates a new variable if one with the specified name does not yet exist in the same(!) scope.
5. It is 0 because 1 and 2 are untyped integer constants, so `1 / 2` is too, which leads to cut decimals. Workarounds: `var f float64 = 1.0 / 2`, `var f float64 = float64(1) / 2`, `a, b := 1, 2; float64(a) / float64(b)` 

**Surprised me today:**
- Constants can be untyped (`const limit = 30`), they then get a type when needed (e.g. as a function parameter). They can also be typed: `const limit int = 30`
- JSON unmarshalling doesn't complain about unexported fields
- `:=` in a block will create new variables if they don't exist in the same(!) block
- maps and slices have nil as default values, yet accessing `map["x"]` works (and gives back the zero value of the map type)

**Can't explain yet:**


### Module 02, 2027-01-01

**Warm Up**
1. The zero value of config is {BotID:"" CommandSign:""}. For *config it's nil, for []string it's also nil
2. The outer err isn't modified, because x, err := func() creates a new err which only exists in the if block
3. Because 30 is an untyped literal constant, and gets casted to time.Duration, like time.Second is
4. It is not, because botID isn't visible to the json package. It isn't exported because of the lower-case b. `go vet` tells me, but there will be no error when the code runs
5. The type of unicode.IsSpace is func

**Predictions**

| Experiment | I expected | It printed | Why I was wrong |
| --- | --- | --- | --- |
| copies | `b := a` copies, `p := &a` shares. `q := p` copies again -> `{30, 20} {10, 2} {30, 20}` `true false true`| `{30 20} {10 2} {30 20}` `true false true` | I was correct|
| rangecopy | `[{name: "anna", points: 0}, {name: "bert", points: 0}]`, `[{name: "anna", points: 1}, {name: "bert", points: 1}]`, `{"anna": {name: "anna", points: 0}}`, `{"anna": {name: "anna", points: 1}}`. The commented line compiles | `[{anna 0} {bert 0}]` `[{anna 1} {bert 1}]` `map[anna:{anna 0}]` `{anna 1}`. The commented line fails with `cannot assign to struct field byName["anna"].points in map`| While my values where correct, I didn't read the last Println properly. The line doesn't work because map elements have no address. That is because they might move in memory, which could leave dangling pointers |
| receiver | `1` `0` `0` `func (*counter) \| func (*counter)`| `1` `3` `4` `func() \| func(*main.counter)`| There is no pointer arithmetics, field assignments and method calls dereference automatically for me. Because `incValue` operates on a copy, therefore its change is lost|
| compare | `true false true`, `2 1`. The commented-out code does compile, and prints `false`, because nil != nil.| `true false true` `1 2`, the line doesn't compile: `invalid operation: withSlice{} == withSlice{} (struct containing []string cannot be compared)`| Multiple structs with the same values map to the same key, even if they have different addresses. Slices cannot be compared, guarding against surprising behavior, and that extends to structs containing them|
| nilrecv | `0` `2` `calling incPointer on a nil *counter`. It crashes in line 130| `0` `2` `calling incPointer on a nil *counter`, crash at 130, but the first line in the "stacktrace" is 69, because the nil dereference occurs there| The crash happens at line 69, where the nil pointer is actually dereferenced. If there had been a nil check in incPointer, there would be no crash|
| size | `10 9 0` `1 0 0 0`  | `24 16 0` `16 24 8 16`| I didn't know about alignment, or how much space a nil "thing" needs. But they have stack headers, which have different lengths per type. For the empty string, I assumed a null byte. Go strings don't have that. |

**Notes**
- `fmt.Println(creds)` prints the password right now, which will be sanitized later in module 06

**Explain-back**
1. 
   1. A struct only holds values, not methods
   2. Methods can declare a struct as receiver later, so `mystruct.Something()` works
   3. A struct cannot be null (well, nil, since it's Go), its "empty" value has all fields set to their zero values (false, 0, "", nil)
   4. Two structs are equal (`==`) if their fields are equal, quite similar to records
   5. `a := mystruct` puts a copy of `mystruct` into `a`, while `a := &mystruct` stores a reference to `mystruct`
2. It does nothing because p is assigned a copy of the `players` entry. One fix would be `for i := range players { players[i].points++ }`, the other would be a map:
   `pointers := map[string]*player{"test": {name: "test", points: 1}; pointers["test"].points++`. Remember to access `*pointers` to get the values!
   Correction: A slice of pointers is the second way to fix it with a slice: `players := []*player{{"anna", 0}, {"bert", 0}}; for _, p := range players { p.points++ }` Caveat: `fmt.Println(players)` then prints the addresses, not the dereferenced structs
3. I would use a pointer receiver, when:
   1. Consistency: There are other pointer receivers already
   2. Setting Values: Setting values on copies is useless, so I need the original struct
   3. ~~Shared instances: For global state, every caller must use the same instance~~
   4. The struct must not be copied (e.g. if it contains a sync.Mutex)
   5. The struct is large, so many fields would have to be copied
4. `Unmarshal` will return an error (`non-pointer`), but only at runtime.
5. Map keys must support `==` for equality checking, and `config` will contain slices soon, which don't support it

**Surprised me today:**
- There is no pointer arithmetic
- Slices can't be compared with `==`, neither can structs containing them
- References on nil pointers (to structs) don't crash on variable assignment, but on dereferencing (reading or writing fields, `*p`)

**Can't explain yet:**
- Why chatURL can be a map key, and config cannot
