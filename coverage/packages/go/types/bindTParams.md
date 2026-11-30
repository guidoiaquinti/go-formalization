# Independent review of `go/types.bindTParams`

**Verdict: FAITHFUL**

Controls cover nil return for an empty slice, original backing identity on success, and preservation of prior writes at both duplicate binding and a nil parameter. In the duplicate case the first parameter remains bound and later entries remain untouched.

Pinned Go 1.27.0 and compiled Lean agreed on 1,354 exhaustive fixture rows on darwin/arm64 across four declarations. Twelve literal controls passed and rejected twelve altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/bind-and-list/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/bind-and-list/review`.

Evidence SHA-256: `0796ba8c482b7136ac80db7dc018699768bc11c13d7ccad0d9f8ee6ede7f72a2`
