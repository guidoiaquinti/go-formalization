import GoLean.Encoding.Json.TextOptions

namespace GoLean.Encoding.Json

/-- Canonicalization defaults precede caller options.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L223-L229 -/
def valueCanonicalize (caller : List ComposeOptions.Source) : ComposeOptions.JoinResult :=
  let bools := fun flag => ComposeOptions.Source.bools (BitVec.ofNat 64 flag)
  ComposeOptions.join (some {}) ([
    bools (TextOptions.canonicalizeRawInts true),
    bools (TextOptions.canonicalizeRawFloats true),
    bools (TextOptions.reorderRawObjects true)] ++ caller)

theorem valueCanonicalize_defaults :
    (valueCanonicalize []).state.map (fun opts => opts.flags.values) = some 448 := rfl

theorem valueCanonicalize_callerKeepsInteger :
    (valueCanonicalize [.bools (BitVec.ofNat 64 (TextOptions.canonicalizeRawInts false))]).state.map
      (fun opts => opts.flags.values) = some 384 := rfl

end GoLean.Encoding.Json
