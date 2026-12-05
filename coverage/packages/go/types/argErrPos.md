# Independent review of `go/types.argErrPos`

**Verdict: FAITHFUL**

The pinned source constructs a span from the whole call and supplies the call's closing parenthesis as its primary position. For a parsed `ast.CallExpr`, the start is the callee's start and the end is one byte after that parenthesis. The Lean theorems establish those exact offsets and the one-byte distance from the highlight to the exclusive end. Malformed or nil AST nodes, file-set encoding and unrelated diagnostic formatting are outside scope.

The exact author comparison covers 144 deterministic valid-parser profiles formed from twelve call shapes, four source prefixes and three closing shifts. It also checks the actual type-checker diagnostic for both builtin arity errors.

The independent Go control checks a parenthesized generic callee and a real wrong-arity builtin call. The sources include misleading parentheses in comments and strings, multibyte text, and a preceding file that changes the token-position base. Expected offsets come directly from literal anchors. The builtin case additionally checks that the actual `WrongArgCount` diagnostic uses the same start, highlight and exclusive end. Both fixtures distinguish the result from using the opening parenthesis, the last argument, or an end offset that excludes the closing parenthesis.

Run `make diff TARGET=go/types PACKAGE=go/types SYMBOL=argErrPos` and `go run difftest/go/types/arg-err-pos/review/main.go`.

Evidence SHA-256: `8be063563c5dfde9390a541ec89acde2346ff952c17964561862f76bc953e1a8`
