# Independent review of `reflect.Value.Seq2`

**Verdict: FAITHFUL**

Evidence SHA-256: `afbb446040d39c667b3cb614428eaa696f0766e356c440e1b759de613715e9a9`

The pinned pointer branch checks whether `Elem` is an array when constructing
the iterator. The closure assigns the element Value back to its captured
receiver on its first invocation, even when the array is empty or the
callback stops immediately. The next invocation calls `Elem` on that array
and panics before yielding. The model's `pointerArray` to `pointerConsumed`
transition and `valueSeq2_pointer_repeat` theorem describe both invocations,
including the exact diagnostic. Nil array pointers and integer receivers
take the pinned eager error path. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/iter.go#L124-L173)

For indexed receivers, the theorem supplies a prefix of indexed entries and
keeps the original addressability and element identity. The Go comparison
uses direct values from the original backing array or slice, checks exact
yielded types and CanAddr/CanSet flags, and checks whether an addressable
element points to its expected element. For strings, a kernel proof
connects the source-shaped decoder scan to decoded runes and cumulative
byte positions. The Go check compares against native string range over the
same byte strings, including malformed UTF-8. A callback budget of zero
still observes the first yielded pair. The check runs successful iterators
twice. Maps, function-backed iterators, callback panics and arbitrary
element types are outside the claim. [Model](../../../lean/GoLean/Reflect/ValueSeq2.lean) · [Comparison](../../../difftest/reflect/value-seq2/check.go)

The independent Go control compares 11 native observations with fixed
semantic checks. The real implementation has zero mismatches, and the
control detects each altered constructor.

| Alteration | Mismatches | Distinguishing observations |
| --- | ---: | --- |
| Start each pointer traversal with a fresh receiver | 3 | Early, complete and empty first traversals retain the pinned repeat panic |
| Ignore the callback's stopping result | 4 | Early pointer, array, slice and string traversal |
| Copy an addressable yielded element | 4 | Both nonempty pointers, addressable array and slice lose aliasing and settable access |
| Use rune ordinal indices | 2 | Both strings begin with a multibyte rune, so the second yielded key must be 2 |
| Delay unsupported-receiver validation | 2 | Integer and nil array-pointer receivers panic during construction |

On Go 1.27.0 darwin/arm64, the exact scoped differential and the reviewer
control replay both passed. The differential covers 440 deterministic
profiles across ten callback budgets. The control checks the discrepancy
counts itself and exits unsuccessfully if the real implementation or a
mutant differs from the recorded count.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Seq2
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/reflect/controls/Value.Seq2
```

[Runnable reviewer control](controls/Value.Seq2/main.go)
