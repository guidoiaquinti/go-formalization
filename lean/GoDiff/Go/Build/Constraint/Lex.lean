import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.Lex

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let offset :: values := row | throw (IO.userError "expected byte offset")
  let runes := values.map fun value =>
    let packed := value.toNat
    LexRune.mk (packed / 8) (packed % 8 / 2 + 1) (packed % 2 == 1)
  match lexExpr offset.toNat runes with
  | .token start length isTag => return s!"token {start} {length} {isTag}"
  | .invalid start code => return s!"invalid {start} {code}"
