namespace GoLean.Index.Suffixarray

private def lmsStarts (text : List Nat) : List Nat :=
  let (_, _, starts) := text.zipIdx.reverse.foldl (fun (next, isS, starts) (value, index) =>
    if value < next then (value, true, starts)
    else if value > next && isS then (value, false, (index + 1) :: starts)
    else (value, isS, starts)) (0, false, [])
  starts

private def packed (wordSize : Nat) (text : List Nat) : BitVec wordSize :=
  let raw : BitVec wordSize := text.reverse.foldl
    (fun acc c => (acc <<< 8) ||| BitVec.ofNat wordSize ((c + 1) % 256)) (0 : BitVec wordSize)
  ~~~raw

private def storeLengths (text : List Nat) (byteText : Bool) :
    List Nat → Array (BitVec width) → Array (BitVec width)
  | [], sa => sa
  | [j], sa => sa.set! (j / 2) 0
  | j :: k :: tail, sa =>
    let count := k + 1 - j
    let plain := BitVec.ofNat width count
    let value := if byteText && count ≤ width / 8 then
        let encoded := packed width ((text.drop j).take count)
        if encoded.toNat ≥ text.length then encoded else plain
      else plain
    storeLengths text byteText (k :: tail) (sa.set! (j / 2) value)

def lengthByte32 (text : List Nat) (sa : Array (BitVec 32)) := storeLengths text true (lmsStarts text) sa
def lengthByte64 (text : List Nat) (sa : Array (BitVec 64)) := storeLengths text true (lmsStarts text) sa
def length32 (text : List Nat) (sa : Array (BitVec 32)) := storeLengths text false (lmsStarts text) sa
def length64 (text : List Nat) (sa : Array (BitVec 64)) := storeLengths text false (lmsStarts text) sa

private def unmapSlots (text : List Nat) (sa : Array (BitVec width)) (size num : Nat) : Array (BitVec width) :=
  let positions := (lmsStarts text).map (BitVec.ofNat width) |>.toArray
  let start := size - num
  let mapped := (List.range num).foldl (fun working j => working.set! (start + j) positions[j]!) sa
  (List.range num).foldl (fun working j => working.set! j mapped[start + mapped[j]!.toNat]!) mapped

def unmapByte32 (text : List Nat) (sa : Array (BitVec 32)) (size num : Nat) := unmapSlots text sa size num
def unmapByte64 (text : List Nat) (sa : Array (BitVec 64)) (size num : Nat) := unmapSlots text sa size num
def unmap32 (text : List Nat) (sa : Array (BitVec 32)) (size num : Nat) := unmapSlots text sa size num
def unmap64 (text : List Nat) (sa : Array (BitVec 64)) (size num : Nat) := unmapSlots text sa size num

theorem lengthByte32_terminal : lengthByte32 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl
theorem lengthByte64_terminal : lengthByte64 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl
theorem length32_terminal : length32 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl
theorem length64_terminal : length64 [2, 1, 3] #[9, 9, 9] = #[0, 9, 9] := rfl

theorem unmapByte32_single : unmapByte32 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl
theorem unmapByte64_single : unmapByte64 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl
theorem unmap32_single : unmap32 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl
theorem unmap64_single : unmap64 [2, 1, 3] #[0, 9, 9, 10] 3 1 = #[1, 9, 1, 10] := rfl

end GoLean.Index.Suffixarray
