import GoLean.Index.Suffixarray.Buckets

namespace GoLean.Index.Suffixarray

structure InduceState (width : Nat) where
  buckets : BucketState width
  suffixes : Array (BitVec width)
  length : Nat

private def putLeft (symbol : Nat) (entry : BitVec width)
    (state : Nat × BitVec width × Array (BitVec width) × Array (BitVec width)) :=
  let (saved, cursor, bucket, sa) := state
  let (cursor, bucket) :=
    if saved == symbol then (cursor, bucket)
    else (bucket[symbol]!, bucket.set! saved cursor)
  (symbol, cursor+1, bucket, sa.set! cursor.toNat entry)

private def putRight (symbol : Nat) (entry : BitVec width)
    (state : Nat × BitVec width × Array (BitVec width) × Array (BitVec width)) :=
  let (saved, cursor, bucket, sa) := state
  let (cursor, bucket) :=
    if saved == symbol then (cursor, bucket)
    else (bucket[symbol]!, bucket.set! saved cursor)
  let cursor := cursor-1
  (symbol, cursor, bucket, sa.set! cursor.toNat entry)

private def induceLeft (lower : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceState width) : InduceState width :=
  let (_, buckets) := lower text state.buckets
  let bucket := (buckets.bucket.backing.getD []).toArray
  let chars := text.toArray
  let last := text.length-1
  let symbol := chars[last]!.toNat
  let initial := putLeft symbol
    (BitVec.ofInt width (if chars[last-1]! < chars[last]! then -Int.ofNat last else Int.ofNat last))
    (symbol, bucket[symbol]!, bucket, state.suffixes)
  let (_, _, bucket, suffixes) := (List.range state.length).foldl
    (fun (symbol,cursor,bucket,sa) i =>
      let j : Int := sa[i]!.toInt
      if j ≤ 0 then (symbol,cursor,bucket,sa) else
        let k := j.toNat-1
        let ch := chars[k]!
        let value := if k > 0 && chars[k-1]! < ch then -Int.ofNat k else Int.ofNat k
        putLeft ch.toNat (BitVec.ofInt width value) (symbol,cursor,bucket,sa))
    initial
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}},suffixes,state.length⟩

private def induceRight (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceState width) : InduceState width :=
  let (_, buckets) := upper text state.buckets
  let bucket := (buckets.bucket.backing.getD []).toArray
  let chars := text.toArray
  let (_, _, bucket, suffixes) := (List.range state.length).reverse.foldl
    (fun (symbol,cursor,bucket,sa) i =>
      let j : Int := sa[i]!.toInt
      if j ≥ 0 then (symbol,cursor,bucket,sa) else
        let sa := sa.set! i (BitVec.ofInt width (-j))
        let k := (-j).toNat-1
        let ch := chars[k]!
        let value := if k > 0 && chars[k-1]! ≤ ch then -Int.ofNat k else Int.ofNat k
        putRight ch.toNat (BitVec.ofInt width value) (symbol,cursor,bucket,sa))
    (0,bucket[0]!,bucket,state.suffixes)
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}},suffixes,state.length⟩

def induceLByte32 := induceLeft bucketMinByte32
def induceLByte64 := induceLeft bucketMinByte64
def induceL32 := induceLeft bucketMin32
def induceL64 := induceLeft bucketMin64

def induceSByte32 := induceRight bucketMaxByte32
def induceSByte64 := induceRight bucketMaxByte64
def induceS32 := induceRight bucketMax32
def induceS64 := induceRight bucketMax64

private def exampleState (width size : Nat) (ordered : Bool) : InduceState width :=
  ⟨⟨⟨none,0⟩,⟨some (List.replicate size 0),size⟩⟩,if ordered then #[0,-1] else #[0,0],2⟩

set_option maxRecDepth 4096 in
theorem induceLByte32_two :
    (induceLByte32 [0,1] (exampleState 32 256 false)).suffixes = #[0,-1] := rfl
set_option maxRecDepth 4096 in
theorem induceLByte64_two :
    (induceLByte64 [0,1] (exampleState 64 256 false)).suffixes = #[0,-1] := rfl
theorem induceL32_two :
    (induceL32 [0,1] (exampleState 32 2 false)).suffixes = #[0,-1] := rfl
theorem induceL64_two :
    (induceL64 [0,1] (exampleState 64 2 false)).suffixes = #[0,-1] := rfl

set_option maxRecDepth 4096 in
theorem induceSByte32_two :
    (induceSByte32 [0,1] (exampleState 32 256 true)).suffixes = #[0,1] := rfl
set_option maxRecDepth 4096 in
theorem induceSByte64_two :
    (induceSByte64 [0,1] (exampleState 64 256 true)).suffixes = #[0,1] := rfl
theorem induceS32_two :
    (induceS32 [0,1] (exampleState 32 2 true)).suffixes = #[0,1] := rfl
theorem induceS64_two :
    (induceS64 [0,1] (exampleState 64 2 true)).suffixes = #[0,1] := rfl

end GoLean.Index.Suffixarray
