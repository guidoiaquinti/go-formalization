import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeIndirect

open GoLean.Reflect.MakeIndirect

private def render : Except Nat Made → String
  | .error code => s!"e{code}"
  | .ok made => s!"{made.identity}:{made.length}:{made.capacity}"

def main : IO Unit := runTuple fun row => do
  let [identity, kind, direction, length, capacity, buffer, hint, indirectCase] := row
    | throw (IO.userError "expected reflect constructor fixture")
  let typ : Shape := ⟨identity.toNat, kind.toNat, direction.toNat⟩
  let value := match indirectCase with
    | 0 => Value.invalid
    | 1 => .pointer none
    | 2 | 3 => .pointer (some 2)
    | _ => .nonpointer 1
  return String.intercalate " " [render (makeSlice typ length capacity),
    render (makeChan typ buffer), render (makeMap typ),
    render (makeMapWithSize typ hint), toString (indirect value)]
