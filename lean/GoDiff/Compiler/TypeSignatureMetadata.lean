import GoLean.Compiler.TypeSignatureMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeSignatureMetadata

private def wire (s : FieldSlice) : String :=
  s!"{s.capacity}:{String.intercalate "," (s.entries.map toString)}"

def main : IO Unit := runTuple fun row => do
  let [r,p,s,v,i,j] := row | throw (IO.userError "expected signature partition")
  let f : Signature := ⟨(List.range (r+p+s).toNat).map (· + 1),r.toNat,(r+p).toNat,v != 0⟩
  let slices := [recvs f, params f, results f, recvParamsResults f, recvParams f, paramsResults f]
  return String.intercalate "|" (slices.map wire ++ [toString (numRecvs f),toString (numParams f),
    toString (numResults f),toString (variadic f),toString ((recv f).getD 0),
    toString ((param f i.toNat).getD 0),toString ((result f j.toNat).getD 0)])
