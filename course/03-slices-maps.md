# 03 · Slices and maps

**Go:** arrays, slice headers, `append` and aliasing, nil vs empty, map rules
**Your code:** `fields[1:]` in `parseCommand`, `slices.Equal` in its test, the test tables
**Bot milestone:** bot roles and levels, message counts · **Lab:** `go run ./m03` (`append`, `pass`, `nilslice`, `maps`)

## Warm-up

1. `b := a` where `a` is a struct. You change `b.x`. What happened to `a`, and why?
2. A method changes its receiver's field, but the caller never sees the change. What is wrong with the method?
3. `m["anna"].points++` on a `map[string]player` doesn't compile. Why not, and what are two ways out?
4. What does `:=` do when one name on its left already exists in the same scope? And in an outer scope?
5. Why must a field be upper-case for `encoding/json` to fill it?

## Predict, then run

Four experiments in `lab/m03/main.go`. Take your time with `append`: write down both slices after each step.
`nilslice` uses the exact value your `parseCommand` returns for `!greet`.

## Concepts

### Arrays are values, slices are windows

An array, `[4]int`, has its length in its type and is a value like a struct: assigning it copies all elements.
You will rarely declare one.

A **slice**, `[]int`, is a small struct of three words: a pointer into an array, a length, and a capacity (how
far the array goes from that pointer). Lab `size` in module 02 showed the 24 bytes. Slicing, `a[:2]`, makes a
new header that looks at the **same array**.

Lab `append`, step by step:

- `b := a[:2]` has length 2 and capacity 4: it could grow into `a`'s third and fourth element.
- `append(b, 99)` finds room and writes into the shared array. `a[2]` is now 99. Nobody asked `a`.
- `append(b, 100, 101)` needs five elements, the array has four. `append` allocates a bigger array, copies,
  and returns a header to the new one. From here `a` and `b` are separate, so `b[0] = -1` doesn't touch `a`.
- `a[:2:2]` is the three-index form: it also limits the capacity. The first `append` to it must copy, so it
  can never write into `a`.

So whether two slices share memory can depend on a capacity you never see in the source. Two habits prevent
the bug: always write `s = append(s, x)`, and when you hand a slice to someone who keeps it, hand them
`slices.Clone(s)` or keep your hands off it afterwards.

Lab `pass`: a function gets a copy of the header. Writing to an element reaches the caller, since both headers
look at the same array. `append` inside the function changes only the callee's header, so the caller's length
stays 1. The value is in the caller's array anyway, as `s[:2]` shows. A function that grows a slice must
return it.

None of your earlier languages has this. Java's `ArrayList`, PHP's arrays and Python's lists hide the header
from you; `subList` and array slicing in PHP and Python either copy or are clearly views. Go's slice is both a
view and a growable list, and which one you have depends on capacity.

### Nil and empty

Lab `nilslice`. A nil slice has no array; an empty slice has one of length 0. Both have `len` 0, both can be
ranged over and appended to. For almost all code they are the same, and `var s []string` is the normal way to
start a list.

They differ in two places: `s == nil`, and encoding. `encoding/json` writes a nil slice as `null` and an empty
one as `[]`. That will matter when you write an API for the web interface.

Your `parseCommand` returns `fields[1:]`, which for `!greet` is empty but not nil, while the test table says
`nil`. The test passes because `slices.Equal` compares length and elements only. Nothing is wrong; you should
know why it works.

### The `slices` package and memory

`slices` has what you expect from a list library: `Contains`, `Index`, `Sort`, `SortFunc`, `Equal`, `Clone`,
`Delete`, `Insert`, `Compact`, `Reverse`, `BinarySearch`. They are generic functions (module 11b), which is why
they work for any element type. `make([]T, length, capacity)` allocates up front when you know the size.

