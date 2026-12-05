import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.OutBufLifecycle

open GoLean.Cmd.Link.Internal.Ld.OutBufLifecycle

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (r : Nat × State) : String :=
  let (code, state) := r
  s!"{code}:{if handlePresent state.handle then 1 else 0}:{state.name}:{state.offset}:{bytes state.heap}:{bytes state.disk}"

def main : IO Unit := runTuple fun row => do
  let pre :: available :: closeKind :: view :: offset :: data := row
    | throw (IO.userError "expected output file lifecycle fixture")
  let handle := match pre with
    | 1 => Handle.writable
    | 2 => Handle.readOnly
    | 3 => Handle.closed
    | _ => Handle.none
  let state : State := ⟨handle, 1, offset, data.map Int.toNat, [5, 6, 7], false⟩
  let opened := openFile state (available = 1)
  let state := if view = 1 then {opened.2 with handle := .none, isView := true} else opened.2
  let closed := if closeKind = 1 then errorClose state else close state
  return render opened ++ "|" ++ render closed
