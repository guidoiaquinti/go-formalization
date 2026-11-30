import GoLean.Index.Suffixarray.InduceSub
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def state (text : List Int) (mode : Int) (size : Nat) (sa : List Int) : InduceSubState width :=
  let counts := text.foldl (fun (bins : Array (BitVec width)) c =>
    bins.set! c.toNat (bins[c.toNat]! + 1)) (Array.replicate size 0)
  let bins : List (BitVec width) :=
    if mode == 1 then (-1) :: List.replicate (size-1) 90 else counts.toList
  let freq : View (BitVec width) := if mode == 0 then ⟨none,0⟩ else ⟨some (bins ++ [91,92]),size⟩
  ⟨⟨freq,⟨some (List.replicate size 90 ++ [93,94]),size⟩⟩,
    ((sa.map (BitVec.ofInt width)) ++ [95,96]).toArray,text.length⟩

private def runs (xs : List (BitVec w)) : String :=
  let (_, _, out) := xs.foldl (fun (i, prev, out) value =>
    (i+1,some value,if prev == some value then out else s!"{i}:{value.toInt}" :: out))
    (0,none,[])
  String.intercalate "," out.reverse

private def wire (r : InduceSubState w) : String :=
  s!"{runs r.suffixes.toList}/{runs (r.buckets.bucket.backing.getD [])}/{runs (r.buckets.frequency.backing.getD [])}"

def main : IO Unit := runTuple fun row => do
  let mode :: bins :: length :: raw := row | throw (IO.userError "expected substring induced passes fixture")
  let text := raw.take length.toNat
  let left := (raw.drop length.toNat).take length.toNat
  let right := raw.drop (2 * length.toNat)
  let size := bins.toNat
  return String.intercalate "|" [
    wire (induceSubLByte32 text (state text mode 256 left)),wire (induceSubLByte64 text (state text mode 256 left)),
    wire (induceSubL32 text (state text mode size left)),wire (induceSubL64 text (state text mode size left)),
    wire (induceSubSByte32 text (state text mode 256 right)),wire (induceSubSByte64 text (state text mode 256 right)),
    wire (induceSubS32 text (state text mode size right)),wire (induceSubS64 text (state text mode size right))]
