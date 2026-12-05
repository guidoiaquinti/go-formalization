import GoLean.Index.Suffixarray.Accessors

namespace GoLean.Index.Suffixarray

structure BucketState (width : Nat) where
  frequency : View (BitVec width)
  bucket : View (BitVec width)

private def cells (view : View α) := view.backing.getD []

private def save (view : View α) (backing : List α) : View α :=
  { view with backing := view.backing.map (fun _ => backing) }

private def countSymbols (length : Nat) (text : List Int) (counts : List (BitVec width)) :
    Bool × List (BitVec width) :=
  match text with
  | [] => (true, counts)
  | c :: rest =>
    if c < 0 || length ≤ c.toNat then (false, counts)
    else
      match counts[c.toNat]? with
      | none => (false, counts)
      | some old => countSymbols length rest (counts.set c.toNat (old + 1))

private def frequency (byteInput : Bool) (text : List Int) (state : BucketState width) :
    Option (View (BitVec width)) × BucketState width :=
  let separate := state.frequency.backing.isSome
  let original := if separate then state.frequency else state.bucket
  if separate && original.length = 0 then (none, state)
  else if separate && 0 ≤ ((cells original).headD 0).toInt then (some original, state)
  else
    let length := if byteInput then 256 else original.length
    let backing := cells original
    if backing.length < length then (none, state)
    else
      let initial := List.replicate length 0 ++ backing.drop length
      let (ok, counted) := countSymbols length text initial
      let updated := save original counted
      let state := if separate then { state with frequency := updated }
        else { state with bucket := updated }
      (if ok then some { updated with length := length } else none, state)

private def prefixTotals (rightEdge : Bool) (total : BitVec width) :
    List (BitVec width) → List (BitVec width)
  | [] => []
  | n :: rest =>
    let next := total + n
    (if rightEdge then next else total) :: prefixTotals rightEdge next rest

private def bucketize (byteInput rightEdge : Bool) (text : List Int) (state : BucketState width) :
    Bool × BucketState width :=
  let (counts, state) := frequency byteInput text state
  match counts with
  | none => (false, state)
  | some view =>
    let length := if byteInput then 256 else view.length
    let backing := cells state.bucket
    let target := if byteInput then 256 else state.bucket.length
    if byteInput && ((cells view).length < length || backing.length < target) then (false, state)
    else
      let output := (prefixTotals rightEdge 0 ((cells view).take length)).take target
      let data := output ++ backing.drop output.length
      (length ≤ target, { state with bucket := save state.bucket data })

/-- Go 1.27.0 src/index/suffixarray/sais.go:213–228. Byte data uses 256 bins. -/
def freqByte32 (text : List Int) (state : BucketState 32) := frequency true text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:202–216. Byte data uses 64-bit bins. -/
def freqByte64 (text : List Int) (state : BucketState 64) := frequency true text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:218–231. The selected length is preserved. -/
def freq32 (text : List Int) (state : BucketState 32) := frequency false text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:233–246. The selected length is preserved. -/
def freq64 (text : List Int) (state : BucketState 64) := frequency false text state

/-- Go 1.27.0 src/index/suffixarray/sais.go:231–240. Emit before the addition. -/
def bucketMinByte32 (text : List Int) (state : BucketState 32) := bucketize true false text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:248–257. Emit before the addition. -/
def bucketMinByte64 (text : List Int) (state : BucketState 64) := bucketize true false text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:259–266. Emit before the addition. -/
def bucketMin32 (text : List Int) (state : BucketState 32) := bucketize false false text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:268–275. Emit before the addition. -/
def bucketMin64 (text : List Int) (state : BucketState 64) := bucketize false false text state

/-- Go 1.27.0 src/index/suffixarray/sais.go:246–255. Emit after the addition. -/
def bucketMaxByte32 (text : List Int) (state : BucketState 32) := bucketize true true text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:277–286. Emit after the addition. -/
def bucketMaxByte64 (text : List Int) (state : BucketState 64) := bucketize true true text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:288–295. Emit after the addition. -/
def bucketMax32 (text : List Int) (state : BucketState 32) := bucketize false true text state

/-- Go 1.27.0 src/index/suffixarray/sais2.go:297–304. Emit after the addition. -/
def bucketMax64 (text : List Int) (state : BucketState 64) := bucketize false true text state

