import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverValue

open GoLean.Database.Sql.Driver

def main : IO Unit := runTuple fun row => do
  let [code] := row | throw (IO.userError "expected dynamic type category")
  let kind : ValueKind := match code with
    | 0 => .nilInterface
    | 1 => .bytes
    | 2 => .boolean
    | 3 => .float64
    | 4 => .int64
    | 5 => .string
    | 6 => .time
    | 7 => .decimal
    | _ => .other
  return s!"{isValue kind} {isScanValue kind}"
