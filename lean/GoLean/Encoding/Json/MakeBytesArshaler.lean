namespace GoLean.Encoding.Json

inductive ByteArshalerInput where
  | null
  | other
  | string (textLength : Nat) (decoded : List Nat) (malformed reused : Bool)

private def overwriteBytes (current decoded : List Nat) : List Nat :=
  decoded.take current.length ++ current.drop decoded.length

/-- Base64 decode path in Go 1.27.0 arshal_default.go:374–464.
The base64 decoder supplies its output, error flag and backing reuse.
The optional result distinguishes nil and non-nil byte slices. -/
def makeBytesArshaler (fixed merge anyLength loose : Bool) (current : List Nat)
    (input : ByteArshalerInput) : Option (List Nat) × String :=
  match input with
  | .null =>
    if fixed then (some (if merge then current else List.replicate current.length 0), "ok")
    else (none, "ok")
  | .other => (some current, "type")
  | .string textLength decoded malformed reused =>
    let afterDecode := if reused then overwriteBytes current decoded else current
    if malformed then (some afterDecode, "alphabet")
    else if !loose && textLength != ((decoded.length + 2) / 3) * 4 then
      (some afterDecode, "newline")
    else if fixed then
      let result := decoded.take current.length ++ List.replicate (current.length - decoded.length) 0
      (some result, if anyLength || decoded.length == current.length then "ok" else "length")
    else (some decoded, "ok")

theorem makeBytesArshaler_shortArray (old₁ old₂ octet : Nat) (merge : Bool) :
    makeBytesArshaler true merge false false [old₁, old₂] (.string 4 [octet] false true) =
      (some [octet, 0], "length") := by simp [makeBytesArshaler]

theorem makeBytesArshaler_newlineMutates (fixed merge anyLength : Bool) (old₁ old₂ octet : Nat) :
    makeBytesArshaler fixed merge anyLength false [old₁, old₂] (.string 5 [octet] false true) =
      (some [octet, old₂], "newline") := by simp [makeBytesArshaler, overwriteBytes]

end GoLean.Encoding.Json
