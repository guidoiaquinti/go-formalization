import GoLean.Go.Types.InterfaceLayout
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.InterfaceLayout

private def pool : List (Option View) :=
  [none, some ⟨true,false,[],[]⟩, some ⟨false,false,[],[]⟩,
   some ⟨false,false,["M()"],[]⟩, some ⟨false,false,["Z() bool","M()"],[]⟩,
   some ⟨false,false,[],["int","[]string"]⟩,
   some ⟨false,false,["M()"],["example/p.X","A"]⟩,
   some ⟨false,true,[],["~int | string"]⟩,
   some ⟨false,true,["M()"],[]⟩,
   some ⟨false,true,[],["int","string"]⟩,
   some ⟨false,true,[],[]⟩, some ⟨false,false,[],["~int | string"]⟩]

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, checker, cleaners] =>
    let c := if checker == 0 then none else some 1
    let s := newInterface c (List.range cleaners.toNat) 99
    return s!"{s.checker.isSome}:{s.complete}:{s.cached}:{s.implicit}:{s.methodCount}:{s.embeddedCount}:{String.intercalate "," (s.cleaners.map toString)}"
  | [1, variant, _, _] =>
    let some data := pool[variant.toNat]? | throw (IO.userError "unknown interface formatting fixture")
    let value := (interfaceString data).getD "panic"
    return String.intercalate "," (value.toUTF8.data.toList.map (fun b => toString b.toNat))
  | _ => throw (IO.userError "invalid interface layout fixture")
