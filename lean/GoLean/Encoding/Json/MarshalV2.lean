namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/arshal.go:163–173. The encoder sees the
newline-suppression flag. Returned bytes have value semantics in the model. -/
def marshalV2 (encode : Bool → List Nat × Option ε) (legacy : Bool)
    (transform : ε → ε) : Option (List Nat) × Option ε :=
  let (buffer, failure) := encode true
  match failure with
  | some err => if legacy then (none, some (transform err)) else (some buffer, some err)
  | none => (some buffer, none)

theorem marshalV2_legacyError (bytes : List Nat) (err : ε) (transform : ε → ε) :
    marshalV2 (fun _ => (bytes, some err)) true transform =
      (none, some (transform err)) := rfl

theorem marshalV2_partial (bytes : List Nat) (err : ε) (transform : ε → ε) :
    marshalV2 (fun _ => (bytes, some err)) false transform =
      (some bytes, some err) := rfl

theorem marshalV2_suppressesNewline (encode : Bool → List Nat × Option ε)
    (legacy : Bool) (transform : ε → ε) (bytes : List Nat)
    (success : encode true = (bytes, none)) :
    marshalV2 encode legacy transform = (some bytes, none) := by
  simp [marshalV2, success]

end GoLean.Encoding.Json
