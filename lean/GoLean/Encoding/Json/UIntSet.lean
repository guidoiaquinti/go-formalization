namespace GoLean.Encoding.Json.UIntSet

def has64 (word : UInt64) (index : Nat) : Bool :=
  index < 64 && (word &&& (1 <<< index.toUInt64)) != 0

def set64 (word : UInt64) (index : Nat) : UInt64 :=
  if index < 64 then word ||| (1 <<< index.toUInt64) else word

structure Words where
  low : UInt64
  high : Array UInt64

def has (words : Words) (index : Nat) : Bool :=
  if index < 64 then has64 words.low index
  else
    let j := index - 64
    has64 (words.high[j / 64]?.getD 0) (j % 64)

def insert (words : Words) (index : Nat) : Bool × Words :=
  if index < 64 then
    (!has64 words.low index, { words with low := set64 words.low index })
  else
    let j := index - 64
    let slot := j / 64
    let old := words.high[slot]?.getD 0
    let high := words.high ++ Array.replicate (slot + 1 - words.high.size) 0
    (!has64 old (j % 64), { words with high := high.set! slot (set64 old (j % 64)) })

theorem has64_beyond (word : UInt64) : has64 word 64 = false := rfl
theorem set64_beyond (word : UInt64) : set64 word 64 = word := rfl
theorem has_boundary : has ⟨0, #[1]⟩ 64 = true := rfl
theorem insert_duplicate : (insert ⟨0, #[1]⟩ 64).1 = false := rfl
theorem insert_grows : (insert ⟨0, #[]⟩ 128).2.high = #[0,1] := rfl

end GoLean.Encoding.Json.UIntSet
