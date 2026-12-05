import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerContext

open GoLean.Go.Types.CheckerContext

private def inputState (kind : Int) : CheckerState :=
  ⟨if kind < 2 then none else some (kind.toNat - 2)⟩

private def simulate (states : List CheckerState) (nextFresh : Nat) :
    List Int → Except Unit (List Nat)
  | [] => .ok []
  | index :: more => do
    let result ← context states[index.toNat]? nextFresh
    let rest ← simulate (states.set index.toNat result.stored) result.nextFresh more
    return result.returned :: rest

def main : IO Unit := runTuple fun row => do
  let outcome ← match row with
    | [-1] => pure (simulate [] 3 [0])
    | a :: b :: calls => pure (simulate [inputState a, inputState b] 3 calls)
    | _ => throw (IO.userError "expected two checker states or nil receiver")
  return match outcome with
  | .error () => "panic"
  | .ok identities => String.intercalate "," (identities.map toString)
