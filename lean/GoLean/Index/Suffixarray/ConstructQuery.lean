import GoLean.Index.Suffixarray.Lookup
import Init.Data.List.Lex
import Init.Data.List.Sort.Lemmas

namespace GoLean.Index.Suffixarray

/-- Compare suffixes in nondecreasing lexicographic order. -/
def suffixOrder (text : List Nat) : List Nat :=
  (List.range text.length).mergeSort (fun a b =>
    !(text.drop b).lex (text.drop a) (· < ·))

theorem suffixOrder_spec (text : List Nat) :
    (suffixOrder text).Perm (List.range text.length) ∧
      (suffixOrder text).Pairwise (fun a b => text.drop a ≤ text.drop b) := by
  refine ⟨List.mergeSort_perm _ _, ?_⟩
  have cmp (a b : Nat) :
      (!(text.drop b).lex (text.drop a) (· < ·)) = true ↔
        text.drop a ≤ text.drop b := by
    simp [← List.not_lt]
  apply List.Pairwise.imp (fun h => (cmp _ _).mp h)
  apply List.pairwise_mergeSort
  · intro a b c ab bc
    exact (cmp a c).mpr (List.le_trans ((cmp a b).mp ab) ((cmp b c).mp bc))
  · intro a b
    simpa only [Bool.or_eq_true, cmp] using List.le_total (text.drop a) (text.drop b)

theorem suffixOrder_offsets_roundTrip (text : List Nat) (width : Nat)
    (fits : text.length ≤ 2 ^ width) :
    ((suffixOrder text).map (BitVec.ofNat width)).map BitVec.toNat = suffixOrder text := by
  rw [List.map_map]
  calc
    _ = (suffixOrder text).map id := by
      apply List.map_congr_left
      intro i hi
      have bound : i < text.length :=
        List.mem_range.mp ((suffixOrder_spec text).1.mem_iff.mp hi)
      simp [Nat.mod_eq_of_lt (Nat.lt_of_lt_of_le bound fits)]
    _ = _ := List.map_id _

def text32 (raw : List (BitVec 8)) : List (BitVec 32) :=
  (suffixOrder (raw.map BitVec.toNat)).map (BitVec.ofNat 32)

def text64 (raw : List (BitVec 8)) : List (BitVec 64) :=
  (suffixOrder (raw.map BitVec.toNat)).map (BitVec.ofNat 64)

def newIndex (data : View (BitVec 8)) (max32 : Int) : IndexState :=
  let raw := (data.backing.getD []).take data.length
  let suffixes :=
    if Int.ofNat raw.length ≤ max32 then ⟨⟨some (text32 raw),raw.length⟩,⟨none,0⟩⟩
    else ⟨⟨none,0⟩,⟨some (text64 raw),raw.length⟩⟩
  ⟨data,suffixes⟩

/-- The decoded offsets cover each input position once, in suffix order. -/
def IsByteSuffixOrder (raw : List (BitVec 8)) (offsets : List Nat) : Prop :=
  let keys := raw.map BitVec.toNat
  offsets.Perm (List.range raw.length) ∧
    offsets.Pairwise (fun a b => keys.drop a ≤ keys.drop b)

theorem text32_spec (raw : List (BitVec 8)) (fits : raw.length ≤ 2 ^ 32) :
    IsByteSuffixOrder raw ((text32 raw).map BitVec.toNat) := by
  rw [text32, suffixOrder_offsets_roundTrip _ 32 (by simpa using fits)]
  simpa [IsByteSuffixOrder] using suffixOrder_spec (raw.map BitVec.toNat)

theorem text64_spec (raw : List (BitVec 8)) (fits : raw.length ≤ 2 ^ 64) :
    IsByteSuffixOrder raw ((text64 raw).map BitVec.toNat) := by
  rw [text64, suffixOrder_offsets_roundTrip _ 64 (by simpa using fits)]
  simpa [IsByteSuffixOrder] using suffixOrder_spec (raw.map BitVec.toNat)