private def validSymbol (length : Nat) (c : Int) : Bool :=
  0 ≤ c && c.toNat < length

private theorem outsidePrefix (length index : Nat) (text : List Int) (outside : length ≤ index) :
    (text.takeWhile (validSymbol length)).count (Int.ofNat index) = 0 := by
  induction text with
  | nil => rfl
  | cons c rest ih =>
    by_cases valid : validSymbol length c = true
    · have different : c ≠ Int.ofNat index := by
        intro same
        subst c
        have invalid : validSymbol length (Int.ofNat index) = false := by
          simp [validSymbol, Nat.not_lt_of_ge outside]
        rw [invalid] at valid
        contradiction
      simp only [List.takeWhile_cons, valid, ite_true, List.count_cons_of_ne different, ih]
    · have invalid : validSymbol length c = false := Bool.eq_false_iff.mpr valid
      simp [invalid]

private def countsAfter (length : Nat) (text : List Int) (counts : List (BitVec width)) :
    List (BitVec width) :=
  let accepted := text.takeWhile (validSymbol length)
  counts.zipIdx.map fun (old, index) =>
    if index < length then old + BitVec.ofNat width (accepted.count (Int.ofNat index)) else old

private theorem countSymbols_positions (length : Nat) (text : List Int)
    (counts : List (BitVec width)) (enough : length ≤ counts.length) :
    let result := countSymbols length text counts
    result.1 = text.all (validSymbol length) ∧
    ∀ index, result.2[index]? = counts[index]?.map (fun old =>
      old + BitVec.ofNat width ((text.takeWhile (validSymbol length)).count (Int.ofNat index))) := by
  induction text generalizing counts with
  | nil => simp [countSymbols]
  | cons c rest ih =>
    by_cases nonnegative : 0 ≤ c
    · by_cases inside : c.toNat < length
      · have idxBounds : c.toNat < counts.length := Nat.lt_of_lt_of_le inside enough
        have nonnegInt : Int.ofNat c.toNat = c := Int.toNat_of_nonneg nonnegative
        have present : counts[c.toNat]? = some counts[c.toNat] := List.getElem?_eq_getElem idxBounds
        have bad : ¬ (c < 0 ∨ length ≤ c.toNat) := by omega
        have good : validSymbol length c = true := by simp [validSymbol, nonnegative, inside]
        simp only [countSymbols, Bool.or_eq_true, decide_eq_true_eq, bad, ite_false, present,
          List.all_cons, good, Bool.true_and, List.takeWhile_cons, ite_true]
        obtain ⟨ok, atIndex⟩ := ih (counts.set c.toNat (counts[c.toNat] + 1)) (by simpa using enough)
        refine ⟨ok, fun index => ?_⟩
        rw [atIndex]
        by_cases same : index = c.toNat
        · subst index
          rw [List.getElem?_set_self idxBounds, present, nonnegInt, List.count_cons_self, BitVec.ofNat_add]
          change some ((counts[c.toNat] + 1#width) + _) = some (counts[c.toNat] + (_ + 1#width))
          rw [BitVec.add_assoc, BitVec.add_comm (1#width)]
        · have distinct : c ≠ Int.ofNat index := by
            intro eq
            exact same (by rw [eq]; rfl)
          rw [List.getElem?_set_ne (Ne.symm same), List.count_cons_of_ne distinct]
      · simp [countSymbols, validSymbol, nonnegative, inside, Nat.le_of_not_gt inside]
    · have negative : c < 0 := by omega
      simp [countSymbols, validSymbol, nonnegative, negative]

private theorem countSymbols_spec (length : Nat) (text : List Int)
    (counts : List (BitVec width)) (enough : length ≤ counts.length) :
    countSymbols length text counts = (text.all (validSymbol length), countsAfter length text counts) := by
  have spec := countSymbols_positions length text counts enough
  apply Prod.ext spec.1
  apply List.ext_getElem?
  intro index
  rw [spec.2]
  by_cases inside : index < length
  · simp [countsAfter, List.getElem?_map, List.getElem?_zipIdx, Option.map_map, Function.comp_def, inside]
  · have zero := outsidePrefix length index text (Nat.le_of_not_gt inside)
    rw [zero]
    simp [countsAfter, List.getElem?_map, List.getElem?_zipIdx, Option.map_map, Function.comp_def,
      inside]

/-- Independently specify the resulting table by the multiplicity in the
    maximal valid input prefix. This includes the table left by a panic. -/
private def frequencySpec (byteInput : Bool) (text : List Int) (state : BucketState width) :
    Option (View (BitVec width)) × BucketState width :=
  let separate := state.frequency.backing.isSome
  let original := if separate then state.frequency else state.bucket
  if separate && original.length = 0 then (none, state)
  else if separate && 0 ≤ ((cells original).headD 0).toInt then (some original, state)
  else
    let length := if byteInput then 256 else original.length
    let backing := cells original
    if backing.length < length then (none, state)
    else
      let initial := List.replicate length 0 ++ backing.drop length
      let updated := save original (countsAfter length text initial)
      let state := if separate then { state with frequency := updated }
        else { state with bucket := updated }
      (if text.all (validSymbol length) then some { updated with length := length } else none, state)

private theorem frequency_spec (byteInput : Bool) (text : List Int) (state : BucketState width) :
    frequency byteInput text state = frequencySpec byteInput text state := by
  have counted (length : Nat) (backing : List (BitVec width)) :
      countSymbols length text (List.replicate length 0 ++ backing.drop length) =
        (text.all (validSymbol length), countsAfter length text
          (List.replicate length 0 ++ backing.drop length)) :=
    countSymbols_spec length text _ (by simp)
  simp only [frequency, frequencySpec, counted]

private theorem prefixTotals_length (rightEdge : Bool) (total : BitVec width)
    (counts : List (BitVec width)) :
    (prefixTotals rightEdge total counts).length = counts.length := by
  induction counts generalizing total with
  | nil => rfl
  | cons n rest ih => simp [prefixTotals, ih]

private theorem prefixTotals_get (rightEdge : Bool) (total : BitVec width)
    (counts : List (BitVec width)) (index : Nat) (inside : index < counts.length) :
    (prefixTotals rightEdge total counts)[index]? =
      some (total + (counts.take (index + if rightEdge then 1 else 0)).sum) := by
  induction counts generalizing total index with
  | nil => simp at inside
  | cons n rest ih =>
    cases index with
    | zero => cases rightEdge <;> simp [prefixTotals]
    | succ index =>
      have within : index < rest.length := by simpa using inside
      have step : index + 1 + (if rightEdge then 1 else 0) =
          (index + (if rightEdge then 1 else 0)) + 1 := by omega
      simp [prefixTotals, ih _ _ within, step, BitVec.add_assoc]

private def prefixSums (rightEdge : Bool) (counts : List (BitVec width)) : List (BitVec width) :=
  List.ofFn (fun index : Fin counts.length =>
    (counts.take (index.val + if rightEdge then 1 else 0)).sum)

private theorem prefixTotals_spec (rightEdge : Bool) (counts : List (BitVec width)) :
    prefixTotals rightEdge 0 counts = prefixSums rightEdge counts := by
  apply List.ext_getElem?
  intro index
  by_cases inside : index < counts.length
  · rw [prefixTotals_get rightEdge 0 counts index inside]
    simp [prefixSums, inside]
  · have length : (prefixTotals rightEdge 0 counts).length ≤ index := by
      rw [prefixTotals_length]; omega
    rw [List.getElem?_eq_none length]
    simp [prefixSums, inside]

/-- Prefix sums are specified by an independent sum from the start for
    every written cell. The untouched tail and partial writes are retained. -/
private def bucketSpec (byteInput rightEdge : Bool) (text : List Int) (state : BucketState width) :
    Bool × BucketState width :=
  let (counts, state) := frequencySpec byteInput text state
  match counts with
  | none => (false, state)
  | some view =>
    let length := if byteInput then 256 else view.length
    let backing := cells state.bucket
    let target := if byteInput then 256 else state.bucket.length
    if byteInput && ((cells view).length < length || backing.length < target) then (false, state)
    else
      let output := (prefixSums rightEdge ((cells view).take length)).take target
      (length ≤ target, { state with bucket := save state.bucket (output ++ backing.drop output.length) })

private theorem bucketize_spec (byteInput rightEdge : Bool) (text : List Int)
    (state : BucketState width) :
    bucketize byteInput rightEdge text state = bucketSpec byteInput rightEdge text state := by
  simp only [bucketize, bucketSpec, frequency_spec, prefixTotals_spec]

theorem freqByte32_spec (text : List Int) (state : BucketState 32) :
    freqByte32 text state = frequencySpec true text state := frequency_spec true text state
theorem freqByte64_spec (text : List Int) (state : BucketState 64) :
    freqByte64 text state = frequencySpec true text state := frequency_spec true text state
theorem freq32_spec (text : List Int) (state : BucketState 32) :
    freq32 text state = frequencySpec false text state := frequency_spec false text state
theorem freq64_spec (text : List Int) (state : BucketState 64) :
    freq64 text state = frequencySpec false text state := frequency_spec false text state

theorem bucketMinByte32_spec (text : List Int) (state : BucketState 32) :
    bucketMinByte32 text state = bucketSpec true false text state := bucketize_spec true false text state
theorem bucketMinByte64_spec (text : List Int) (state : BucketState 64) :
    bucketMinByte64 text state = bucketSpec true false text state := bucketize_spec true false text state
theorem bucketMin32_spec (text : List Int) (state : BucketState 32) :
    bucketMin32 text state = bucketSpec false false text state := bucketize_spec false false text state
theorem bucketMin64_spec (text : List Int) (state : BucketState 64) :
    bucketMin64 text state = bucketSpec false false text state := bucketize_spec false false text state

theorem bucketMaxByte32_spec (text : List Int) (state : BucketState 32) :
    bucketMaxByte32 text state = bucketSpec true true text state := bucketize_spec true true text state
theorem bucketMaxByte64_spec (text : List Int) (state : BucketState 64) :
    bucketMaxByte64 text state = bucketSpec true true text state := bucketize_spec true true text state
theorem bucketMax32_spec (text : List Int) (state : BucketState 32) :
    bucketMax32 text state = bucketSpec false true text state := bucketize_spec false true text state
theorem bucketMax64_spec (text : List Int) (state : BucketState 64) :
    bucketMax64 text state = bucketSpec false true text state := bucketize_spec false true text state

private def cached (width n : Nat) : BucketState width :=
  ⟨⟨some (List.replicate n 3), n⟩, ⟨some (List.replicate n 9), n⟩⟩

theorem freqByte32_cached : freqByte32 [255] (cached 32 256) =
    (some (cached 32 256).frequency, cached 32 256) := rfl
theorem freqByte64_cached : freqByte64 [255] (cached 64 256) =
    (some (cached 64 256).frequency, cached 64 256) := rfl
theorem freq32_cached : freq32 [1] (cached 32 2) =
    (some (cached 32 2).frequency, cached 32 2) := rfl
theorem freq64_cached : freq64 [1] (cached 64 2) =
    (some (cached 64 2).frequency, cached 64 2) := rfl

set_option maxRecDepth 4096 in
theorem bucketMinByte32_first : ((bucketMinByte32 [] (cached 32 256)).2.bucket.backing.map List.head?) =
    some (some 0) := rfl
set_option maxRecDepth 4096 in
theorem bucketMinByte64_first : ((bucketMinByte64 [] (cached 64 256)).2.bucket.backing.map List.head?) =
    some (some 0) := rfl
theorem bucketMin32_prefix : (bucketMin32 [] (cached 32 2)).2.bucket.backing = some [0, 3] := rfl
theorem bucketMin64_prefix : (bucketMin64 [] (cached 64 2)).2.bucket.backing = some [0, 3] := rfl

set_option maxRecDepth 4096 in
theorem bucketMaxByte32_first : ((bucketMaxByte32 [] (cached 32 256)).2.bucket.backing.map List.head?) =
    some (some 3) := rfl
set_option maxRecDepth 4096 in
theorem bucketMaxByte64_first : ((bucketMaxByte64 [] (cached 64 256)).2.bucket.backing.map List.head?) =
    some (some 3) := rfl
theorem bucketMax32_prefix : (bucketMax32 [] (cached 32 2)).2.bucket.backing = some [3, 6] := rfl
theorem bucketMax64_prefix : (bucketMax64 [] (cached 64 2)).2.bucket.backing = some [3, 6] := rfl

end GoLean.Index.Suffixarray
