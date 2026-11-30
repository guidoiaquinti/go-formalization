import GoLean.Compiler.ABIMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.ABIMetadata

def main : IO Unit := runTuple fun row => do
  let [ints, floats, locals, which, reg, incoming, outgoing, spill, size, pos, value, boundary] := row |
    throw (IO.userError "expected configuration, register usage and offsets")
  let c := newABIConfig ints floats locals which.toNat
  let r : ResultInfo := ⟨c, 1, incoming, outgoing, spill, size⟩
  return String.intercalate "|" [s!"{c.intRegs},{c.floatRegs},{c.locals},{c.which}",
    toString (configWhich c), toString (localsOffset c), toString (floatIndexFor c reg.toNat),
    toString (resultConfig r), toString (inRegistersUsed r), toString (outRegistersUsed r),
    toString (spillAreaOffset r), toString (spillAreaSize r), toString (argWidth r),
    s!"{frameOffset r pos false},{frameOffset r pos true}", toString (alignTo value boundary.toNat)]
