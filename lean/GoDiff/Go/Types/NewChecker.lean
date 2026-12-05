import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NewChecker

open GoLean.Go.Types.NewChecker

def main : IO Unit := runTuple fun row => do
  let [config, fileSet, pkg, info] := row | throw (IO.userError "expected checker inputs")
  let slot (n : Int) := if n = 0 then none else some n.toNat
  let conf : Option Config :=
    if config = 0 then none else some ⟨if config = 2 then some 1 else none⟩
  let checker := newChecker conf (slot fileSet) (slot pkg) (slot info)
  let empty (state : Option (List Nat)) := state == some []
  return s!"{checker.allocatedConfig} {checker.context.getD 0} {checker.fileSet.getD 0} {checker.pkg.getD 0} {checker.allocatedInfo} {empty checker.objMap} {empty checker.impMap} {empty checker.usedVars} {empty checker.usedPkgNames}"
