import GoLean.Index.Suffixarray.Buckets
import Init.Data.Array.Lemmas

namespace GoLean.Index.Suffixarray

structure ExpandState (width : Nat) where
  buckets : BucketState width
  suffixes : Array (BitVec width)

private def reserve (text : Array Int) (sa : Array (BitVec width))
    (bucket : Array (BitVec width)) (index : Nat) :
    BitVec width × BitVec width × Array (BitVec width) :=
  let slot := sa[index]!
  let symbol := text[slot.toNat]!.toNat
  let target := bucket[symbol]! - 1
  (slot, target, bucket.set! symbol target)

private def sweep (text : Array Int) :
    Nat → Nat → BitVec width → BitVec width → Array (BitVec width) →
      Array (BitVec width) → Array (BitVec width) × Array (BitVec width)
  | 0, _, _, _, bucket, sa => (bucket, sa)
  | i + 1, source, slot, target, bucket, sa =>
    if i == target.toNat then
      let sa := sa.set! i slot
      if source == 0 then sweep text i source slot target bucket sa
      else
        let (nextSlot, nextTarget, bucket) := reserve text sa bucket (source - 1)
        sweep text i (source - 1) nextSlot nextTarget bucket sa
    else sweep text i source slot target bucket (sa.set! i 0)

