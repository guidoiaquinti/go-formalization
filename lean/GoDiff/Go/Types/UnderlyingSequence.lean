import GoLean.Go.Types.UnderlyingSequence
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.UnderlyingSequence

private def source (id : Nat) : Source :=
  match id with
  | 10 | 11 => .ordinary id 4
  | 12 | 13 => .ordinary id 1
  | 16 | 17 => .parameter []
  | 18 | 20 => .parameter [⟨4,4,4,true⟩,⟨10,10,4,false⟩,⟨5,5,5,false⟩]
  | 19 => .parameter [⟨13,12,1,false⟩,⟨4,4,4,true⟩]
  | 21 => .parameter [⟨11,10,4,true⟩]
  | 22 => .parameter [⟨2,2,2,false⟩]
  | 23 => .ordinary id 9
  | _ => .ordinary id id

private def classify : Nat → NilKind
  | 2 => .unsafePointer
  | 4 | 5 | 6 | 7 | 8 | 10 => .reference
  | 9 => .ordinaryInterface
  | _ => .other

private def pairText (pair : Pair) : String := s!"{pair.1.getD 0}:{pair.2.getD 0}"

def main : IO Unit := runTuple fun row => do
  let [id, stop1, stop2, refresh] := row | throw (IO.userError "invalid underlying-sequence row")
  let left := source id.toNat
  let right := if refresh != 0 then .parameter [⟨1,1,1,false⟩] else left
  let gather := fun stop item (r : List String) =>
    (stop == 0 || r.length + 1 < stop, r ++ [item])
  let (a, pairs) := all left (fun p => gather stop1.toNat (pairText p)) []
  let (b, under) := underIs left (fun u => gather stop1.toNat (toString (u.getD 0))) []
  let first := typeSet (fun _ => left) (fun p => gather stop1.toNat (pairText p)) []
  let second := typeSet (fun _ => right) (fun p => gather stop2.toNat (pairText p)) []
  return s!"{a}|{String.intercalate "," pairs}|{b}|{String.intercalate "," under}|{String.intercalate "," first}|{String.intercalate "," second}|{hasNil left classify}"
