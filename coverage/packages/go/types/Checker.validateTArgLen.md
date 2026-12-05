# Independent review of `go/types.Checker.validateTArgLen`

**Verdict: FAITHFUL**

The pinned checker returns true for equal counts. Short and long lists use distinct qualifiers in the same `WrongTypeArgCount` diagnostic. A configured checker reports the supplied position through its callback and returns false. A nil checker panics with the raw position and the same message. The three Lean theorems establish those outcomes for arbitrary nonnegative counts, independent of the modeled name and position, and cover both checker routes. The model's diagnostic constructor denotes the fixed code and false return. Diagnostic abort and callback behavior beyond collection are outside scope.

The author comparison calls the exact declaration through an in-package fixture across 216 deterministic count, name, position and checker combinations. It checks full messages, the panic's string type, and the diagnostic's code, severity and span.

The independent Go control reuses one checker across equal, short and long calls and checks its callback count and raw point spans. It uses zero and the platform's maximum int, a qualified Unicode type name, and a token position in a second file with an adjusted source mapping. Both nil-checker mismatch cases must panic with the numeric token position. A temporary argument-order mutation was rejected when the nil-checker short case reported the long-list qualifier instead.

Run `make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.validateTArgLen` and `go run difftest/go/types/checker-type-argument-count/review/main.go`.

Evidence SHA-256: `935244eab2a29b932970946f40a7c68585dc92befb072fab01dadfddee43efe8`
