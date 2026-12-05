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

private abbrev Cached (width : Nat) := Nat × BitVec width × Array (BitVec width) × Array (BitVec width)

private def leftCachedStep (chars : Array Int) (input : Cached width) (i : Nat) : Cached width :=
  let (symbol,cursor,bucket,sa) := input
  let j : Int := sa[i]!.toInt
  if j == 0 then (symbol,cursor,bucket,sa)
  else if j < 0 then (symbol,cursor,bucket,sa.set! i (BitVec.ofInt width (-j)))
  else
    let k := j.toNat-1
    let ch := chars[k]!
    let value := if chars[k-1]! < ch then -Int.ofNat k else Int.ofNat k
    putLeft ch.toNat (BitVec.ofInt width value) (symbol,cursor,bucket,sa.set! i 0)

private def rightCachedStep (chars : Array Int) (input : Nat × Cached width) (i : Nat) :
    Nat × Cached width :=
  let (top,symbol,cursor,bucket,sa) := input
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
      (top,symbol,cursor,bucket,sa)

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
    (leftCachedStep chars)
    initial
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}},suffixes,state.length⟩

private def induceSubRight (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceSubState width) : InduceSubState width :=
  let (_, buckets) := upper text state.buckets
  let bucket := (buckets.bucket.backing.getD []).toArray
  let chars := text.toArray
  let (_, _, _, bucket, suffixes) := (List.range state.length).reverse.foldl
    (rightCachedStep chars)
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

/-- The scan oracle uses one current offset per symbol. Published offsets
    are separately visible in the backing array and updated only when an
    insertion changes symbols, with no flush at the end of the scan. -/
private structure Scan (width : Nat) where
  active : Nat
  offsets : Nat → BitVec width
  visible : Array (BitVec width)
  sa : Array (BitVec width)

private def viewCached (input : Cached width) : Scan width :=
  let (active, cursor, bucket, sa) := input
  ⟨active, fun symbol => if symbol = active then cursor else bucket[symbol]!, bucket, sa⟩

private def scanPut (right : Bool) (symbol : Nat) (entry : BitVec width)
    (input : Scan width) : Scan width :=
  let current := input.offsets symbol
  let next := if right then current - 1 else current + 1
  let slot := if right then next else current
  let visible := if input.active = symbol then input.visible
    else input.visible.set! input.active (input.offsets input.active)
  let offsets := fun i =>
    if i = symbol then next
    -- On supported inputs all symbols are in bounds. This branch matches
    -- the totalization of an out-of-bounds array read and write.
    else if i = input.active ∧ ¬ i < input.visible.size then input.visible[i]!
    else input.offsets i
  ⟨symbol, offsets, visible, input.sa.set! slot.toNat entry⟩

private theorem scanPut_cached (right : Bool) (symbol : Nat) (entry : BitVec width)
    (input : Cached width) :
    viewCached ((if right then putRight else putLeft) symbol entry input) =
      scanPut right symbol entry (viewCached input) := by
  obtain ⟨active, cursor, bucket, sa⟩ := input
  by_cases same : active = symbol
  · subst symbol
    have offsets : (fun i => if i = active then (if right then cursor - 1 else cursor + 1)
        else bucket[i]!) =
        (fun i => if i = active then (if right then cursor - 1 else cursor + 1)
          else if i = active ∧ ¬ i < bucket.size then bucket[i]!
          else if i = active then cursor else bucket[i]!) := by
      funext i
      by_cases selected : i = active <;> simp [selected]
    have equal := congrArg (fun f => Scan.mk active f bucket
        (sa.set! (if right then cursor - 1 else cursor).toNat entry)) offsets
    cases right <;> simpa [putRight, putLeft, scanPut, viewCached] using equal
  · have opposite : symbol ≠ active := Ne.symm same
    have offsets : (fun i => if i = symbol then
          (if right then bucket[symbol]! - 1 else bucket[symbol]! + 1)
        else (bucket.set! active cursor)[i]!) =
        (fun i => if i = symbol then
          (if right then bucket[symbol]! - 1 else bucket[symbol]! + 1)
        else if i = active ∧ ¬ i < bucket.size then bucket[i]!
        else if i = active then cursor else bucket[i]!) := by
      funext i
      by_cases selected : i = symbol
      · simp [selected]
      · by_cases old : i = active
        · subst i
          by_cases inside : active < bucket.size
          · simp [same, inside]
          · simp [same, inside, Array.set!_eq_setIfInBounds]
        · simp only [selected, old, false_and, ite_false]
          exact Array.getElem!_set!_ne _ _ _ _ (Ne.symm old)
    have equal := congrArg (fun f => Scan.mk symbol f (bucket.set! active cursor)
        (sa.set! (if right then bucket[symbol]! - 1 else bucket[symbol]!).toNat entry)) offsets
    cases right <;> simpa [putRight, putLeft, scanPut, viewCached, same, opposite] using equal

