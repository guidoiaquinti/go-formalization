import GoLean.Strconv.PrintClassification
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.PrintClassification

private def evaluate (width : Nat) (target : Int) (values : List Int) : IO String := do
  let key ← wordInput width target
  let list ← values.mapM fun value => (·.toNat) <$> wordInput width value
  let (pos, found) := bsearch list.toArray key.toNat
  return s!"{pos} {found}"

def main : IO Unit := runTuple fun row => do
  match row with
  | 16 :: target :: values => evaluate 16 target values
  | 32 :: target :: values => evaluate 32 target values
  | _ => throw (IO.userError "expected key width, target, and values")
