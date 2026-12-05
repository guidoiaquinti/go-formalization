import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.InputMemory

open GoLean.Regexp

private def render {α : Type} (outcome : Except Unit α) (showValue : α → String) : String :=
  match outcome with
  | .error _ => "panic"
  | .ok value => showValue value

private def flag (value : Bool) : Nat := if value then 1 else 0

def main : IO Unit := runTuple fun row => do
  let position :: length :: bytesLength :: data := row
    | throw (IO.userError "expected position, input length and prefix byte length")
  let xs := data.map Int.toNat
  let input : MemoryInput := ⟨xs.take length.toNat⟩
  let keys := xs.drop length.toNat
  let key : MemoryPrefix := ⟨keys.take bytesLength.toNat, keys.drop bytesLength.toNat⟩
  let pair := fun (r, w) => s!"{r} {w}"
  return String.intercalate " | " [
    s!"{flag (InputBytes.canCheckPrefix input)} {InputBytes.context input position} {flag (InputBytes.hasPrefix input key)} {render (InputBytes.index input key position) toString} {render (InputBytes.step input position) pair}",
    s!"{flag (InputString.canCheckPrefix input)} {InputString.context input position} {flag (InputString.hasPrefix input key)} {render (InputString.index input key position) toString} {render (InputString.step input position) pair}"]
