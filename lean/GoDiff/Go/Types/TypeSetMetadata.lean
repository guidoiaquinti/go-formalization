import GoLean.Go.Types.TypeSetMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.TermAlgebra (TypeView)
open GoLean.Go.Types.TermList (Entry)
open GoLean.Go.Types.TypeSetMetadata

private def types : Array TypeView := #[
  ⟨1,1,"int"⟩, ⟨2,2,"[]int"⟩, ⟨3,1,"p.A"⟩, ⟨4,4,"*[]int"⟩]

private def entry : Nat → Entry
  | 0 => ⟨0,none⟩
  | 1 => ⟨1,some ⟨false,none⟩⟩
  | 2 => ⟨2,some ⟨false,types[0]?⟩⟩
  | 3 => ⟨3,some ⟨true,types[0]?⟩⟩
  | 4 => ⟨4,some ⟨false,types[1]?⟩⟩
  | 5 => ⟨5,some ⟨true,types[1]?⟩⟩
  | 6 => ⟨6,some ⟨false,types[2]?⟩⟩
  | _ => ⟨7,some ⟨false,types[3]?⟩⟩

private def methodText (id : Nat) : List String :=
  match id with
  | 0 => []
  | 1 => ["func p.A()"]
  | 2 => ["func p.A()", "func p.b(x int) bool"]
  | _ => ["func p.b(x int) bool"]

private abbrev Seen := Option (List (Nat × Bool))

private def compare (entry : Entry) (seen : Seen) : Bool × Seen :=
  let id := ((entry.term.bind (·.typ)).map (·.identical)).getD 0
  match seen with
  | none => (id != 2, none)
  | some entries =>
    let old := entries.lookup id
    if old == some true then (true, seen)
    else (id != 2, some ((id,true) :: entries.filter (fun e => e.1 != id)))

private def initialSeen : Nat → Seen
  | 0 => none
  | 1 => some []
  | 2 => some [(2,true)]
  | _ => some [(2,false)]

private def describeSeen (seen : Seen) : String :=
  match seen with
  | none => "-"
  | some entries => String.ofList ([1,2,3,4].map fun id => match entries.lookup id with
    | some true => '1'
    | some false => '0'
    | none => '-')

def main : IO Unit := runTuple fun row => do
  let lm :: rm :: flag :: mode :: count :: ids := row | throw (IO.userError "invalid type-set row")
  let left : TypeSet := ⟨(ids.take count.toNat).map (entry ∘ Int.toNat), methodText lm.toNat, flag != 0⟩
  let right : TypeSet := ⟨(ids.drop count.toNat).map (entry ∘ Int.toNat), methodText rm.toNat, flag == 0⟩
  let (answer, seen) := isComparable left compare (initialSeen mode.toNat)
  let answer := (answer.map toString).getD "panic"
  return s!"{typeSetString left}|{answer}|{describeSeen seen}|{subsetOf left right}"
