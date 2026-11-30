namespace GoLean.Go.Types.WriterBytes

abbrev Bytes := List UInt8

structure Writer where
  buffer : Option Nat
  seen : List Nat := []
  qualifier : Option Nat := none
  context : Option Nat := none
  typeParams : Option Nat := none
  paramNames : Bool := false
  tpSubscripts : Bool := false
  pkgInfo : Bool := false

def newTypeWriter (buffer qualifier : Option Nat) : Writer :=
  { buffer, qualifier, paramNames := true }

def newTypeHasher (buffer context : Option Nat) : Option Writer :=
  context.map fun ctxt => { buffer, context := some ctxt }

inductive WriteResult where
  | written (bytes : Bytes)
  | missingBuffer
  | hashPanic (message : Bytes)

def writerByte (buffer : Option Bytes) (hash : Bool) (byte : UInt8) : WriteResult :=
  match buffer with
  | none => .missingBuffer
  | some bytes =>
    let suffix := if hash then [if byte == 32 then 35 else byte]
      else if byte == 44 || byte == 59 then [byte, 32] else [byte]
    .written (bytes ++ suffix)

def writerString (buffer : Option Bytes) (text : Bytes) : WriteResult :=
  match buffer with
  | none => .missingBuffer
  | some bytes => .written (bytes ++ text)

def writerError (buffer : Option Bytes) (hash : Bool) (message : Bytes) : WriteResult :=
  if hash then .hashPanic message else writerString buffer ([60] ++ message ++ [62])

def ndigits (x : Int) : Nat :=
  if x < 10 then 1 else if x < 100 then 2 else 3

theorem newTypeWriter_fields (b q : Option Nat) :
    newTypeWriter b q = ⟨b, [], q, none, none, true, false, false⟩ := rfl

theorem newTypeHasher_missing (b : Option Nat) : newTypeHasher b none = none := rfl

theorem writerByte_hashSpace (bytes : Bytes) :
    writerByte (some bytes) true 32 = .written (bytes ++ [35]) := rfl

theorem writerString_raw (bytes text : Bytes) :
    writerString (some bytes) text = .written (bytes ++ text) := rfl

theorem writerError_hash (buffer : Option Bytes) (message : Bytes) :
    writerError buffer true message = .hashPanic message := rfl

theorem ndigits_between (x : Int) (lo : 10 ≤ x) (hi : x < 100) : ndigits x = 2 := by
  simp [ndigits, Int.not_lt.mpr lo, hi]

end GoLean.Go.Types.WriterBytes
