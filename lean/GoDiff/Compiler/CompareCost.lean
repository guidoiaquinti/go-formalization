import GoLean.Compiler.CompareCost
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.CompareCost

private def specimen : Nat → ValueType
  | 0 => .atom .small
  | 1 => .atom .wide
  | 2 => .atom .text
  | 3 => .atom .iface
  | 4 => .atom .complex
  | 5 => .atom .float
  | 6 => .array 2 (.atom .small)
  | 7 => .array 2 (.atom .iface)
  | _ => .array 0 (.atom .iface)

def main : IO Unit := runTuple fun row => do
  let tag :: merge :: strict :: reg :: raw := row | throw (IO.userError "expected comparison profile and fields")
  let typ := specimen tag.toNat
  let spec := raw.map fun n => (specimen (n.toNat / 2), n.toNat % 2 != 0)
  let fields := fieldLayout spec 0
  let merge := merge != 0
  let strict := strict != 0
  let reg := reg.toNat
  let wire := (List.range fields.length).map fun i =>
    let (size, next) := memrun fields strict i
    let (cost, bytes, endIndex) := eqStructFieldCost fields merge strict reg i
    s!"{size},{next}:{cost},{bytes},{endIndex}"
  let panicStruct := eqCanPanic (.inr spec)
  return s!"{isRegularMemory typ}|{eqCanPanic (.inl typ)},{panicStruct}|{calculateCostForType reg typ}|{eqStructCost fields merge strict reg}|{String.intercalate "/" wire}"
