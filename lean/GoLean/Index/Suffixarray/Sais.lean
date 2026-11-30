import GoLean.Index.Suffixarray.ConstructQuery
import Init.Data.List.Sort.Lemmas

namespace GoLean.Index.Suffixarray

structure SaisResult (width : Nat) where
  order : List (BitVec width)
  scratchHead : Int

private def integerOrder (text : List Nat) : List Nat :=
  (List.range text.length).mergeSort (fun a b =>
    (text.drop a).lex (text.drop b) (· < ·))

private def finish (order : List (BitVec width)) (scratchHead : Int) : SaisResult width :=
  ⟨order, if order.length ≤ 1 then scratchHead else -1⟩

def saisByte32 (text : List (BitVec 8)) (scratchHead : Int) : SaisResult 32 :=
  finish (text32 text) scratchHead

def saisByte64 (text : List (BitVec 8)) (scratchHead : Int) : SaisResult 64 :=
  finish (text64 text) scratchHead

def sais32 (text : List Nat) (scratchHead : Int) : SaisResult 32 :=
  finish ((integerOrder text).map (BitVec.ofNat 32)) scratchHead

def sais64 (text : List Nat) (scratchHead : Int) : SaisResult 64 :=
  finish ((integerOrder text).map (BitVec.ofNat 64)) scratchHead

theorem saisByte32_empty (marker : Int) : (saisByte32 [] marker).scratchHead = marker := rfl
theorem saisByte64_single (b : BitVec 8) : (saisByte64 [b] 7).order = [0] := rfl
theorem sais32_length (text : List Nat) (marker : Int) :
    (sais32 text marker).order.length = text.length := by
  simp [sais32, finish, integerOrder]

theorem sais64_marker (text : List Nat) (marker : Int) (h : 1 < text.length) :
    (sais64 text marker).scratchHead = -1 := by
  simp [sais64, finish, integerOrder, Nat.not_le_of_lt h]

end GoLean.Index.Suffixarray
