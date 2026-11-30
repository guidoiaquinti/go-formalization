import GoLean.Compress.Flate.HuffmanGeneration
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open GoLean.Compress.Flate.HuffmanGeneration

private def nums (ns : List Nat) : String := String.intercalate "," (ns.map toString)

private def leafText (leaves : List Leaf) : String :=
  String.intercalate "," (leaves.map fun leaf => s!"{leaf.literal}={leaf.frequency}")

private def initial (n : Nat) : Encoder :=
  ⟨Array.replicate n 264, Array.replicate 17 99, Array.replicate 287 ⟨65534,111⟩⟩

private def state (e : Encoder) : String :=
  let observed := e.frequencyCache.toList.zipIdx.filterMap fun (leaf,i) =>
    if leaf == ⟨65534,111⟩ then none else some s!"{i}={leaf.literal}={leaf.frequency}"
  s!"{nums (e.codes.toList.map BitVec.toNat)};{nums e.bitCount.toList};{String.intercalate "," observed}"

private def balanced (count : Nat) : List Nat :=
  if count ≤ 2 then [0,count]
  else
    let log := count.log2
    let short := 2^(log+1)-count
    (List.replicate log 0) ++ [short,count-short]

def main : IO Unit := runTuple fun row => do
  let bits :: bad :: num :: data := row.map Int.toNat
    | throw (IO.userError "expected Huffman generation row")
  let freq := data.take num
  let offsets := data.drop num
  let leaves := freq.zipIdx.filterMap (fun (n,i) => if n == 0 then none else some (⟨i,n⟩ : Leaf))
  let ordered := leaves.mergeSort (fun a b =>
    a.frequency < b.frequency || (a.frequency == b.frequency && a.literal ≤ b.literal))
  let encoder := initial (num+2)
  let cache := ordered.zipIdx.foldl (fun table (value, i) => table.set! i value) encoder.frequencyCache
  let counted := if ordered.length < 3 then "-" else
    match bitCounts { encoder with frequencyCache := cache } ordered (if bad == 1 then 16 else bits) with
    | .error problem => problem
    | .ok (table, e) => s!"{nums table};{state e}"
  let (assigned, sorted) := assignEncodingAndSize encoder (balanced leaves.length) ordered
  let encoded := match generate encoder freq bits with
    | .error issue => issue
    | .ok e => state e
  let literalTable := freq ++ List.replicate (286-freq.length) 0
  let offsetTable := offsets ++ List.replicate (30-offsets.length) 0
  let writer := match writerGenerate (initial 286) (initial 30) literalTable offsetTable with
    | .error issue => issue
    | .ok (l,o) => state l ++ "|" ++ state o
  return s!"{counted}|{state assigned};{leafText sorted}|{encoded}|{writer}"
