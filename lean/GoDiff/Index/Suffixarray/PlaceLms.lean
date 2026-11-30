import GoLean.Index.Suffixarray.PlaceLms
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def initial (text : List Int) (mode : Int) (size : Nat) : PlaceState width :=
  let bins : List (BitVec width) :=
    if mode == 1 then (-1) :: List.replicate (size-1) 90
    else (List.range size).map (fun i => BitVec.ofNat width ((text.filter (· == Int.ofNat i)).length))
  let freq : View (BitVec width) := if mode == 0 then ⟨none,0⟩ else ⟨some (bins ++ [91,92]),size⟩
  ⟨⟨freq,⟨some (List.replicate size 90 ++ [93,94]),size⟩⟩,
    (List.replicate text.length (0 : BitVec width) ++ [95,96]).toArray⟩

private def runs (xs : List (BitVec w)) : String :=
  let (_, _, out) := xs.foldl (fun (i, prev, out) value =>
    (i+1,some value,if prev == some value then out else s!"{i}:{value.toInt}" :: out))
    (0,none,[])
  String.intercalate "," out.reverse

private def wire (r : Nat × PlaceState w) : String :=
  s!"{r.1}/{runs r.2.suffixes.toList}/{runs (r.2.buckets.bucket.backing.getD [])}/{runs (r.2.buckets.frequency.backing.getD [])}"

def main : IO Unit := runTuple fun row => do
  let mode :: size :: text := row | throw (IO.userError "expected LMS placement fixture")
  return String.intercalate "|" [wire (placeLmsByte32 text (initial text mode 256)),
    wire (placeLmsByte64 text (initial text mode 256)),
    wire (placeLms32 text (initial text mode size.toNat)),
    wire (placeLms64 text (initial text mode size.toNat))]
