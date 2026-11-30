import GoLean.Compress.Flate.HCode
import GoLean.Compress.Flate.ReverseBits

namespace GoLean.Compress.Flate.HuffmanGeneration

structure Leaf where
  literal : Nat := 0
  frequency : Nat := 0
  deriving DecidableEq, Inhabited

structure Encoder where
  codes : Array HCode
  bitCount : Array Nat
  frequencyCache : Array Leaf

structure Package where
  weight : Nat
  leaves : List Nat

private def makePairs : List Package → List Package
  | one :: two :: rest =>
    ⟨one.weight+two.weight,one.leaves ++ two.leaves⟩ :: makePairs rest
  | _ => []

private def merge : Nat → List Package → List Package → List Package
  | _, [], packages => packages
  | _, leaves, [] => leaves
  | 0, _, _ => []
  | fuel+1, a :: xs, b :: ys =>
    if a.weight < b.weight then a :: merge fuel xs (b :: ys)
    else b :: merge fuel (a :: xs) ys

private def packageLevels (leaves : List Package) : Nat → List Package
  | 0 => leaves
  | n+1 =>
    let pairs := makePairs (packageLevels leaves n)
    merge (leaves.length+pairs.length) leaves pairs

private def countDepths (leaves : List Leaf) (depth : Nat) : List Nat :=
  let items := leaves.zipIdx.map (fun (leaf, i) => (⟨leaf.frequency,[i]⟩ : Package))
  let packages := (packageLevels items (depth-1)).take (2*leaves.length-2)
  let counts := packages.foldl (fun totals p =>
    p.leaves.foldl (fun table id => table.modify id (·+1)) totals)
    (Array.replicate leaves.length 0)
  counts.toList

/-- Go 1.27.0 compress/flate/huffman_code.go:198. Builds the same ordered
package levels explicitly. Positive frequencies select pairs first on ties. -/
def bitCounts (encoder : Encoder) (list : List Leaf) (maxBits : Nat) :
    Except String (List Nat × Encoder) :=
  if maxBits ≥ 16 then .error "flate: maxBits too large"
  else
    let depth := min maxBits (list.length-1)
    let lengths := countDepths list depth
    let counts := (List.range depth).map (fun i => (lengths.filter (· == i+1)).length)
    let table := encoder.bitCount[0]! :: counts
    let bitCount := table.zipIdx.foldl (fun acc (value,index) => acc.set! index value) encoder.bitCount
    let frequencyCache := encoder.frequencyCache.set! list.length ⟨65535,65535⟩
    .ok (table,{ encoder with bitCount,frequencyCache })

private def insert (all : Array Leaf) (position : Nat) (leaves : List Leaf) : Array Leaf :=
  leaves.zipIdx.foldl (fun table (leaf,index) => table.set! (position+index) leaf) all

/-- Go 1.27.0 compress/flate/huffman_code.go:320. Ordered groups by width
are consumed from the back of the active frequency list. -/
def assignEncodingAndSize (encoder : Encoder) (bitCount : List Nat) (list : List Leaf) :
    Encoder × List Leaf :=
  let (encoder,remaining,assigned,_) :=
    bitCount.zipIdx.foldl (fun (encoder, remaining, assigned, code) (count, width) =>
      let current := code <<< 1
      if width == 0 || count == 0 then (encoder,remaining,assigned,current)
      else
        let prefixSize := remaining.length-count
        let group := (remaining.drop prefixSize).mergeSort (fun a b => a.literal ≤ b.literal)
        let codes := group.zipIdx.foldl (fun table (leaf,i) =>
          let width := BitVec.ofNat 8 width
          let value := reverseBits (BitVec.ofNat 16 (current+i)) width
          table.set! leaf.literal (newHCode value width)) encoder.codes
        ({ encoder with codes }, remaining.take prefixSize, group ++ assigned, current+count))
      (encoder,list,[],0)
  (encoder,remaining ++ assigned)

def generate (encoder : Encoder) (frequencies : List Nat) (maxBits : Nat) : Except String Encoder :=
  let nonzero := frequencies.zipIdx.filterMap (fun (freq,i) =>
    if freq == 0 then none else some (⟨i,freq⟩ : Leaf))
  let codes := frequencies.zipIdx.foldl (fun table (freq,i) =>
    if freq == 0 then table.set! i 0 else table) encoder.codes
  let frequencyCache := (insert encoder.frequencyCache 0 nonzero).set! nonzero.length ⟨0,0⟩
  let encoder := { encoder with codes, frequencyCache }
  if nonzero.length ≤ 2 then
    let codes := nonzero.zipIdx.foldl (fun table (leaf,i) =>
      table.set! leaf.literal (newHCode (BitVec.ofNat 16 i) 1)) codes
    .ok { encoder with codes }
  else
    let ordered := nonzero.mergeSort (fun a b =>
      a.frequency < b.frequency || (a.frequency == b.frequency && a.literal ≤ b.literal))
    let encoder := { encoder with frequencyCache := insert encoder.frequencyCache 0 ordered }
    (bitCounts encoder ordered maxBits).map fun (bitCount, counted) =>
      let (assigned, leaves) := assignEncodingAndSize counted bitCount ordered
      { assigned with frequencyCache := insert assigned.frequencyCache 0 leaves }

def writerGenerate (literal distance : Encoder) (counts offsets : List Nat) :
    Except String (Encoder × Encoder) := do
  return (← generate literal (counts.take 286) 15, ← generate distance (offsets.take 30) 15)

theorem bitCounts_invalid (e : Encoder) (leaves : List Leaf) :
    bitCounts e leaves 16 = .error "flate: maxBits too large" := rfl

theorem assignEncodingAndSize_empty (e : Encoder) (leaves : List Leaf) :
    assignEncodingAndSize e [] leaves = (e,leaves) := by simp [assignEncodingAndSize]

theorem generate_none (e : Encoder) (maxBits : Nat) :
    generate e [] maxBits = .ok { e with frequencyCache := e.frequencyCache.set! 0 ⟨0,0⟩ } := rfl

theorem writerGenerate_wraps (literal distance : Encoder) (counts offsets : List Nat) :
    writerGenerate literal distance counts offsets = (do
      let a ← generate literal (counts.take 286) 15
      let b ← generate distance (offsets.take 30) 15
      pure (a,b)) := rfl

end GoLean.Compress.Flate.HuffmanGeneration
