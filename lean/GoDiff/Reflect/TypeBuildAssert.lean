import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeBuildAssert

open GoLean.Reflect

private def result (r : Except String α) (success : α → String) : String :=
  match r with
  | .error msg => "!" ++ msg
  | .ok x => success x

private def member (id word a64 : Nat) : MemberLayout :=
  match id with
  | 0 => ⟨1,1,true⟩
  | 1 => ⟨4,4,true⟩
  | 2 => ⟨8,a64,true⟩
  | 3 => ⟨3*word,word,false⟩
  | 4 => ⟨word,word,true⟩
  | 5 => ⟨0,1,true⟩
  | _ => ⟨2*word,word,true⟩

private def structFixture (mode a b word a64 : Nat) : Except String StructLayout :=
  let x := member a word a64
  let y := member b word a64
  let fields := if mode == 0 then [] else if mode == 1 then [x]
    else if mode == 3 then [x,member 5 word a64] else if mode == 5 then [⟨word,word,true⟩]
    else [x,y]
  let error : Option String :=
    if mode == 6 then some "no-name" else if mode == 7 then some "bad-name" else
    if mode == 8 then some "no-type" else if mode == 9 then some "duplicates" else
    if mode == 10 then some "package" else if mode == 11 then some "embedded-pointer" else
    if mode == 12 then some "embedded-method-first" else if mode == 13 then some "embedded-method-extra" else none
  structOf fields error

def main : IO Unit := runTuple fun row => do
  let [word,a64,mode,a,b,element,nil,n,source,target,hidden,number] := row
    | throw (IO.userError "expected struct/slice/assert profile")
  let str := result (structFixture mode.toNat a.toNat b.toNat word.toNat a64.toNat) fun s =>
    s!"{s.size}:{s.align}:{s.comparable}:{String.intercalate "." (s.offsets.map toString)}"
  let slice := result (sliceAt (nil == 1) n) fun (length,nil) =>
    s!"{length}:{nil}:{element}"
  let dynamic := (#[0,2,3,4,1,4,3,5,6,7,6] : Array Nat)[source.toNat]?.getD 0
  let value := if dynamic == 2 || dynamic == 3 then toString number
    else if dynamic == 4 then if source == 5 then "ptr:nil" else "ptr:live"
    else if dynamic == 5 then s!"func:{number+7}"
    else if dynamic == 6 then if source == 10 then "slice:nil" else "slice:1.2"
    else if dynamic == 7 then "true" else "slice:nil"
  let assertion := result (typeAssert dynamic target.toNat (hidden == 1) value) fun outcome =>
    outcome.getD "false"
  return s!"{str}|{slice}|{assertion}"
