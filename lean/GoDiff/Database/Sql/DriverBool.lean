import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverBool

open GoLean.Database.Sql.Driver

def main : IO Unit := runTuple fun row => do
  let kind :: value :: data := row | throw (IO.userError "expected boolean conversion profile")
  let input : BoolInput := match kind with
    | 0 => .boolean (value != 0)
    | 1 | 2 => .integer value
    | 3 | 4 => .text (data.map fun n => UInt8.ofNat n.toNat)
    | _ => .unsupported
  return boolString ++ " " ++ (convertBool input).elim "error" toString
