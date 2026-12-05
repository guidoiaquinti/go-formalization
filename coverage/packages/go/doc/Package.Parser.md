# Independent review of `go/doc.Package.Parser`

**Verdict: FAITHFUL**

Evidence SHA-256: `2773b71c19c0e2babf645d629ddfb4e95b4bdbb484bcfc7e823aaff8f727304e`

The pinned constructor stores the two bound method values and starts with a nil Words map. Lean proves configuration, distinct allocation tokens and dispatch to each method with its captured receiver. The comparison passed 16 ordered receiver pairs and 48 allocations, checking two disjoint parsed packages, nil, and zero receivers. The independent control confirms that later changes to the package name are observed and that nil callback invocation panics after successful construction. Lean rejected swapping the package callback for the symbol callback. Projects receiver pointers and allocation identities to abstract tags. Models method-value binding and deferred invocation. Nonnil lookup results are delegated to a receiver-and-method projection and tested on distinguishing fixtures. Full import resolution, symbol-table construction, document parsing, allocation failure, and concurrent mutation are outside scope.

Pinned Go 1.27.0 on Darwin arm64.

[Model](../../../../lean/GoLean/Go/Doc/PackageParser.lean) · [Comparison](../../../../difftest/go/doc/package-parser/check.go) · [Reviewer control](../../../../coverage/packages/go/doc/controls/Parser/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=Package.Parser
```

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
