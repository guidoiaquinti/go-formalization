import GoDiff.Math.Bits.Tuple
import GoLean.Go.Constant.BinaryOp
import GoLean.Go.Constant.Make
import GoLean.Math.Big.FloatBinaryFormat

open GoLean.Go.Constant
open GoLean.Math.Big

private def floating (n e : Int) : BinaryValue :=
  let magnitude := if n = 0 then .zero else .finite n.natAbs e
  .floating ⟨magnitude, n < 0, max 1 (n.natAbs.log2 + 1), 0, 0⟩

private def operand (tag : Nat) (n d e : Int) : BinaryValue :=
  match tag with
  | 0 => .invalid
  | 1 => .unknown
  | 2 => .boolean (n != 0)
  | 3 => .text ((List.range d.toNat).map fun i => UInt8.ofNat (n.natAbs / 256^i))
  | 4 => .small (BitVec.ofInt 64 n)
  | 5 => .integer n
  | 6 => .rational (normalizedFraction n d.natAbs)
  | 7 => floating n e
  | 8 => .floating ⟨if d = 0 then .zero else .infinity, n < 0, 512, 0, 0⟩
  | 9 => .complex (.small (BitVec.ofInt 64 n)) (.small (BitVec.ofInt 64 d))
  | 10 => .complex (.rational (normalizedFraction n 3)) (.rational (normalizedFraction d 5))
  | _ => .complex (floating n e) (floating d (-e))

private def operator : Nat → BinaryOperator
  | 0 => .add
  | 1 => .sub
  | 2 => .mul
  | 3 => .quo
  | 4 => .integerQuo
  | 5 => .rem
  | 6 => .and
  | 7 => .or
  | 8 => .xor
  | 9 => .andNot
  | 10 => .land
  | 11 => .lor
  | _ => .invalid

private def describe : BinaryValue → String
  | .invalid => "invalid"
  | .unknown => "unknown"
  | .boolean value => s!"bool:{value}"
  | .text value => "text:" ++ String.intercalate "," (value.map (toString ∘ UInt8.toNat))
  | .small word => s!"small:{word.toInt}"
  | .integer value => s!"wide:{value}"
  | .rational value => s!"rat:{value.n}/{value.d}"
  | .floating value => "float:" ++ String.ofList
      ((FloatBinaryFormat.text value .fractionHex 0).map (Char.ofNat ∘ UInt8.toNat))
  | .complex re im => s!"complex({describe re},{describe im})"

def main : IO Unit := runTuple fun row => do
  let [op, xt, xn, xd, xe, yt, yn, yd, ye] := row |
    throw (IO.userError "expected operator and two tagged operands")
  let x := operand xt.toNat xn xd xe
  let y := operand yt.toNat yn yd ye
  return match binaryOp (operator op.toNat) x y with
  | none => "panic"
  | some value => describe value
