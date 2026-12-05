import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerCycleError

open GoLean.Go.Types.CheckerCycleError

private def declarations (fuel : Nat) (raw : List Int) : IO (List Declaration) := do
  match fuel, raw with
  | 0, [] => pure []
  | n+1, pos :: typ :: alias :: size :: bytes =>
    if size < 0 || bytes.length < size.toNat then throw (IO.userError "bad name size")
    let name := String.ofList ((bytes.take size.toNat).map fun c => Char.ofNat c.toNat)
    return ⟨pos.toNat, name, typ == 1, alias == 1⟩ :: (← declarations n (bytes.drop size.toNat))
  | _, _ => throw (IO.userError "invalid declaration list")

def main : IO Unit := runTuple fun row => do
  let start :: count :: raw := row | throw (IO.userError "expected declaration cycle")
  let cycle ← declarations count.toNat raw
  let some (changedAlias, diagnostics) := cycleError cycle start.toNat
    | throw (IO.userError "start outside cycle")
  let fields := diagnostics.map fun (pos, message) => s!"{pos}:{message}"
  return String.intercalate ";" ((changedAlias.map toString).getD "-" :: fields)
