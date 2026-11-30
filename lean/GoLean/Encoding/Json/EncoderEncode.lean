namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2_stream.go:136–162. Marshaling and optional
indentation supply their outcomes. The writer receives the newline-terminated
bytes and only its error is retained for later calls. -/
def encoderEncode (cached : Option ε) (encoded : Except ε (List Nat))
    (format : Option (List Nat → Except ε (List Nat)))
    (write : σ → List Nat → σ × Option ε) (state : σ) : σ × Option ε × Option ε :=
  match cached with
  | some err => (state, cached, some err)
  | none =>
    let prepared := encoded >>= fun bytes => match format with
      | none => .ok bytes
      | some indent => indent bytes
    match prepared with
    | .error err => (state, none, some err)
    | .ok bytes =>
      let (next, failure) := write state (bytes ++ [10])
      (next, failure, failure)

theorem encoderEncode_cached (err : ε) (encoded : Except ε (List Nat))
    (format : Option (List Nat → Except ε (List Nat)))
    (write : σ → List Nat → σ × Option ε) (state : σ) :
    encoderEncode (some err) encoded format write state =
      (state, some err, some err) := rfl

theorem encoderEncode_marshalError (err : ε)
    (format : Option (List Nat → Except ε (List Nat)))
    (write : σ → List Nat → σ × Option ε) (state : σ) :
    encoderEncode none (.error err) format write state = (state, none, some err) := rfl

theorem encoderEncode_newline (bytes : List Nat)
    (write : σ → List Nat → σ × Option ε) (state : σ) :
    encoderEncode none (.ok bytes) none write state =
      let (next, failure) := write state (bytes ++ [10])
      (next, failure, failure) := rfl

end GoLean.Encoding.Json