private def startScan (active : Nat) (bucket sa : Array (BitVec width)) : Scan width :=
  ⟨active, fun symbol => bucket[symbol]!, bucket, sa⟩

private theorem view_startScan (active : Nat) (bucket sa : Array (BitVec width)) :
    viewCached (active, bucket[active]!, bucket, sa) = startScan active bucket sa := by
  dsimp only [viewCached, startScan]
  congr 1
  funext i
  by_cases h : i = active <;> simp [h]

private def scanEntry (right : Bool) (text : List Int) (position : Nat) : Nat × BitVec width :=
  let previous := text[position - 1]!
  let current := text[position]!
  let stop := if right then previous > current else previous < current
  (current.toNat, BitVec.ofInt width (if stop then -Int.ofNat position else Int.ofNat position))

private def leftOracleStep (text : List Int) (input : Scan width) (index : Nat) : Scan width :=
  let j := input.sa[index]!.toInt
  if j < 0 then { input with sa := input.sa.set! index (BitVec.ofInt width (-j)) }
  else if j > 0 then
    let (symbol, entry) := scanEntry false text (j.toNat - 1)
    scanPut false symbol entry { input with sa := input.sa.set! index 0 }
  else input

private def rightOracleStep (text : List Int) (input : Nat × Scan width) (index : Nat) :
    Nat × Scan width :=
  let (top, input) := input
  let j := input.sa[index]!.toInt
  if j < 0 then
    (top - 1, { input with sa := (input.sa.set! index 0).set! (top - 1) (BitVec.ofInt width (-j)) })
  else if j > 0 then
    let (symbol, entry) := scanEntry true text (j.toNat - 1)
    (top, scanPut true symbol entry { input with sa := input.sa.set! index 0 })
  else (top, input)

private def leftOracle (text : List Int) (bucket sa : Array (BitVec width)) (length : Nat) :
    Scan width :=
  let (symbol, entry) := scanEntry false text (text.length - 1)
  (List.range length).foldl (leftOracleStep text) (scanPut false symbol entry (startScan symbol bucket sa))

private def rightOracle (text : List Int) (bucket sa : Array (BitVec width)) (length : Nat) :
    Scan width :=
  ((List.range length).reverse.foldl (rightOracleStep text) (length, startScan 0 bucket sa)).2

private theorem fold_view (f : A → B) (step : A → Nat → A) (spec : B → Nat → B)
    (correct : ∀ a i, f (step a i) = spec (f a) i) (indices : List Nat) (initial : A) :
    f (indices.foldl step initial) = indices.foldl spec (f initial) := by
  induction indices generalizing initial with
  | nil => rfl
  | cons i rest ih => rw [List.foldl_cons, List.foldl_cons, ih, correct]

private theorem textRead (text : List Int) (i : Nat) :
    text.toArray[i]! = text[i]! := by
  by_cases h : i < text.length
  · rw [getElem!_pos text.toArray i (by simpa using h), getElem!_pos text i h]
    simp
  · rw [getElem!_neg text.toArray i (by simpa using h), getElem!_neg text i h]

private theorem leftStep_spec (text : List Int) (input : Cached width) (index : Nat) :
    viewCached (leftCachedStep text.toArray input index) =
      leftOracleStep text (viewCached input) index := by
  obtain ⟨active, cursor, bucket, sa⟩ := input
  by_cases zero : sa[index]!.toInt = 0
  · simp [leftCachedStep, leftOracleStep, viewCached, zero]
  · by_cases negative : sa[index]!.toInt < 0
    · simp [leftCachedStep, leftOracleStep, viewCached, zero, negative]
    · have positive : sa[index]!.toInt > 0 := by omega
      simp only [leftCachedStep, leftOracleStep, viewCached, beq_iff_eq, zero, ite_false,
        negative, positive, ite_true, scanEntry, textRead]
      exact scanPut_cached false _ _ (active, cursor, bucket, sa.set! index 0)

private def viewTop (input : Nat × Cached width) : Nat × Scan width :=
  (input.1, viewCached input.2)

private theorem rightStep_spec (text : List Int) (input : Nat × Cached width) (index : Nat) :
    viewTop (rightCachedStep text.toArray input index) =
      rightOracleStep text (viewTop input) index := by
  obtain ⟨top, active, cursor, bucket, sa⟩ := input
  by_cases zero : sa[index]!.toInt = 0
  · simp [rightCachedStep, rightOracleStep, viewTop, viewCached, zero]
  · by_cases negative : sa[index]!.toInt < 0
    · simp [rightCachedStep, rightOracleStep, viewTop, viewCached, zero, negative]
    · have positive : sa[index]!.toInt > 0 := by omega
      simp only [rightCachedStep, rightOracleStep, viewTop, viewCached, beq_iff_eq, zero,
        ite_false, negative, positive, ite_true, scanEntry, textRead]
      exact congrArg (Prod.mk top) (scanPut_cached true _ _ (active, cursor, bucket, sa.set! index 0))

