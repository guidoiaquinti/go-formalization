import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverDefault

open GoLean.Database.Sql.Driver

private def wire (data : List Nat) : String := String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let kind :: word :: bytes := row | throw (IO.userError "expected kind, word and bytes")
  let bytes := bytes.map Int.toNat
  let word := BitVec.ofInt 64 word
  let input : DefaultInput := match kind with
    | 0 => .accepted (.signed word.toInt)
    | 1 => .signed word.toInt
    | 2 => .unsigned word true
    | 3 => .unsigned word false
    | 4 => .nilPointer
    | 5 => .pointer (.pointer (.signed word.toInt))
    | 7 => .bytes none
    | 8 => .bytes (some bytes)
    | 9 => .text bytes
    | 10 => .boolean (word != 0)
    | 11 | 12 => .floating word.toNat
    | 13 | 17 => .valuer (.ok (some (.signed word.toInt)))
    | 14 => .valuer (.ok none)
    | 15 => .valuer (.error "delegate")
    | 16 => .valuer (.ok (some .nullValue))
    | 18 => .accepted .decimal
    | 19 => .uuid bytes
    | _ => .unsupported
  return match defaultConvert input with
  | .error msg => "error:" ++ msg
  | .ok .nullValue => "nil"
  | .ok (.signed n) => s!"int:{n}"
  | .ok (.boolean b) => s!"bool:{b}"
  | .ok (.bytes none) => "nil-bytes"
  | .ok (.bytes (some b)) => "bytes:" ++ wire b
  | .ok (.text b) => "text:" ++ wire b
  | .ok (.floating bits) => s!"float:{bits}"
  | .ok .decimal => "decimal"
