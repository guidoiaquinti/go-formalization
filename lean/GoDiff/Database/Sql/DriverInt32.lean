import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverInt32

open GoLean.Database.Sql.Driver

def main : IO Unit := runTuple fun row => do
  let width :: kind :: number :: text := row | throw (IO.userError "expected conversion profile")
  let input : Int32Input := match kind with
    | 0 | 1 => .integer number
    | 2 => .text (text.map Int.toNat)
    | _ => .unsupported
  return (convertInt32 width.toNat input).elim "error" toString
