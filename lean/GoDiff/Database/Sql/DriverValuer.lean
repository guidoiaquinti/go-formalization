import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverValuer

open GoLean.Database.Sql.Driver

def main : IO Unit := runTuple fun row => do
  let [kind, value, fail] := row | throw (IO.userError "expected Valuer profile")
  let invoke := fun () =>
    if kind = 4 then ValuerResult.panicked else .returned value (fail != 0)
  return match callValuerValue (kind = 0 || kind = 1) (kind = 0 || kind = 2) invoke with
  | .nullValue => "nil"
  | .returned n failed => s!"{n}:{failed}:1"
  | .panicked => "panic"
