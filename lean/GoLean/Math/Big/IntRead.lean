import GoLean.Math.Big.IntParse

namespace GoLean.Math.Big.IntRead

open IntParse (intScan natScan scanSign)

structure ReadResult where
  value : Int
  error : String
  remaining : List Nat

private def verbBase : Nat → Option Nat
  | 98 => some 2
  | 111 => some 8
  | 100 => some 10
  | 120 | 88 => some 16
  | 115 | 118 => some 0
  | _ => none

private def readInteger (initial : Int) (base : Nat) (bytes : List Nat) : ReadResult :=
  let signed := intScan base bytes
  match signed.value with
  | some value => ⟨value, "", signed.remaining⟩
  | none =>
    let (_, signError, rest) := scanSign bytes
    if signError != "" then ⟨initial, signError, rest⟩
    else
      -- If the mantissa scanner fails, it writes abs and leaves neg alone.
      let magnitude := Int.ofNat (natScan base rest).value
      ⟨if initial < 0 then -magnitude else magnitude, signed.error, signed.remaining⟩

private def asciiSpace (b : Nat) : Bool :=
  b == 32 || (b ≥ 9 && b ≤ 13)

-- Go 1.27.0 math/big/intconv.go:251–270, ASCII fmt.Fscan state.
def scan (initial : Int) (verb : Nat) (bytes : List Nat) : ReadResult :=
  let rest := bytes.dropWhile asciiSpace
  match verbBase verb with
  | none => ⟨initial, "Int.Scan: invalid verb", rest⟩
  | some base => readInteger initial base rest

private def quoteByte (b : Nat) : String :=
  match b with
  | 9 => "\\t"
  | 10 => "\\n"
  | 11 => "\\v"
  | 12 => "\\f"
  | 13 => "\\r"
  | 34 => "\\\""
  | 92 => "\\\\"
  | _ => String.singleton (Char.ofNat b)

private def errorText (bytes : List Nat) : String :=
  "math/big: cannot unmarshal \"" ++ String.join (bytes.map quoteByte) ++ "\" into a *big.Int"

-- Go 1.27.0 math/big/intmarsh.go:59–64 and 79–85.
def unmarshalText (initial : Int) (bytes : List Nat) : Int × String :=
  let r := readInteger initial 0 bytes
  (r.value, if r.error != "" || !r.remaining.isEmpty then errorText bytes else "")

def unmarshalJSON (initial : Int) (bytes : List Nat) : Int × String :=
  if bytes == [110, 117, 108, 108] then (initial, "") else unmarshalText initial bytes

theorem scanInvalidVerb (initial : Int) :
    (scan initial 102 [32, 49]).value = initial ∧
    (scan initial 102 [32, 49]).remaining = [49] ∧
    (scan initial 102 [32, 49]).error = "Int.Scan: invalid verb" := by
  simp [scan, asciiSpace, verbBase]

theorem scanBinaryPrefix (initial : Int) :
    (scan initial 98 [32, 45, 49, 48, 49, 50]).value = -5 ∧
    (scan initial 98 [32, 45, 49, 48, 49, 50]).remaining = [50] := by
  exact ⟨rfl, rfl⟩

theorem unmarshalTextTrailing (initial : Int) :
    unmarshalText initial [49, 50, 101, 51] =
      (12, "math/big: cannot unmarshal \"12e3\" into a *big.Int") := rfl

theorem unmarshalJSONNull (initial : Int) :
    unmarshalJSON initial [110, 117, 108, 108] = (initial, "") := rfl

theorem unmarshalJSONDelegate (initial : Int) (bytes : List Nat)
    (different : bytes ≠ [110, 117, 108, 108]) :
    unmarshalJSON initial bytes = unmarshalText initial bytes := by
  simp [unmarshalJSON, different]

end GoLean.Math.Big.IntRead
