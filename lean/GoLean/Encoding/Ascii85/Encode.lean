namespace GoLean.Encoding.Ascii85

/-- Go 1.27.0 encoding/ascii85/ascii85.go:86. The addition wraps
before signed division. -/
def maxEncodedLen (n : BitVec w) : BitVec w :=
  BitVec.ofInt w ((n+3).toInt.tdiv 4 * 5)

def corruptInputError (offset : BitVec 64) : String :=
  "illegal ascii85 data at input byte " ++ toString offset.toInt

private def digits (word : Nat) : List Nat :=
  (List.range 5).map fun i => 33 + (word / 85^(4-i)) % 85

private def word (bytes : List Nat) : Nat :=
  let initial := bytes.foldl (fun value b => value * 256 + b) 0
  initial * 256^(4-bytes.length)

private def encodeBlocks : Nat → List Nat → List Nat → Nat → List Nat × Nat
  | 0, _, destination, count => (destination,count)
  | fuel+1, source, destination, count =>
    if source.isEmpty then (destination,count)
    else
      let block := source.take 4
      let value := word block
      let offset := if value == 0 && block.length == 4 then 1 else block.length+1
      let stored := if value == 0 && block.length == 4 then [122,0,0,0,0] else digits value
      let destination := destination.take count ++ stored ++ destination.drop (count+5)
      encodeBlocks fuel (source.drop 4) destination (count+offset)

/-- Go 1.27.0 encoding/ascii85/ascii85.go:27–83. Includes writes
past the reported count when the destination has the recommended size. -/
def encode (destination source : List Nat) : List Nat × Nat :=
  encodeBlocks source.length source destination 0

theorem encode_empty (destination : List Nat) :
    encode destination [] = (destination,0) := rfl

theorem encode_zero_block (destination : List Nat) :
    encode destination [0,0,0,0] = ([122,0,0,0,0] ++ destination.drop 5,1) := rfl

theorem maxEncodedLen_partial :
    maxEncodedLen (1 : BitVec 32) = 5 ∧ maxEncodedLen (5 : BitVec 64) = 10 :=
  ⟨rfl,rfl⟩

theorem corruptInputError_negative :
    corruptInputError (BitVec.ofInt 64 (-1)) = "illegal ascii85 data at input byte -1" := rfl

end GoLean.Encoding.Ascii85
