namespace GoLean.Compress.Flate

structure FastStep where
  block : Nat
  encode : Bool
  resetHistory : Bool
  pending : Nat
  tokens : Nat
  failed : Bool

/-- Block codes are zero for no work, one for stored, two for Huffman-only,
and three for a token block. Encode and block-writing results are inputs.
https://github.com/golang/go/blob/go1.27.0/src/compress/flate/deflate.go#L639-L674 -/
def deflateFast (capacity pending oldTokens encodedTokens : Nat)
    (sync writeFails : Bool) : FastStep :=
  if pending < capacity && (!sync || pending == 0) then
    ⟨0, false, false, pending, oldTokens, false⟩
  else if pending < capacity && pending < 128 then
    ⟨if pending ≤ 32 then 1 else 2, false, true, 0, 0, writeFails⟩
  else
    let block := if encodedTokens == 0 then 1
      else if encodedTokens > pending - pending / 16 then 2 else 3
    ⟨block, true, false, 0, 0, writeFails⟩

theorem deflateFast_smallBoundary (oldTokens encodedTokens : Nat) (failed : Bool) :
    (deflateFast 256 32 oldTokens encodedTokens true failed).block = 1 ∧
    (deflateFast 256 33 oldTokens encodedTokens true failed).block = 2 := ⟨rfl, rfl⟩

theorem deflateFast_savingsBoundary (oldTokens : Nat) (sync failed : Bool) :
    (deflateFast 128 128 oldTokens 120 sync failed).block = 3 ∧
    (deflateFast 128 128 oldTokens 121 sync failed).block = 2 := ⟨rfl, rfl⟩

end GoLean.Compress.Flate
