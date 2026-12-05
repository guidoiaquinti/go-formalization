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

private abbrev Marker := Nat × Nat

/-- Classify a position by the next symbol and its type. Record a
    marker precisely at a transition from L to S, in text order. -/
private def classifyMarkers (offset : Nat) : List Int → Bool × List Marker
  | [] => (false, [])
  | symbol :: rest =>
    let (nextS, markers) := classifyMarkers (offset + 1) rest
    let next := rest.headD 0
    let thisS := if symbol = next then nextS else decide (symbol < next)
    (thisS, if !thisS && nextS then (next.toNat, offset + 1) :: markers else markers)

private abbrev Placement (width : Nat) :=
  Nat × Nat × Array (BitVec width) × Array (BitVec width)

private def insertMarker (state : Placement width) (marker : Marker) : Placement width :=
  let (count, _, buckets, sa) := state
  let slot := buckets[marker.1]! - 1
  (count + 1, slot.toNat, buckets.set! marker.1 slot,
    sa.set! slot.toNat (BitVec.ofNat width marker.2))

private def scanSite (site : Int × Nat) (scan : Int × Bool × Placement width) :
    Int × Bool × Placement width :=
  let (next, isS, state) := scan
  let (current, index) := site
  if current < next then (current, true, state)
  else if isS && current > next then (current, false, insertMarker state (next.toNat, index + 1))
  else (current, isS, state)

private theorem classifyMarkers_scan (text : List Int) (offset : Nat) (initial : Placement width) :
    (text.zipIdx offset).foldr scanSite (0, false, initial) =
      let (isS, markers) := classifyMarkers offset text
      (text.headD 0, isS, markers.reverse.foldl insertMarker initial) := by
  induction text generalizing offset with
  | nil => rfl
  | cons symbol rest ih =>
    simp only [List.zipIdx_cons, List.foldr_cons, ih, List.headD_cons, classifyMarkers, scanSite]
    generalize rest.headD 0 = following
    by_cases smaller : symbol < following
    · simp [smaller, show symbol ≠ following by omega]
    · by_cases larger : following < symbol
      · cases (classifyMarkers (offset + 1) rest).1 <;>
          simp [smaller, larger, show symbol ≠ following by omega, List.foldl_append]
      · have same : symbol = following := by omega
        cases (classifyMarkers (offset + 1) rest).1 <;> simp [same]

/-- Every recognized marker consumes one slot. Placement order is
    right-to-left, so the final insertion identifies the leftmost marker. -/
private def sweep (markers : List Marker) (bucket sa : Array (BitVec width)) :
    Placement width :=
  markers.foldl insertMarker (0, 0, bucket, sa)

private theorem insertMarker_count (markers : List Marker) (initial : Placement width) :
    (markers.foldl insertMarker initial).1 = initial.1 + markers.length := by
  induction markers generalizing initial with
  | nil => simp
  | cons marker rest ih =>
    simp only [List.foldl_cons, ih, insertMarker, List.length_cons]
    omega

private theorem place_classified
    (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : PlaceState width) :
    place upper text state =
      let prepared := (upper text state.buckets).2
      let descending := (classifyMarkers 0 text).2.reverse
      let (_, last, bucket, sa) := sweep descending (prepared.bucket.backing.getD []).toArray state.suffixes
      let sa := if descending.length > 1 then sa.set! last 0 else sa
      (descending.length, ⟨{prepared with bucket := {prepared.bucket with backing := some bucket.toList}}, sa⟩) := by
  have scanner : (fun (scan : Int × Bool × Placement width) (site : Int × Nat) => scanSite site scan) =
      (fun (next, isS, count, last, bucket, sa) (current, index) =>
        if current < next then (current, true, count, last, bucket, sa)
        else if isS && current > next then
          let symbol := next.toNat
          let slot := bucket[symbol]! - 1
          (current, false, count + 1, slot.toNat, bucket.set! symbol slot,
            sa.set! slot.toNat (BitVec.ofNat width (index + 1)))
        else (current, isS, count, last, bucket, sa)) := by
    funext scan site
    rcases scan with ⟨next, isS, count, last, bucket, sa⟩
    rcases site with ⟨current, index⟩
    rfl
  unfold place
  simp only [← scanner]
  rw [List.foldl_reverse, classifyMarkers_scan]
  have count := insertMarker_count (classifyMarkers 0 text).2.reverse
    (0, 0, ((upper text state.buckets).2.bucket.backing.getD []).toArray, state.suffixes)
  simp only [sweep] at count ⊢
  rw [count, Nat.zero_add]

