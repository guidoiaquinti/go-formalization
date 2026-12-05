import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverString

open GoLean.Database.Sql.Driver

def main : IO Unit := runTuple fun row => do
  let kind :: data := row | throw (IO.userError "expected kind and bytes")
  let data := data.map Int.toNat
  let input : StringInput := match kind with
    | 0 => .text data
    | 1 => .bytes (some data)
    | 2 => .bytes none
    | _ => .formatted data
  let wire := fun bs : List Nat => String.intercalate "," (bs.map toString)
  return match convertString input with
    | .text bs => "text:" ++ wire bs
    | .bytes none => "nil-bytes"
    | .bytes (some bs) => "bytes:" ++ wire bs
