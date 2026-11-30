import GoLean.Go.Types.InterfaceProjection
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types
open GoLean.Go.Types.InterfaceProjection

private def pool : List View :=
  [⟨0,false,.panic,0⟩,
   ⟨0,false,.other 1,0⟩,
   ⟨0,false,.interface 2 true,0⟩,
   ⟨3,false,.interface 2 true,2⟩,
   ⟨0,false,.interface 2 true,0⟩,
   ⟨0,true,.interface 2 true,0⟩,
   ⟨0,true,.interface 2 true,0⟩,
   ⟨0,false,.interface 7 false,0⟩,
   ⟨0,false,.other 8,0⟩,
   ⟨0,false,.pointer 9 (some true),0⟩,
   ⟨0,false,.pointer 10 (some true),0⟩,
   ⟨0,false,.pointer 11 (some true),0⟩,
   ⟨0,false,.pointer 12 (some true),0⟩,
   ⟨0,false,.pointer 13 (some false),0⟩,
   ⟨0,false,.pointer 14 none,0⟩,
   ⟨0,false,.pointer 15 (some true),0⟩,
   ⟨0,false,.interface 2 true,0⟩,
   ⟨17,false,.other 0,0⟩,
   ⟨17,false,.other 0,0⟩,
   ⟨0,false,.panic,0⟩,
   ⟨0,true,.panic,0⟩,
   ⟨21,false,.pointer 9 (some true),9⟩,
   ⟨0,false,.pointer 9 (some true),0⟩,
   ⟨0,false,.panic,0⟩,
   ⟨0,false,.panic,0⟩,
   ⟨25,false,.other 1,1⟩, ⟨26,false,.interface 2 true,0⟩,
   ⟨28,false,.interface 2 true,0⟩]

private def showResult [ToString α] (v : Option α) :=
  v.map toString |>.getD "panic"

def main : IO Unit := runTuple fun row => do
  let [i] := row | throw (IO.userError "invalid interface projection row")
  let some t := pool[i.toNat]? | throw (IO.userError "unknown type fixture")
  return s!"{(AliasResolution.asNamed t.terminal).getD 0}|{BasicPredicates.isTypeParam t.predicateView}|{showResult (BasicPredicates.isInterface t.predicateView)}|{showResult (BasicPredicates.isNonTypeParamInterface t.predicateView)}|{showResult (asInterface t)}|{showResult (isInterfacePtr t)}|{showResult (safeUnderlying t)}"
