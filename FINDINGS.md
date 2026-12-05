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

The project filed 31 issues and 38 pull requests in the Go repository. 9 patches landed through Gerrit and 29 remain open as of 2026-12-05. Each row represents one finding. The patch outcome links to the Gerrit review or landed commit.

| # | Finding | Go issue | Go PR | Patch outcome |
| ---: | --- | --- | --- | --- |
| 1 | [`TimeHistogram` hiding bucket zero](#internaltracetraceviewer-timehistogram-can-hide-its-first-populated-bucket) | [#83719](https://github.com/golang/go/issues/83719) | [#83720](https://github.com/golang/go/pull/83720) | Open |
| 2 | [driver.Int32 string bounds](#databasesqldriver-int32-applies-different-bounds-to-numeric-text) | [#83690](https://github.com/golang/go/issues/83690) | [#83691](https://github.com/golang/go/pull/83691) | Open · [CL 869825](https://go.dev/cl/869825) |
| 3 | [ascii85.Decode partial output](#encodingascii85decode-can-report-zero-bytes-after-writing-a-valid-block) | [#83687](https://github.com/golang/go/issues/83687) | [#83688](https://github.com/golang/go/pull/83688) | Open · [CL 869045](https://go.dev/cl/869045) |
| 4 | [`base64.NewDecoder` dropping a read error](#encodingbase64newdecoder-can-lose-an-underlying-reader-error) | [#83684](https://github.com/golang/go/issues/83684) | [#83685](https://github.com/golang/go/pull/83685) | Open · [CL 870022](https://go.dev/cl/870022) |
| 5 | [`hex.Dumper` after a write error](#encodinghex-dumper-can-panic-on-a-later-write-after-a-delegate-error) | [#83678](https://github.com/golang/go/issues/83678) | [#83679](https://github.com/golang/go/pull/83679) | Open · [CL 870102](https://go.dev/cl/870102) |
| 6 | [`ring.Ring.Unlink` at the integer limit](#containerring-ringunlink-can-overflow-its-movement-offset) | [#83673](https://github.com/golang/go/issues/83673) | [#83674](https://github.com/golang/go/pull/83674) | Open · [CL 870101](https://go.dev/cl/870101) |
| 7 | [`reflect.Type.Name` with brackets in struct tags](#reflect-typename-can-retain-the-package-qualifier-for-a-generic-type-with-a-bracket-in-a-struct-tag) | [#83635](https://github.com/golang/go/issues/83635) | [#83636](https://github.com/golang/go/pull/83636) | Open · [CL 869245](https://go.dev/cl/869245) |
| 8 | [`reflect.Type.CanSeq`](#reflect-typecanseq-returns-true-for-a-send-only-channel) | [#83633](https://github.com/golang/go/issues/83633) | [#83634](https://github.com/golang/go/pull/83634) | Open · [CL 868604](https://go.dev/cl/868604) |
| 9 | [`reflect.Value.Comparable`](#reflect-valuecomparable-accepts-zero-length-arrays-with-incomparable-aggregate-elements) | [#83631](https://github.com/golang/go/issues/83631) | [#83632](https://github.com/golang/go/pull/83632) | Open · [CL 869464](https://go.dev/cl/869464) |
| 10 | [`reflect.Value.String`](#reflect-valuestring-documents-a-lowercase-suffix-for-non-string-values) | — | [#83630](https://github.com/golang/go/pull/83630) | Open · [CL 869244](https://go.dev/cl/869244) |
| 11 | [`reflect.Value.Methods`](#reflect-valuemethods-does-not-panic-for-a-nil-empty-interface-value) | [#83628](https://github.com/golang/go/issues/83628) | [#83629](https://github.com/golang/go/pull/83629) | Open · [CL 868603](https://go.dev/cl/868603) |
| 12 | [`encoding/asn1` UTCTime offset during century correction](#encodingasn1-utctime-can-change-a-numeric-offset-during-century-correction) | [#83625](https://github.com/golang/go/issues/83625) | [#83626](https://github.com/golang/go/pull/83626) | Open · [CL 869622](https://go.dev/cl/869622) |
| 13 | [`regexp.Expand` documentation for leading-zero references](#regexp-expand-resolves-leading-zero-decimal-references-as-names) | — | [#83618](https://github.com/golang/go/pull/83618) | Open · [CL 869621](https://go.dev/cl/869621) |
| 14 | [`mvs.Graph.WalkBreadthFirst` on duplicate roots](#cmdgointernalmvs-graphwalkbreadthfirst-visits-duplicate-roots-more-than-once) | — | [#83617](https://github.com/golang/go/pull/83617) | Open · [CL 869463](https://go.dev/cl/869463) |
| 15 | [`bufio.Reader.UnreadRune` after an empty read](#bufio-readerunreadrune-accepts-an-unread-after-an-intervening-readslice) | [#83615](https://github.com/golang/go/issues/83615) | [#83616](https://github.com/golang/go/pull/83616) | [Landed](https://github.com/golang/go/commit/b57f2d2694f81e7666db532dc91a7891cd13e3c1) |
| 16 | [`compress/lzw.Reader.Close` with buffered output](#compresslzw-readerclose-can-leave-bytes-available-to-read) | [#83612](https://github.com/golang/go/issues/83612) | [#83613](https://github.com/golang/go/pull/83613) | Open · [CL 869462](https://go.dev/cl/869462) |
| 17 | [`bufio.Reader.Discard` and `WriteTo` with a pending error](#bufio-readerdiscard-and-readerwriteto-can-replace-a-pending-source-error) | [#83610](https://github.com/golang/go/issues/83610) | [#83611](https://github.com/golang/go/pull/83611) | Open · [CL 869103](https://go.dev/cl/869103) |
| 18 | [`image.Rectangle.Inset` at integer limits](#image-rectangleinset-can-overflow-for-well-formed-rectangles) | [#83599](https://github.com/golang/go/issues/83599) | [#83600](https://github.com/golang/go/pull/83600) | Open · [CL 869242](https://go.dev/cl/869242) |
| 19 | [`cmplx.Sqrt` on subnormal pure-imaginary inputs](#mathcmplx-sqrt-loses-the-smallest-imaginary-input-before-taking-the-square-root) | [#83596](https://github.com/golang/go/issues/83596) | [#83597](https://github.com/golang/go/pull/83597) | Open · [CL 869122](https://go.dev/cl/869122) |
| 20 | [`cmplx.Sqrt` on tiny negative imaginary components](#mathcmplx-sqrt-loses-the-sign-of-a-negative-imaginary-component-during-scaling) | [#83594](https://github.com/golang/go/issues/83594) | [#83595](https://github.com/golang/go/pull/83595) | Open · [CL 868823](https://go.dev/cl/868823) |
| 21 | [`cmplx.Sinh` and `cmplx.Cosh` near overflow](#mathcmplx-sinh-and-cosh-overflow-on-a-finite-real-axis-input) | [#83592](https://github.com/golang/go/issues/83592) | [#83593](https://github.com/golang/go/pull/83593) | Open · [CL 869361](https://go.dev/cl/869361) |
| 22 | [`go/token.File.Offset` and `File.Position` before the file start](#gotoken-fileoffset-can-return-the-end-offset-for-a-negative-position) | [#83586](https://github.com/golang/go/issues/83586) | [#83587](https://github.com/golang/go/pull/83587) | [Landed](https://github.com/golang/go/commit/00722f832c7efcc804240cd163da8d39543fa018) |
| 23 | [`go/types` and `types2` variadic signature validation for type-set unions](#gotypes-signature-constructors-accept-a-variadic-type-parameter-based-on-union-order) | [#83583](https://github.com/golang/go/issues/83583) | [#83584](https://github.com/golang/go/pull/83584) | [Landed](https://github.com/golang/go/commit/ce991fa8197ced012816b86d9f0f7c752c8b4701) |
| 24 | [`html/template.stripTags` on literal less-than signs in RCDATA](#htmltemplate-striptags-drops-textarea-text-after-a-literal-less-than-sign) | [#83495](https://github.com/golang/go/issues/83495) | [#83496](https://github.com/golang/go/pull/83496) | Open · [CL 868184](https://go.dev/cl/868184) |
| 25 | [`jsontext.Token.Int` and `Token.Uint` at overflow boundaries](#encodingjsonjsontext-typed-tokenint-and-tokenuint-omit-range-errors-at-overflow-boundaries) | [#83492](https://github.com/golang/go/issues/83492) | [#83493](https://github.com/golang/go/pull/83493) | Open · [CL 868106](https://go.dev/cl/868106) |
| 26 | [`jsontext.AppendFloat` on non-finite values](#encodingjsonjsontext-appendfloat-emits-invalid-json-for-non-finite-values) | [#83490](https://github.com/golang/go/issues/83490) | [#83491](https://github.com/golang/go/pull/83491) | Open · [CL 868183](https://go.dev/cl/868183) |
| 27 | [`math/big.Float.Parse` and `ParseFloat` on trailing input](#mathbig-floatparse-and-parsefloat-return-a-non-nil-float-on-trailing-input) | [#83483](https://github.com/golang/go/issues/83483) | [#83484](https://github.com/golang/go/pull/83484) | [Landed](https://github.com/golang/go/commit/abaf0cb5e2eaf4e095f2f56ff425003d8a588501) |
| 28 | [`math.Sinh` and `math.Cosh` near overflow](#mathsinh-and-mathcosh-overflow-before-halving-their-exponentials) | [#83480](https://github.com/golang/go/issues/83480) | [#83481](https://github.com/golang/go/pull/83481) | [Landed](https://github.com/golang/go/commit/29ec011007359056add816ea42798ba6534e77de) |
| 29 | [`strconv.IsGraphic` on negative runes](#strconv-isgraphic-accepts-negative-runes-with-graphic-low-bits) | [#83478](https://github.com/golang/go/issues/83478) | [#83479](https://github.com/golang/go/pull/83479) | [Landed](https://github.com/golang/go/commit/2300b88341ea917e18b4fed04d43daf301258879) |
| 30 | [`math.Exp` near the binary64 underflow midpoint](#mathexp-returns-zero-for-an-input-that-rounds-to-a-subnormal) | [#83460](https://github.com/golang/go/issues/83460) | [#83461](https://github.com/golang/go/pull/83461) | Open · [CL 867923](https://go.dev/cl/867923) |
| 31 | [`math.Exp2` near the binary64 underflow midpoint](#mathexp2-returns-zero-above-the-binary64-underflow-midpoint) | [#83457](https://github.com/golang/go/issues/83457) | [#83458](https://github.com/golang/go/pull/83458) | Open · [CL 867904](https://go.dev/cl/867904) |
| 32 | [`math.Hypot` near the overflow rounding midpoint](#mathhypot-returns-infinity-below-the-overflow-rounding-midpoint) | [#83455](https://github.com/golang/go/issues/83455) | [#83456](https://github.com/golang/go/pull/83456) | Open · [CL 868041](https://go.dev/cl/868041) |
| 33 | [`internal/dag.Graph.TransitiveReduction` retaining redundant edges](#internaldag-transitivereduction-can-retain-a-shortcut-in-a-closed-dag) | [#83444](https://github.com/golang/go/issues/83444) | [#83445](https://github.com/golang/go/pull/83445) | Open · [CL 867981](https://go.dev/cl/867981) |
| 34 | [`sort.SliceIsSorted` argument documentation](#sortsliceissorted-documents-a-panic-for-accepted-inputs) | — | [#83441](https://github.com/golang/go/pull/83441) | [Landed](https://github.com/golang/go/commit/e24cdbccd0f15c1d670990d26ed11fd550f3e9a8) |
| 35 | [`net/netip.Addr.Next` on the zero address](#netnetip-addrnext-changes-the-stored-bits-of-the-zero-addr) | [#83551](https://github.com/golang/go/issues/83551) | [#83440](https://github.com/golang/go/pull/83440) | [Landed](https://github.com/golang/go/commit/fbcaf99ac0b02fd6bfcaa7552cfb7c2ae767a227) |
| 36 | [`slices.Grow` nilness documentation](#slices-grow-nilness-differs-from-its-documentation) | — | [#83439](https://github.com/golang/go/pull/83439) | [Landed](https://github.com/golang/go/commit/1c286e8dd3084fe29b91337b5475e61a16490c81) |
| 37 | [`math.Ldexp` at the limits of `int`](#math-ldexp-reverses-overflow-and-underflow-at-int-extrema) | — | [#83438](https://github.com/golang/go/pull/83438) | Open · [CL 867901](https://go.dev/cl/867901) |
| 38 | [`math.Jn` near zeros of `J0`](#mathjn-can-return-infinity-near-a-zero-of-j0) | — | [#83437](https://github.com/golang/go/pull/83437) | Open · [CL 866063](https://go.dev/cl/866063) |

## Findings

### go/doc/comment: Smart-quote conversion depends on where a backtick run begins

**Status** `CONFIRMED_INTERNAL`

On Go 1.27.0 darwin/arm64, `comment.Parser.Parse` preserves five consecutive
backticks at the start of an ordinary paragraph. With the prefix `x `, it
preserves the first three and replaces the last two with a left smart quote.
The source's triple-backtick branch intends to skip the entire backtick run,
but indexes the remaining suffix with the absolute paragraph offset.
[Pinned parser source](https://github.com/golang/go/blob/go1.27.0/src/go/doc/comment/parse.go#L943-L954)

```go
var parser comment.Parser
run := strings.Repeat(string(rune(96)), 5)
for _, prefix := range []string{"", "x "} {
    paragraph := parser.Parse(prefix + run + " suffix").Content[0].(*comment.Paragraph)
    fmt.Printf("%q\n", paragraph.Text[0])
}
```

Observed output was five backticks followed by ` suffix` with the empty prefix,
and `x ` followed by three backticks, `“`, and ` suffix` with the second prefix.
The backtick run should remain unchanged in both positions.

### reflect: Type.Name can retain the package qualifier for a generic type with a bracket in a struct tag

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch finds the package separator before the type argument list.
[Go issue #83635](https://github.com/golang/go/issues/83635) · [Go PR #83636](https://github.com/golang/go/pull/83636) · [CL 869245](https://go.dev/cl/869245)

On Go 1.27.0 darwin/arm64, the name of `Box[int]` is `Box[int]`. When the
type argument is an anonymous struct with a tag containing an unmatched
`[` or `]`, `Type.Name` instead returns the full type string beginning with
`main.Box[`. The type is defined, and the documentation describes the result as
its name within its package.

The reverse scan counts brackets inside quoted tag text. In both cases its
bracket depth remains nonzero at the outer package separator, so it leaves the
qualifier in place. The pinned differential includes both cases and ordinary
generic names as controls. [Replay](difftest/reflect/type-name/check.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Name
```

### math/big: Float.Parse and ParseFloat return a non-nil Float on trailing input

**Status** `FIXED_UPSTREAM`

The fix returns a nil Float while preserving the detected base and trailing-input error.
[Go issue #83483](https://github.com/golang/go/issues/83483) · [Go PR #83484](https://github.com/golang/go/pull/83484) · [CL 868104](https://go.dev/cl/868104) · [Landed commit](https://github.com/golang/go/commit/abaf0cb5e2eaf4e095f2f56ff425003d8a588501)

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

**Status** `FIXED_UPSTREAM`

The fix rejects negative runes before narrowing to `uint16`.
[Go issue #83478](https://github.com/golang/go/issues/83478) · [Go PR #83479](https://github.com/golang/go/pull/83479) · [CL 868103](https://go.dev/cl/868103) · [Landed commit](https://github.com/golang/go/commit/2300b88341ea917e18b4fed04d43daf301258879)

Go 1.27.0 on darwin/arm64 returns true for `strconv.IsGraphic(-65376)`
and `strconv.IsGraphic(-2147483488)`. The Unicode category contract
check expects false and `unicode.IsGraphic` returns false for both. The
signed upper-bound check passes these negative inputs before a conversion
to `uint16` maps both to U+00A0. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/strconv/quote.go#L561-L580)

Run the original contract assertion from the repository root.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/print-classification/contract
```

[Contract evidence and pinned replay](coverage/packages/strconv/IsGraphic-contract.md)

### net/netip: Addr.Next changes the stored bits of the zero Addr

**Status** `FIXED_UPSTREAM`

The landed fix returns the zero Addr before incrementing its stored bits.
[Go issue #83551](https://github.com/golang/go/issues/83551) · [Go PR #83440](https://github.com/golang/go/pull/83440) · [CL 867803](https://go.dev/cl/867803) · [Landed commit](https://github.com/golang/go/commit/fbcaf99ac0b02fd6bfcaa7552cfb7c2ae767a227)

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

### internal/dag: TransitiveReduction can retain a shortcut in a closed DAG

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that visits source nodes in
topological order and adds a four-node regression test.
[Go issue #83444](https://github.com/golang/go/issues/83444) · [Go PR #83445](https://github.com/golang/go/pull/83445) · [CL 867981](https://go.dev/cl/867981)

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
[Go PR #83438](https://github.com/golang/go/pull/83438) · [CL 867901](https://go.dev/cl/867901)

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

**Status** `FIXED_UPSTREAM`

The documentation now says Grow returns nil exactly when the input slice is nil and the requested growth is zero.
[Go PR #83439](https://github.com/golang/go/pull/83439) · [CL 867921](https://go.dev/cl/867921) · [Landed commit](https://github.com/golang/go/commit/1c286e8dd3084fe29b91337b5475e61a16490c81)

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
[Go issue #83455](https://github.com/golang/go/issues/83455) · [Go PR #83456](https://github.com/golang/go/pull/83456) · [CL 868041](https://go.dev/cl/868041)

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
[Go issue #83457](https://github.com/golang/go/issues/83457) · [Go PR #83458](https://github.com/golang/go/pull/83458) · [CL 867904](https://go.dev/cl/867904)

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
[Go issue #83460](https://github.com/golang/go/issues/83460) · [Go PR #83461](https://github.com/golang/go/pull/83461) · [CL 867923](https://go.dev/cl/867923)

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

**Status** `FIXED_UPSTREAM`

The fix computes the halved exponential without overflowing the intermediate exponential.
[Go issue #83480](https://github.com/golang/go/issues/83480) · [Go PR #83481](https://github.com/golang/go/pull/83481) · [CL 868202](https://go.dev/cl/868202) · [Landed commit](https://github.com/golang/go/commit/29ec011007359056add816ea42798ba6534e77de)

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
independent mathematical outcomes for both signs.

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
[Go PR #83437](https://github.com/golang/go/pull/83437) · [CL 866063](https://go.dev/cl/866063)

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

**Status** `FIXED_UPSTREAM`

The fix enforces the documented slice requirement by panicking on nonslice inputs.
[Go PR #83441](https://github.com/golang/go/pull/83441) · [CL 867922](https://go.dev/cl/867922) · [Landed commit](https://github.com/golang/go/commit/e24cdbccd0f15c1d670990d26ed11fd550f3e9a8)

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
[Go issue #83490](https://github.com/golang/go/issues/83490) · [Go PR #83491](https://github.com/golang/go/pull/83491) · [CL 868183](https://go.dev/cl/868183)

On Go 1.27.0 darwin/arm64, `jsontext.AppendFloat` emits unquoted `NaN`,
`+Inf` and `-Inf` at both supported widths. Its documentation specifies
quoted strings, and `json.Valid` rejects all six observed outputs.
[Contract evidence and pinned replay](coverage/packages/encoding/json/jsontext/AppendFloat-contract.md)

### encoding/json/jsontext: typed Token.Int and Token.Uint omit range errors at overflow boundaries

**Status** `PENDING_UPSTREAM_CONFIRMATION`

We filed an upstream issue and opened a PR that reports `strconv.ErrRange`
at the inclusive overflow thresholds for float tokens, with regression
cases for `Float` and `Float32`.
[Go issue #83492](https://github.com/golang/go/issues/83492) · [Go PR #83493](https://github.com/golang/go/pull/83493) · [CL 868106](https://go.dev/cl/868106)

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
[Go issue #83495](https://github.com/golang/go/issues/83495) · [Go PR #83496](https://github.com/golang/go/pull/83496) · [CL 868184](https://go.dev/cl/868184)

On Go 1.27.0 darwin/arm64, rendering trusted HTML
`<textarea>a < b</textarea>` into a quoted attribute yields the value
`a `. The equivalent snippet with `&lt;` retains the full text. The
pinned RCDATA state transition stops at the closing tag, then
`stripTags` backs up to the preceding literal less-than sign and drops
the suffix. The public behavior reproduces. The intended compatibility
contract for extracting text from a trusted HTML value remains open.
[Contract evidence and pinned replay](coverage/packages/html/template/stripTags-rcdata-contract.md)

### go/types: signature constructors accept a variadic type parameter based on union order

**Status** `FIXED_UPSTREAM`

The fix rejects unsupported variadic type-set terms
regardless of their order in both `go/types` and the compiler’s `types2`.
[Go issue #83583](https://github.com/golang/go/issues/83583) · [Go PR #83584](https://github.com/golang/go/pull/83584) · [CL 869241](https://go.dev/cl/869241) · [Landed commit](https://github.com/golang/go/commit/ce991fa8197ced012816b86d9f0f7c752c8b4701)

Robert Griesemer acknowledged the report and reviewed the proposed fix.
[Maintainer response](https://github.com/golang/go/issues/83583#issuecomment-7353154761)

On Go 1.27.0 darwin/arm64, `NewSignature` and `NewSignatureType`
accept a variadic last parameter of type `T` constrained by
`~int | ~[]byte`. With the same two terms reversed, both constructors
panic with `got T, want variadic parameter of slice or string type`.
The documented common unnamed slice requirement and the append-specific
string and byte-slice allowance both exclude the integer term. Both
orders should be rejected.

The validator uses a nil slice both before examining any term and when
a term is unsupported. An unsupported leading term can therefore be
overwritten by the next valid term, while an unsupported later term
clears an already populated accumulator and stops the scan.

Run the Go-only contract probe from the repository root. It exits
unsuccessfully on the pinned version after reporting both term orders
for both constructors. The registered comparison separately checks the
pinned results, including the accepted invalid signature.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/go/types/new-signature -contract
```

[Contract probe and pinned comparison](difftest/go/types/new-signature/check.go)

### go/token: File.Offset can return the end offset for a negative position

**Status** `FIXED_UPSTREAM`

The fix clamps positions before subtracting the base and uses `File.Offset`
to compute the offset in `File.Position`.
[Go issue #83586](https://github.com/golang/go/issues/83586) · [Go PR #83587](https://github.com/golang/go/pull/83587) · [CL 869341](https://go.dev/cl/869341) · [Landed commit](https://github.com/golang/go/commit/00722f832c7efcc804240cd163da8d39543fa018)

Go 1.27.0 darwin/arm64 returns 4 from `File.Offset(token.Pos(math.MinInt))`
for a file with base 1 and size 4. The documentation says a position
before the file starts yields 0. Subtracting the base in a signed word
wraps to a positive value, which the subsequent clamp reduces to the
file's size.

The witness uses a synthetic negative `Pos` that a file set cannot
produce. The upstream fix covers that input.

Run the Go-only contract probe from the repository root. It exits with
status 1 on the pinned version after reporting the discrepancy. The
registered comparison separately checks the actual wrapping behavior.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/go/token/file-pos-offset -contract
```

[Contract probe and pinned comparison](difftest/go/token/file-pos-offset/check.go)

### math/cmplx: Sinh and Cosh overflow on a finite real-axis input

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch avoids premature overflow in the shared hyperbolic helper.
[Go issue #83592](https://github.com/golang/go/issues/83592) · [Go PR #83593](https://github.com/golang/go/pull/83593) · [CL 869361](https://go.dev/cl/869361)

Go 1.27.0 darwin/arm64 returns `(+Inf, NaN)` for both
`cmplx.Sinh(710+0i)` and `cmplx.Cosh(710+0i)`. At `-710+0i` their
real components are finite with magnitude word `0x7fe3e21a464507fa`,
and their imaginary components are zero. The real-axis identities
give finite real results for both signs and zero imaginary components.
The [scalar hyperbolic reference](#mathsinh-and-mathcosh-overflow-before-halving-their-exponentials)
rounds the magnitude at 710 to `0x7fe3e21a464507f9`.

The complex helper evaluates `Exp(x)` before halving it. At positive
710 this overflows, and the later multiplication of the hyperbolic
factor by `sin(0)` yields NaN. At negative 710 the helper instead
gets a finite dominant contribution from its half reciprocal. The
complex functions use this shared helper for large real arguments.

Run the Go-only contract probe from the repository root. It exits with
status 1 on the pinned version after reporting both signs for both
functions. The registered comparison retains the pinned results.
Confirm the intended finite-range guarantee and reproduce on another
native architecture before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/sinh-cosh -contract
```

[Contract probe and pinned comparison](difftest/math/cmplx/sinh-cosh/check.go)

### math/cmplx: Sqrt loses the smallest imaginary input before taking the square root

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch rescales tiny pure-imaginary inputs before halving them.
[Go issue #83596](https://github.com/golang/go/issues/83596) · [Go PR #83597](https://github.com/golang/go/pull/83597) · [CL 869122](https://go.dev/cl/869122)

Go 1.27.0 darwin/arm64 returns `(+0, +0)` and `(+0, -0)`
for `cmplx.Sqrt(complex(0, ±math.SmallestNonzeroFloat64))`.
The exact components have magnitude `2^-537 / sqrt(2)`, approximately
`1.5717277847026285e-162`, with the sign of the input on the imaginary
component. The pure-imaginary shortcut halves the smallest subnormal
before taking the square root. The half rounds to zero.

Run the Go-only contract probe from the repository root. It exits with
status 1 on the pinned version after reporting both signed inputs and
the related sign witness below. The registered comparison preserves
the pinned results. Reproduce on a second architecture before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/sqrt -contract
```

[Contract probe and comparison](difftest/math/cmplx/sqrt/check.go)

### math/cmplx: Sqrt loses the sign of a negative imaginary component during scaling

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch preserves the sign of the original imaginary component during rescaling.
[Go issue #83594](https://github.com/golang/go/issues/83594) · [Go PR #83595](https://github.com/golang/go/pull/83595) · [CL 868823](https://go.dev/cl/868823)

Go 1.27.0 darwin/arm64 returns a positive zero imaginary component
from `cmplx.Sqrt(complex(8, -math.SmallestNonzeroFloat64))`.
The documented sign rule requires a negative imaginary sign. The actual
imaginary magnitude rounds to zero, so the expected value is negative
zero. The scaled branch quarters the imaginary input, which rounds it
to negative zero. The final `b < 0` comparison is false for that zero.

The same [Go-only contract probe](difftest/math/cmplx/sqrt/check.go)
checks the signed zero and preserves the witness in the registered
comparison. Reproduce on a second architecture before triage.

### math/cmplx: Tan, Tanh and Cot return NaN in finite saturation cases

**Status** `POTENTIAL`

Go 1.27.0 darwin/arm64 returns `(0, NaN)` for `cmplx.Tan(complex(0, ±360))`,
`(NaN, 0)` for `cmplx.Tanh(complex(±360, 0))`, and `(0, NaN)` for
`cmplx.Cot(complex(0, ±360))`. The axis identities give
`Tan(iy) = i*tanh(y)`, `Tanh(y) = tanh(y)`, and `Cot(iy) = -i*coth(y) = -i/tanh(y)`.
The expected nonzero components round to unit magnitude.

Each function evaluates hyperbolic functions of the doubled argument.
Those rounded values overflow separately, and the final finite ratio
becomes an infinite value divided by an infinite value. The registered
comparisons preserve the pinned observations. Reproduce the results on
a second architecture before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/tan-tanh -contract
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/cot -contract
```

[Complex tangent comparison](difftest/math/cmplx/tan-tanh/check.go) · [Complex cotangent comparison](difftest/math/cmplx/cot/check.go)

### math/cmplx: Tanh returns complex infinity at rounded imaginary half-pi

**Status** `POTENTIAL`

Go 1.27.0 darwin/arm64 returns `(+Inf, +Inf)` for
`cmplx.Tanh(complex(0, ±float64(math.Pi/2)))`. The binary64 argument
differs from the mathematical pole. The identity
`tanh(iy) = i tan(y)` and the scalar tangent result give a zero
real component and a finite imaginary component near
`±1.6331239353195392e16`.

At these inputs the rounded cosine and hyperbolic cosine sum to zero.
The complex hyperbolic path then returns the complex infinity sentinel.
The circular tangent refines a small denominator before checking zero.
The same Go-only contract probe reports both signed inputs and exits
with status 1 on the pinned version. Reproduce on a second architecture
before triage.

[Contract probe and comparison](difftest/math/cmplx/tan-tanh/check.go)

### math/cmplx: Pow panics for zero base and a mixed NaN/infinity exponent

**Status** `POTENTIAL`

Go 1.27.0 darwin/arm64 panics with the string `"not reached"` for
`cmplx.Pow(0, complex(math.NaN(), math.Inf(1)))` and with negative imaginary
infinity. The same calls with a finite imaginary component return complex
NaN. The zero-base branch uses `cmplx.IsNaN`, which gives infinity
precedence, then tests whether the real component is zero, negative, or
positive. All three comparisons are false for NaN, making the final
panic reachable.

The documented special cases leave this mixed exponent unspecified.
Returning complex NaN would match the nearby zero-base NaN branch. The
comparison records the current panic. Reproduce on a second architecture
before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/pow -contract
```

[Contract probe and comparison](difftest/math/cmplx/pow/check.go)

### math/cmplx: Inverse circular and hyperbolic functions return infinity on finite axis inputs

**Status** `POTENTIAL`

Go 1.27.0 darwin/arm64 returns infinite components on the following
finite axis inputs. In each column `y` is positive.

| `y` | `Asin(iy)` | `Acos(iy)` | `Asinh(-y)` | `Acosh(iy)` |
| --- | --- | --- | --- | --- |
| `1e8` or `1e100` | `(0,+Inf)` | `(π/2,-Inf)` | `(-Inf,0)` | `(+Inf,π/2)` |
| `1e200` | `(0,-Inf)` | `(π/2,+Inf)` | `(+Inf,0)` | `(+Inf,-π/2)` |

The axis identities give `asin(iy) = i*asinh(y)`,
`acos(iy) = π/2 - i*asinh(y)`, and `acosh(iy) = asinh(y) + i*π/2`.
On the negative real axis, the complex `Asinh` agrees analytically
with scalar `asinh(-y)`. The scalar magnitudes are finite for all three
inputs and are approximately `19.11382792451231`, `230.95165647996453`,
and `461.2101657793691`.

For the first two magnitudes the general branches of `Asin` and
`Asinh` round `sqrt(1+y*y)` to `y`, so their logarithm receives zero
after subtraction. For the third, the square overflows and the
logarithm receives positive infinity. `Acos` and `Acosh` inherit the
loss from `Asin`. The comparisons preserve the pinned observations.
Reproduce on a second architecture before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/asin-acos -contract
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/asinh-acosh -contract
```

[Asin and Acos comparison](difftest/math/cmplx/asin-acos/check.go) · [Asinh and Acosh comparison](difftest/math/cmplx/asinh-acosh/check.go)

### math/cmplx: Atan and Atanh lose finite components near poles and at large arguments

**Status** `POTENTIAL`

Go 1.27.0 darwin/arm64 reproduces three discrepancies for
`Atan(x+i)` and the rotated input `Atanh(1-x*i)`. The contract
probe computes a finite reference by simplifying the two unit squares
in the real-phase formula and evaluating the ratio of norms with Hypot.

- At `x=±0x1p-30`, both functions return two NaNs. The exact
  denominator for the phase is `-x*x`. The subtraction in Go rounds
  it to zero and the general branch returns complex NaN. The reference
  for Atan is approximately `(±0.7853981636302789, 10.743781298679153)`.
- At `x=1e17`, Atan returns a real component near `-π/2` where
  the reference is near `+π/2`. The rounded half-angle reaches
  `+π/2` and the subsequent reduction subtracts π. The corresponding
  imaginary component of Atanh also reverses sign.
- At `x=±1e200`, both squared norms overflow, so Atan takes the
  logarithm of `Inf/Inf` and returns a NaN imaginary component. The
  reference imaginary component is near zero. Atanh carries the NaN
  into its real component.

The registered comparison preserves the pinned observations. Reproduce
on a second architecture before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/math/cmplx/atan-atanh -contract
```

[Contract probe and comparison](difftest/math/cmplx/atan-atanh/check.go)

### image: Rectangle.Inset can overflow for well-formed rectangles

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch computes each axis midpoint and half-width without integer overflow.
[Go issue #83599](https://github.com/golang/go/issues/83599) · [Go PR #83600](https://github.com/golang/go/pull/83600) · [CL 869242](https://go.dev/cl/869242)

Go 1.27.0 on darwin/arm64 moves the horizontal collapse point to `-2`
for `image.Rect(math.MaxInt-2, 0, math.MaxInt, 4).Inset(2)`. The original
horizontal midpoint is the representable value `math.MaxInt-1`. The
implementation adds both endpoints in an `int` before dividing by two.

On the same toolchain, `image.Rect(0, 0, 1, 1).Inset(math.MaxInt)`
returns reversed endpoints on both axes because `2*n` wraps and skips
the collapse branch. The `Rectangle` documentation says its methods
preserve well-formedness for well-formed inputs. The `Inset`
documentation describes collapse near the center. Both witnesses start
with well-formed bounds and representable original dimensions. The
remaining question is whether the contract is intended to exclude
intermediate arithmetic overflow even when the expected result fits.

Run the contract probe against the pinned version. It prints each
observed discrepancy and exits with status 1.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run difftest/image/rectangle-transforms/contract/main.go
```

[Contract probe](difftest/image/rectangle-transforms/contract/main.go) · [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/image/geom.go#L134)

### bufio: Reader.Discard and Reader.WriteTo can replace a pending source error

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch returns the pending source error before reading again.
[Go issue #83610](https://github.com/golang/go/issues/83610) · [Go PR #83611](https://github.com/golang/go/pull/83611) · [CL 869103](https://go.dev/cl/869103)

Go 1.27.0 darwin/arm64 loses a source error when the source's first
read returns one byte with a custom error and its next read returns
EOF. After `ReadByte` consumes the byte successfully, `Discard(1)`
reads the source again and returns `(0, io.EOF)`. In the same state,
`Peek(1)` returns the pending error without calling the source again.

With a destination that implements `io.Writer` alone, `WriteTo`
copies the byte and returns `(1, nil)` after two reads. The expected
results for Discard and WriteTo are `(0, injectedError)` and
`(1, injectedError)`, respectively, each after a single source call.
This follows the `io.Reader` convention of processing bytes before
reporting their accompanying error. Both methods call `fill` again
after the buffered byte has been consumed. The next read overwrites
the saved error. WriteTo also suppresses the replacement EOF.
Reproduce on a second architecture before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/bufio/reader-buffer -contract
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/bufio/reader-transfer -contract
```

[Discard comparison](difftest/bufio/reader-buffer/check.go) · [WriteTo comparison](difftest/bufio/reader-transfer/check.go)

### image: Point.Mod can lose congruence across the integer range

**Status** `POTENTIAL`

Go 1.27.0 on darwin/arm64 returns `(9223372036854775805,0)` for
`image.Pt(math.MinInt, 0).Mod(image.Rect(math.MaxInt-3, 0, math.MaxInt, 1))`.
The rectangle has width 3. Exact arithmetic gives a zero remainder for
the difference between the input x coordinate and the rectangle's left
edge, making `(9223372036854775804,0)` the congruent point in the rectangle.
The pinned implementation subtracts the left edge in an `int` before
taking the remainder. The subtraction wraps to 4, so the returned x
coordinate is one position too far right.

The documentation specifies both rectangle membership and congruence
modulo its size. The observed result is inside the rectangle. The
rectangle's dimensions and the expected point are representable. The
remaining question is whether the contract excludes intermediate
arithmetic overflow in this case.

The contract probe checks the offset with arbitrary-precision integers.
It prints the discrepancy and exits with status 1.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run difftest/image/point-mod-string/contract/main.go
```

[Contract probe](difftest/image/point-mod-string/contract/main.go) · [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/image/geom.go#L53)

### compress/lzw: Reader.Close can leave bytes available to Read

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch discards buffered output on close.
[Go issue #83612](https://github.com/golang/go/issues/83612) · [Go PR #83613](https://github.com/golang/go/pull/83613) · [CL 869462](https://go.dev/cl/869462)

Go 1.27.0 on darwin/arm64. The `(*Reader).Close` documentation says
future reads return an error. Compress `AB`, read one byte, and close
the reader. The next one-byte read returns `B` with `n = 1` and a nil
error. The following read returns `n = 0` and the closed error.
`Close` updates the stored error while `Read` handles pending output
first. An independent review should determine whether the contract or
the implementation should change. [Pinned Close](https://github.com/golang/go/blob/go1.27.0/src/compress/lzw/reader.go#L228-L233) · [Pinned Read](https://github.com/golang/go/blob/go1.27.0/src/compress/lzw/reader.go#L121-L133)

The pinned replay preserves the documented expectation and checks the
observed sequence. [Public API reproducer](difftest/compress/lzw/reader-state/testdata/close_contract_test.go)

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go test ./difftest/compress/lzw/reader-state/testdata/close_contract_test.go -run '^TestCloseWithBufferedLZWOutput$' -v
```

### bufio: Reader.UnreadRune accepts an unread after an intervening ReadSlice

**Status** `FIXED_UPSTREAM`

The landed fix invalidates the saved rune after `Read` or `ReadSlice` returns no data.
[Go issue #83615](https://github.com/golang/go/issues/83615) · [Go PR #83616](https://github.com/golang/go/pull/83616) · [CL 869123](https://go.dev/cl/869123) · [Landed commit](https://github.com/golang/go/commit/b57f2d2694f81e7666db532dc91a7891cd13e3c1)

Go 1.27.0 darwin/arm64 accepts `UnreadRune` after `ReadSlice` returned an
empty slice and EOF. A source returns `'A'` with EOF in one read.
`ReadRune` returns the byte as a rune, leaving EOF pending, and
`ReadSlice('\n')` reports the pending EOF. The following `UnreadRune`
returns nil, so another `ReadRune` returns `'A'` a second time.

The `UnreadRune` documentation says the most recent method must be
`ReadRune`. The expected outcome is `ErrInvalidUnreadRune` after the
intervening `ReadSlice`. Its empty-result branch preserves the saved
rune width and does not change the read index. Reproduce on a second
architecture before triage.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/bufio/reader-runes -contract
```

[Contract probe and comparison](difftest/bufio/reader-runes/check.go)

### cmd/go/internal/mvs: Graph.WalkBreadthFirst visits duplicate roots more than once

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch skips roots that are already enqueued.
[Go PR #83617](https://github.com/golang/go/pull/83617) · [CL 869463](https://go.dev/cl/869463)

Go 1.27.0 on darwin/arm64. The documentation promises one callback per
non-`none` module version. Construct a graph with the same
non-`none` module version twice in the root slice and no requirements.
The callback receives that version twice. Initial queue construction
appends every root occurrence, while edge discovery checks whether the
version was already enqueued. `Graph.BuildList` explicitly handles
duplicate roots. Independent review should confirm whether the traversal
contract should extend to that input.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/cmd/go/internal/mvs/graph.go#L116-L175)

The in-package replay preserves the one-callback expectation and checks
the observed two callbacks. [Replay fixture](difftest/cmd/go/internal/mvs/graph-traversal/testdata/traversal_test.go)

```sh
make diff TARGET=cmd/go/internal/mvs PACKAGE=cmd/go/internal/mvs SYMBOL=Graph.WalkBreadthFirst
```

### regexp: QuoteMeta preserves invalid UTF-8 that Compile rejects

**Status** `DISMISSED`

The same behavior was reported and closed as working as intended on
June 11, 2015. The maintainer pointed to the package documentation,
which defines regexp characters as UTF-8-encoded code points.
[Go issue #11173](https://github.com/golang/go/issues/11173) · [Maintainer response](https://github.com/golang/go/issues/11173#issuecomment-111272689)

Go 1.27.0 darwin/arm64 returns `"x\xff\\.y"` for
`regexp.QuoteMeta("x\xff.y")`. Compiling the result fails with an
invalid UTF-8 parse error. The QuoteMeta documentation says the
result matches the literal text and gives no UTF-8 precondition.
Its byte loop preserves the invalid byte, and the regexp parser
rejects it. The comparison still checks exact quoting for arbitrary
bytes and checks compilability and literal matching for valid UTF-8.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/regexp/text -contract
```

[Contract probe and comparison](difftest/regexp/text/check.go)

### image/draw: Draw can panic on noncomparable image values

**Status** `POTENTIAL`

Go 1.27.0 on darwin/arm64. A value type wrapping `*image.RGBA` and
containing a slice implements the documented source and destination
interfaces. Copying one pixel between separate images of that value
type with `Draw` and `Src` panics during the interface comparison in
`processBackward`. Passing pointers to the same wrappers copies the
pixel. Independent review should confirm whether the draw contract
requires support for noncomparable image values.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/image/draw/draw.go#L103-L116)

The pinned replay preserves the expected successful copy and verifies the
observed panic. [Public API reproducer](difftest/image/draw/helpers/testdata/incomparable_test.go)

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go test ./difftest/image/draw/helpers/testdata/incomparable_test.go -run '^TestDrawWithIncomparableImages$' -v
```

### regexp: Expand resolves leading-zero decimal references as names

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed documentation change explains that leading-zero references
such as `$01` are treated as capture names. It updates an existing report
about expansion rules. [Go issue #40329](https://github.com/golang/go/issues/40329) · [Go PR #83618](https://github.com/golang/go/pull/83618) · [CL 869621](https://go.dev/cl/869621)

Go 1.27.0 darwin/arm64 expands `"$01|$1|${01}|${1}"` to
`"a|b|a|b"` for the expression `(b)(?P<01>a)` and input `"ba"`.
The documentation says purely numeric names refer to submatch indices.
Reading `01` as decimal index 1 gives `"b|b|b|b"`.

The pinned extractor explicitly rules out leading zeros in numeric
references and sends `01` to named capture lookup. The comparison
preserves the current results. Confirm whether the intended decimal
syntax excludes leading zeros before treating this as an implementation
defect.

```sh
GOWORK=off GOTOOLCHAIN="go$(cat .go-version)" go run ./difftest/regexp/expand -contract
```

[Contract probe and comparison](difftest/regexp/expand/check.go)

### image: Paletted.Opaque panics with an unused 257th palette entry

**Status** `POTENTIAL`

Go 1.27.0 on darwin/arm64 accepts a 257-entry palette in
`image.NewPaletted`. A one-pixel image created with that palette contains
index zero and its palette entry is fully opaque. `Opaque` panics with
`index out of range [256] with length 256` while visiting the unused 257th
entry. The implementation uses a 256-entry array for the presence map but
iterates over the entire supplied palette.

The constructor documentation states no size limit. Pixel indices are
`uint8`, so an implicit 256-entry limit may have been intended. The
witness uses only an addressable palette entry. The remaining question is
whether passing the larger palette violates an implicit precondition.

The probe prints the discrepancy and exits with status 1.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run difftest/image/paletted-mutate/contract/main.go
```

[Contract probe](difftest/image/paletted-mutate/contract/main.go) · [Pinned Opaque implementation](https://github.com/golang/go/blob/go1.27.0/src/image/image.go#L1258)

### image: NewYCbCr can allocate no chroma for an in-bounds pixel at a negative origin

**Status** `POTENTIAL`

Go 1.27.0 on darwin/arm64 accepts `image.Rect(-1, 0, 0, 1)` with
`YCbCrSubsampleRatio422`. The resulting image has one luma sample and zero
samples in each chroma plane. Its only in-bounds point, `(-1, 0)`, maps to
chroma index zero. Reading that point via `YCbCrAt` panics with
`index out of range [0] with length 0`.

The size calculation uses `(Max.X+1)/2 - Min.X/2`. Both terms round
toward zero for this rectangle. Allocating one chroma cell would cover
the offset computed by `COffset`. The rectangle is well formed, and the
constructor documentation states no nonnegative-origin requirement.
Check another architecture and whether an origin restriction was intended.

The probe prints the dimensions and discrepancy and exits with status 1.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run difftest/image/ycbcr-access/contract/main.go
```

[Contract probe](difftest/image/ycbcr-access/contract/main.go) · [Pinned sizing and constructor](https://github.com/golang/go/blob/go1.27.0/src/image/ycbcr.go#L147)

### encoding/asn1: UTCTime can change a numeric offset during century correction

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The upstream report also reproduces the offset change in the certificate
`NotBefore` value returned by `x509.ParseCertificate`. The proposed patch
preserves the numeric offset during century correction.
[Go issue #83625](https://github.com/golang/go/issues/83625) · [Go PR #83626](https://github.com/golang/go/pull/83626) · [CL 869622](https://go.dev/cl/869622)

Go 1.27.0 on darwin/arm64. The UTCTime content
`550423191933+0200` denotes 1955-04-23 19:19:33 at +0200, or
17:19:33 UTC. `asn1.Unmarshal` returns that instant when
`time.Local` is UTC. With `time.Local` set to the pinned
`Europe/Amsterdam` timezone, it returns 1955-04-23 19:19:33 at
+0100, or 18:19:33 UTC, with no error. The initial `time.Parse`
matches the +0200 offset to the local zone in 2055.
`parseUTCTime` then subtracts 100 calendar years using that zone,
which recomputes the offset from its 1955 rules. Independent review
should confirm the expected handling of explicit numeric offsets in
the accepted UTCTime layout.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/encoding/asn1/asn1.go#L336-L361)

The pinned replay preserves the explicit-offset expectation, checks the
control under UTC, and verifies the observed one-hour discrepancy using
the timezone data bundled with the pinned Go toolchain.
[Public API reproducer](difftest/encoding/asn1/time-values/testdata/utc_location_test.go)

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go test ./difftest/encoding/asn1/time-values/testdata/utc_location_test.go -run '^TestUTCTimeLocalOffsetReplay$' -v
```

### runtime: parseByteCount accepts signs outside its documented grammar

**Status** `DISMISSED`

Go's original parser test explicitly accepts `-0`. The grammar in
the internal source comment is narrower than the public `GOMEMLIMIT`
documentation, which describes a numeric byte value with an optional unit
suffix. Rejecting signs would cause currently valid configurations to
fail at startup. [Original parser and test](https://go.googlesource.com/go/+/0feebe6eb594e28c29022c65ffcd2ae0e8bebac7%5E%21/) · [Go runtime documentation](https://pkg.go.dev/runtime#hdr-Environment_Variables)

The follow-up report reproduced both forms on Go 1.27.4 and Go master.
`GOMEMLIMIT=+1GiB` sets a 1 GiB limit and `GOMEMLIMIT=-0` sets a zero
limit. The report flags that the decimal-value parser rewrite in CL 733820
would reject both forms. [Go issue #76923](https://github.com/golang/go/issues/76923) · [Compatibility comment on CL 733820](https://go-review.googlesource.com/c/go/+/733820/comment/7de6c9a4_e4d350c8/)

Go 1.27.0 on darwin/arm64. The comment specifies
`^[0-9]+(([KMGT]i)?B)?$`, which rejects a leading plus or minus sign.
Direct calls returned the following results.

| Input | Expected from grammar | Observed `(value, ok)` |
| --- | --- | --- |
| `+1` | `(0, false)` | `(1, true)` |
| `+1B` | `(0, false)` | `(1, true)` |
| `+1KiB` | `(0, false)` | `(1024, true)` |
| `-0` | `(0, false)` | `(0, true)` |
| `-0B` | `(0, false)` | `(0, true)` |
| `-0MiB` | `(0, false)` | `(0, true)` |

The parser delegates decimal conversion to signed `ParseInt` and rejects
negative numeric results. Positive values with a leading plus sign and
zeros with a leading minus sign pass that check. The replay holds the
documented grammar and observed behavior separately. It also checks
`0`, `1KiB`, and `-1KiB` as controls. [Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/runtime/string.go#L403-L477) · [Go-only replay](difftest/runtime/debug-parsers/testdata/debug_parsers_test.go)

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/debug-parsers -contract-replay
```

### reflect: Value.Comparable accepts zero-length arrays with incomparable aggregate elements

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch checks the array type after checking its elements.
[Go issue #83631](https://github.com/golang/go/issues/83631) · [Go PR #83632](https://github.com/golang/go/pull/83632) · [CL 869464](https://go.dev/cl/869464)

On Go 1.27.0 darwin/arm64, `reflect.ValueOf([0]struct{ S []int }{}).Comparable()`
returns true even though the array type is incomparable and comparing the
Value with itself using Value.Equal panics. The same results hold for
`[0][1][]int{}`. A direct slice element, `[0][]int{}`, reports false
from both comparability queries. A comparable struct element,
`[0]struct{ N int }{}`, reports true from both and compares equal to itself.

The Value.Comparable documentation promises that a true result rules out a
panic from Value.Equal. The implementation walks actual array elements for
struct, array, and interface element kinds and returns true for an empty
walk. Value.Equal checks the element type's comparability for length zero.
[Value.Comparable contract and branch](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3299-L3335) · [Value.Equal empty-array branch](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3378-L3391)

```go
package main

import (
	"fmt"
	"reflect"
)

func main() {
	v := reflect.ValueOf([0]struct{ S []int }{})
	fmt.Println(v.Type().Comparable(), v.Comparable())
	fmt.Println(v.Equal(v))
}
```

With `GOTOOLCHAIN=go1.27.0`, this prints `false true` and panics with
`reflect.Value.Equal: values of type [0]struct { S []int } are not comparable`.

Replay both failing contracts and the two controls from the repository root.
The replay asserts the observed Go 1.27.0 behavior.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./coverage/packages/reflect/controls/comparable-zero-length
```

[Go replay](coverage/packages/reflect/controls/comparable-zero-length/main.go)

### reflect: Value.Methods does not panic for a nil empty interface value

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch checks for a nil interface before returning the iterator.
[Go issue #83628](https://github.com/golang/go/issues/83628) · [Go PR #83629](https://github.com/golang/go/pull/83629) · [CL 868603](https://go.dev/cl/868603)

On Go 1.27.0 darwin/arm64, calling `Value.Methods` on a Value
representing a nil empty interface returns an iterator that completes
without yielding or panicking. The documentation promises a panic for
nil interface Values. For a nil interface with a method, construction
also returns normally, but traversal panics with
`reflect: Method on nil interface value` before yielding.
[Pinned implementation and contract](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L2671-L2692)

The implementation reads the type and method count before returning
the iterator. The nil check happens when traversal calls `Value.Method`.
A zero-method interface never reaches that call.

```go
var value any
methods := reflect.ValueOf(&value).Elem().Methods()
for range methods {
    panic("unexpected method")
}
// Go 1.27.0 reaches this point without panicking.
```

The [differential comparison](difftest/reflect/value-methods-iter/check.go)
and [independent Go control](coverage/packages/reflect/controls/Value.Methods/main.go)
exercise construction and traversal separately.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Methods
```

### reflect: Value.Seq2 on an array pointer panics on a second traversal

**Status** `PENDING_UPSTREAM_CONFIRMATION`

Go issue #83570 already reports this behavior, and PR #83577 proposes
keeping the dereferenced array local to each traversal. The PR is open.
[Go issue #83570](https://github.com/golang/go/issues/83570) · [Go PR #83577](https://github.com/golang/go/pull/83577)

On Go 1.27.0 darwin/arm64, the first traversal of an iterator over a
pointer to a two-element array yields both elements, or one when the
callback stops early. In either case, traversing that same iterator
again panics with `reflect: call of reflect.Value.Elem on array Value`
before yielding. Iterators over the array value and a slice of the
array both yield two elements on the second traversal. The pointer
iterator assigns the array to its captured receiver during traversal,
so the next traversal calls `Elem` on an array.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/iter.go#L133-L153)

```go
values := [2]string{"a", "b"}
sequence := reflect.ValueOf(&values).Seq2()
for range sequence {
    break
}
for range sequence {
    // The pinned implementation panics before yielding.
}
```

The [differential comparison](difftest/reflect/value-seq2/check.go)
checks repeated traversal after both complete runs and early stops.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Seq2
```

### reflect: Value.String documents a lowercase suffix for non-string values

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch corrects the documented format to `<T Value>`,
matching the implementation and existing Go tests.
[Go PR #83630](https://github.com/golang/go/pull/83630) · [CL 869244](https://go.dev/cl/869244)

On Go 1.27.0 darwin/arm64, `reflect.ValueOf(42).String()` returns
`"<int Value>"`. The doc comment specifies the pattern `"<T value>"`,
with lowercase `value`. A named integer also returns the uppercase
suffix. Calling `String` on a Value holding a string still returns the
underlying string. [Pinned comment and implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L2448-L2468)

The [differential comparison](difftest/reflect/string-non-string/check.go)
checks the exact helper and the public integer case.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.stringNonString
```

### reflect: Type.CanSeq returns true for a send-only channel

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch limits channel support to types that permit receiving.
[Go issue #83633](https://github.com/golang/go/issues/83633) · [Go PR #83634](https://github.com/golang/go/pull/83634) · [CL 868604](https://go.dev/cl/868604)

On Go 1.27.0 darwin/arm64, `reflect.TypeFor[chan<- int]().CanSeq()`
returns true, but iterating the corresponding Value panics with
`reflect: recv on send-only channel` before yielding. On the same
closed buffered channel, the receive-only Value reports true and yields
the queued element. [Pinned CanSeq contract](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L270-L276) · [CanSeq implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L904-L917) · [Channel iterator](https://github.com/golang/go/blob/go1.27.0/src/reflect/iter.go#L107-L114)

```go
channel := make(chan int, 1)
channel <- 7
close(channel)
value := reflect.ValueOf((chan<- int)(channel))
fmt.Println(value.Type().CanSeq()) // true
for range value.Seq() {
    // The pinned implementation panics before yielding.
}
```

The [CanSeq comparison](difftest/reflect/type-can-seq/check.go) includes
the pinned send-only traversal as a Go-only control.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.CanSeq
```

### container/ring Ring.Unlink can overflow its movement offset

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch advances one node after moving by the requested count.
[Go issue #83673](https://github.com/golang/go/issues/83673) · [Go PR #83674](https://github.com/golang/go/pull/83674) · [CL 870101](https://go.dev/cl/870101)

In the pinned Go 1.27.0 source, the contract removes the positive
remainder of the requested count and ring length. The implementation
adds one to the count before calling `Move`. On darwin/arm64, with a
three-node ring and the maximum signed `int` count, the contract
predicts one removed node and two nodes remaining at the receiver.
The signed addition instead wraps to the minimum signed `int`.
The corresponding cyclic offset predicts that the receiver keeps all
three nodes. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/container/ring/ring.go#L39-L57)
· [Unlink contract and implementation](https://github.com/golang/go/blob/go1.27.0/src/container/ring/ring.go#L104-L112)

A bounded source projection on the pinned toolchain checked the two
offsets below and observed receiver lengths two and three, respectively.

```go
n := math.MaxInt
for _, offset := range []int{n%3 + 1, (n + 1) % 3} {
    r := ring.New(3)
    r.Link(r.Move(offset))
    fmt.Println(r.Len())
}
```

This checks the signed arithmetic and final link effect. A direct
pinned call would need to traverse the ring for the full wrapped
offset. The direct result remains unobserved, and a source-level
equivalence proof for the skipped iterations is still needed to
confirm the discrepancy. The scoped differential exercises bounded
initialized-ring offsets. [Comparison](difftest/container/ring/ring-operations/check.go)
· [Review](coverage/packages/container/ring/Ring.Unlink.md)

### encoding/hex Dumper can panic on a later write after a delegate error

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch retries the pending ASCII column before accepting more input.
[Go issue #83678](https://github.com/golang/go/issues/83678) · [Go PR #83679](https://github.com/golang/go/pull/83679) · [CL 870102](https://go.dev/cl/870102)

On pinned Go 1.27.0 darwin/arm64, a bounded local fixture supplied an
in-memory writer that succeeds except on the ASCII-column write of the
first full line. The first call to the dumper returned a count of 16
and the injected error. The next call panicked with an index of 18 in
an array of length 18. The first error leaves the current-line count at
16. A later write can continue incrementing that count without flushing
the line. [Pinned dumper implementation](https://github.com/golang/go/blob/go1.27.0/src/encoding/hex/hex.go#L238-L319)

```go
type transientWriter struct{ calls int }

func (w *transientWriter) Write(p []byte) (int, error) {
    w.calls++
    if w.calls == 18 {
        return 0, errors.New("injected ASCII column error")
    }
    return len(p), nil
}

// Run locally under Go 1.27.0. Imports: encoding/hex, errors, fmt.
func main() {
    d := hex.Dumper(new(transientWriter))
    fmt.Println(d.Write([]byte("abcdefghijklmnop")))
    defer func() { fmt.Println(recover()) }()
    d.Write([]byte("qrs"))
}
```

If reuse is supported, the later call should return a normal
write count and error rather than panic. Dumper's documentation does
not specify that an underlying error terminates the stream, and the
general Writer documentation does not expressly promise reuse after an
error. Whether continuation is supported remains unresolved. The
scoped evidence covers the first call's retained state and leaves
subsequent writes from that state outside the claim.
[Writer documentation](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L90-L101)
· [Comparison](difftest/encoding/hex/dump/check.go)
· [Scoped review](coverage/packages/encoding/hex/dumper.Write.md)

### strconv.ParseInt omits a range error for out-of-range negative one-bit integers

**Status** `PENDING_UPSTREAM_CONFIRMATION`

An existing upstream issue reproduces the same one-bit overflow and carries
the `FixPending` label. The open patch preserves `ParseUint`'s range error
for negative inputs, including when the saturated magnitude equals the
signed cutoff.
[Go issue #83263](https://github.com/golang/go/issues/83263) · [Go PR #83281](https://github.com/golang/go/pull/83281) · [CL 865009](https://go.dev/cl/865009)

Go 1.27.0 and Go 1.27.4 on darwin/arm64 both return `(-1, nil)` from
`strconv.ParseInt("-2", 10, 1)`. The signed one-bit range is −1 through 0.
The pinned documentation specifies a saturated value and `ErrRange` when
the input value does not fit. The neighboring inputs `"-1"` and `"1"`
return `(-1, nil)` and `(0, ErrRange)`, respectively.

The internal parser strips the sign and calls `ParseUint` with the same
one-bit width. The unsigned parse of `"2"` produces 1 with `ErrRange`.
The signed branch then compares that saturated magnitude with the
negative cutoff of 1 and returns success on equality.

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.ParseInt("-2", 10, 1)
	fmt.Printf("n=%d err=%v range=%t\n", n, err, errors.Is(err, strconv.ErrRange))
}
```

The pinned result is `n=-1 err=<nil> range=false`.


### `encoding/base64.NewDecoder` can lose an underlying reader error

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch preserves the source error when a read returns only newlines.
[Go issue #83684](https://github.com/golang/go/issues/83684) · [Go PR #83685](https://github.com/golang/go/pull/83685) · [CL 870022](https://go.dev/cl/870022)

On Go 1.27.0 darwin/arm64, a reader returns CR/LF and a sentinel error
in the same read, then returns EOF. The public Base64 decoder returns
`(0, io.EOF)` after two reads. The sentinel is lost when the newline
filter retries after discarding all the bytes. The expected behavior
under investigation is to surface the first error after processing the
bytes from that read, so a failed source is distinguishable from a clean
end of stream. The fixture pins the observed behavior. Upstream intent
and the compatibility impact of preserving the first error still need review.
[Reproducer](difftest/encoding/base64/filter/testdata/filter_test.go)

```sh
make diff TARGET=encoding/base64 PACKAGE=encoding/base64 SYMBOL=newlineFilteringReader.Read
```


### `encoding/base32.DecodeString` can accept garbage after the final padding

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The first case in the existing upstream report describes the same behavior.
The proposed fix rejects trailing data after padding. The project stopped
after finding the existing report and patch.
[Go issue #82616](https://github.com/golang/go/issues/82616) · [CL 854825](https://go.dev/cl/854825)

On Go 1.27.0 darwin/arm64, `base32.StdEncoding.DecodeString("MY======!")`
and the same input with two exclamation marks return `"f", nil`. With
three exclamation marks the call returns no bytes and `CorruptInputError(2)`.
The expected behavior under investigation is to reject non-newline bytes
after a complete padded message, since the public decoder documents a
corruption error for malformed input. The fixture pins the observed
boundary. Upstream intent and compatibility implications remain open.
[Reproducer](difftest/encoding/base32/decode/testdata/decode_test.go)

```sh
make diff TARGET=encoding/base32 PACKAGE=encoding/base32 SYMBOL=Encoding.DecodeString
```

### `encoding/base32.NewDecoder` can stall or panic after a raw fragment

**Status** `PENDING_UPSTREAM_CONFIRMATION`

An open upstream report describes the same premature end-of-message
decision after a short read in an unpadded stream. Its proposed fix keeps
partial quanta buffered. A project comment describes the stall and panic
and requests a regression test that reads again after the error. The two
pinned cases still need verification against the patch.
[Go issue #80704](https://github.com/golang/go/issues/80704) · [Project comment](https://github.com/golang/go/issues/80704#issuecomment-7414183289) · [CL 810100](https://go.dev/cl/810100)

CL 854845 is linked to the separate error-offset report in #82616.
[Go issue #82616](https://github.com/golang/go/issues/82616) · [CL 854845](https://go.dev/cl/854845)

On Go 1.27.0 darwin/arm64, a raw standard decoder reading
`"AAAAAAAAAAAAAA"` from a source that returns at most four bytes per
call can reach a zero-length source request while two encoded bytes
remain. The public read destination lengths are 2, 0, 3, and 2. Earlier
calls leave eight encoded bytes buffered after an end-of-message check.
The fourth call asks the source to read into the empty remainder of an
eight-byte window. A source returning `(0, nil)` for that request is
called repeatedly without progress. The fixture returns
`io.ErrNoProgress` on the first such request to bound the replay.
A second fixture uses 22 ASCII A bytes, a five-byte source chunk limit,
and destination lengths 5, 0, 6, and 5. The final read panics with a
slice-bounds error after earlier calls leave ten encoded bytes buffered
for an eight-byte read window. The expected behavior under investigation
is for the decoder to return data or an error without stalling or panicking.
Upstream intent and compatibility implications remain open.
[Reproducer](difftest/encoding/base32/stream-decoder/testdata/stream_decoder_test.go)

```sh
make diff TARGET=encoding/base32 PACKAGE=encoding/base32 SYMBOL=decoder.Read
```

### `encoding/ascii85.Decode` can report zero bytes after writing a valid block

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch reports output written before invalid input and lets
the stream decoder return buffered output before the error.
[Go issue #83687](https://github.com/golang/go/issues/83687) · [Go PR #83688](https://github.com/golang/go/pull/83688) · [CL 869045](https://go.dev/cl/869045)

On Go 1.27.0 darwin/arm64, decoding `"z~"` with an eight-byte
destination and flushing enabled writes four zero bytes, then returns
`(0, 0, CorruptInputError(1))`. The doc comment says that invalid
input returns the number of bytes successfully written. This fixture
pins the mismatch between the returned count and the visible writes.
Upstream intent and compatibility implications remain open.
[Reproducer](difftest/encoding/ascii85/decode/check.go)

```sh
make diff TARGET=encoding/ascii85 PACKAGE=encoding/ascii85 SYMBOL=Decode
```

### `internal/coverage/slicewriter.WriteSeeker.Read` repeatedly returns no progress at EOF

**Status** POTENTIAL

On Go 1.27.0 darwin/arm64, three reads with a nonempty destination
from an empty `WriteSeeker` each return `(0, nil)`. The same return
path applies once the cursor reaches the end of a nonempty payload.
The expected behavior under investigation is to report EOF when no
bytes remain. Generic reader consumers that retry `(0, nil)` can
otherwise loop. The replay is bounded. Existing callers and upstream
intent still need review.
[Reproducer](difftest/internal/coverage/slicewriter/state/testdata/state_test.go)

```sh
make diff TARGET=internal/coverage/slicewriter PACKAGE=internal/coverage/slicewriter SYMBOL=WriteSeeker.Read
```

## internal/coverage/encodecounter AppendSegment carries the previous function count into the next segment

**Status** CONFIRMED_INTERNAL

On Go 1.27.0, darwin/arm64, a fresh counter writer emitted one function
through `Write` and one through `AppendSegment`. After reading the first
function and advancing to the second segment, the decoder returned 2
from `NumFunctionsInSegment`. The current segment contains one function,
so its count should be 1. The check reproduces the discrepancy with both
raw and ULEB128 counters.

`AppendSegment` recreates the string table but retains the segment
header's `FcnEntries`. Each visitor callback increments that field, and
`patchSegmentHeader` writes the cumulative count into the new header.
The decoder uses the field as the count for the current segment. The
reproducer stops after reading the reported count.

Reproduce from the repository root with:

```sh
make diff TARGET=internal/coverage/encodecounter PACKAGE=internal/coverage/encodecounter SYMBOL=CoverageDataWriter.AppendSegment
```

The check logs `second segment reports 2 functions after its visitor
emitted exactly 1` for both flavors while the pinned behavior persists.
[Reproducer](difftest/internal/coverage/encodecounter/segments/testdata/segments_test.go)

## database/sql/driver Int32 applies different bounds to numeric text

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch applies the int32 range to numeric strings.
[Go issue #83690](https://github.com/golang/go/issues/83690) · [Go PR #83691](https://github.com/golang/go/pull/83691) · [CL 869825](https://go.dev/cl/869825)

On Go 1.27.0, darwin/arm64, `driver.Int32.ConvertValue("2147483648")`
returned `int64(2147483648)` with no error. The same converter rejected
`int64(2147483648)`. The documentation describes respecting int32 limits,
but the string branch applies only the native `int` bounds through
`strconv.Atoi`. Check whether maintaining the existing string behavior is
intentional and the documentation should be clarified.

Reproduce with
`make diff TARGET=database/sql/driver PACKAGE=database/sql/driver SYMBOL=int32Type.ConvertValue`.
[Go comparison](difftest/database/sql/driver/int32/check.go)

## internal/coverage/encodemeta HashFuncDesc documents MD5 but computes FNV-1a

**Status** CONFIRMED_INTERNAL

On Go 1.27.0, darwin/arm64, the comment on `HashFuncDesc` describes an
MD5 digest. The implementation uses `fnv.New128a`. For an empty function
descriptor the input is four zero bytes, and the function returns
`66ad387c16757277b806e89d2e80f03d`, the FNV-1a digest. The MD5 digest
of those bytes is `f1d3ff8443297732862df21dc4e57262`.

Reproduce with
`make diff TARGET=internal/coverage/encodemeta PACKAGE=internal/coverage/encodemeta SYMBOL=HashFuncDesc`.
[Go comparison](difftest/internal/coverage/encodemeta/builder/testdata/builder_test.go)

## internal/coverage/decodemeta can stall while reading a truncated package header

**Status** POTENTIAL

On Go 1.27.0, darwin/arm64, the metadata blob check stalled twice
when its first truncated-header fixture passed 17 bytes to
`NewCoverageMetaDataDecoder`. Both runs were canceled. A live
`decodemeta.test` process was observed during the second run.

The decoder passes a slice reader to `binary.Read` for the fixed 44-byte
header. The slice reader returns `(0, nil)` after exhausting its data,
so the full-read loop has no EOF or progress to report. A bounded
stack trace or isolated timeout test is still needed to confirm
the blocked call. The regular differential check uses complete headers
and retains independent checks of rejected table seeks and function offsets.

## internal/trace/traceviewer TimeHistogram can hide its first populated bucket

**Status** `PENDING_UPSTREAM_CONFIRMATION`

The proposed patch preserves bucket zero as the minimum when it contains
samples. [Go issue #83719](https://github.com/golang/go/issues/83719) · [Go PR #83720](https://github.com/golang/go/pull/83720)

On Go 1.27.0, darwin/arm64, adding 1 ns and then 1 µs leaves one
sample in bucket zero but sets `MinBucket` to 14. Adding the same
durations in reverse order leaves `MinBucket` at zero. Both histograms
count two samples and have identical bucket counts. The rendered table
should show the same populated buckets for either insertion order, but
`ToHTML` omits the 1 ns row when 1 ns is added first.

`Add` treats `MaxBucket == 0` as an empty-histogram condition even
after bucket zero is populated. The next sample in a higher bucket can
therefore replace the minimum. `ToHTML` starts rendering at that
minimum, so the lower sample remains counted internally but disappears
from the table.

Reproduce with
`make diff TARGET=internal/trace/traceviewer PACKAGE=internal/trace/traceviewer SYMBOL=TimeHistogram.Add`.
The `bucket-zero-display-order` subtest records the pinned result for
both insertion orders.
[Go comparison](difftest/internal/trace/traceviewer/histogram-buckets/testdata/histogram_test.go)

## internal/trace/traceviewer adjacent split ranges duplicate boundary events

**Status** CONFIRMED_INTERNAL

On Go 1.27.0, darwin/arm64, a trace containing three optional events
named A, B, and C with a split limit of one byte produces ranges
with bounds `[0, 1]`, `[1, 2]`, and `[2, 3]`. Passing those
bounds to `ViewerDataTraceConsumer` yields event lists `[A, B]`,
`[B, C]`, and `[C]`. The expected partition is `[A]`, `[B]`,
and `[C]`.

The splitter sets the end of each committed range to the first
index of the next range. The viewer consumer also includes events at that
end index, so the first event of each following range appears twice.

Reproduce with
`make diff TARGET=internal/trace/traceviewer PACKAGE=internal/trace/traceviewer SYMBOL=SplittingTraceConsumer`.
The `adjacent-ranges-overlap` subtest replays both consumers.
[Go comparison](difftest/internal/trace/traceviewer/splitting/testdata/splitting_test.go)

## internal/trace/traceviewer ViewerDataTraceConsumer can emit invalid JSON with no selected events

**Status** POTENTIAL

On Go 1.27.0, darwin/arm64, a direct `ViewerDataTraceConsumer`
call with bounds 1 through 1, time unit `ns`, and one optional
event at index zero writes `{"displayTimeUnit":"ns"\n,], "stackFrames":{}\n}`.
The output should contain a valid empty `traceEvents` array.
The event callback opens the array only after selecting an event, but
the flush callback closes the array unconditionally.

The direct helper behavior is reproduced. Command-level impact remains
open because `cmd/trace` normally defers an emitter flush that sends
required metadata events, which open the array regardless of selection.

Reproduce with
`make diff TARGET=internal/trace/traceviewer PACKAGE=internal/trace/traceviewer SYMBOL=ViewerDataTraceConsumer`.
The `empty-selection-json` subtest verifies the pinned output.
[Go comparison](difftest/internal/trace/traceviewer/viewer-data/testdata/viewer_data_test.go)

## internal/trace/traceviewer BuildProfile can merge distinct file and function pairs

**Status** CONFIRMED_INTERNAL

On Go 1.27.0, darwin/arm64, a profile record containing a frame
with PC 1, file `a`, and function `bc`, followed by a frame with
PC 2, file `ab`, and function `c`, produces two locations that share
one function record. The second location should retain `ab` and
`c`. It instead reports the first frame's file `a` and function
`bc`.

`BuildProfile` interns functions by concatenating the file and
function strings without a separator. Both pairs produce the key
`abc`, so the later frame reuses the first function record. The
reproducer uses synthetic trace frames and establishes the behavior
of the profile builder. It does not measure frequency in collected traces.

Reproduce with
`make diff TARGET=internal/trace/traceviewer PACKAGE=internal/trace/traceviewer SYMBOL=BuildProfile`.
The `function-key-collision` subtest verifies the pinned attribution.
[Go comparison](difftest/internal/trace/traceviewer/build-profile/testdata/build_profile_test.go)

## image/gif EncodeAll writes the Netscape identifier after a sink error

**Status**: POTENTIAL

On Go 1.27.0 (darwin/arm64), a two-frame GIF with looping enabled and a
sink that fails only its second write receives three write calls. The
first call writes `GIF89a`, the second fails while writing the screen
dimensions, and the third writes `NETSCAPE2.0`. `EncodeAll` returns the
original sink error.

The encoder documents that attempted writes after the first error are
no-ops. The animation header bypasses the encoder's guarded write helper
when writing the application identifier. Confirm whether maintainers
intend that internal invariant to apply to every sink call made by
`EncodeAll`.

The `write-after-sink-error` subtest pins the write count, exact bytes and
error identity. Replay with
`make diff TARGET=image/gif PACKAGE=image/gif SYMBOL=encoder.writeHeader`.
[Reproducer](difftest/image/gif/write-header/testdata/write_header_test.go)

### fmt: Sscanf can accept an unrecognized character as false under %t

**Status** `POTENTIAL`

On Go 1.27.0, darwin/arm64, `fmt.Sscanf("?", "%t", &value)`
reports one successfully parsed item and no error, and overwrites a true
destination with false. In contrast, `fmt.Sscanf("tr?", "%t", &value)`
reports zero items and a boolean syntax error. The comparison pins both
outcomes.

The scanning documentation describes verbs as analogous to the printing
verbs and counts successfully parsed items. That suggests that a rune
outside the boolean syntax should produce a scan error. The scanner
also deliberately accepts abbreviations such as `t` and `f`; confirmation
is needed that rejecting an unrelated rune is the intended public
contract. The final default return in `ss.scanBool` explains the current
behavior. [Pinned documentation](https://github.com/golang/go/blob/go1.27.0/src/fmt/doc.go#L323-L355) · [Pinned scanner](https://github.com/golang/go/blob/go1.27.0/src/fmt/scan.go#L531-L556)

Replay with `make diff TARGET=fmt PACKAGE=fmt SYMBOL=ss.scanBool`.
[Public reproducer](difftest/fmt/scan-bool/testdata/bool_test.go)
