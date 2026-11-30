# Go findings

## Finding lifecycle

Give each finding one current `**Status**` field below its heading.
Advance it when the evidence or the next action changes. Findings can
skip stages when upstream has already investigated or fixed the same
behavior.

| Status | When to use it |
| --- | --- |
| `POTENTIAL` | Evidence points to a possible Go bug. Record what is still needed to reproduce it or establish the expected behavior. |
| `CONFIRMED_INTERNAL` | Repository evidence establishes the Go bug. A decision about reporting is still pending. |
| `TO_REPORT_UPSTREAM` | The finding has been selected for submission and the report or patch is being prepared. |
| `PENDING_UPSTREAM_CONFIRMATION` | A matching issue or proposed fix exists upstream and upstream confirmation is pending. |
| `CONFIRMED_UPSTREAM` | Go maintainers have acknowledged the same bug. A fix may be in progress. |
| `FIXED_UPSTREAM` | A matching fix has landed upstream, regardless of who submitted it. Record the change and any known release or backport. |
| `VERIFIED_FIXED` | The original reproducer passes on a Go version or commit containing the fix. Record the version, platform and result. |
| `DEFERRED` | Work is paused. Record the reason and what would trigger another look. |
| `CLOSED_UNFIXED` | A confirmed bug was closed without a fix. Record the decision and rationale. |
| `DISMISSED` | Investigation established that the behavior is expected or that the discrepancy came from the model, harness or claim. Record the reason. |
| `DUPLICATE` | Another finding in this log tracks the same behavior. Link to that entry for its current status. |

Link matching upstream issues, PRs, CLs or commits where available.
An issue or proposed change alone establishes that the behavior was
reported. Use a maintainer acknowledgment or accepted fix to establish
upstream confirmation. A closed issue also needs a resolution before
it can be classified. Keep the pinned reproducer and original result
after resolution. Reopen a finding at the appropriate stage if new
evidence warrants it.

## Upstream contributions

