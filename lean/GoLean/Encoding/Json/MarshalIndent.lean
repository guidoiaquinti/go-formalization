namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2_encode.go:192–202. A failure at either stage
returns an error without publishing a byte slice. -/
def marshalIndent (encoded : Except ε (List Nat))
    (format : List Nat → List Nat → List Nat → Except ε (List Nat))
    (pfx unitBytes : List Nat) : Except ε (List Nat) := do
  let bytes ← encoded
  format bytes pfx unitBytes

theorem marshalIndent_encodeError (err : ε)
    (format : List Nat → List Nat → List Nat → Except ε (List Nat))
    (pfx unitBytes : List Nat) :
    marshalIndent (.error err) format pfx unitBytes = .error err := rfl

theorem marshalIndent_encoded (bytes pfx unitBytes : List Nat)
    (format : List Nat → List Nat → List Nat → Except ε (List Nat)) :
    marshalIndent (.ok bytes) format pfx unitBytes = format bytes pfx unitBytes := rfl

end GoLean.Encoding.Json
