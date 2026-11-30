import GoLean.Math.Big.FloatParse

namespace GoLean.Math.Big.FloatUnmarshal

open FloatState (State)

private def hex (digit : Nat) : Char :=
  Char.ofNat (if digit < 10 then digit + 48 else digit + 87)

private def quoteByte (c : Nat) : String :=
  match c with
  | 7 => "\\a"
  | 8 => "\\b"
  | 9 => "\\t"
  | 10 => "\\n"
  | 11 => "\\v"
  | 12 => "\\f"
  | 13 => "\\r"
  | 34 => "\\\""
  | 92 => "\\\\"
  | _ => if c < 32 || c == 127 then "\\x" ++ String.ofList [hex (c/16), hex (c%16)]
         else String.singleton (Char.ofNat c)

private def quote (bytes : List Nat) : String :=
  "\"" ++ String.join (bytes.map quoteByte) ++ "\""

-- Go 1.27.0 math/big/floatmarsh.go:130–137. With a fresh zero
-- receiver, early parser errors leave a zero whose sign came from scanSign.
-- A trailing-byte error follows a completed prefix parse and keeps that state.
def unmarshalText (bytes : List Nat) (precision mode : Nat) : State × String :=
  let result := FloatParse.parse bytes 0 precision mode
  let early := ⟨.zero, bytes.head? == some 45, precision, mode, 0⟩
  let error := if result.error == "" then ""
    else "math/big: cannot unmarshal " ++ quote bytes ++ " into a *big.Float (" ++ result.error ++ ")"
  (result.value.getD early, error)

theorem unmarshalTextEmpty (precision mode : Nat) :
    (unmarshalText [] precision mode).2 =
      "math/big: cannot unmarshal \"\" into a *big.Float (EOF)" := rfl

theorem unmarshalTextInf (precision mode : Nat) :
    (unmarshalText [45,73,110,102] precision mode).1.negative = true := rfl

theorem unmarshalTextEarlyKeepsPrecision (precision mode : Nat) :
    (unmarshalText [45,46] precision mode).1.precision = precision ∧
    (unmarshalText [45,46] precision mode).1.negative = true := ⟨rfl,rfl⟩

end GoLean.Math.Big.FloatUnmarshal
