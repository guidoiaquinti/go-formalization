# Independent review of `go/doc.Package.Printer`

**Verdict: FAITHFUL**

Evidence SHA-256: `8324a6f4192284b1ba357321de9fb82d96496ecd516b5097cc2072324e92bf6d`

The pinned body ignores the receiver and returns the address of a zero-valued printer. Lean proves every configuration field is zero and successive modeled allocation identities differ. All 16 ordered pairs across nil, zero, directly populated, and parser-derived receiver categories passed. The native control changes one printer and checks that two other live results remain distinct and zero. The kernel rejected reuse of the allocation token. Rendering behavior and concrete addresses are outside scope.

Pinned Go 1.27.0 on Darwin arm64.

[Model](../../../../lean/GoLean/Go/Doc/PackagePrinter.lean) · [Comparison](../../../../difftest/go/doc/package-printer/check.go) · [Reviewer control](../../../../coverage/packages/go/doc/controls/Printer/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=Package.Printer
```

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
