import GoLean.Time.ParseComponents

namespace GoLean.Time

def packFractionFormat (code digits : BitVec width) (separator : Int) : BitVec width :=
  code ||| ((digits &&& 4095) <<< 16) ||| (if separator == 46 then 0 else (1 <<< 28))

def fractionDigits (format : BitVec width) : Nat := (format.toNat / 65536) % 4096

def fractionSeparator (format : BitVec width) : Nat :=
  if format.toNat < 268435456 then 46 else 44

private def fractionPrefix : List Nat → Nat → Float → Bool → Nat × Float × List Nat
  | [], value, scale, _ => (value, scale, [])
  | b :: rest, value, scale, frozen =>
    if b < 48 || b > 57 then (value, scale, b :: rest)
    else if frozen then fractionPrefix rest value scale true
    else
      let next := 10 * value + (b - 48)
      if value > 922337203685477580 || next > 9223372036854775808 then
        fractionPrefix rest value scale true
      else fractionPrefix rest next (scale * 10) false

def leadingFraction (input : List Nat) : Nat × Float × List Nat :=
  fractionPrefix input 0 1 false

inductive NanosecondValue where
  | ok (value : Int)
  | negative (value : Int)
  | badDelimiter
  | badInteger
  | panic

def parseNanoseconds (wordSize : Nat) (input : List Nat) (count : Int) : NanosecondValue :=
  match input with
  | [] => .panic
  | b :: _ =>
    if !delimiterByte b then .badDelimiter
    else
      let width := min 10 count
      if width < 1 || width.toNat > input.length then .panic
      else match parseInteger wordSize ((input.take width.toNat).drop 1) with
        | none => .badInteger
        | some n => if n < 0 then .negative n
          else .ok ((BitVec.ofInt wordSize (n * (10 ^ (10 - width).toNat))).toInt)

theorem packFractionFormat_comma : packFractionFormat (0 : BitVec 64) 3 44 = 268632064 :=
  by decide

theorem fractionDigits_mask : fractionDigits (0xffff0000 : BitVec 64) = 4095 := by decide

theorem fractionSeparator_highBit : fractionSeparator (0x100000000 : BitVec 64) = 44 := by decide

theorem leadingFraction_suffix : (leadingFraction [49, 50, 120, 51]).1 = 12 ∧
    (leadingFraction [49, 50, 120, 51]).2.2 = [120, 51] := ⟨rfl, rfl⟩

theorem parseNanoseconds_badDelimiter (w : Nat) : parseNanoseconds w [120] 1 = .badDelimiter :=
  rfl

end GoLean.Time
