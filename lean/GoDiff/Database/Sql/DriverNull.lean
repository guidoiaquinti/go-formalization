import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverNull

open GoLean.Database.Sql.Driver

private def render : Conversion → String
  | .nullValue => "nil"
  | .rejected => "reject"
  | .delegated value failed => s!"{value}:{failed}:1"
  | .panicked => "panic"

def main : IO Unit := runTuple fun row => do
  let [kind, value, failure, missing] := row | throw (IO.userError "expected converter profile")
  let delegate := fun () =>
    if missing != 0 then Conversion.panicked else .delegated value (failure != 0)
  return s!"{render (convertNull (kind = 0) delegate)} {render (convertNotNull (kind = 0) delegate)}"