Watch out for built-in `copy(dst, src)`: it copies `min(len(dst), len(src))` elements and never grows `dst`.
Copying into `var dst []byte` copies zero bytes because `len(dst)` is 0; allocate `make([]byte, len(src))` or
use `slices.Clone(src)`. And prefer `slices.Delete` over manual `append(s[:i], s[i+1:]...)`: `slices.Delete`
zeroes the vacated tail slots so pointers in them don't keep dead objects in memory.

A slice keeps its whole array alive. Two words of a 256 KiB stream line, kept in a map for hours, hold the full
256 KiB. The same is true for substrings (module 04).

### Maps

A map variable is a pointer to a hash table that the runtime manages. Copying the variable copies the pointer,
so maps behave the way objects do in your other languages.

Lab `maps` has the rules:

- **Iteration order is random**, on purpose, and differs from run to run. Python's dict keeps insertion order
  and PHP's array is an ordered map; Go's map is neither. For stable output, sort the keys:
  `slices.Sorted(maps.Keys(m))`. If you need insertion order, keep a slice beside the map. JSON objects
  decoded into a map lose their order too.
- **A missing key gives the zero value**, not an error. So `counts[kind]++` works without preparing anything:
  that is Python's `Counter` for free. To tell "missing" from "zero", use `v, ok := m[k]`.
- **A nil map can be read but not written.** Reading gives zero values; writing panics. `map[string]int{}` or
  `make(map[string]int)` creates a usable one. A struct with a map field needs that map created before use,
  which is one reason for constructor functions. Like a nil slice, a nil map encodes to JSON `null`, while an
  empty `map[string]int{}` encodes to `{}`. `wkqb-web`'s `/api/stats.php` rejects `"messages": null` with status
  400, so `Counts.take` will care about that difference.
- `delete(m, k)` removes a key, `clear(m)` all of them, `len(m)` counts.
- Keys must be comparable: strings, numbers, structs of comparable fields. Not slices.
- A map must not be written by one goroutine while another uses it. The program doesn't get a wrong result,
  it is killed (module 13).

### Who owns it?

Slices and maps are shared unless you copy them. Whenever one crosses a function boundary, ask who may still
change it. The Python bot's `Counts.take()` returns the counts so far and starts again at zero; `give_back()`
adds them back when a report failed. In Go, think about what `take` returns: the internal map itself (then the
struct needs a fresh one), or a copy (then the internal one must be cleared). Both are right. Mixing them up
is the bug.

## Build

Two small pieces of the bot's core, both pure.

1. **Message counts** (`../wkqb-bot/src/wkqb/stats.py`: `Kind`, `Counts`). A kind is one of 16 strings; the
   counts are a number per kind, with `add`, `take` and `give_back`. Decide what type a kind is (module 01,
   defined types). Leave the HTTP report for module 09. Don't make it safe for several goroutines yet; note in
   a comment that it isn't.
2. **Roles and levels** (`bot.py`: `Level`, `Bot.level`). The settings name a master, admins, mods and ignored
   users; names compare without regard to case; team members can't be ignored; everyone else is a guest or a
   user. This needs the `users` part of the settings in `config`. Your tutor states the exact rules.
   Think about the lookups: a slice searched on every message, or a map built once when the settings load?
   What is the key, given that names compare case-insensitively?

## Read

- Go blog: [Go Slices: usage and internals](https://go.dev/blog/slices-intro). Old and exactly right.
- Go blog: [Go maps in action](https://go.dev/blog/maps).
- Source: `go doc -src slices.Equal` and `go doc -src slices.Clone`. One uses nothing but a loop; the other is
  a single `append` with a trick in it. Work out the trick.

## Check yourself

1. Draw (on paper) `a := []int{1,2,3,4}`, `b := a[:2]`, then `b = append(b, 99)`: headers and array.
2. Why must you write `s = append(s, x)` and not just `append(s, x)`?
3. A function receives a slice and appends to it. What does the caller see? What if it only overwrites elements?
4. Name the two situations in which nil and empty slices behave differently.
5. Your PHP habit says "an array is an ordered map". Which two Go types replace it, and when do you need both?
