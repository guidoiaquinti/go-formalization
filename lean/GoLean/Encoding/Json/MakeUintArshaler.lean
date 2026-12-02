import GoLean.Encoding.Json.MakeIntArshaler

namespace GoLean.Encoding.Json

private def parseUnsignedJSON (bits : Nat) (bytes : List Nat) : Except String Nat :=
  let (value, ok) := Wire.parseUint bytes
  if !ok && value != 0xffffffffffffffff then .error "syntax"
  else if !ok || value ≥ 2 ^ bits then .error "range"
  else .ok value

/-- Go 1.27.0 arshal_default.go:566–654. Compact root formatting with
normalized tokens and a destination of width 8, 16, 32, or 64 bits. -/
def makeUintArshaler (bits : Nat) (options : IntArshalerOptions) (initial : Nat)
    (input : IntArshalerInput) : Except String String × (Nat × String) :=
  if options.formatTag then (.error "format", initial, "format")
  else
    let token := toString initial
    let output := if options.stringify then "\"" ++ token ++ "\"" else token
    let nullValue := if options.legacyMerge then initial else 0
    let parsed : Except String Nat := match input with
      | .null => .ok nullValue
      | .number bytes =>
        if options.stringify then .error "type" else parseUnsignedJSON bits bytes
      | .string bytes =>
        if !options.stringify then .error "type"
        else if options.legacyString then
          let (value, status) := GoLean.Strconv.ParseIntegers.parseUint 64 bytes 10 bits
          match status with
          | .ok => .ok value
          | .range => .error "range"
          | _ => if bytes == [110, 117, 108, 108] then .ok nullValue else .error "syntax"
        else parseUnsignedJSON bits bytes
      | .other => .error "type"
    let decoded := match parsed with
      | .ok value => (value, "ok")
      | .error err => (initial, err)
    (.ok output, decoded)

theorem makeUintArshaler_negativeZero (bits initial : Nat) (legacy merge : Bool) :
    (makeUintArshaler bits ⟨false, legacy, merge, false⟩ initial (.number [45, 48])).2 =
      (initial, "syntax") := rfl

theorem makeUintArshaler_legacyQuotedNull (bits initial : Nat) (merge : Bool)
    (width : bits = 8 ∨ bits = 16 ∨ bits = 32 ∨ bits = 64) :
    (makeUintArshaler bits ⟨true, true, merge, false⟩ initial
      (.string [110, 117, 108, 108])).2 =
      (if merge then initial else 0, "ok") := by
  rcases width with rfl | rfl | rfl | rfl <;> rfl

end GoLean.Encoding.Json