/-- The slot uses the initial upper bound and the multiplicity of
    this symbol among the markers already visited, rather than a mutable
    bucket cursor. The subtraction is in a native-width word. -/
private def remaining (base : Array (BitVec width)) (seen : List Nat) (symbol : Nat) :
    BitVec width :=
  (base[symbol]?.map (fun bound => bound - BitVec.ofNat width (seen.count symbol))).getD 0

private def placementPlan (base : Array (BitVec width)) (seen : List Nat) :
    List Marker → List (Nat × BitVec width)
  | [] => []
  | (symbol, position) :: rest =>
    let slot := (remaining base seen symbol - 1).toNat
    (slot, BitVec.ofNat width position) :: placementPlan base (symbol :: seen) rest

private def writePlan (sa : Array (BitVec width)) (plan : List (Nat × BitVec width)) :
    Array (BitVec width) :=
  plan.foldl (fun running (slot, word) => running.set! slot word) sa

private def seenSymbols (markers : List Marker) (seen : List Nat) : List Nat :=
  (markers.map Prod.fst).reverse ++ seen

private theorem nextRemaining (base : Array (BitVec width)) (bucket : Array (BitVec width))
    (seen : List Nat) (symbol : Nat) (sameSize : bucket.size = base.size)
    (consistent : ∀ i, bucket[i]! = remaining base seen i) (i : Nat) :
    (bucket.set! symbol (bucket[symbol]! - 1))[i]! = remaining base (symbol :: seen) i := by
  by_cases same : symbol = i
  · subst i
    by_cases inside : symbol < base.size
    · have insideBucket : symbol < bucket.size := by omega
      rw [Array.getElem!_set!_self _ _ _ insideBucket, consistent]
      simp [remaining, getElem?_pos base symbol inside, BitVec.sub_sub, BitVec.ofNat_add]
    · have outsideBucket : ¬ symbol < bucket.size := by omega
      simp [remaining, getElem?_neg base symbol inside, Array.set!_eq_setIfInBounds, outsideBucket]
      rfl
  · rw [Array.getElem!_set!_ne _ _ _ _ same, consistent]
    simp [remaining, List.count_cons_of_ne same]

private theorem sweep_plan (base : Array (BitVec width)) (seen : List Nat)
    (markers : List Marker) (initial : Placement width)
    (sameSize : initial.2.2.1.size = base.size)
    (consistent : ∀ i, initial.2.2.1[i]! = remaining base seen i) :
    let plan := placementPlan base seen markers
    let final := markers.foldl insertMarker initial
    final.2.2.1.size = base.size ∧
    (∀ i, final.2.2.1[i]! = remaining base (seenSymbols markers seen) i) ∧
    final.2.1 = (plan.getLast?.map Prod.fst).getD initial.2.1 ∧
    final.2.2.2 = writePlan initial.2.2.2 plan := by
  induction markers generalizing initial seen with
  | nil => exact ⟨sameSize, consistent, rfl, rfl⟩
  | cons marker rest ih =>
    obtain ⟨symbol, position⟩ := marker
    obtain ⟨count, last, bucket, sa⟩ := initial
    have old := consistent symbol
    let slot := (remaining base seen symbol - 1).toNat
    let next : Placement width := insertMarker (count, last, bucket, sa) (symbol, position)
    have size : next.2.2.1.size = base.size := by
      change (bucket.set! symbol (bucket[symbol]! - 1)).size = _
      rw [Array.size_set!, sameSize]
    have cells : ∀ i, next.2.2.1[i]! = remaining base (symbol :: seen) i :=
      nextRemaining base bucket seen symbol sameSize consistent
    obtain ⟨sizeFinal, bucketsFinal, lastFinal, saFinal⟩ :=
      ih (symbol :: seen) next size cells
    have symbols : seenSymbols rest (symbol :: seen) = seenSymbols ((symbol, position) :: rest) seen := by
      simp [seenSymbols, List.append_assoc]
    have lastSlot : next.2.1 = slot := by
      change (bucket[symbol]! - 1).toNat = slot
      rw [old]
    have suffixStep : next.2.2.2 = sa.set! slot (BitVec.ofNat width position) := by
      change sa.set! (bucket[symbol]! - 1).toNat _ = _
      rw [old]
    let final := rest.foldl insertMarker next
    let planned := placementPlan base seen ((symbol, position) :: rest)
    change final.2.2.1.size = base.size ∧
      (∀ i, final.2.2.1[i]! = remaining base (seenSymbols ((symbol, position) :: rest) seen) i) ∧
      final.2.1 = (planned.getLast?.map Prod.fst).getD last ∧
      final.2.2.2 = writePlan sa planned
    dsimp only [final, planned]
    refine ⟨sizeFinal, ?_, ?_, ?_⟩
    · simpa only [symbols] using bucketsFinal
    · rw [lastFinal, lastSlot]
      cases h : (placementPlan base (symbol :: seen) rest).getLast? <;>
        simp [placementPlan, slot, List.getLast?_cons, h]
    · rw [saFinal, suffixStep]
      rfl