1. [`html/template.stripTags` on literal less-than signs in RCDATA](#htmltemplate-striptags-drops-textarea-text-after-a-literal-less-than-sign). [Go PR #83496](https://github.com/golang/go/pull/83496)
1. [`jsontext.Token.Int` and `Token.Uint` at overflow boundaries](#encodingjsonjsontext-typed-tokenint-and-tokenuint-omit-range-errors-at-overflow-boundaries). [Go PR #83493](https://github.com/golang/go/pull/83493)
1. [`jsontext.AppendFloat` on non-finite values](#encodingjsonjsontext-appendfloat-emits-invalid-json-for-non-finite-values). [Go PR #83491](https://github.com/golang/go/pull/83491)
1. [`math/big.Float.Parse` and `ParseFloat` on trailing input](#mathbig-floatparse-and-parsefloat-return-a-non-nil-float-on-trailing-input). [Go PR #83484](https://github.com/golang/go/pull/83484)
1. [`math.Sinh` and `math.Cosh` near overflow](#mathsinh-and-mathcosh-overflow-before-halving-their-exponentials). [Go PR #83481](https://github.com/golang/go/pull/83481)
1. [`strconv.IsGraphic` on negative runes](#strconv-isgraphic-accepts-negative-runes-with-graphic-low-bits). [Go PR #83479](https://github.com/golang/go/pull/83479)
1. [`math.Exp` near the binary64 underflow midpoint](#mathexp-returns-zero-for-an-input-that-rounds-to-a-subnormal). [Go PR #83461](https://github.com/golang/go/pull/83461)
1. [`math.Exp2` near the binary64 underflow midpoint](#mathexp2-returns-zero-above-the-binary64-underflow-midpoint). [Go PR #83458](https://github.com/golang/go/pull/83458)
1. [`math.Hypot` near the overflow rounding midpoint](#mathhypot-returns-infinity-below-the-overflow-rounding-midpoint). [Go PR #83456](https://github.com/golang/go/pull/83456)
1. [`internal/dag.Graph.TransitiveReduction` retaining redundant edges](#internaldag-transitivereduction-can-retain-a-shortcut-in-a-closed-dag). [Go PR #83445](https://github.com/golang/go/pull/83445)
1. [`sort.SliceIsSorted` argument documentation](#sortsliceissorted-documents-a-panic-for-accepted-inputs). [Go PR #83441](https://github.com/golang/go/pull/83441)
1. [`net/netip.Addr.Next` on the zero address](#netnetip-addrnext-changes-the-stored-bits-of-the-zero-addr). [Go PR #83440](https://github.com/golang/go/pull/83440)
1. [`slices.Grow` nilness documentation](#slices-grow-nilness-differs-from-its-documentation). [Go PR #83439](https://github.com/golang/go/pull/83439)
1. [`math.Ldexp` at the limits of `int`](#math-ldexp-reverses-overflow-and-underflow-at-int-extrema). [Go PR #83438](https://github.com/golang/go/pull/83438)
1. [`math.Jn` near zeros of `J0`](#mathjn-can-return-infinity-near-a-zero-of-j0). [Go PR #83437](https://github.com/golang/go/pull/83437)

## Findings

### math/big: Float.Parse and ParseFloat return a non-nil Float on trailing input

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that returns a nil Float
while preserving the detected base and trailing-input error.
[Go issue #83483](https://github.com/golang/go/issues/83483) · [Go PR #83484](https://github.com/golang/go/pull/83484)

On Go 1.27.0 darwin/arm64, both `new(big.Float).Parse("1!", 10)` and
`big.ParseFloat("1!", 10, 64, big.ToNearestEven)` return a Float holding
1, base 10, and a trailing-byte error. With `"0x1p2!"` and base 0, both
return a Float holding 4, detected base 16, and the error. The prefix scan
sets the result pointer before the end-of-input check detects the suffix.
`Float.Parse` promises a nil pointer on error, and `ParseFloat` delegates
to it. For the same invalid input, `Float.SetString` returns nil and false.

```go
z := new(big.Float)
f, base, err := z.Parse("1!", 10)
fmt.Printf("%t %d %v\n", f == z, base, err)
// true 10 expected end of string, found '!'
```

[Float parsing comparison](difftest/math/big/float-parse/check.go)

### strconv: IsGraphic accepts negative runes with graphic low bits

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that rejects negative runes
before narrowing them to `uint16` and adds regression tests for both inputs.
[Go issue #83478](https://github.com/golang/go/issues/83478) · [Go PR #83479](https://github.com/golang/go/pull/83479)

Go 1.27.0 on darwin/arm64 returns true for `strconv.IsGraphic(-65376)`
and `strconv.IsGraphic(-2147483488)`. The Unicode category contract
check expects false and `unicode.IsGraphic` returns false for both. The
signed upper-bound check passes these negative inputs before a conversion
to `uint16` maps both to U+00A0. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/strconv/quote.go#L561-L580)

Run the original contract assertion from the repository root.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/print-classification/contract
```

Confirm whether the public documentation's Unicode category rule is
intended to reject every negative `rune` before classifying the behavior
as a confirmed implementation bug. [Contract evidence and pinned replay](coverage/packages/strconv/IsGraphic-contract.md)

### net/netip: Addr.Next changes the stored bits of the zero Addr

**Status** `PENDING_UPSTREAM_CONFIRMATION`

An open Go PR returns the zero Addr before incrementing its stored bits.
[Go PR #83440](https://github.com/golang/go/pull/83440)

Go 1.27.0 on darwin/arm64. The documentation says that Next returns the
zero Addr when there is no following address. If that includes a zero
receiver, the expected result is Addr{} with all-zero As16 bytes. The
observed result has BitLen 0 and As16 bytes ending in 1, so it differs
from Addr{}. The pinned implementation increments the address words
before checking overflow.

Reproducer from the repository root after building the Lean executables:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/addr-next
```

The boundary case with the zero receiver checks the observed behavior.
Confirm whether the documented no-successor rule is intended to apply
to the zero receiver before treating this as a Go implementation bug.

### internal/dag: TransitiveReduction can retain a shortcut in a closed DAG

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that visits source nodes in
topological order and adds a four-node regression test.
[Go issue #83444](https://github.com/golang/go/issues/83444) · [Go PR #83445](https://github.com/golang/go/pull/83445)

Go 1.27.0 on darwin/arm64. The source comment says TransitiveReduction
removes edges that are transitively reachable and requires a transitively
closed graph. The overlay constructs four nodes in insertion order
`0, 1, 2, 3` and adds the full closure of the chain
`1 → 0 → 2 → 3`. The original claim was that the method returns exactly
the cover relation for every transitively closed DAG. The expected edges
are `0 → 2`, `1 → 0` and `2 → 3`. Go and the source-shaped Lean model also
retain `1 → 3`. Earlier deletions remove witnesses that later iterations
could use to remove that shortcut.

Reproducer from the repository root after registering the evidence:

```sh
make diff TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/graph-transitive-reduction/check.go -cover-counterexample
```

The last command intentionally fails against the preserved exact-cover
claim and prints the input, Go result, Lean result and expected matrix.
The regular comparison checks the sequential scan and its deletion
invariants. Confirm whether a construction-order restriction is intended
in addition to transitive closure before attributing this to the
implementation. The repro establishes the behavior on a graph constructed
using newGraph, addNode and AddEdge. Whether the runtime's
lock-rank generator supplies such a graph remains unverified.

### math: Ldexp reverses overflow and underflow at int extrema

**Status** `PENDING_UPSTREAM_CONFIRMATION`

An open Go PR checks the exponent bounds before adding the exponents.
[Go PR #83438](https://github.com/golang/go/pull/83438)

Go 1.27.0 on darwin/arm64. The documented scaling law is
`Ldexp(frac, exp) = frac × 2**exp`. It predicts positive infinity
for `Ldexp(2, math.MaxInt)` and positive zero for
`Ldexp(0.5, math.MinInt)` after rounding to binary64. Go returns
positive zero and positive infinity respectively. The pinned
implementation adds the normalized fraction's leading exponent to
the supplied `int` before checking floating-point bounds. The
integer addition wraps at both inputs. [Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/math/ldexp.go#L22-L42)

The reproducer intentionally exits unsuccessfully against the original
scaling claim and prints both expected and observed bit patterns.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/math/ldexp/check.go -contract-counterexample
```

The regular comparison models the observed wraparound. Check whether
the public contract intends to exclude exponents at these native integer
extrema before treating the discrepancy as an implementation bug.

### slices: Grow nilness differs from its documentation

**Status** `PENDING_UPSTREAM_CONFIRMATION`

An open Go PR clarifies that Grow returns nil exactly when the input
slice is nil and the requested growth is zero.
[Go PR #83439](https://github.com/golang/go/pull/83439)

Go 1.27.0 on darwin/arm64. The documentation says Grow preserves the
nilness of its input. With `slices.Grow([]int(nil), 1)` the documented
nilness would be true. The observed result is nonnil with length zero
and capacity of at least one. The pinned source takes its allocation
branch and reslices the newly allocated result to length zero.
[Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/slices/slices.go#L417-L430)

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run coverage/packages/slices/controls/Grow/main.go
```

The control prints the observed nilness. The ordinary comparison checks
the pinned implementation behavior.

### math/big: Float.Sqrt overwrites the receiver rounding mode

**Status** `PENDING_UPSTREAM_CONFIRMATION`

@cristiangirlea reported that Sqrt rounds with the operand's mode. The
issue remains open with the `NeedsInvestigation` label, and an upstream
PR proposes a fix.
[Go issue #82995](https://github.com/golang/go/issues/82995) · [Go PR #82901](https://github.com/golang/go/pull/82901)

Go 1.27.0 on darwin/arm64. The documentation specifies rounding with the
receiver's precision and mode. With input 2, a distinct 53-bit receiver
set to ToZero should keep ToZero and produce the binary64 word
`0x3ff6a09e667f3bcc`. It instead reports ToNearestEven and produces
`0x3ff6a09e667f3bcd`, whose exact square exceeds 2. In the finite-input
branch, `x.MantExp(z)` copies the input's rounding mode to the receiver.
The implementation restores precision only. [Sqrt implementation](https://github.com/golang/go/blob/go1.27.0/src/math/big/sqrt.go#L23-L60) · [MantExp implementation](https://github.com/golang/go/blob/go1.27.0/src/math/big/float.go#L268-L282)

Save this program as `sqrt-rounding.go` and run
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run sqrt-rounding.go`.

```go
package main

import (
	"fmt"
	"math"
	"math/big"
)

func main() {
	x := new(big.Float).SetFloat64(2)
	z := new(big.Float).SetPrec(53).SetMode(big.ToZero)
	z.Sqrt(x)
	f, _ := z.Float64()
	r := new(big.Rat).SetFloat64(f)
	square := new(big.Rat).Mul(r, r)
	fmt.Printf("mode=%v bits=%#016x square-vs-two=%d\n",
		z.Mode(), math.Float64bits(f), square.Cmp(big.NewRat(2, 1)))
}
```

The registered `math.Sqrt` oracle uses ToNearestEven on both input and
receiver, so the mode copy has no effect on that comparison.

At one-bit precision, a receiver set to `ToPositiveInf` should round
√2 to 2. With a `ToZero` operand, the pinned implementation returns
1 and leaves the receiver in `ToZero`.

```go
x := new(big.Float).SetMode(big.ToZero).SetInt64(2)
z := new(big.Float).SetPrec(1).SetMode(big.ToPositiveInf)
fmt.Println(z.Sqrt(x), z.Mode()) // 1 ToZero
```

[Registered square-root review control](difftest/math/big/float-sqrt/review/main.go)

### math.Hypot returns infinity below the overflow rounding midpoint

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that uses an exact squared
norm comparison near overflow and adds regression tests on both sides
of the rounding boundary.
[Go issue #83455](https://github.com/golang/go/issues/83455) · [Go PR #83456](https://github.com/golang/go/pull/83456)

On Go 1.27.0 darwin/arm64, `math.Hypot(x, x)` returns positive infinity
for `x := math.Float64frombits(0x7fe6a09e667f3bcc)`. All four operand
sign combinations give the same result. The exact mathematical norm
rounds to the largest finite binary64 value.

Writing the magnitude as `k * 2^971` with `k = 0x16a09e667f3bcc`,
the squared norm in units of `2^1940` is `8*k*k`. It lies strictly
between the squared midpoints `(2^54-3)^2` and `(2^54-1)^2`,
with respective gaps 50548499069883511 and 21509094968044417.
The first is the midpoint between the two largest finite values.
The second is the overflow rounding midpoint.

Reproducer from the repository root after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/hypot
```

The staged Lean model agrees with the pinned native result. Whether the
numerical contract requires the finite result remains open for triage.

### math.Exp2 returns zero above the binary64 underflow midpoint

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that moves the underflow
cutoff to −1075 in Go and assembly and adds regression tests near the
rounding boundary.
[Go issue #83457](https://github.com/golang/go/issues/83457) · [Go PR #83458](https://github.com/golang/go/pull/83458)

On Go 1.27.0 darwin/arm64, `math.Exp2(-1074.5)` returns positive zero.
The exact value is the smallest positive subnormal divided by the
square root of two. Its nearest binary64 result is the smallest
positive subnormal. The pinned implementation cuts off inputs below
`-1074`, including `-1075 < x < -1074`, where the exact
result exceeds the midpoint between zero and the first subnormal.

Reproducer from the repository root after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/exp2
```

The source-shaped Lean model preserves the cutoff. The comparison
records agreement with Go and checks the high-precision reference in
the cutoff interval. Whether Go's accuracy contract requires the
subnormal result remains open for triage.

### math.Exp returns zero for an input that rounds to a subnormal

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that fixes subnormal scaling
in the arm64, loong64, and riscv64 assembly implementations and adds
regression cases around the underflow midpoint.
[Go issue #83460](https://github.com/golang/go/issues/83460) · [Go PR #83461](https://github.com/golang/go/pull/83461)

Go 1.27.0 on darwin/arm64 returns positive zero for `math.Exp(-745)`.
The 256-bit reference rounds the exact exponential to the smallest
positive binary64 subnormal. This is one encoded step from the pinned
Go result. The staged Lean model reproduces the native result. The
private generic helper returns the smallest subnormal on the same
platform, as checked by a direct overlay.

Reproducer from the repository root after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/exp
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/exp/review
```

The native amd64 result for this input and the required rounding
accuracy remain open for triage.

### math.Atan2 selects positive π after lower-left quotient underflow

**Status** `PENDING_UPSTREAM_CONFIRMATION`

Go is reviewing a fix that chooses the quadrant from the input signs.
[Go issue #82498](https://github.com/golang/go/issues/82498) · [Go CL 861441](https://go.dev/cl/861441)

Go 1.27.0 on darwin/arm64 returns positive π for
`math.Atan2(-math.SmallestNonzeroFloat64, -2)`. Its quotient rounds
to positive zero. The comparison `q <= 0` then selects `q + Pi`,
giving `0x400921fb54442d18`. The mathematical angle rounds to
negative π, `0xc00921fb54442d18`. With `x` one representable step
toward zero from `-2`, the quotient rounds to the smallest positive
subnormal and Go returns negative π. At `-2` and its neighbor toward
negative infinity, Go returns positive π.
[Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/math/atan2.go#L37-L76)

Reproducer from the repository root after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/atan2
```

The driver confirms all three boundary words, retains the observed Go
behavior in the model and reports the independent mathematical reference.
Native amd64 execution and whether Go intends a wrapped angle when the
rounded quotient is zero remain open for triage.

### math.Sinh and math.Cosh overflow before halving their exponentials

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that computes the halved
exponential without first overflowing `Exp(x)` and adds regression cases
on both sides of the overflow boundary.
[Go issue #83480](https://github.com/golang/go/issues/83480) · [Go PR #83481](https://github.com/golang/go/pull/83481)

Go 1.27.0 on darwin/arm64 returns positive infinity for
`math.Sinh(710)` and negative infinity for `math.Sinh(-710)`. Both signs give positive
infinity for `math.Cosh` at the same magnitude.
The 256-bit reference computes `(exp(|x|) - 1/exp(|x|))/2` before
rounding to binary64. It gives finite values with words
`0x7fe3e21a464507f9` and `0xffe3e21a464507f9`, respectively. The Cosh reference adds
the reciprocal before halving, giving `0x7fe3e21a464507f9`
for both signs.
Both pinned large-magnitude branches round Exp to binary64 before
multiplication by 0.5, so the intermediate overflows.
[Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/math/sinh.go#L33-L93)

Reproducer from the repository root after building the Lean executables:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/sinh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/cosh
```

Both comparisons preserve the pinned implementation and report the
independent mathematical outcomes for both signs. Confirm whether Go
intends finite results throughout the representable mathematical range
and reproduce the discrepancy on other architecture profiles before
attributing it to the public contract.

### math.Erfcinv returns positive infinity for some negative inputs

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The open upstream change checks the domain before transforming the input.
[Go issue #82102](https://github.com/golang/go/issues/82102) · [Go CL 848186](https://go.dev/cl/848186)

Go 1.27.0 on darwin/arm64 documents NaN for negative inputs.
`math.Erfcinv(-math.SmallestNonzeroFloat64)` and
`math.Erfcinv(-0x1p-53)` both return positive infinity,
word `0x7ff0000000000000`. The subtraction `1-x` rounds to
one before Erfinv is called. One representable step below
`-0x1p-53` produces staged word `0x3ff0000000000001`
and NaN. [Pinned source and documented domain](https://github.com/golang/go/blob/go1.27.0/src/math/erfinv.go#L119-L129)

The differential reproduces these words and preserves the pinned
behavior. Run it after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/erfcinv
```

### math.Erfcinv loses tiny positive inputs in its subtraction

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The same open upstream change evaluates the tail from the original input.
[Go issue #82102](https://github.com/golang/go/issues/82102) · [Go CL 848186](https://go.dev/cl/848186)

The inverse of the complementary error function is finite for all
inputs strictly between zero and two. Go 1.27.0 on darwin/arm64
returns positive infinity for positive inputs through `0x1p-54`
because `1-x` rounds to one. The next binary64 input above that
cutoff returns a finite result. The same reproducer checks both
sides of the boundary, including the smallest positive subnormal.
Confirm the intended accuracy contract for tiny positive inputs
before treating the finite-precision loss as a separate Go bug.

### path/filepath: Rel can loop on a Windows UNC share

**Status** `FIXED_UPSTREAM`

Fixed on Go's master branch, with a Windows regression test for equivalent
UNC share roots.
[Go issue #79784](https://github.com/golang/go/issues/79784) · [Go CL 786100](https://go.dev/cl/786100)

Go 1.27.0 Windows source, reproduced by executing the extracted pinned
algorithm on darwin/arm64. The call below is expected to return a lexical
result or an error. In the extracted implementation it did not return
within two seconds.

```go
filepath.Rel(`\\host\share`, `\\host\share\`)
```

The cleaned full paths differ by the trailing separator. After volume
removal the base UNC share is normalized to a lone separator, and the
target already has that body. Both cursors consume the separator.
Each subsequent iteration compares two empty tails and advances neither
cursor. The Lean comparison exposes the stationary state as `diverges`.

### math.J1 returns a positive result for tiny negative inputs

**Status** `PENDING_UPSTREAM_CONFIRMATION`

Go is reviewing a fix that preserves the input sign for tiny arguments.
[Go issue #82101](https://github.com/golang/go/issues/82101) · [Go CL 847626](https://go.dev/cl/847626)

Go 1.27.0 on darwin/arm64 returns `0x1p-29` for both `J1(0x1p-28)`
and `J1(-0x1p-28)`. The order-one Bessel function is odd. The pinned
implementation records the sign and makes the input positive, then
returns half that magnitude for inputs strictly below `0x1p-27`.
At the cutoff and the next representable magnitude above it, the
negative input again yields a negative result. The smallest negative
subnormal produces positive zero and the next produces the smallest
positive subnormal.

The differential checks the exact result words around this boundary and
compares the other finite inputs with an independent series and Hankel
reference. Run it after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/j1
```

### math.Jn can return infinity near a zero of J0

**Status** `PENDING_UPSTREAM_CONFIRMATION`

An open Go PR normalizes with the larger recurrence estimate.
[Go PR #83437](https://github.com/golang/go/pull/83437)

Go 1.27.0 on darwin/arm64 returns negative infinity for
`math.Jn(3, math.Float64frombits(0x40033d152e971b40))`. An independent
256-bit series gives approximately `0.19899990535769083`. At the two
adjacent input words the pinned results are approximately `0.1765760121`
and `0.1751340834`. The series remains close to `0.1989999054` on both
sides.

In the backward recurrence, the final normalization divides
`t * J0(x)` by the recurrence estimate `b`. For the central word, the
pinned sequence gives numerator word `0xbc7d8a1e96d116a3` and denominator
word `0x0000000000000000`. The differential preserves the pinned words,
checks the independent series at the witness, and records additional
rows that exceed its numerical tolerance close to J0 zeros.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/jn
```

### sort.SliceIsSorted documents a panic for accepted inputs

**Status** `PENDING_UPSTREAM_CONFIRMATION`

An open Go PR documents the slice argument requirement.
[Go PR #83441](https://github.com/golang/go/pull/83441)

Go 1.27.0 on darwin/arm64. The function documentation says a nonslice
input panics. The pinned implementation instead calls reflected Len,
which accepts arrays, strings, maps and channels. For example,
`sort.SliceIsSorted([2]int{1, 2}, func(i, j int) bool { return i < j })`
returns true. A nonslice type without a reflected length, such as int,
panics before any callback. This is a documentation discrepancy.

Reproducer from the repository root after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/sort/comparison-entrypoints/review
```

The test calls the pinned public declaration with each accepted reflected
kind and checks the result and callback trace.

### encoding/binary.Decode panics on trailing bytes for two fast-path slice types

**Status** `FIXED_UPSTREAM`

Fixed on Go's master branch by bounding the fast-path loops to the
destination length.
[Go issue #82241](https://github.com/golang/go/issues/82241) · [Go CL 849467](https://go.dev/cl/849467)

Go 1.27.0 on darwin/arm64. Decoding three bytes `[0,255,3]` into a
two-element bool slice writes `[false,true]` and then panics with an index
bounds error. The same source writes `[0,-1]` into a two-element int8 slice
and then panics. Byte slices and slices of a defined byte type consume two
bytes successfully. Decode checks that the source contains at least the
encoded size before passing the full source to decodeFast. The bool and
int8 slice loops iterate over the source length.

The documentation describes the number of consumed bytes as the result.

Reproducer from the repository root after building the Lean executable:

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/binary/public-buffer/review
```


### math/big: Float.Uint64 reports Exact for a fractional input

**Status** `FIXED_UPSTREAM`

The upstream fix compares minimum precision with the value's exponent
and adds regression cases for binary fractions.
[Go issue #81535](https://github.com/golang/go/issues/81535) · [Go commit db0c25c](https://go.googlesource.com/go/+/db0c25c187be94f3617ee15f7bc6ed613b8ea76c)

Go 1.27.0 on darwin/arm64. The documentation promises Below when a
nonnegative in-range Float is truncated. The call below returns 1 with
Exact accuracy. The pinned unsigned branch compares MinPrec with 64
after truncating the mantissa.

```go
v, accuracy := big.NewFloat(1.5).Uint64()
fmt.Println(v, accuracy) // 1 Exact
```

The differential cases include this input and preserve the pinned
result. [Float conversion comparison](difftest/math/big/float-conversions/check.go)

### math/big: Rat.Float32 and Rat.Float64 can mark underflow exact

**Status** `PENDING_UPSTREAM_CONFIRMATION`

Johan Jansons previously reported this upstream, and @mauri870 opened
a PR to correct the exactness flag when conversion underflows to zero.
[Go issue #56164](https://github.com/golang/go/issues/56164) · [Go PR #61531](https://github.com/golang/go/pull/61531)

Go 1.27.0 on darwin/arm64. The documentation says the Boolean result
indicates whether the float represents the rational exactly.
Converting 2^-151 to binary32 and 2^-1076 to binary64 returns positive
zero with a true exactness flag. The final scale underflows after the
quotient stage sets the flag. The Go and Lean differential cases
preserve the observed result.

```go
x := new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 151))
fmt.Println(x.Float32()) // 0 true
x.SetFrac(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 1076))
fmt.Println(x.Float64()) // 0 true
```

[Comparisons](difftest/math/big/rat-ieee/check.go)

### math/big: Int.Divide can reuse the divisor before rounding

**Status** `FIXED_UPSTREAM`

@cuishuang reported the remainder aliasing bug and authored the upstream
fix, which preserves the divisor magnitude when either output aliases it.
[Go issue #80882](https://github.com/golang/go/issues/80882) · [Go CL 814621](https://go.dev/cl/814621) · [Go commit d8af7eb](https://go.googlesource.com/go/+/d8af7eb741df245a289f2b096d85e7417ed0b8b9)

Go 1.27.0 on darwin/arm64. A call with separate inputs and the divisor
as the remainder destination returns zero for the remainder of 1/2
under Round. Ties-to-even selects quotient zero and remainder one.
The direct call below returns nil for the unused quotient and zero for
the remainder. The helper preserves the divisor when it aliases the
quotient destination. It can reuse the same storage when the remainder
aliases the divisor.

```go
y := big.NewInt(2)
var q *big.Int
_, r := q.Divide(big.NewInt(1), y, y, big.Round)
fmt.Println(r.String()) // 0
```

The original `Round` reproducer has yet to be rerun on a Go build
containing the fix.

### math/big: shortest Float.Text can fail a same-precision round trip

**Status** `PENDING_UPSTREAM_CONFIRMATION`

@cristiangirlea reported the same round-trip failure for powers of two.
An upstream change proposes correcting the shortest decimal representation
for those values.
[Go issue #82994](https://github.com/golang/go/issues/82994) · [Go CL 860262](https://go.dev/cl/860262)

Go 1.27.0 on darwin/arm64. At precision four, the nearest-even Float
with exact value 32 formats as `30` with shortest `g` formatting.
Reading that text at the same precision yields 30. Reading `31` yields
32 because it is the true midpoint with the preceding Float value, 30.
The shortest formatter uses the symmetric interval [30, 34] around 32.
The lower midpoint differs from the symmetric bound where the exponent
changes. The comparison and reviewer fixture preserve pinned behavior.
Confirm whether same-precision round trips are intended at this boundary.

```go
x := new(big.Float).SetPrec(4).SetInt64(32)
text := x.Text('g', -1)
y, _ := new(big.Float).SetPrec(4).SetString(text)
fmt.Println(text, y.Text('f', 0), x.Cmp(y)) // 30 30 1
```

[Reviewer control](difftest/math/big/round-shortest/review/main.go)

### math/big: Int.Exp changes the inverse of a negative base

**Status** `FIXED_UPSTREAM`

Cristian Girlea (@cristiangirlea) contributed the fix. It prevents
`Int.Exp` from applying the original base's sign after substituting its
modular inverse. Gerrit merged the change and closed the GitHub PR.
[Go PR #82900](https://github.com/golang/go/pull/82900) · [Go CL 860581](https://go.dev/cl/860581)

Go 1.27.0 on darwin/arm64 returns 3 for `Exp(-2, -1, 5)`. The modular
inverse is 2. Multiplying the observed result by the base gives remainder
4 modulo 5, whereas an inverse gives remainder 1. The equivalent positive
base 3 produces 2.

The implementation takes the magnitude of the modular inverse, then applies
the original base's negative sign when the exponent is odd. For a nonzero
residue it subtracts that magnitude from the modulus.

```go
x, y, m := big.NewInt(-2), big.NewInt(-1), big.NewInt(5)
got := new(big.Int).Exp(x, y, m)
inverse := new(big.Int).ModInverse(x, m)
product := new(big.Int).Mod(new(big.Int).Mul(x, got), m)
sameClass := new(big.Int).Exp(big.NewInt(3), y, m)
fmt.Println(got, inverse, product, sameClass) // 3 2 4 2
```

[Registered exponent review control](difftest/math/big/int-exponent/review/main.go)

### math/big: Int.ModInverse documents a panic for accepted zero moduli

**Status** `CONFIRMED_UPSTREAM`

@FiloSottile reported the discrepancy upstream. The issue remains open
with the `NeedsFix` label. An earlier patch proposed returning `nil` for
every zero modulus and updating the documentation, avoiding new panics
for existing callers. Gerrit abandoned the change when its PR closed.
[Go issue #47606](https://github.com/golang/go/issues/47606) · [Abandoned Go CL 342211](https://go.dev/cl/342211)

The Go 1.27.0 comment says that a zero modulus causes a division-by-zero
panic. On darwin/arm64, a base of 1 returns 1 and a base of 2 returns nil
with the receiver unchanged. A base of −1 reaches the division-by-zero
panic during the initial reduction of the negative operand.

```go
for _, base := range []int64{1, 2, -1} {
	func() {
		defer func() {
			if p := recover(); p != nil {
				fmt.Println(base, p)
			}
		}()
		z := big.NewInt(17)
		fmt.Println(base, z.ModInverse(big.NewInt(base), new(big.Int)), z)
	}()
}
// 1 1 1
// 2 <nil> 17
// -1 division by zero
```

[Registered modular inverse review control](difftest/math/big/mod-inverse/review/main.go)

### math/big: Int.ProbablyPrime skips Miller–Rabin at MaxInt rounds

**Status** `CONFIRMED_UPSTREAM`

The upstream report credits zkao with finding the bug and @FiloSottile
with confirming it. The issue remains open with the `FixPending` label.
[Go issue #81491](https://github.com/golang/go/issues/81491)

On Go 1.27.0 darwin/arm64, `ProbablyPrime(math.MaxInt)` accepts 10877,
which is 73 × 149. `ProbablyPrime(0)` rejects it. The call adds one to
the requested round count before entering Miller–Rabin. At `MaxInt` the
count wraps negative, the round loop is skipped, and the Lucas test
alone accepts this composite.

```go
x := big.NewInt(73 * 149)
fmt.Println(x.ProbablyPrime(0), x.ProbablyPrime(math.MaxInt)) // false true
```

[Registered primality review control](difftest/math/big/miller-rabin/review/main.go)

### encoding/json/jsontext: AppendFloat emits invalid JSON for non-finite values

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that quotes non-finite values
as documented, including values that overflow when narrowed to float32.
[Go issue #83490](https://github.com/golang/go/issues/83490) · [Go PR #83491](https://github.com/golang/go/pull/83491)

On Go 1.27.0 darwin/arm64, `jsontext.AppendFloat` emits unquoted `NaN`,
`+Inf` and `-Inf` at both supported widths. Its documentation specifies
quoted strings, and `json.Valid` rejects all six observed outputs.
[Contract evidence and pinned replay](coverage/packages/encoding/json/jsontext/AppendFloat-contract.md)

### encoding/json/jsontext: typed Token.Int and Token.Uint omit range errors at overflow boundaries

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that reports `strconv.ErrRange`
at the inclusive overflow thresholds for float tokens, with regression
cases for `Float` and `Float32`.
[Go issue #83492](https://github.com/golang/go/issues/83492) · [Go PR #83493](https://github.com/golang/go/pull/83493)

On Go 1.27.0 darwin/arm64, `jsontext.Float(0x1p63).Int()` and
`jsontext.Float(0x1p64).Uint()` saturate and return nil errors. Decoded tokens
of the same integer values return saturated values and errors matching
`strconv.ErrRange`. The typed branch compares the float against an integer bound
that rounds up to the overflow boundary in the comparison.
[Contract evidence and pinned replay](coverage/packages/encoding/json/jsontext/Token-integer-range-contract.md)

### html/template: stripTags drops textarea text after a literal less-than sign

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that preserves literal
less-than signs and the text that follows them in `textarea` and `title`
elements. The patch limits the backward tag-start search to text-state
transitions.
[Go issue #83495](https://github.com/golang/go/issues/83495) · [Go PR #83496](https://github.com/golang/go/pull/83496)

On Go 1.27.0 darwin/arm64, rendering trusted HTML
`<textarea>a < b</textarea>` into a quoted attribute yields the value
`a `. The equivalent snippet with `&lt;` retains the full text. The
pinned RCDATA state transition stops at the closing tag, then
`stripTags` backs up to the preceding literal less-than sign and drops
the suffix. The public behavior reproduces. The intended compatibility
contract for extracting text from a trusted HTML value remains open.
[Contract evidence and pinned replay](coverage/packages/html/template/stripTags-rcdata-contract.md)
