import GoLean.Index.Suffixarray.Buckets
import Init.Data.Array.Lemmas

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

private abbrev WorkQueue (width : Nat) :=
  Nat × BitVec width × Array (BitVec width) × Array (BitVec width)

private def leftStep (chars : Array Int) : WorkQueue width → Nat → WorkQueue width
  | (symbol, cursor, bucket, sa), i =>
    let j := sa[i]!.toInt
    if j ≤ 0 then (symbol,cursor,bucket,sa) else
      let k := j.toNat-1
      let ch := chars[k]!
      let value := if k > 0 && chars[k-1]! < ch then -Int.ofNat k else Int.ofNat k
      putLeft ch.toNat (BitVec.ofInt width value) (symbol,cursor,bucket,sa)

private def rightStep (chars : Array Int) : WorkQueue width → Nat → WorkQueue width
  | (symbol, cursor, bucket, sa), i =>
    let j := sa[i]!.toInt
    if j ≥ 0 then (symbol,cursor,bucket,sa) else
      let sa := sa.set! i (BitVec.ofInt width (-j))
      let k := (-j).toNat-1
      let ch := chars[k]!
      let value := if k > 0 && chars[k-1]! ≤ ch then -Int.ofNat k else Int.ofNat k
      putRight ch.toNat (BitVec.ofInt width value) (symbol,cursor,bucket,sa)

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
  let (_, _, bucket, suffixes) := (List.range state.length).foldl (leftStep chars) initial
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}},suffixes,state.length⟩

private def induceRight (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceState width) : InduceState width :=
  let (_, buckets) := upper text state.buckets
  let bucket := (buckets.bucket.backing.getD []).toArray
  let chars := text.toArray
  let (_, _, bucket, suffixes) := (List.range state.length).reverse.foldl
    (rightStep chars) (0,bucket[0]!,bucket,state.suffixes)
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}},suffixes,state.length⟩

def induceLByte32 := induceLeft bucketMinByte32
def induceLByte64 := induceLeft bucketMinByte64
def induceL32 := induceLeft bucketMin32
def induceL64 := induceLeft bucketMin64

def induceSByte32 := induceRight bucketMaxByte32
def induceSByte64 := induceRight bucketMaxByte64
def induceS32 := induceRight bucketMax32
def induceS64 := induceRight bucketMax64

private abbrev QueueLists (width : Nat) :=
  Nat × BitVec width × List (BitVec width) × List (BitVec width)

private def contents : WorkQueue width → QueueLists width
  | (symbol, cursor, bucket, sa) => (symbol, cursor, bucket.toList, sa.toList)

private theorem listArray_read [Inhabited α] (xs : Array α) (i : Nat) :
    xs.toList[i]! = xs[i]! := by
  simp [getElem!_def]

/-- Advance the active bucket cursor and update the one destination.
The previous bucket receives its last cursor only on a symbol switch. -/
private def useCursor (right : Bool) (symbol : Nat) (entry : BitVec width) :
    QueueLists width → QueueLists width
  | (oldSymbol, cursor, bucket, suffixes) =>
    let start := if oldSymbol = symbol then cursor else bucket[symbol]!
    let stop := if right then start - 1 else start + 1
    let dest := if right then stop else start
    let bucket := if oldSymbol = symbol then bucket else bucket.set oldSymbol cursor
    (symbol, stop, bucket, suffixes.set dest.toNat entry)

private theorem putLeft_contents (symbol : Nat) (entry : BitVec width)
    (q : WorkQueue width) :
    contents (putLeft symbol entry q) = useCursor false symbol entry (contents q) := by
  obtain ⟨old, cursor, bucket, sa⟩ := q
  by_cases same : old = symbol <;>
    simp [contents, putLeft, useCursor, same, getElem!_def]

private theorem putRight_contents (symbol : Nat) (entry : BitVec width)
    (q : WorkQueue width) :
    contents (putRight symbol entry q) = useCursor true symbol entry (contents q) := by
  obtain ⟨old, cursor, bucket, sa⟩ := q
  by_cases same : old = symbol <;>
    simp [contents, putRight, useCursor, same, getElem!_def]

private def leftQueue (text : List Int) (q : QueueLists width) (i : Nat) : QueueLists width :=
  let (symbol, cursor, bucket, suffixes) := q
  let next := suffixes[i]!.toInt
  if 0 < next then
    let predecessor := next.toNat - 1
    let c := text[predecessor]!
    let marked := predecessor > 0 ∧ text[predecessor - 1]! < c
    let entry := BitVec.ofInt width (if marked then -Int.ofNat predecessor else Int.ofNat predecessor)
    useCursor false c.toNat entry (symbol, cursor, bucket, suffixes)
  else q

