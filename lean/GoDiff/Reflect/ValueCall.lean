import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueCall

open GoLean.Reflect

private def profile (mode : Int) (a b c : Int) : List CallArg :=
  let named : Int → CallArg := fun n => ⟨1,n,[],false,false⟩
  let plain : Int → CallArg := fun n => ⟨2,n,[],false,false⟩
  let x : CallArg := named a
  let y : CallArg := named b
  let z : CallArg := named c
  let zero : CallArg := ⟨0,0,[],false,false⟩
  match mode with
  | 0 => []
  | 1 => [x]
  | 2 => [x,y]
  | 3 => [x,y,z]
  | 4 => [x,plain b]
  | 5 => [plain a,plain b]
  | 6 => [x,zero]
  | 7 => [{x with hidden := true},y]
  | 8 => [x,{y with hidden := true}]
  | 9 => [x,⟨3,0,[b,c],false,false⟩]
  | 10 => [x,⟨3,0,[],true,false⟩]
  | 11 => [x,⟨3,0,[],false,false⟩]
  | 12 => [x,⟨5,0,[b,c],false,false⟩]
  | 13 => [x,⟨3,0,[b,c],false,true⟩]
  | 14 => [zero,plain b]
  | 15 => [x,plain b,zero]
  | _ => [x,⟨4,0,[b,c],false,false⟩]

private def render (r : CallResult) : String :=
  s!"{r.status}:{r.trace}:{(r.first.map toString).getD "-"}"

def main : IO Unit := runTuple fun row => do
  let [fn, hidden, fail, mode, a, b, c] := row
    | throw (IO.userError "expected Value call profile")
  let args := profile mode a b c
  return s!"{render (valueCall fn.toNat (hidden == 1) (fail == 1) args)}|{render (valueCallSlice fn.toNat (hidden == 1) (fail == 1) args)}"
