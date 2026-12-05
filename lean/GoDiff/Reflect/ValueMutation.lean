import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueMutation

open GoLean.Reflect

private def result (r : Except String MutationState) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok s =>
    if s.kind == 23 then
      s!"{s.length}:{s.capacity}:{s.nil}:{s.detached}:{s.grown}:{String.intercalate "." (s.backing.map toString)}"
    else if s.kind == 21 then s!"{s.length}:{s.nil}:{s.detached}"
    else toString s.zero

def main : IO Unit := runTuple fun row => do
  let [kind, len, cap, nil, zero, route, n, width] := row
    | throw (IO.userError "expected Value mutation profile")
  let s : MutationState := ⟨kind.toNat,len.toNat,cap.toNat,nil == 1,
    (List.range cap.toNat).map (·+1),zero == 1,false,false⟩
  let r := route.toNat
  return s!"{result (valueSetLen s r n)}|{result (valueSetCap s r n)}|{result (valueGrow s r width.toNat n)}|{result (valueClear s)}|{result (valueSetZero s r)}"
