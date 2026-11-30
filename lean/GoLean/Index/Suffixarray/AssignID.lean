import GoLean.Index.Suffixarray.LmsLengthUnmap

namespace GoLean.Index.Suffixarray

private def assign (text : List Nat) (len : Nat) (order : List Nat)
    (sa : Array (BitVec width)) : Nat × Array (BitVec width) :=
  let (id, _, _, state) := order.foldl (fun
      (id, lastLength, lastPos, state) pos =>
    let currentLength := state[pos / 2]!
    let n := currentLength.toNat
    let equalLength := currentLength == lastLength
    let equalText := n ≥ len || (text.drop pos).take n == (text.drop lastPos).take n
    if equalLength && equalText then (id,lastLength,lastPos,state.set! (pos / 2) (BitVec.ofNat width id))
    else (id+1,currentLength,pos,state.set! (pos / 2) (BitVec.ofNat width (id+1))))
    (0, (-1 : BitVec width), 0, sa)
  (id,state)

def assignIDByte32 (text : List Nat) (order : List Nat) (sa : Array (BitVec 32)) :=
  assign text text.length order sa

def assignIDByte64 (text : List Nat) (order : List Nat) (sa : Array (BitVec 64)) :=
  assign text text.length order sa

def assignID32 (text : List Nat) (order : List Nat) (sa : Array (BitVec 32)) :=
  assign text text.length order sa

def assignID64 (text : List Nat) (order : List Nat) (sa : Array (BitVec 64)) :=
  assign text text.length order sa

theorem assignIDByte32_empty (text : List Nat) (sa : Array (BitVec 32)) :
    assignIDByte32 text [] sa = (0,sa) := rfl

theorem assignIDByte64_empty (text : List Nat) (sa : Array (BitVec 64)) :
    assignIDByte64 text [] sa = (0,sa) := rfl

theorem assignID32_empty (text : List Nat) (sa : Array (BitVec 32)) :
    assignID32 text [] sa = (0,sa) := rfl

theorem assignID64_empty (text : List Nat) (sa : Array (BitVec 64)) :
    assignID64 text [] sa = (0,sa) := rfl

end GoLean.Index.Suffixarray