private def expand (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (num : Nat) (s : ExpandState width) : ExpandState width :=
  let (_, buckets) := upper text s.buckets
  let bucket := (buckets.bucket.backing.getD []).toArray
  let (slot, target, bucket) := reserve text.toArray s.suffixes bucket (num - 1)
  let (bucket, sa) := sweep text.toArray s.suffixes.size (num - 1) slot target bucket s.suffixes
  ⟨{buckets with bucket := {buckets.bucket with backing := some bucket.toList}}, sa⟩

def expandByte32 := expand bucketMaxByte32
def expandByte64 := expand bucketMaxByte64
def expand32 := expand bucketMax32
def expand64 := expand bucketMax64

abbrev LmsPlacement (width : Nat) := BitVec width × BitVec width

/-- Derive tail placements from the original prefix, without observing any
of the in-place suffix-array writes. -/
private def plan (text : Array Int) (original : Array (BitVec width)) :
    Nat → Array (BitVec width) → List (LmsPlacement width) × Array (BitVec width)
  | 0, bucket => ([], bucket)
  | n + 1, bucket =>
    let (slot, target, reduced) := reserve text original bucket n
    let (rest, final) := plan text original n reduced
    ((slot, target) :: rest, final)

/-- Each destination is below the preceding destination (or visible length)
and at or above the source position. The latter keeps the unread prefix
intact while the sweep clears gaps. -/
def LmsPlanFits (bound source : Nat) : List (LmsPlacement width) → Prop
  | [] => True
  | (_, target) :: rest =>
    target.toNat < bound ∧ source ≤ target.toNat ∧ LmsPlanFits target.toNat (source - 1) rest

private def paint : Nat → List (LmsPlacement width) → Array (BitVec width) → Array (BitVec width)
  | 0, _, sa => sa
  | i + 1, [], sa => paint i [] (sa.set! i 0)
  | i + 1, entry :: rest, sa =>
    if i == entry.2.toNat then paint i rest (sa.set! i entry.1)
    else paint i (entry :: rest) (sa.set! i 0)

private def placedAt (k : Nat) (placements : List (LmsPlacement width)) : BitVec width :=
  ((placements.find? fun entry => entry.2.toNat == k).map Prod.fst).getD 0

private theorem placedAt_above (placements : List (LmsPlacement width))
    (bound source k : Nat) (safe : LmsPlanFits bound source placements) (outside : bound ≤ k) :
    placedAt k placements = 0 := by
  induction placements generalizing bound source with
  | nil => rfl
  | cons entry rest ih =>
    obtain ⟨inside, _, tailFits⟩ := safe
    have different : entry.2.toNat ≠ k := by omega
    simpa [placedAt, different] using ih _ _ tailFits (by omega)

private theorem paint_spec (bound source : Nat) (placements : List (LmsPlacement width))
    (sa : Array (BitVec width)) (safe : LmsPlanFits bound source placements)
    (visible : bound ≤ sa.size) :
    let out := paint bound placements sa
    out.size = sa.size ∧ ∀ k : Nat,
      out[k]? = if k < bound then some (placedAt k placements) else sa[k]? := by
  induction bound generalizing source placements sa with
  | zero => simp [paint]
  | succ i ih =>
    have step (tail : List (LmsPlacement width)) (value : BitVec width)
        (remaining : Nat) (smaller : LmsPlanFits i remaining tail)
        (atTop : placedAt i placements = value)
        (same : ∀ k < i, placedAt k placements = placedAt k tail) :
        (paint i tail (sa.set! i value)).size = sa.size ∧
          ∀ k : Nat, (paint i tail (sa.set! i value))[k]? =
            if k < i + 1 then some (placedAt k placements) else sa[k]? := by
      have size := Array.size_set! sa i value
      obtain ⟨len, cells⟩ := ih remaining tail (sa.set! i value) smaller (by omega)
      refine ⟨len.trans size, ?_⟩
      intro k
      rw [cells]
      by_cases low : k < i
      · simp [low, Nat.lt_succ_of_lt low, same k low]
      · by_cases eq : k = i
        · subst k
          rw [ite_eq_right low, ite_eq_left (Nat.lt_succ_self _), atTop,
            Array.set!_eq_setIfInBounds, Array.getElem?_setIfInBounds_self_of_lt (by omega)]
        · have above : ¬ k < i + 1 := by omega
          rw [ite_eq_right low, ite_eq_right above, Array.set!_eq_setIfInBounds,
            Array.getElem?_setIfInBounds_ne (Ne.symm eq)]
    cases placements with
    | nil => exact step [] 0 source trivial rfl (fun _ _ => rfl)
    | cons entry tail =>
      obtain ⟨inside, ordered, tailFits⟩ := safe
      by_cases hit : i = entry.2.toNat
      · have tailSafe : LmsPlanFits i (source - 1) tail := by simpa [hit] using tailFits
        have atTop : placedAt i (entry :: tail) = entry.1 := by
          simp [placedAt, hit]
        have lower (k : Nat) (low : k < i) :
            placedAt k (entry :: tail) = placedAt k tail := by
          have different : entry.2.toNat ≠ k := by omega
          simp [placedAt, different]
        simp only [paint, beq_iff_eq, hit, ↓reduceIte]
        rw [← hit]
        exact step tail entry.1 (source - 1) tailSafe atTop lower
      · have reduced : LmsPlanFits i source (entry :: tail) :=
          ⟨by omega, ordered, tailFits⟩
        simp only [paint, beq_iff_eq, hit, ↓reduceIte]
        exact step (entry :: tail) 0 source reduced
          (placedAt_above _ i source i reduced (Nat.le_refl _)) (fun _ _ => rfl)

private theorem sweep_clear (text : Array Int) (n source : Nat) (slot target : BitVec width)
    (bucket sa : Array (BitVec width)) (ahead : n ≤ target.toNat) :
    sweep text n source slot target bucket sa = (bucket, paint n [] sa) := by
  induction n generalizing sa with
  | zero => rfl
  | succ n ih =>
    have different : n ≠ target.toNat := by omega
    simp [sweep, paint, different, ih _ (by omega)]

private theorem reserve_same (text : Array Int) (orig sa bucket : Array (BitVec width))
    (index : Nat) (agree : sa[index]? = orig[index]?) :
    reserve text sa bucket index = reserve text orig bucket index := by
  have same : sa[index]! = orig[index]! := by
    simp only [Array.getElem!_eq_getD, Array.getD_eq_getD_getElem?, agree]
  simp [reserve, same]

private theorem unread_set (orig sa : Array (BitVec width)) (source j : Nat)
    (value : BitVec width) (above : source ≤ j)
    (agree : ∀ i < source, sa[i]? = orig[i]?) :
    ∀ i < source, (sa.set! j value)[i]? = orig[i]? := by
  intro i hi
  rw [Array.set!_eq_setIfInBounds, Array.getElem?_setIfInBounds_ne (by omega)]
  exact agree i hi

private theorem sweep_plan (text : Array Int) (orig : Array (BitVec width))
    (bound source : Nat) (slot target : BitVec width) (bucket sa : Array (BitVec width))
    (agree : ∀ i < source, sa[i]? = orig[i]?)
    (safe : LmsPlanFits bound source ((slot, target) :: (plan text orig source bucket).1)) :
    sweep text bound source slot target bucket sa =
      ((plan text orig source bucket).2,
       paint bound ((slot, target) :: (plan text orig source bucket).1) sa) := by
  induction bound generalizing source slot target bucket sa with
  | zero => exact (Nat.not_lt_zero _ safe.1).elim
  | succ i ih =>
    obtain ⟨inside, ordered, tailFits⟩ := safe
    by_cases hit : i = target.toNat
    · have stillAgrees := unread_set orig sa source i slot (by omega) agree
      cases source with
      | zero =>
        simpa [sweep, paint, hit, plan] using
          sweep_clear text i 0 slot target bucket (sa.set! i slot) (by omega)
      | succ source =>
        have same := reserve_same text orig (sa.set! i slot) bucket source
          (stillAgrees source (by omega))
        cases reservation : reserve text orig bucket source with
        | mk nextSlot pair =>
          cases pair with
          | mk nextTarget reduced =>
            have safeNext : LmsPlanFits i source
                ((nextSlot, nextTarget) :: (plan text orig source reduced).1) := by
              simpa [plan, ← hit, reservation] using tailFits
            have step := ih source nextSlot nextTarget reduced (sa.set! i slot)
              (fun j hj => stillAgrees j (by omega)) safeNext
            simp only [sweep, paint, beq_iff_eq, hit, ↓reduceIte, Nat.succ_ne_zero,
              Nat.add_sub_cancel, plan, reservation]
            rw [← hit, same, reservation]
            exact step
    · have safeNext : LmsPlanFits i source ((slot, target) :: (plan text orig source bucket).1) :=
        ⟨by omega, ordered, tailFits⟩
      have step := ih source slot target bucket (sa.set! i 0)
        (unread_set orig sa source i 0 (by omega) agree) safeNext
      simpa [sweep, paint, hit] using step

private def sourceSymbols (text : Array Int) (input : Array (BitVec width))
    (num : Nat) : List Nat :=
  (List.range num).map fun i => text[input[i]!.toNat]!.toNat

private theorem plan_bucket (text : Array Int) (input : Array (BitVec width))
    (num : Nat) (bucket : Array (BitVec width)) :
    let final := (plan text input num bucket).2
    final.size = bucket.size ∧
      ∀ k : Nat, final[k]? =
        bucket[k]?.map (fun initial =>
          initial - BitVec.ofNat width ((sourceSymbols text input num).count k)) := by
  induction num generalizing bucket with
  | zero => simp [plan, sourceSymbols]
  | succ n ih =>
    let symbol := text[input[n]!.toNat]!.toNat
    let bucket' := bucket.set! symbol (bucket[symbol]! - 1)
    have size : bucket'.size = bucket.size := Array.size_set! ..
    obtain ⟨len, cell⟩ := ih bucket'
    refine ⟨len.trans size, ?_⟩
    intro k
    change (plan text input n bucket').2[k]? =
      bucket[k]?.map (fun initial =>
        initial - BitVec.ofNat width ((sourceSymbols text input (n + 1)).count k))
    rw [cell]
    have symbols : sourceSymbols text input (n + 1) = sourceSymbols text input n ++ [symbol] := by
      simp [sourceSymbols, List.range_succ, symbol]
    rw [symbols, List.count_append]
    by_cases same : k = symbol
    · subst k
      by_cases existsCell : symbol < bucket.size
      · have atCell := Array.getElem?_eq_some_getElem! bucket symbol existsCell
        simp only [bucket', Array.set!_eq_setIfInBounds,
          Array.getElem?_setIfInBounds_self_of_lt existsCell, atCell, Option.map_some,
          List.count_singleton_self, BitVec.ofNat_add]
        rw [BitVec.sub_sub, BitVec.add_comm 1]
        rfl
      · have absent : bucket[symbol]? = none := by simp [Nat.le_of_not_gt existsCell]
        have absent' : bucket'[symbol]? = none := by simp [size, Nat.le_of_not_gt existsCell]
        rw [absent, absent']
        rfl
    · have unchanged : bucket'[k]? = bucket[k]? :=
        Array.getElem?_setIfInBounds_ne (Ne.symm same)
      simp [unchanged, Ne.symm same]

/-- The expected poststate uses the immutable input prefix for reservations.
Every suffix cell is either the placement at its reserved target or zero.
The frequency view and all bucket storage outside the reserved writes are
preserved from the initialized buckets. -/
def IsLmsExpansion (initialized : BucketState width) (text : List Int)
    (num : Nat) (input : Array (BitVec width)) (result : ExpandState width) : Prop :=
  let bucket := (initialized.bucket.backing.getD []).toArray
  let (placements, final) := plan text.toArray input num bucket
  result.buckets = {initialized with bucket :=
    {initialized.bucket with backing := some final.toList}} ∧
  final.size = bucket.size ∧
  (∀ k : Nat, final[k]? =
    bucket[k]?.map (fun initial =>
      initial - BitVec.ofNat width ((sourceSymbols text.toArray input num).count k))) ∧
  result.suffixes.size = input.size ∧
  ∀ k < input.size, result.suffixes[k]? = some (placedAt k placements)

/-- Checkable layout condition on the immutable-prefix reservation plan. -/
def LmsExpansionFits (initialized : BucketState width) (text : List Int)
    (num : Nat) (input : Array (BitVec width)) : Prop :=
  LmsPlanFits input.size (num - 1)
    (plan text.toArray input num (initialized.bucket.backing.getD []).toArray).1

private theorem expand_spec (upper : List Int → BucketState width → Bool × BucketState width)
    (text : List Int) (num : Nat) (s : ExpandState width) (nonempty : 0 < num)
    (safe : LmsExpansionFits (upper text s.buckets).2 text num s.suffixes) :
    IsLmsExpansion (upper text s.buckets).2 text num s.suffixes (expand upper text num s) := by
  cases num with
  | zero => omega
  | succ n =>
    let initialized := (upper text s.buckets).2
    let bucket := (initialized.bucket.backing.getD []).toArray
    cases reservation : reserve text.toArray s.suffixes bucket n with
    | mk slot pair =>
      cases pair with
      | mk target reduced =>
        let rest := plan text.toArray s.suffixes n reduced
        have safeSweep : LmsPlanFits s.suffixes.size n ((slot, target) :: rest.1) := by
          simpa only [LmsExpansionFits, plan, ← show bucket = (((upper text s.buckets).2).bucket.backing.getD []).toArray from rfl, reservation,
            Nat.add_sub_cancel] using safe
        have moved := sweep_plan text.toArray s.suffixes s.suffixes.size n slot target
          reduced s.suffixes (fun _ _ => rfl) safeSweep
        obtain ⟨len, cell⟩ := paint_spec s.suffixes.size n ((slot, target) :: rest.1)
          s.suffixes safeSweep (Nat.le_refl _)
        simp only [IsLmsExpansion, expand, plan, Nat.add_sub_cancel,
          ← show bucket = (((upper text s.buckets).2).bucket.backing.getD []).toArray from rfl, reservation, moved]
        have boundaries := plan_bucket text.toArray s.suffixes (n + 1) bucket
        simp only [plan, reservation] at boundaries
        exact ⟨trivial, boundaries.1, boundaries.2, len,
          fun k within => by simpa only [ite_eq_left within] using cell k⟩

theorem expandByte32_spec (text : List Int) (num : Nat) (s : ExpandState 32) (nonempty : 0 < num)
    (safe : LmsExpansionFits (bucketMaxByte32 text s.buckets).2 text num s.suffixes) :
    IsLmsExpansion (bucketMaxByte32 text s.buckets).2 text num s.suffixes
      (expandByte32 text num s) := expand_spec bucketMaxByte32 text num s nonempty safe

theorem expandByte64_spec (text : List Int) (num : Nat) (s : ExpandState 64) (nonempty : 0 < num)
    (safe : LmsExpansionFits (bucketMaxByte64 text s.buckets).2 text num s.suffixes) :
    IsLmsExpansion (bucketMaxByte64 text s.buckets).2 text num s.suffixes
      (expandByte64 text num s) := expand_spec bucketMaxByte64 text num s nonempty safe

theorem expand32_spec (text : List Int) (num : Nat) (s : ExpandState 32) (nonempty : 0 < num)
    (safe : LmsExpansionFits (bucketMax32 text s.buckets).2 text num s.suffixes) :
    IsLmsExpansion (bucketMax32 text s.buckets).2 text num s.suffixes
      (expand32 text num s) := expand_spec bucketMax32 text num s nonempty safe

theorem expand64_spec (text : List Int) (num : Nat) (s : ExpandState 64) (nonempty : 0 < num)
    (safe : LmsExpansionFits (bucketMax64 text s.buckets).2 text num s.suffixes) :
    IsLmsExpansion (bucketMax64 text s.buckets).2 text num s.suffixes
      (expand64 text num s) := expand_spec bucketMax64 text num s nonempty safe

private def exampleState (width bins : Nat) : ExpandState width :=
  ⟨⟨⟨none, 0⟩, ⟨some (List.replicate bins 9), bins⟩⟩, #[1, 9, 9]⟩

set_option maxRecDepth 4096 in
theorem expandByte32_places :
    (expandByte32 [2, 1, 3] 1 (exampleState 32 256)).suffixes = #[1, 0, 0] := rfl

set_option maxRecDepth 4096 in
theorem expandByte64_places :
    (expandByte64 [2, 1, 3] 1 (exampleState 64 256)).suffixes = #[1, 0, 0] := rfl

theorem expand32_places :
    (expand32 [2, 1, 3] 1 (exampleState 32 4)).suffixes = #[1, 0, 0] := rfl

theorem expand64_places :
    (expand64 [2, 1, 3] 1 (exampleState 64 4)).suffixes = #[1, 0, 0] := rfl

end GoLean.Index.Suffixarray
