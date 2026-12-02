import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakePointerArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, hasPointer] := row | throw (IO.userError "expected input and pointer state")
  let initial : Option Bool := if hasPointer == 1 then some true else none
  let input : PointerInput Bool := match index with
    | 0 => .nullToken (.ok ())
    | 1 => .nullToken (.error "unexpected-eof")
    | 2 => .other fun _ => (true, none)
    | 3 => .other fun _ => (false, none)
    | _ => .other fun old => (old, some "type")
  let (marshal, unmarshal) := makePointerArshaler false (fun b => .ok (toString b))
  let encoded ← match marshal initial with
    | .ok token => pure token
    | .error err => throw (IO.userError err)
  let (result, allocated, err) := unmarshal initial input
  let value := result.map toString |>.getD "nil"
  let identity := if allocated then "new" else if result.isSome then "same" else "nil"
  return s!"{encoded}|{value}|{identity}|{err.getD "ok"}"