/-- The expected state is the published bucket backing and the suffix work
    array of the eager scan, together with the original logical length and the
    frequency and slice metadata obtained during bucket preparation. -/
private def applyOracle
    (right : Bool) (prepare : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceSubState width) : InduceSubState width :=
  let prepared := (prepare text state.buckets).2
  let bucket := (prepared.bucket.backing.getD []).toArray
  let scan := (if right then rightOracle else leftOracle) text bucket state.suffixes state.length
  ⟨{prepared with bucket := {prepared.bucket with backing := some scan.visible.toList}},
    scan.sa, state.length⟩

private theorem left_spec
    (prepare : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceSubState width) :
    induceSubLeft prepare text state = applyOracle false prepare text state := by
  simp only [induceSubLeft, applyOracle, Bool.false_eq_true, ite_false, textRead]
  change InduceSubState.mk _ _ _ = _
  let prepared := (prepare text state.buckets).2
  let bucket := (prepared.bucket.backing.getD []).toArray
  let mark : Nat × BitVec width := scanEntry false text (text.length - 1)
  let symbol := mark.1
  let entry := mark.2
  let initial : Cached width := (symbol, bucket[symbol]!, bucket, state.suffixes)
  have started : viewCached (putLeft symbol entry initial) =
      scanPut false symbol entry (startScan symbol bucket state.suffixes) := by
    change viewCached ((if false then putRight else putLeft) symbol entry initial) = _
    rw [scanPut_cached, view_startScan]
  have result := fold_view viewCached (leftCachedStep text.toArray) (leftOracleStep text)
    (leftStep_spec text) (List.range state.length) (putLeft symbol entry initial)
  rw [started] at result
  have observed := congrArg (fun (scan : Scan width) =>
    InduceSubState.mk {prepared with bucket := {prepared.bucket with backing := some scan.visible.toList}}
      scan.sa state.length) result
  exact observed

private theorem right_spec
    (prepare : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : InduceSubState width) :
    induceSubRight prepare text state = applyOracle true prepare text state := by
  let prepared := (prepare text state.buckets).2
  let bucket := (prepared.bucket.backing.getD []).toArray
  have result := fold_view viewTop (rightCachedStep text.toArray) (rightOracleStep text)
    (rightStep_spec text) (List.range state.length).reverse
    (state.length, 0, bucket[0]!, bucket, state.suffixes)
  change _ = _ at result
  have started : viewTop (state.length, 0, bucket[0]!, bucket, state.suffixes) =
      (state.length, startScan 0 bucket state.suffixes) :=
    congrArg (Prod.mk state.length) (view_startScan _ _ _)
  rw [started] at result
  have observed := congrArg (fun (scan : Nat × Scan width) =>
    InduceSubState.mk {prepared with bucket := {prepared.bucket with backing := some scan.2.visible.toList}}
      scan.2.sa state.length) result
  exact observed

theorem induceSubLByte32_spec (text : List Int) (state : InduceSubState 32) :
    induceSubLByte32 text state = applyOracle false bucketMinByte32 text state := left_spec _ _ _
theorem induceSubLByte64_spec (text : List Int) (state : InduceSubState 64) :
    induceSubLByte64 text state = applyOracle false bucketMinByte64 text state := left_spec _ _ _
theorem induceSubL32_spec (text : List Int) (state : InduceSubState 32) :
    induceSubL32 text state = applyOracle false bucketMin32 text state := left_spec _ _ _
theorem induceSubL64_spec (text : List Int) (state : InduceSubState 64) :
    induceSubL64 text state = applyOracle false bucketMin64 text state := left_spec _ _ _
theorem induceSubSByte32_spec (text : List Int) (state : InduceSubState 32) :
    induceSubSByte32 text state = applyOracle true bucketMaxByte32 text state := right_spec _ _ _
theorem induceSubSByte64_spec (text : List Int) (state : InduceSubState 64) :
    induceSubSByte64 text state = applyOracle true bucketMaxByte64 text state := right_spec _ _ _
theorem induceSubS32_spec (text : List Int) (state : InduceSubState 32) :
    induceSubS32 text state = applyOracle true bucketMax32 text state := right_spec _ _ _
theorem induceSubS64_spec (text : List Int) (state : InduceSubState 64) :
    induceSubS64 text state = applyOracle true bucketMax64 text state := right_spec _ _ _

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
