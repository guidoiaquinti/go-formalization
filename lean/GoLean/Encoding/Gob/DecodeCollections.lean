import GoLean.Encoding.Gob.DecodeArrays

namespace GoLean.Encoding.Gob

structure SliceResult where
  values : List Int
  capacity : Nat
  isNil : Bool
  remaining : Nat

/-- Bounded canonical slices with an element allocation below the allocator cap. -/
def decoderDecodeSlice (payload : List Nat) (capacity : Nat) (wasNil : Bool) : Option SliceResult := do
  let count :: rest := payload | none
  let (values, remaining) ← decoderDecodeArrayHelper rest count
  return ⟨values, max capacity count, wasNil && count == 0, remaining⟩

private def insertPair (k v : Int) : List (Int × Int) → List (Int × Int)
  | [] => [(k,v)]
  | (key, value) :: entries =>
    if k < key then (k,v) :: (key,value) :: entries
    else if k == key then (k,v) :: entries
    else (key,value) :: insertPair k v entries

private def overlay : List Int → List (Int × Int) → List (Int × Int)
  | k :: v :: more, entries => overlay more (insertPair k v entries)
  | _, entries => entries

/-- Bounded canonical maps with signed keys and signed values, in key order. -/
def decoderDecodeMap (payload : List Nat) (prior : List (Int × Int)) :
    Option (List (Int × Int) × Nat) := do
  let count :: rest := payload | none
  let (values, remaining) ← decoderDecodeArrayHelper rest (2*count)
  return (overlay values prior, remaining)

theorem decoderDecodeSlice_reuse :
    (decoderDecodeSlice [1,4] 3 false).map SliceResult.capacity = some 3 := rfl
theorem decoderDecodeMap_overwrite :
    decoderDecodeMap [1,0,4] [(0,-1),(1,7)] = some ([(0,2),(1,7)],0) := rfl

end GoLean.Encoding.Gob
