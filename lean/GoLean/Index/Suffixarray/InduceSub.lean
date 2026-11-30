import GoLean.Index.Suffixarray.Buckets

namespace GoLean.Index.Suffixarray

structure InduceSubState (width : Nat) where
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

private def induceSubLeft (lower : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceSubState width) : InduceSubState width :=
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
      if j == 0 then (symbol,cursor,bucket,sa)
      else if j < 0 then (symbol,cursor,bucket,sa.set! i (BitVec.ofInt width (-j)))
      else
        let k := j.toNat-1
        let ch := chars[k]!
        let value := if chars[k-1]! < ch then -Int.ofNat k else Int.ofNat k
        putLeft ch.toNat (BitVec.ofInt width value) (symbol,cursor,bucket,sa.set! i 0))
    initial
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}},suffixes,state.length⟩

private def induceSubRight (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceSubState width) : InduceSubState width :=
  let (_, buckets) := upper text state.buckets
  let bucket := (buckets.bucket.backing.getD []).toArray
  let chars := text.toArray
  let (_, _, _, bucket, suffixes) := (List.range state.length).reverse.foldl
    (fun (top,symbol,cursor,bucket,sa) i =>
      let j : Int := sa[i]!.toInt
      if j == 0 then (top,symbol,cursor,bucket,sa)
      else
        let sa := sa.set! i 0
        if j < 0 then
          (top-1,symbol,cursor,bucket,sa.set! (top-1) (BitVec.ofInt width (-j)))
        else
          let k := j.toNat-1
          let ch := chars[k]!
          let value := if chars[k-1]! > ch then -Int.ofNat k else Int.ofNat k
          let (symbol,cursor,bucket,sa) := putRight ch.toNat (BitVec.ofInt width value) (symbol,cursor,bucket,sa)
          (top,symbol,cursor,bucket,sa))
    (state.length,0,bucket[0]!,bucket,state.suffixes)
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}},suffixes,state.length⟩

def induceSubLByte32 := induceSubLeft bucketMinByte32
def induceSubLByte64 := induceSubLeft bucketMinByte64
def induceSubL32 := induceSubLeft bucketMin32
def induceSubL64 := induceSubLeft bucketMin64

def induceSubSByte32 := induceSubRight bucketMaxByte32
def induceSubSByte64 := induceSubRight bucketMaxByte64
def induceSubS32 := induceSubRight bucketMax32
def induceSubS64 := induceSubRight bucketMax64

private def exampleState (width size : Nat) (afterL : Bool) : InduceSubState width :=
  ⟨⟨⟨none,0⟩,⟨some (List.replicate size 0),size⟩⟩,
    if afterL then #[0,0,4,2,0] else #[0,3,0,0,0],5⟩

set_option maxRecDepth 4096 in
theorem induceSubLByte32_alternating :
    (induceSubLByte32 [2,1,2,1,2] (exampleState 32 256 false)).suffixes = #[0,0,4,2,0] := rfl
set_option maxRecDepth 4096 in
theorem induceSubLByte64_alternating :
    (induceSubLByte64 [2,1,2,1,2] (exampleState 64 256 false)).suffixes = #[0,0,4,2,0] := rfl
theorem induceSubL32_alternating :
    (induceSubL32 [2,1,2,1,2] (exampleState 32 3 false)).suffixes = #[0,0,4,2,0] := rfl
theorem induceSubL64_alternating :
    (induceSubL64 [2,1,2,1,2] (exampleState 64 3 false)).suffixes = #[0,0,4,2,0] := rfl
set_option maxRecDepth 4096 in
theorem induceSubSByte32_alternating :
    (induceSubSByte32 [2,1,2,1,2] (exampleState 32 256 true)).suffixes = #[0,0,0,3,1] := rfl
set_option maxRecDepth 4096 in
theorem induceSubSByte64_alternating :
    (induceSubSByte64 [2,1,2,1,2] (exampleState 64 256 true)).suffixes = #[0,0,0,3,1] := rfl
theorem induceSubS32_alternating :
    (induceSubS32 [2,1,2,1,2] (exampleState 32 3 true)).suffixes = #[0,0,0,3,1] := rfl
theorem induceSubS64_alternating :
    (induceSubS64 [2,1,2,1,2] (exampleState 64 3 true)).suffixes = #[0,0,0,3,1] := rfl

end GoLean.Index.Suffixarray