theorem newIndex_select32 (data : View (BitVec 8)) (threshold : Int)
    (raw : List (BitVec 8)) (visible : raw = (data.backing.getD []).take data.length)
    (small : Int.ofNat raw.length ≤ threshold) (fits : raw.length ≤ 2 ^ 32) :
    ∃ offsets : List (BitVec 32),
      newIndex data threshold = ⟨data, ⟨⟨some offsets, raw.length⟩, ⟨none, 0⟩⟩⟩ ∧
      IsByteSuffixOrder raw (offsets.map BitVec.toNat) := by
  refine ⟨text32 raw, ?_, text32_spec raw fits⟩
  simpa [newIndex, ← visible] using small

theorem newIndex_select64 (data : View (BitVec 8)) (threshold : Int)
    (raw : List (BitVec 8)) (visible : raw = (data.backing.getD []).take data.length)
    (large : threshold < Int.ofNat raw.length) (fits : raw.length ≤ 2 ^ 64) :
    ∃ offsets : List (BitVec 64),
      newIndex data threshold = ⟨data, ⟨⟨none, 0⟩, ⟨some offsets, raw.length⟩⟩⟩ ∧
      IsByteSuffixOrder raw (offsets.map BitVec.toNat) := by
  refine ⟨text64 raw, ?_, text64_spec raw fits⟩
  simpa [newIndex, ← visible] using large

inductive QueryPattern
  | runs | literal (bytes : List (BitVec 8)) | aRun

private abbrev Match := Nat × Nat

private def inRun (b : BitVec 8) : Bool := b == 97 || b == 98

private def unprefixed : Nat → Nat → Nat → List (BitVec 8) → List Match
  | 0, _, _, _ | _, 0, _, _ | _, _, _, [] => []
  | fuel+1, limit+1, i, h :: t =>
    if inRun h then
      let n := 1 + (t.takeWhile inRun).length
      (i,i+n) :: unprefixed fuel limit (i+n) (t.drop (n-1))
    else unprefixed fuel (limit+1) (i+1) t

private def collect (raw : List (BitVec 8)) (pattern : QueryPattern) :
    Nat → Nat → List Nat → List Match
  | 0, _, _ | _, _, [] => []
  | budget+1, prev, i :: rest =>
    let length :=
      match pattern with
      | .literal lit => lit.length
      | .aRun => (raw.drop i |>.takeWhile inRun).length
      | .runs => 0
    let minimum := match pattern with | .aRun => 2 | _ => 1
    if i < prev || length < minimum then collect raw pattern (budget+1) prev rest
    else (i,i+length) :: collect raw pattern budget (i+length) rest

private def prefixed (width : Nat) (index : IndexState) (pattern : QueryPattern)
    (prefixBytes : List (BitVec 8)) (limit : Int) : Nat → Int → List Match
  | 0, _ => []
  | fuel+1, requested =>
    let candidates := ((indexLookup width (some index) prefixBytes requested).toOption.join).getD []
    let raw := (index.data.backing.getD []).take index.data.length
    let ordered := (candidates.map Int.toNat).mergeSort (· ≤ ·)
    let quota := if limit < 0 then index.data.length else limit.toNat
    let selected := collect raw pattern quota 0 ordered
    if Int.ofNat selected.length ≥ limit || Int.ofNat candidates.length != requested then selected
    else prefixed width index pattern prefixBytes limit fuel (requested+2*(limit-selected.length))

def indexFindAllIndex (width : Nat) (index : IndexState) (pattern : QueryPattern) (limit : Int) :
    Option (List Match) :=
  if limit == 0 then none else
  let raw := (index.data.backing.getD []).take index.data.length
  let quota := if limit < 0 then raw.length else limit.toNat
  let pairs := match pattern with
    | .runs => unprefixed raw.length quota 0 raw
    | .literal lit => prefixed width index pattern lit limit (raw.length+1) limit
    | .aRun => prefixed width index pattern [97] limit (raw.length+1) limit
  if pairs.isEmpty then none else some pairs

theorem text32_single (b : BitVec 8) : text32 [b] = [0] := by simp [text32, suffixOrder, List.range_succ]
theorem text64_single (b : BitVec 8) : text64 [b] = [0] := by simp [text64, suffixOrder, List.range_succ]
theorem newIndex_data (data : View (BitVec 8)) (threshold : Int) :
    (newIndex data threshold).data = data := rfl
theorem indexFindAllIndex_zero (width : Nat) (x : IndexState) (p : QueryPattern) :
    indexFindAllIndex width x p 0 = none := rfl

end GoLean.Index.Suffixarray
