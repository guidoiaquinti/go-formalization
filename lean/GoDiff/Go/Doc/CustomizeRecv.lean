import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.CustomizeRecv

open GoLean.Go.Doc

private def wire (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let shape :: embedded :: level :: position :: raw := row |
    throw (IO.userError "incomplete customizeRecv profile")
  let name ← raw.mapM (wordInput 8)
  let input := match shape with
    | 0 => CustomizeRecvInput.nilFunc
    | 1 | 2 | 3 | 4 => .rejected 1
    | 5 | 6 | 7 | 8 => .invalidField
    | 9 | 11 => .live false (Int64.ofInt position) [0, 0, 0, 0, 0] 1
    | _ => .live true (Int64.ofInt position) [0, 0, 0, 0, 0] 1
  match customizeRecv input (name.map BitVec.toNat) (embedded == 1) level with
  | .error () => return "panic"
  | .ok .nilFunc => return "nil"
  | .ok (.unchanged id) => return s!"unchanged:{id}"
  | .ok (.copied layers shared star pos name recv level) =>
    let mark := star.map (toString ∘ Int64.toInt) |>.getD "-"
    return s!"copy:{layers == [1, 1, 1, 1, 1]}:{shared == 1}:{mark}:{pos.toInt}:{wire name}:{wire recv}:{level}"
