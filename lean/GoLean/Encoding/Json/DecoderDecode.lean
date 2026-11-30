namespace GoLean.Encoding.Json

structure DecodeState (ε : Type) where
  cached : Option ε := none
  peeked : Bool := false
  hadEOF : Bool := false

/-- Go 1.27.0 encoding/json/v2_stream.go:74–91. Normalization includes
the legacy conversion of a truncated input diagnostic to unexpected EOF. -/
def decoderDecode (state : DecodeState ε) (read : Except ε β)
    (normalize : ε → ε) (unmarshal : β → Except ε α) :
    DecodeState ε × Except ε α :=
  match state.cached with
  | some err => (state, .error err)
  | none =>
    match read with
    | .error err =>
      let failure := normalize err
      ({state with cached := some failure}, .error failure)
    | .ok value => ({}, unmarshal value)

theorem decoderDecode_cached (err : ε) (peek eof : Bool) (read : Except ε β)
    (normalize : ε → ε) (unmarshal : β → Except ε α) :
    decoderDecode ⟨some err, peek, eof⟩ read normalize unmarshal =
      (⟨some err, peek, eof⟩, .error err) := rfl

theorem decoderDecode_readError (err : ε) (peek eof : Bool)
    (normalize : ε → ε) (unmarshal : β → Except ε α) :
    decoderDecode ⟨none, peek, eof⟩ (.error err) normalize unmarshal =
      (⟨some (normalize err), peek, eof⟩, .error (normalize err)) := rfl

theorem decoderDecode_consumed (value : β) (peek eof : Bool)
    (normalize : ε → ε) (unmarshal : β → Except ε α) :
    decoderDecode ⟨none, peek, eof⟩ (.ok value) normalize unmarshal =
      (⟨none, false, false⟩, unmarshal value) := rfl

end GoLean.Encoding.Json
