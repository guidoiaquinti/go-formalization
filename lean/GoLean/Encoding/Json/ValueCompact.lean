import GoLean.Encoding.Json.TextOptions

namespace GoLean.Encoding.Json

/-- Options supplied to Value.format, in application order.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L137-L170 -/
def valueCompact (caller : List ComposeOptions.Source) : ComposeOptions.JoinResult :=
  let bools := fun flag => ComposeOptions.Source.bools (BitVec.ofNat 64 flag)
  ComposeOptions.join (some {}) ([
    bools (TextOptions.allowDuplicateNames true),
    bools (TextOptions.allowInvalidUTF8 true),
    bools (TextOptions.preserveRawStrings true)] ++ caller)

theorem valueCompact_defaults :
    (valueCompact []).state.map (fun opts => opts.flags.values) = some 38 := rfl

theorem valueCompact_callerDisablesPreservation :
    (valueCompact [.bools (BitVec.ofNat 64 (TextOptions.preserveRawStrings false))]).state.map
      (fun opts => opts.flags.values) = some 6 := rfl

end GoLean.Encoding.Json
