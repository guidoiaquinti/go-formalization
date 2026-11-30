import GoLean.Math.Big.NatStack
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.NatStack

private def words (xs : List Nat) : String :=
  String.intercalate "," (xs.map toString)

private def state (s : Stack) : String :=
  match s with
  | none => "-"
  | some inner => s!"{inner.top}:{words (inner.backing.take inner.top)}"

def main : IO Unit := runTuple fun row => do
  let top :: count :: installed :: poolHit :: raw := row
    | throw (IO.userError "expected stack fixture")
  let backing := raw.map Int.toNat
  let initial : Inner := ⟨backing, top.toNat⟩
  let pooled := if poolHit == 0 then none else some (innerFree initial)
  let picked := getStackInner pooled
  let (inner, innerWords) := innerNat initial count.toNat
  let restored := innerRestore inner (innerSave initial)
  let s := if installed == 0 then getStack else some initial
  let (allocated, wrappedWords) := stackNat s pooled count.toNat
  let wrappedRestore := stackRestore allocated (stackSave s)
  return String.intercalate "|" [
    state getStack, state (some picked), toString (innerSave initial),
    state (some inner), words innerWords, state (some restored), state (some (innerFree restored)),
    toString (stackSave s), state allocated, words wrappedWords,
    state wrappedRestore, state (stackFree wrappedRestore)]
