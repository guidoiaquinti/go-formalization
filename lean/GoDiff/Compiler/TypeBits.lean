import GoLean.Compiler.TypeBits
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeBits

private def fixture (tag count : Nat) : Layout :=
  match tag with
  | 0 => .scalar
  | 1 | 2 | 3 | 4 | 5 => .pointer
  | 6 => .string
  | 7 => .iface
  | 8 => .slice
  | 9 => .array count 2 .iface
  | 10 => .pair .scalar 1 .pointer
  | 11 => .array count 3 (.pair .string 2 .pointer)
  | 12 => .array count 0 .scalar
  | 13 => .scalar
  | _ => .pair (.array 2 2 .iface) 4 (.pair .slice 3 .string)

def main : IO Unit := runTuple fun row => do
  let [tag, count, offset, initial, unchecked] := row | throw (IO.userError "expected layout and bitmap")
  let layout := fixture tag.toNat count.toNat
  let initial ← wordInput 64 initial
  let offset := offset.toNat
  let checked := if unchecked == 0 then toString (typeBitsSet layout offset 8 initial).toNat else "-"
  let core := typeBitsSetCore layout offset 8 initial
  let skip := typeBitsSetNoCheck layout offset 8 initial
  return s!"{checked}|{skip.toNat}|{core.toNat}"
