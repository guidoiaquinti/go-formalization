import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ConvertibleTo

open GoLean.Go.Types.ConvertibleTo

private def decodeKind : Int → Kind
  | 1 => .integer
  | 2 => .float
  | 3 => .complex
  | 4 => .string
  | 5 => .textSlice
  | 6 => .unsafePointer
  | 7 => .pointer
  | 8 => .uintptr
  | 9 => .slice
  | 10 => .array
  | 11 => .arrayPointer
  | _ => .other

private def decode : List Int → IO View
  | [id, underlying, named, tags, base, kind, elem] =>
    let shape := if kind = 12 then GoLean.Go.Types.AssignableTo.Shape.interfaceType []
      else .scalar 0
    pure ⟨⟨true, id.toNat, underlying.toNat, named == 1, 0, shape, []⟩,
      tags.toNat, (if base = 0 then none else some base.toNat), decodeKind kind, elem.toNat⟩
  | _ => throw (IO.userError "expected conversion fixture")

def main : IO Unit := runTuple fun row => do
  let src ← decode (row.take 7)
  let dst ← decode (row.drop 7)
  return toString (convertibleTo src dst)
