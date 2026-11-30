import GoLean.Go.Types.TermList
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.TermAlgebra (TypeView)
open GoLean.Go.Types.TermList

private def types : Array TypeView := #[⟨1,1,"int"⟩, ⟨2,2,"string"⟩, ⟨3,1,"p.A"⟩]

private def term : Nat → Entry
  | 0 => ⟨0,none⟩
  | 1 => ⟨1,some ⟨false,none⟩⟩
  | 2 => ⟨2,some ⟨true,none⟩⟩
  | 3 => ⟨3,some ⟨false,types[0]?⟩⟩
  | 4 => ⟨4,some ⟨true,types[0]?⟩⟩
  | 5 => ⟨5,some ⟨false,types[1]?⟩⟩
  | 6 => ⟨6,some ⟨false,types[2]?⟩⟩
  | 7 => ⟨7,some ⟨false,types[0]?⟩⟩
  | _ => ⟨8,some ⟨false,none⟩⟩

private def describe (xs : Terms) : String :=
  String.intercalate "," (xs.map (toString ∘ Entry.id))

def main : IO Unit := runTuple fun row => do
  let candidate :: yTerm :: spareCount :: leftLen :: entries := row
    | throw (IO.userError "invalid term-list header")
  let left := (entries.take leftLen.toNat).map (term ∘ Int.toNat)
  let right := (entries.drop leftLen.toNat).map (term ∘ Int.toNat)
  let spare := List.replicate spareCount.toNat (term 7)
  let shared := term 8
  let some t := types[candidate.toNat]? | throw (IO.userError "invalid candidate type")
  let joined := union shared left right spare
  return s!"{termListString left}|{isEmpty left}|{isAll left}|{describe (norm shared left)}|{describe joined.terms}|{describe joined.leftBacking}|{describe (intersect shared left right)}|{equal left right}|{includes left t}|{supersetOf left (term yTerm.toNat).term}|{subsetOf left right}"
