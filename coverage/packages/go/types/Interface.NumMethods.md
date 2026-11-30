# Independent review of `go/types.Interface.NumMethods`

**Verdict: FAITHFUL**

The completed three-method fixture counts an inherited method alongside its two explicit methods.

Pinned Go 1.27.0 and compiled Lean agreed on 952 exhaustive fixture rows on darwin/arm64 across nine declarations. Fourteen literal controls passed and rejected fourteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/interface-methods/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/interface-methods/review`.

Evidence SHA-256: `03fe454621f166f95402e9396ef79623112b3bfd9daad397a72412ef481ab296`
