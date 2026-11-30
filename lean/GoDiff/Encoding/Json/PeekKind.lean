import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PeekKind

def main : IO Unit := runTuple fun row => do
  let mode :: previous :: cached :: tail := row | throw (IO.userError "missing peek inputs")
  let last := match mode with
    | 0 | 1 | 2 => if mode == 2 then 1 else 0
    | 3 => 0x8000000000000000
    | 4 => 0x8000000000000001
    | _ => 0x8000000000000002
  let tokens : GoLean.Encoding.Json.TokenStack.Machine :=
    { stack := if mode == 0 then [] else [1], last := last }
  let bytes := tail.map Int.toNat
  let helper := GoLean.Encoding.Json.peekBufferedKind tokens bytes previous.toNat cached
  let wrapped := GoLean.Encoding.Json.peekTextKind tokens bytes previous.toNat cached
  let render := fun (r : GoLean.Encoding.Json.PeekResult) => s!"{r.kind} {r.position} {r.issue}"
  return render helper ++ "|" ++ render wrapped
