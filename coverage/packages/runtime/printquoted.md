# Independent review of `runtime.printquoted`

**Verdict: FAITHFUL**

Evidence SHA-256: `7534ac58fa2cc817324105fabfc5a71d5d8ea196a3de09f5923154bb7ba6e2be`

The pinned helper surrounds the output with quotes. It emits named
escapes for newline, carriage return and tab, escapes quotes and
backslashes, and preserves the other printable ASCII characters.
Malformed bytes use two lowercase hexadecimal digits, while valid
U+FFFD uses four. The proofs give the output and recursive
continuation for each of the five special escapes before any suffix,
ordinary control bytes, printable ASCII, DEL, malformed bytes and
decoded non-ASCII runes. Empty input establishes the closing quote.
The model reuses the UTF-8 decoder and hexadecimal formatter.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/print.go#L212) · [Lean model](../../../lean/GoLean/Runtime/PrintQuoted.lean)

The differential passed all 60,265 cases on Go 1.27.0 darwin/arm64. It
compares complete bytes from the exact pinned helper and Lean with an
independent Go formatter. It covers nine fixed strings, every one-byte
string and 60,000 sequences of lengths 0 to 32 using PCG seeds (17,0),
(103,0) and (2027,0). Routing, lock policy and panic-time logging remain
outside scope. [Comparison](../../../difftest/runtime/print-quoted/check.go)

The earlier control-byte mutation that changed 0x01 to `\x02` failed
at `printquoted_control`. I reran the second mutation against the
repaired model. It makes newline emit `\n` before carriage return
and `\x0a` otherwise. This mutation had previously built all ten
registered theorems while the differential rejected it. The repaired
`printquoted_newline` theorem now fails to build under the mutation
because the result depends on the arbitrary suffix.

The independent reviewer control uses eight literal fixtures. The
pinned helper had zero mismatches. Each of five altered outputs had
one mismatch. The alterations changed an ordinary control digit,
substituted the replacement rune escape for a malformed byte,
misclassified DEL, shortened a supplementary escape, or hex-escaped
a newline before ASCII `A`.

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=printquoted
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/print-quoted/control
```

[Runnable reviewer control](../../../difftest/runtime/print-quoted/control/main.go) · [Control fixtures](../../../difftest/runtime/print-quoted/control/testdata/control_test.go)
