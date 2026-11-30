import GoLean.Math.Big.IntText

namespace GoLean.Math.Big.IntFormat

open GoLean.Math.Big.IntText (Bytes)

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 math/big/intconv.go:44–65. All enabled writer paths
    produce the same logical output for complete in-memory writes. -/
def writeMultiple (text : Bytes) (count : Int) : Bytes :=
  (List.replicate count.toNat text).flatten

structure Flags where
  plus : Bool
  space : Bool
  sharp : Bool
  left : Bool
  zero : Bool

private def base (verb : Char) : Option Nat :=
  match verb with
  | 'b' => some 2
  | 'o' | 'O' => some 8
  | 'd' | 's' | 'v' => some 10
  | 'x' | 'X' => some 16
  | _ => none

private def qualifier (verb : Char) (sharp : Bool) : Bytes :=
  if verb == 'O' then ascii "0o" else
  if sharp then
    match verb with
    | 'b' => ascii "0b"
    | 'o' => ascii "0"
    | 'x' => ascii "0x"
    | 'X' => ascii "0X"
    | _ => []
  else []

/-- Go 1.27.0 math/big/intconv.go:80–182. -/
def intFormat (value : Option Int) (verb : Char) (flags : Flags)
    (width precision : Option Nat) : Bytes :=
  match base verb with
  | none => ascii ("%!" ++ String.singleton verb ++ "(big.Int=") ++
      (GoLean.Math.Big.IntText.intString value).toOption.getD [] ++ ascii ")"
  | some radix =>
    match value with
    | none => ascii "<nil>"
    | some n =>
      let sign := if n < 0 then [45] else if flags.plus then [43] else if flags.space then [32] else []
      let q := qualifier verb flags.sharp
      let digits := (GoLean.Math.Big.IntText.utoa n.natAbs radix).toOption.getD []
      let digits := if verb == 'X' then
        digits.map (fun c => if 97 ≤ c && c ≤ 122 then c-32 else c) else digits
      if n == 0 && precision == some 0 then [] else
      let p := precision.getD 0 - digits.length
      let fill := width.getD 0 - (sign.length + q.length + p + digits.length)
      let leftPad := if flags.left || (flags.zero && precision.isNone) then 0 else fill
      let zeroPad := p + if !flags.left && flags.zero && precision.isNone then fill else 0
      let rightPad := if flags.left then fill else 0
      List.replicate leftPad 32 ++ sign ++ q ++ List.replicate zeroPad 48 ++ digits ++
        List.replicate rightPad 32

theorem writeMultiple_negative (s : Bytes) : writeMultiple s (-1) = [] := rfl
theorem intFormat_nil (flags : Flags) (w p : Option Nat) :
    intFormat none 'x' flags w p = [60,110,105,108,62] := rfl
theorem intFormat_zero_precision (flags : Flags) (w : Option Nat) :
    intFormat (some 0) 'd' flags w (some 0) = [] := rfl

end GoLean.Math.Big.IntFormat
