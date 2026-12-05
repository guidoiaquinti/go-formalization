import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Remember

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let mode :: offset :: n :: c :: id :: grown :: raw := row |
    throw (IO.userError "incomplete reader.remember row")
  let key := raw.map Int.toNat
  let other := key ++ [255]
  let original := (List.range 8 |>.map fun i => some (i + 1)).toArray
  let initial : RememberState := {
    fresh := 2
    heap := fun allocation => if allocation == 1 then original else #[]
    fixmap := if mode < 2 then none else some fun name =>
      if name == other then some (some ⟨1, 0, 8, 8⟩)
      else if name != key then none
      else if mode == 4 then some (some ⟨1, offset.toNat, n.toNat, c.toNat⟩)
      else if mode == 3 then some none else none
  }
  match remember (if mode == 0 then none else some initial) key
      (if id == 0 then none else some id.toNat) grown.toNat with
  | .error () => return "panic"
  | .ok result =>
    let some lookup := result.fixmap | throw (IO.userError "nil result map")
    let some (some dst) := lookup key | throw (IO.userError "missing result slice")
    let projection := ((result.heap dst.allocation).toList.drop dst.offset).take dst.capacity
    let values := [dst.allocation, dst.offset, dst.length, dst.capacity] ++
      (projection ++ (result.heap 1).toList).map (·.getD 0)
    return String.intercalate ":" (values.map toString)
