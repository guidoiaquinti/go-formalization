import GoLean.Compress.Flate.HashWindow
import GoLean.Compress.Flate.MatchLength

namespace GoLean.Compress.Flate

structure MatchAtEndResult where
  length : Nat
  offset : Nat
  index : Nat
  literals : List (BitVec 8) := []
  inserted : List Nat := []
  tokens : Nat
  block : Option Nat := none
  failed : Bool := false

/-- The hash lookup supplies the current table head. Block writing is represented
by its outcome. The result records the insertion and literal emission order.
https://github.com/golang/go/blob/go1.27.0/src/compress/flate/deflate.go#L373-L429 -/
def tryBetterMatchAtEnd (window : List (BitVec 8)) (head : BitVec 32 → Int)
    (hashOffset : Int) (position maxInsert previousLength previousOffset lookahead tokens : Nat)
    (writeFails : Bool) : MatchAtEndResult :=
  let unchanged : MatchAtEndResult :=
    { length := previousLength, offset := previousOffset, index := position, tokens := tokens }
  let previous := position - 1
  if previousLength ≥ 256 || previous + previousLength ≥ maxInsert then unchanged
  else
    let h := (hash4 (window.drop (previous + previousLength))).getD 0
    let candidate := head h - hashOffset - Int.ofNat previousLength
    if Int.ofNat previous - candidate == Int.ofNat previousOffset ||
        candidate ≤ Int.ofNat (position - 32768 + 2) then unchanged
    else
      let base := candidate.toNat
      let right := window.drop (base + 2)
      let left := (window.drop (previous + 2)).take (min lookahead 260 - 2)
      let length := (matchLen left right.length right).getD 0
      if length ≤ previousLength then unchanged
      else
        let s := { unchanged with length := length, offset := previous - base }
        if length ≥ 258 || window[previous + 1]? != window[base + 1]? then
          emit 2 s
        else
          let s := { s with length := length + 1 }
          if s.length ≥ 258 || window[previous]? != window[base]? then emit 1 s
          else { s with length := s.length + 1 }
where
  emit : Nat → MatchAtEndResult → MatchAtEndResult
    | 0, s => s
    | fuel + 1, s =>
      let count := s.tokens + 1
      let full := count == 32768
      let s := { s with
        tokens := if full && !writeFails then 0 else count
        literals := s.literals ++ [window[s.index - 1]?.getD 0]
        block := if full then some s.index else s.block
        failed := full && writeFails }
      if s.failed then s
      else
        let index := s.index + 1
        emit fuel { s with
          index := index
          inserted := if index < maxInsert then s.inserted ++ [index] else s.inserted }

theorem tryBetterMatchAtEnd_keepsLongMatch (window : List (BitVec 8))
    (head : BitVec 32 → Int) (hashOffset : Int)
    (position maxInsert length offset lookahead tokens : Nat) (fail : Bool)
    (h : 256 ≤ length) :
    tryBetterMatchAtEnd window head hashOffset position maxInsert length offset lookahead tokens fail =
      { length := length, offset := offset, index := position, tokens := tokens } := by
  simp [tryBetterMatchAtEnd, h]

end GoLean.Compress.Flate
