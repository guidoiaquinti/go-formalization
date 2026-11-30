namespace GoLean.Compress.Flate

structure SkipLiteralsResult where
  index : Nat
  byteAvailable : Bool
  tokenCount : Nat
  emitted : List Nat := []
  inserted : List Nat := []
  block : Option Nat := none
  ok : Bool := true

/-- Models literal and hash-insertion positions and the first block-write result.
https://github.com/golang/go/blob/go1.27.0/src/compress/flate/deflate.go#L434-L470 -/
def skipLiterals (counter chain index windowEnd maxInsert tokenCount : Nat)
    (byteAvailable writeFails : Bool) : SkipLiteralsResult :=
  if counter ≤ chain then ⟨index, byteAvailable, tokenCount, [], [], none, true⟩
  else loop (1 + (counter - chain) / 64) ⟨index, byteAvailable, tokenCount, [], [], none, true⟩
where
  emit (s : SkipLiteralsResult) : SkipLiteralsResult :=
    let n := s.tokenCount + 1
    let s := { s with emitted := s.emitted ++ [s.index - 1], tokenCount := n }
    if n != 32768 then s
    else
      { s with
        block := some s.index
        ok := !writeFails
        tokenCount := if writeFails then n else 0 }
  loop : Nat → SkipLiteralsResult → SkipLiteralsResult
    | 0, s => emit { s with byteAvailable := false }
    | fuel + 1, s =>
      if s.index ≥ windowEnd - 1 then emit { s with byteAvailable := false }
      else
        let s := emit s
        if !s.ok then s
        else
          let inserted := if s.index < maxInsert then s.inserted ++ [s.index] else s.inserted
          loop fuel { s with index := s.index + 1, inserted := inserted }

theorem skipLiterals_belowChain (counter chain index windowEnd maxInsert tokenCount : Nat)
    (available fail : Bool) (h : counter ≤ chain) :
    skipLiterals counter chain index windowEnd maxInsert tokenCount available fail =
      ⟨index, available, tokenCount, [], [], none, true⟩ := by
  simp [skipLiterals, h]

end GoLean.Compress.Flate
