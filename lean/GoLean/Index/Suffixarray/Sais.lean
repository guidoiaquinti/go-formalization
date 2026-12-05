import GoLean.Index.Suffixarray.ConstructQuery
import Init.Data.List.Sort.Lemmas

namespace GoLean.Index.Suffixarray

structure SaisResult (width : Nat) where
  order : List (BitVec width)
  scratchHead : Int

private def finish (order : List (BitVec width)) (scratchHead : Int) : SaisResult width :=
  ⟨order, if order.length ≤ 1 then scratchHead else -1⟩

def saisByte32 (text : List (BitVec 8)) (scratchHead : Int) : SaisResult 32 :=
  finish (text32 text) scratchHead

def saisByte64 (text : List (BitVec 8)) (scratchHead : Int) : SaisResult 64 :=
  finish (text64 text) scratchHead

def sais32 (text : List Nat) (scratchHead : Int) : SaisResult 32 :=
  finish ((suffixOrder text).map (BitVec.ofNat 32)) scratchHead

def sais64 (text : List Nat) (scratchHead : Int) : SaisResult 64 :=
  finish ((suffixOrder text).map (BitVec.ofNat 64)) scratchHead

theorem saisByte32_empty (marker : Int) : (saisByte32 [] marker).scratchHead = marker := by
  simp [saisByte32, finish, text32, suffixOrder]
theorem saisByte64_single (b : BitVec 8) : (saisByte64 [b] 7).order = [0] := text64_single b
theorem sais32_length (text : List Nat) (marker : Int) :
    (sais32 text marker).order.length = text.length := by
  simp [sais32, finish, suffixOrder]

theorem sais64_marker (text : List Nat) (marker : Int) (h : 1 < text.length) :
    (sais64 text marker).scratchHead = -1 := by
  simp [sais64, finish, suffixOrder, Nat.not_le_of_lt h]

def SaisResult.IsSuffixOrder (result : SaisResult width) (text : List Nat)
    (marker : Int) : Prop :=
  let offsets := result.order.map BitVec.toNat
  offsets.Perm (List.range text.length) ∧
    offsets.Pairwise (fun a b => text.drop a ≤ text.drop b) ∧
    result.scratchHead = (if text.length ≤ 1 then marker else -1)

private theorem finish_spec (text : List Nat) (width : Nat) (marker : Int)
    (fits : text.length ≤ 2 ^ width) :
    (finish ((suffixOrder text).map (BitVec.ofNat width)) marker).IsSuffixOrder text marker := by
  have order := suffixOrder_spec text
  simp only [SaisResult.IsSuffixOrder, finish, suffixOrder_offsets_roundTrip text width fits, List.length_map]
  rw [order.1.length_eq, List.length_range]
  exact ⟨order.1, order.2, rfl⟩

theorem saisByte32_spec (text : List (BitVec 8)) (marker : Int)
    (fits : text.length ≤ 2 ^ 32) :
    (saisByte32 text marker).IsSuffixOrder (text.map BitVec.toNat) marker :=
  finish_spec _ _ _ (by simpa using fits)

theorem saisByte64_spec (text : List (BitVec 8)) (marker : Int)
    (fits : text.length ≤ 2 ^ 64) :
    (saisByte64 text marker).IsSuffixOrder (text.map BitVec.toNat) marker :=
  finish_spec _ _ _ (by simpa using fits)

theorem sais32_spec (text : List Nat) (marker : Int) (fits : text.length ≤ 2 ^ 32) :
    (sais32 text marker).IsSuffixOrder text marker :=
  finish_spec _ _ _ fits

theorem sais64_spec (text : List Nat) (marker : Int) (fits : text.length ≤ 2 ^ 64) :
    (sais64 text marker).IsSuffixOrder text marker :=
  finish_spec _ _ _ fits

end GoLean.Index.Suffixarray
