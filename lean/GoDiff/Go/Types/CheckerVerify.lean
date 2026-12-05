import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerVerify

open GoLean.Go.Types.CheckerVerify

private def decode : Nat → List Int → IO (List (Option String))
  | 0, [] => pure []
  | count + 1, size :: rest => do
    let tail ← decode count (if size < 0 then rest else rest.drop size.toNat)
    let message := if size < 0 then none else
      some (String.ofList ((rest.take size.toNat).map fun point => Char.ofNat point.toNat))
    return message :: tail
  | _, _ => throw (IO.userError "incomplete constraint outcome")

def main : IO Unit := runTuple fun row => do
  let context :: count :: parameters :: raw := row |
    throw (IO.userError "missing verification counts")
  let outcomes ← decode parameters.toNat raw
  let (visited, result) := verify (context == 1) count.toNat outcomes
  return s!"{visited}:" ++ match result with
  | .success => "-1"
  | .failure index cause => s!"{index}:{cause}"
  | .assertion stage => "panic:" ++ stage
