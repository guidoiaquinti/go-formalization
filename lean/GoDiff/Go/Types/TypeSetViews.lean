import GoLean.Go.Types.TypeSetViews
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.TypeSetViews

private def term (i : Nat) (code : Int) : Term :=
  let ident := code.toNat % 4 + 1
  ⟨i+1, ident, if ident == 4 then 2 else ident,
    if ident == 2 || ident == 4 then 1 else ident, code ≥ 4⟩

private def isReceipt (r : Bool × List (Option Term)) :=
  toString r.1 ++ ":" ++ String.intercalate "," (r.2.map fun t => toString ((t.map Term.identity).getD 0))

private def allReceipt (r : Bool × List (Nat × Nat)) :=
  toString r.1 ++ ":" ++ String.intercalate "," (r.2.map fun (t, u) => s!"{t}/{u}")

def main : IO Unit := runTuple fun row => do
  let top :: comparable :: methods :: stop :: codes := row | throw (IO.userError "invalid type-set fixture")
  let ts := codes.zipIdx.map (fun (code, i) => term i code)
  let s : TypeSet := ⟨if top == 0 then some ts else none, comparable != 0, methods.toNat⟩
  return String.intercalate "|" ([isEmpty s, isMethodSet s, isAll s, hasTerms s].map toString ++
    [isReceipt (isTerms s stop.toNat), allReceipt (all s stop.toNat),
     isReceipt (parameterIs s stop.toNat), allReceipt (parameterTypeset s stop.toNat)])