private def rightQueue (text : List Int) (q : QueueLists width) (i : Nat) : QueueLists width :=
  let (symbol, cursor, bucket, suffixes) := q
  let next := suffixes[i]!.toInt
  if next < 0 then
    let unmarked := suffixes.set i (BitVec.ofInt width (-next))
    let predecessor := (-next).toNat - 1
    let c := text[predecessor]!
    let marked := predecessor > 0 ∧ text[predecessor - 1]! ≤ c
    let entry := BitVec.ofInt width (if marked then -Int.ofNat predecessor else Int.ofNat predecessor)
    useCursor true c.toNat entry (symbol, cursor, bucket, unmarked)
  else q

private theorem leftStep_contents (text : List Int) (q : WorkQueue width) (i : Nat) :
    contents (leftStep text.toArray q i) = leftQueue text (contents q) i := by
  obtain ⟨old, cursor, bucket, sa⟩ := q
  by_cases positive : 0 < sa[i]!.toInt
  · have notSkip : ¬ sa[i]!.toInt ≤ 0 := by omega
    simp only [leftStep, ite_eq_right notSkip]
    rw [putLeft_contents]
    simp only [leftQueue, contents, listArray_read, ite_eq_left positive]
    simp [getElem!_def]
  · have skip : sa[i]!.toInt ≤ 0 := by omega
    simp only [leftStep, ite_eq_left skip, leftQueue, contents, listArray_read, ite_eq_right positive]

private theorem rightStep_contents (text : List Int) (q : WorkQueue width) (i : Nat) :
    contents (rightStep text.toArray q i) = rightQueue text (contents q) i := by
  obtain ⟨old, cursor, bucket, sa⟩ := q
  by_cases negative : sa[i]!.toInt < 0
  · have notSkip : ¬ 0 ≤ sa[i]!.toInt := by omega
    simp only [rightStep, ite_eq_right notSkip]
    rw [putRight_contents]
    simp only [rightQueue, contents, listArray_read, ite_eq_left negative, Array.toList_set!]
    simp [getElem!_def]
  · have skip : 0 ≤ sa[i]!.toInt := by omega
    simp only [rightStep, ite_eq_left skip, rightQueue, contents, listArray_read, ite_eq_right negative]

/-- The expected left-to-right pass includes the implicit suffix at the
sentinel and exposes the bucket storage without flushing the last cursor. -/
private def leftExpected (initialized : BucketState width) (text : List Int)
    (state : InduceState width) : QueueLists width :=
  let bucket := initialized.bucket.backing.getD []
  let pos := text.length - 1
  let c := text[pos]!
  let marked := text[pos - 1]! < c
  let entry := BitVec.ofInt width (if marked then -Int.ofNat pos else Int.ofNat pos)
  let seeded := useCursor false c.toNat entry (c.toNat, bucket[c.toNat]!, bucket, state.suffixes.toList)
  (List.range state.length).foldl (leftQueue text) seeded

/-- The expected right-to-left pass reads each marker after preceding
writes, clears it, and places its predecessor using the right cursor. -/
private def rightExpected (initialized : BucketState width) (text : List Int)
    (state : InduceState width) : QueueLists width :=
  let bucket := initialized.bucket.backing.getD []
  (List.range state.length).reverse.foldl (rightQueue text)
    (0, bucket[0]!, bucket, state.suffixes.toList)

private def MatchesQueue (initialized : BucketState width) (length : Nat)
    (queue : QueueLists width) (result : InduceState width) : Prop :=
  result.buckets = {initialized with bucket :=
    {initialized.bucket with backing := some queue.2.2.1}} ∧
  result.suffixes.toList = queue.2.2.2 ∧ result.length = length

/-- Exact projected backing words and view metadata after the left pass. -/
def IsLeftInduction (initialized : BucketState width) (text : List Int)
    (state result : InduceState width) : Prop :=
  MatchesQueue initialized state.length (leftExpected initialized text state) result

/-- Exact projected backing words and view metadata after the right pass. -/
def IsRightInduction (initialized : BucketState width) (text : List Int)
    (state result : InduceState width) : Prop :=
  MatchesQueue initialized state.length (rightExpected initialized text state) result

