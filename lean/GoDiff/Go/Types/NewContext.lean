import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NewContext

open GoLean.Go.Types.NewContext

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected context profile")
  let first := newContext
  let untouched := newContext
  let selected := if profile == 1 then
    { first with typeMap := some [1], originIDs := some [1], nextID := 7 }
    else first
  let view (ctxt : ContextView) :=
    s!"{!ctxt.locked} {ctxt.typeMap.isSome} {(ctxt.typeMap.getD []).length} {ctxt.nextID} {ctxt.originIDs.isSome} {(ctxt.originIDs.getD []).length}"
  return s!"{view selected} | {view untouched}"
