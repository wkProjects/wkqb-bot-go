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
- [ ] Why does 30 * time.Second compile, but not seconds * time.Second?
- [ ] Why can't result := parseCommand(...) work, when it does in Python?
- [ ] When does := reuse a variable, and when does it create one?
- [ ] Why is var f float64 = 1 / 2 zero?
- [ ] Which kinds of types can be nil, and what can you do with a nil slice or map?
- [ ] What does json.Unmarshal do with a lower-case field?"
- [ ] What are the three ways to say 'no value', and when do you need the pointer?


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
| `constants` | first: 30000000000 30000000000 true. both are a duration<br>second: 90 1500000000<br>third: 2^100 divided by 2 98 times should be, like, 8? i'd hope that it compiles, although the value is certainly bigger than a 64bit int. but if `1<<100` compiles, it should be printable<br>fourth: 0.5 0.5 | `30s 30s true`<br>`90ns 1.5s`<br>`4`<br>`0 0.5` | Durations get printed in a readable form (via `String()`), I was off on 8 vs 4; 2^100 / 2^98 == 2^(100 - 98) == 2^2 == 4. The float conversion happens too late, so what happens is integer division, and that cuts of the decimal digits. `big` cant be printed, because its an untyped integer constant, and becomes an `int` (which can't hold 2^100) for `fmt.Println()`. I can calculate with it here, because thats done by the compiler, not the runtime. `fmt.Println(float64(big))` would have worked. |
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
