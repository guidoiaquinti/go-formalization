import GoDiff.Math.Bits.Tuple
import GoLean.Net.Http.TraceContext

open GoLean.Net.Http.Trace

def main : IO Unit := runTuple fun row => do
  let [old, fresh] := row | throw (IO.userError "expected parent and new trace profiles")
  let parent := if old < 32 then TraceValue.trace (BitVec.ofInt 5 old) else .other
  let oldTrace := contextClientTrace parent
  let next := if fresh < 32 then some (BitVec.ofInt 5 fresh) else none
  let parentResult := s!"{oldTrace.elim "-" (fun n => toString n.toNat)} {hasNetHooks oldTrace} "
  return parentResult ++ (withClientTrace parent next).elim "panic" (fun (n, hooks) => s!"{n.toNat} {hooks}")
