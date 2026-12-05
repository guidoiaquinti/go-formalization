# Independent review of `text/template/parse.ChainNode.Add`

**Verdict: FAITHFUL**

Evidence SHA-256: `5b0619ea214c51c4ae26b003567e9a0f28e5c2723fca73cda3266b4521cbbfc7`

Checks for a leading dot before accessing the receiver. An empty or undotted input panics with "no dot in field", and a lone dot panics with "empty field". A dotted input with a nonempty suffix appends its raw suffix as one entry, preserving earlier entries and other node fields. A nil receiver with valid input panics.

The independent native control checked validation order, panic behavior and exact raw suffix appending. An actual pinned Go mutation stripping all leading dots failed.

Direct pinned Go calls on darwin/arm64. 51,044 profiles, including 44 boundary cases for nil receiver, empty/nil/ordered existing fields, malformed UTF-8, NUL, and leading dot variants. 17,000 profiles per PCG seed pair (17,0), (103,0), (2027,0).

Projects Field as an ordered list of raw strings and checks its contents after normal return and panic. Native checks also inspect NodeType, Pos and Node; the Lean model covers field contents and the ordered failure branches. Slice backing identity and capacity, allocation failure, concurrency, private tree state and the runtime panic payload are outside scope.

[Model](../../../../../lean/GoLean/Text/Template/Parse/ChainAdd.lean) · [Comparison](../../../../../difftest/text/template/parse/chain-add/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/chain-add/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=ChainNode.Add
```
