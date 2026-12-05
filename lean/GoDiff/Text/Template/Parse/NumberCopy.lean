import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.NumberCopy

open GoLean.Text.Template.Parse

def main : IO Unit := runTuple fun row => do
  let present :: kind :: pos :: tree :: flags :: intValue :: uintValue :: floatBits :: realBits ::
      imagBits :: text := row
    | throw (IO.userError "expected numeric node copy properties")
  let node := if present == 0 then none
    else some ⟨kind, pos, tree, flags.toNat.testBit 0, flags.toNat.testBit 1, flags.toNat.testBit 2,
      flags.toNat.testBit 3, intValue, BitVec.ofNat 64 uintValue.toNat, BitVec.ofNat 64 floatBits.toNat,
      BitVec.ofNat 64 realBits.toNat, BitVec.ofNat 64 imagBits.toNat, text.map Int.toNat, 0⟩
  let treeResult := (numberNodeTree node).elim "panic" toString
  let copied := (numberNodeCopy node).elim "panic" fun result =>
    let bytes := String.intercalate "," (result.text.map toString)
    s!"{result.nodeType},{result.pos},{result.tree},{result.isInt},{result.isUint},{result.isFloat},{result.isComplex},{result.int64},{result.uint64.toNat},{result.floatBits.toNat},{result.complexRealBits.toNat},{result.complexImagBits.toNat},{result.identity != 0}:{bytes}"
  return treeResult ++ "~" ++ copied
