import GoLean.Encoding.Json.Wire.ParseCompare
import GoLean.Strconv.ParseIntegers

namespace GoLean.Encoding.Json

structure IntArshalerOptions where
  stringify : Bool
  legacyString : Bool
  legacyMerge : Bool
  formatTag : Bool

inductive IntArshalerInput where
  | null
  | number (bytes : List Nat)
  | string (bytes : List Nat)
  | other

private def parseSignedJSON (bits : Nat) (bytes : List Nat) : Except String Int :=
  let negative := bytes.head? == some 45
  let (magnitude, ok) := Wire.parseUint (if negative then bytes.drop 1 else bytes)
  let cutoff := 2 ^ (bits - 1)
  if !ok && magnitude != 0xffffffffffffffff then .error "syntax"
  else if !ok || (if negative then magnitude > cutoff else magnitude ≥ cutoff) then .error "range"
  else .ok (if negative then -(Int.ofNat magnitude) else Int.ofNat magnitude)

/-- Go 1.27.0 arshal_default.go:467–564. Compact root formatting with
normalized tokens and a destination of width 8, 16, 32, or 64 bits. -/
def makeIntArshaler (bits : Nat) (options : IntArshalerOptions) (initial : Int)
    (input : IntArshalerInput) : Except String String × (Int × String) :=
  if options.formatTag then (.error "format", initial, "format")
  else
    let token := toString initial
    let output := if options.stringify then "\"" ++ token ++ "\"" else token
    let nullValue := if options.legacyMerge then initial else 0
    let parsed : Except String Int := match input with
      | .null => .ok nullValue
      | .number bytes =>
        if options.stringify then .error "type" else parseSignedJSON bits bytes
      | .string bytes =>
        if !options.stringify then .error "type"
        else if options.legacyString then
          let (value, status) := GoLean.Strconv.ParseIntegers.parseInt 64 bytes 10 bits
          match status with
          | .ok => .ok value
          | .range => .error "range"
          | _ => if bytes == [110, 117, 108, 108] then .ok nullValue else .error "syntax"
        else parseSignedJSON bits bytes
      | .other => .error "type"
    let decoded := match parsed with
      | .ok value => (value, "ok")
      | .error err => (initial, err)
    (.ok output, decoded)

theorem makeIntArshaler_format (bits : Nat) (stringify legacy merge : Bool)
    (initial : Int) (input : IntArshalerInput) :
    makeIntArshaler bits ⟨stringify, legacy, merge, true⟩ initial input =
      (.error "format", initial, "format") := rfl

theorem makeIntArshaler_legacyQuotedNull (bits : Nat) (initial : Int) (merge : Bool)
    (width : bits = 8 ∨ bits = 16 ∨ bits = 32 ∨ bits = 64) :
    (makeIntArshaler bits ⟨true, true, merge, false⟩ initial
      (.string [110, 117, 108, 108])).2 =
      (if merge then initial else 0, "ok") := by
  rcases width with rfl | rfl | rfl | rfl <;> rfl

end GoLean.Encoding.Json
