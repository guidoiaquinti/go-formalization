import GoLean.Compress.Flate.MatchLength
import GoLean.Compress.Flate.MatchCodes

namespace GoLean.Compress.Flate

structure MatchSearch where
  length : Nat := 3
  offset : Nat := 0
  found : Bool := false

private def matchGain (rawCost : List (BitVec 8) → Nat) (bytes : List (BitVec 8))
    (length offset : Nat) : Int :=
  let code := lengthCode (BitVec.ofNat 8 (length - 3))
  let lengthBits := if code == 28 then 0 else (code - 4) / 4
  let distanceBits := (offsetCode offset - 2) / 2
  Int.ofNat (rawCost bytes) - Int.ofNat (distanceBits + 3 + lengthBits)

/-- Traverses hash-chain candidates in order. The link callback resolves the
stored link and hash offset, and the cost callback supplies Huffman literal cost.
https://github.com/golang/go/blob/go1.27.0/src/compress/flate/deflate.go#L257-L317 -/
def findMatch (window : List (BitVec 8)) (position first lookahead chain nice : Nat)
    (previous : Nat → Option Nat) (rawCost : List (BitVec 8) → Nat) : MatchSearch :=
  search chain first {} 4
where
  width := min lookahead 258
  current := (window.drop position).take width
  minimum := position - 32768
  search : Nat → Nat → MatchSearch → Int → MatchSearch
    | 0, _, best, _ => best
    | fuel + 1, candidate, best, gain =>
      let length := if current[best.length]? == window[candidate + best.length]? then
        (matchLen ((window.drop candidate).take width) current.length current).getD 0
        else 0
      let offset := position - candidate
      let nextGain := matchGain rawCost (current.take length) length offset
      let accepted := length > best.length && (chain < 100 || nextGain > gain)
      let next := if accepted then ⟨length, offset, true⟩ else best
      if (accepted && length ≥ min nice width) || candidate ≤ minimum then next
      else
        match previous candidate with
        | some link => if link < minimum then next
          else search fuel link next (if accepted && chain ≥ 100 then nextGain else gain)
        | none => next

theorem findMatch_noAttempts (window : List (BitVec 8)) (position first lookahead nice : Nat)
    (previous : Nat → Option Nat) (rawCost : List (BitVec 8) → Nat) :
    findMatch window position first lookahead 0 nice previous rawCost = ⟨3, 0, false⟩ := rfl

theorem findMatch_rejectsUnprofitable :
    let window : List (BitVec 8) := (List.range 96).map fun i =>
      if (32 ≤ i && i < 37) || 72 ≤ i then 42 else 0
    (findMatch window 72 32 16 99 20 (fun _ => none) List.length).found = true ∧
    (findMatch window 72 32 16 100 20 (fun _ => none) List.length).found = false :=
  ⟨rfl, rfl⟩

end GoLean.Compress.Flate
