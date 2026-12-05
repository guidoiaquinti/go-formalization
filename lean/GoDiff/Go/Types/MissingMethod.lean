import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.MissingMethod

open GoLean.Go.Types.MissingMethod

def main : IO Unit := runTuple fun row => do
  let [kind, static, reqA, reqZ, gotA, gotZ] := row | throw (IO.userError "expected method profile")
  let offered : Int → Offered
    | 1 => .method 1
    | 2 => .method 2
    | 3 => if kind = 2 then .method 1 else .pointerOnly
    | 4 => .field
    | 5 => .ambiguous
    | _ => .absent
  let required := [(1, reqA, gotA), (2, reqZ, gotZ)].filterMap fun (id, req, got) =>
    if req = 0 then none else some (id, req.toNat, offered got)
  return match missingMethod (kind == 0) (static == 1) required with
  | none => "0 false"
  | some (id, wrong) => s!"{id} {wrong}"
