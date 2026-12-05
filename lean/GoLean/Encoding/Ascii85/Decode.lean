namespace GoLean.Encoding.Ascii85

structure Decoded where
  destination : List Nat
  written : Nat
  consumed : Nat
  failure : Option Nat

private def wordBytes (value : BitVec 32) (length : Nat) : List Nat :=
  (List.range length).map fun i => (value.toNat >>> (8*(3-i))) % 256

private def store (destination : List Nat) (offset : Nat) (bytes : List Nat) : List Nat :=
  destination.take offset ++ bytes ++ destination.drop (offset+bytes.length)

private def finish (flush : Bool) (state : Decoded) (offset count : Nat)
    (value : BitVec 32) : Decoded :=
  if !flush then state
  else if count == 0 then {state with consumed := offset}
  else if count == 1 then ⟨state.destination,0,0,some offset⟩
  else
    let padded := (List.range (5-count)).foldl (fun word _ => word * 85 + 84) value
    let dst := store state.destination state.written (wordBytes padded (count-1))
    ⟨dst,state.written+count-1,offset,none⟩

private def scan (flush : Bool) (state : Decoded) (offset count : Nat) (value : BitVec 32) :
    List Nat → Decoded
  | [] => finish flush state offset count value
  | byte :: rest =>
    if state.destination.length-state.written < 4 then state
    else if byte ≤ 32 then scan flush state (offset+1) count value rest
    else if byte == 122 && count == 0 then
      let dst := store state.destination state.written [0,0,0,0]
      scan flush ⟨dst,state.written+4,offset+1,none⟩ (offset+1) 0 0 rest
    else if 33 ≤ byte && byte ≤ 117 then
      let word := value * 85 + BitVec.ofNat 32 (byte-33)
      if count == 4 then
        let dst := store state.destination state.written (wordBytes word 4)
        scan flush ⟨dst,state.written+4,offset+1,none⟩ (offset+1) 0 0 rest
      else scan flush state (offset+1) (count+1) word rest
    else ⟨state.destination,0,0,some offset⟩

/-- Go 1.27.0 encoding/ascii85/ascii85.go:186–235. Stores are
retained even when the corruption path resets both returned counts. -/
def decode (destination source : List Nat) (flush : Bool) : Decoded :=
  scan flush ⟨destination,0,0,none⟩ 0 0 0 source

theorem decode_empty (destination : List Nat) (flush : Bool) :
    decode destination [] flush = ⟨destination,0,0,none⟩ := by
  cases flush <;> rfl

theorem decode_invalid_after_z :
    decode [165,165,165,165,165,165,165,165] [122,126] true =
      ⟨[0,0,0,0,165,165,165,165],0,0,some 1⟩ := rfl

end GoLean.Encoding.Ascii85
