import GoLean.Encoding.Json.TextOptions

namespace GoLean.Encoding.Json

/-- Indent defaults and the multiline initialization performed before caller options are joined.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L137-L149
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L187-L194
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L118-L129 -/
def valueIndent (caller : List ComposeOptions.Source) : ComposeOptions.JoinResult :=
  let bools := fun flag => ComposeOptions.Source.bools (BitVec.ofNat 64 flag)
  ComposeOptions.join (some {}) ([
    bools (TextOptions.allowDuplicateNames true),
    bools (TextOptions.allowInvalidUTF8 true),
    bools (TextOptions.preserveRawStrings true),
    bools (TextOptions.multiline true),
    bools (TextOptions.spaceAfterColon true),
    bools (TextOptions.spaceAfterComma false),
    .indent [9]] ++ caller)

theorem valueIndent_defaultIndent :
    (valueIndent []).state.map (·.indent) = some [9] := rfl

theorem valueIndent_disablesMultilineKeepsColon :
    (valueIndent [.bools (BitVec.ofNat 64 (TextOptions.multiline false))]).state.map
      (fun opts => (flagsGet opts.flags 2048, flagsGet opts.flags 4096)) =
        some (false, true) := rfl

end GoLean.Encoding.Json
