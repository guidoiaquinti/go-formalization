import GoLean.Internal.Coverage.Uleb128

namespace GoLean.Internal.Coverage.StringTable

structure Writer where
  entries : List (List Nat)
  indices : List (List Nat × Nat)
  initialized : Bool
  frozen : Bool
  scratch : List Nat

def initWriter (w : Writer) : Writer :=
  {w with indices := [], initialized := true, scratch := List.replicate 64 0}

def freeze (w : Writer) : Writer := {w with frozen := true}

def nentries (w : Writer) : Nat := w.entries.length % 2^32

def lookup (w : Writer) (entry : List Nat) : Writer × Option Nat :=
  match w.indices.find? (fun row => row.1 == entry) with
  | some (_, index) => (w,some index)
  | none =>
    if w.frozen || !w.initialized then (w,none)
    else
      let index := nentries w
      ({w with entries := w.entries ++ [entry], indices := (entry,index) :: w.indices},some index)

private def lengthBytes (n : Nat) : List Nat := Uleb128.appendUleb128 [] n

def size (w : Writer) : Writer × Nat :=
  let first := lengthBytes w.entries.length
  let (scratch, total) := w.entries.foldl (fun (_, n) entry =>
    let bytes := lengthBytes entry.length
    (bytes, n + bytes.length + entry.length)) (first,first.length)
  ({w with scratch := scratch},total % 2^32)

theorem initWriter_entries (w : Writer) :
    (initWriter w).entries = w.entries ∧ (initWriter w).frozen = w.frozen := ⟨rfl,rfl⟩
theorem freeze_flag (w : Writer) : (freeze w).frozen = true := rfl
theorem nentries_value (w : Writer) : nentries w = w.entries.length % 2^32 := rfl
theorem lookup_new_frozen (w : Writer) (entry : List Nat)
    (missing : w.indices.find? (fun row => row.1 == entry) = none) (frozen : w.frozen = true) :
    lookup w entry = (w,none) := by simp [lookup, missing, frozen]
theorem size_empty (w : Writer) (empty : w.entries = []) : (size w).2 = 1 := by
  simp [size, empty, lengthBytes, Uleb128.appendUleb128_zero]

end GoLean.Internal.Coverage.StringTable