/-- All observable state after the placement, expressed by the
    independent classification, slot ranks, and original bucket bounds. -/
private def PlaceMatches
    (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (input : PlaceState width) (out : Nat × PlaceState width) : Prop :=
  let prepared := (upper text input.buckets).2
  let base := (prepared.bucket.backing.getD []).toArray
  let markers := (classifyMarkers 0 text).2.reverse
  let plan := placementPlan base [] markers
  let written := writePlan input.suffixes plan
  let expected := if markers.length > 1 then written.set! ((plan.getLast?.map Prod.fst).getD 0) 0 else written
  let actualBuckets := (out.2.buckets.bucket.backing.getD []).toArray
  out.1 = markers.length ∧
  out.2.buckets.frequency = prepared.frequency ∧
  out.2.buckets.bucket.length = prepared.bucket.length ∧
  out.2.buckets.bucket.backing.isSome = true ∧
  actualBuckets.size = base.size ∧
  (∀ i, actualBuckets[i]! = remaining base (seenSymbols markers []) i) ∧
  out.2.suffixes = expected

private theorem place_matches
    (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (state : PlaceState width) :
    PlaceMatches upper text state (place upper text state) := by
  rw [place_classified]
  let prepared := (upper text state.buckets).2
  let base := (prepared.bucket.backing.getD []).toArray
  let markers := (classifyMarkers 0 text).2.reverse
  have original (i : Nat) : base[i]! = remaining base [] i := by
    simp [remaining, Array.getElem!_eq_getD, Array.getD_eq_getD_getElem?]
    rfl
  obtain ⟨size, values, last, suffixes⟩ :=
    sweep_plan base [] markers (0, 0, base, state.suffixes) rfl original
  refine ⟨rfl, rfl, rfl, rfl, ?_, ?_, ?_⟩
  · simpa [sweep, base, prepared, markers] using size
  · simpa [sweep, base, prepared, markers] using values
  · let final := markers.foldl insertMarker (0, 0, base, state.suffixes)
    change (if markers.length > 1 then final.2.2.2.set! final.2.1 0 else final.2.2.2) = _
    dsimp only [final]
    rw [last, suffixes]

theorem placeLmsByte32_spec (text : List Int) (state : PlaceState 32) :
    PlaceMatches bucketMaxByte32 text state (placeLmsByte32 text state) :=
  place_matches bucketMaxByte32 text state
theorem placeLmsByte64_spec (text : List Int) (state : PlaceState 64) :
    PlaceMatches bucketMaxByte64 text state (placeLmsByte64 text state) :=
  place_matches bucketMaxByte64 text state
theorem placeLms32_spec (text : List Int) (state : PlaceState 32) :
    PlaceMatches bucketMax32 text state (placeLms32 text state) :=
  place_matches bucketMax32 text state
theorem placeLms64_spec (text : List Int) (state : PlaceState 64) :
    PlaceMatches bucketMax64 text state (placeLms64 text state) :=
  place_matches bucketMax64 text state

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