private theorem induceLeft_spec (lower : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceState width) :
    IsLeftInduction (lower text state.buckets).2 text state (induceLeft lower text state) := by
  let initialized := (lower text state.buckets).2
  let bucket := (initialized.bucket.backing.getD []).toArray
  let pos := text.length - 1
  let c := text.toArray[pos]!
  let entry := BitVec.ofInt width (if text.toArray[pos - 1]! < c then -Int.ofNat pos else Int.ofNat pos)
  let seed := putLeft c.toNat entry (c.toNat, bucket[c.toNat]!, bucket, state.suffixes)
  let run := (List.range state.length).foldl (leftStep text.toArray) seed
  have agreement : contents run = leftExpected initialized text state := by
    change contents ((List.range state.length).foldl (leftStep text.toArray) seed) = _
    rw [← List.foldl_hom contents (H := fun q i => (leftStep_contents text q i).symm)]
    unfold seed
    rw [putLeft_contents]
    simp [leftExpected, contents, bucket, pos, c, entry, getElem!_def]
  have buckets := congrArg (fun q : QueueLists width => q.2.2.1) agreement
  have suffixes := congrArg (fun q : QueueLists width => q.2.2.2) agreement
  change {initialized with bucket :=
      {initialized.bucket with backing := some run.2.2.1.toList}} = _ ∧
    run.2.2.2.toList = _ ∧ _
  exact ⟨by rw [show run.2.2.1.toList = _ from buckets], suffixes, rfl⟩

private theorem induceRight_spec (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceState width) :
    IsRightInduction (upper text state.buckets).2 text state (induceRight upper text state) := by
  let initialized := (upper text state.buckets).2
  let bucket := (initialized.bucket.backing.getD []).toArray
  let seed : WorkQueue width := (0, bucket[0]!, bucket, state.suffixes)
  let run := (List.range state.length).reverse.foldl (rightStep text.toArray) seed
  have agreement : contents run = rightExpected initialized text state := by
    change contents ((List.range state.length).reverse.foldl (rightStep text.toArray) seed) = _
    rw [← List.foldl_hom contents (H := fun q i => (rightStep_contents text q i).symm)]
    simp [rightExpected, seed, contents, bucket, getElem!_def]
  have buckets := congrArg (fun q : QueueLists width => q.2.2.1) agreement
  have suffixes := congrArg (fun q : QueueLists width => q.2.2.2) agreement
  change {initialized with bucket :=
      {initialized.bucket with backing := some run.2.2.1.toList}} = _ ∧
    run.2.2.2.toList = _ ∧ _
  exact ⟨by rw [show run.2.2.1.toList = _ from buckets], suffixes, rfl⟩

theorem induceLByte32_spec (text : List Int) (state : InduceState 32) :
    IsLeftInduction (bucketMinByte32 text state.buckets).2 text state (induceLByte32 text state) :=
  induceLeft_spec bucketMinByte32 text state

theorem induceLByte64_spec (text : List Int) (state : InduceState 64) :
    IsLeftInduction (bucketMinByte64 text state.buckets).2 text state (induceLByte64 text state) :=
  induceLeft_spec bucketMinByte64 text state

theorem induceL32_spec (text : List Int) (state : InduceState 32) :
    IsLeftInduction (bucketMin32 text state.buckets).2 text state (induceL32 text state) :=
  induceLeft_spec bucketMin32 text state

theorem induceL64_spec (text : List Int) (state : InduceState 64) :
    IsLeftInduction (bucketMin64 text state.buckets).2 text state (induceL64 text state) :=
  induceLeft_spec bucketMin64 text state

theorem induceSByte32_spec (text : List Int) (state : InduceState 32) :
    IsRightInduction (bucketMaxByte32 text state.buckets).2 text state (induceSByte32 text state) :=
  induceRight_spec bucketMaxByte32 text state

theorem induceSByte64_spec (text : List Int) (state : InduceState 64) :
    IsRightInduction (bucketMaxByte64 text state.buckets).2 text state (induceSByte64 text state) :=
  induceRight_spec bucketMaxByte64 text state

theorem induceS32_spec (text : List Int) (state : InduceState 32) :
    IsRightInduction (bucketMax32 text state.buckets).2 text state (induceS32 text state) :=
  induceRight_spec bucketMax32 text state

theorem induceS64_spec (text : List Int) (state : InduceState 64) :
    IsRightInduction (bucketMax64 text state.buckets).2 text state (induceS64 text state) :=
  induceRight_spec bucketMax64 text state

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
