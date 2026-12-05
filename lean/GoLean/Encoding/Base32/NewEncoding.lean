namespace GoLean.Encoding.Base32

structure EncodingState where
  alphabet : List (BitVec 8)
  decodeEntries : List (BitVec 8 × Nat)
  pad : Int

private def scanAlphabet (seen : List (BitVec 8 × Nat)) (index : Nat) :
    List (BitVec 8) → Except Nat (List (BitVec 8 × Nat))
  | [] => .ok seen.reverse
  | byte :: rest =>
    if byte == 10 || byte == 13 then .error 2
    else if seen.any (fun entry => entry.1 == byte) then .error 3
    else scanAlphabet ((byte,index) :: seen) (index+1) rest

/-- Go 1.27.0 encoding/base32/base32.go:61–81. Decode-map entries
omitted from the sparse representation have value 255. -/
def newEncoding (alphabet : List (BitVec 8)) : Except Nat EncodingState :=
  if alphabet.length != 32 then .error 1
  else do
    let entries ← scanAlphabet [] 0 alphabet
    return ⟨alphabet, entries, 61⟩

theorem newEncoding_bad_length (alphabet : List (BitVec 8)) (wrong : alphabet.length ≠ 32) :
    newEncoding alphabet = .error 1 := by
  simp [newEncoding, wrong]

theorem newEncoding_defaults (alphabet : List (BitVec 8)) (state : EncodingState)
    (ok : newEncoding alphabet = .ok state) :
    state.alphabet = alphabet ∧ state.pad = 61 := by
  unfold newEncoding at ok
  split at ok
  · contradiction
  · cases h : scanAlphabet [] 0 alphabet <;> simp [h, bind, Except.bind] at ok
    cases ok
    exact ⟨rfl,rfl⟩

end GoLean.Encoding.Base32
