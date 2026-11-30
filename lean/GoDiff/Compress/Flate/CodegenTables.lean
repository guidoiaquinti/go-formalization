import GoLean.Compress.Flate.CodegenTables
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate.CodegenTables

private def decodeSymbols : List Int → Option (List Symbol)
  | [] => some []
  | g :: i :: count :: word :: rest => do
    let tail ← decodeSymbols rest
    return ⟨g.toNat, i.toNat, count.toNat, BitVec.ofNat 32 word.toNat⟩ :: tail
  | _ => none

private def wire (values : List Nat) : String :=
  String.intercalate "," (values.map toString)

def main : IO Unit := runTuple fun row => do
  let lit :: off :: rest := row | throw (IO.userError "expected code-length table fixture")
  let n := lit.toNat + off.toNat
  let lengths := (rest.take n).map Int.toNat
  let some symbols := decodeSymbols (rest.drop n) | throw (IO.userError "invalid histogram entries")
  let result := generateCodegen (lengths.take lit.toNat) (lengths.drop lit.toNat) (List.replicate 317 197)
  return s!"{canReuse symbols}|{wire (result.buffer.take (n+1))}|{wire result.frequencies}|" ++
    toString ((result.buffer.drop (n+1)).all (· == 197))
