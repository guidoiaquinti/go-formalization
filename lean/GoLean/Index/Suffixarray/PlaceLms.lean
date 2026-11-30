import GoLean.Index.Suffixarray.Buckets

namespace GoLean.Index.Suffixarray

structure PlaceState (width : Nat) where
  buckets : BucketState width
  suffixes : Array (BitVec width)

private def place (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : PlaceState width) : Nat × PlaceState width :=
  let (_, buckets) := upper text state.buckets
  let initial := (buckets.bucket.backing.getD []).toArray
  let (_, _, count, last, bucket, sa) := text.zipIdx.reverse.foldl
    (fun (next, isS, count, last, bucket, sa) (current, index) =>
      if current < next then (current,true,count,last,bucket,sa)
      else if isS && current > next then
        let symbol := next.toNat
        let slot := bucket[symbol]! - 1
        (current,false,count+1,slot.toNat,bucket.set! symbol slot,
          sa.set! slot.toNat (BitVec.ofNat width (index+1)))
      else (current,isS,count,last,bucket,sa))
    (0,false,0,0,initial,state.suffixes)
  let sa := if count > 1 then sa.set! last 0 else sa
  (count, ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}}, sa⟩)

def placeLmsByte32 := place bucketMaxByte32
def placeLmsByte64 := place bucketMaxByte64
def placeLms32 := place bucketMax32
def placeLms64 := place bucketMax64

private def fixture (width size : Nat) : PlaceState width :=
  ⟨⟨⟨none,0⟩,⟨some (List.replicate size 0),size⟩⟩,#[0,0,0,0,0]⟩

set_option maxRecDepth 4096 in
theorem placeLmsByte32_clears :
    (placeLmsByte32 [2,1,2,1,2] (fixture 32 256)).2.suffixes = #[0,3,0,0,0] := rfl

set_option maxRecDepth 4096 in
theorem placeLmsByte64_clears :
    (placeLmsByte64 [2,1,2,1,2] (fixture 64 256)).2.suffixes = #[0,3,0,0,0] := rfl

theorem placeLms32_clears :
    (placeLms32 [2,1,2,1,2] (fixture 32 3)).2.suffixes = #[0,3,0,0,0] := rfl

theorem placeLms64_clears :
    (placeLms64 [2,1,2,1,2] (fixture 64 3)).2.suffixes = #[0,3,0,0,0] := rfl

end GoLean.Index.Suffixarray
