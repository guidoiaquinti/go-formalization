import GoLean.Encoding.Base64.Assemble
import GoLean.Encoding.Base64.DecodeQuantum

namespace GoLean.Encoding.Base64

structure Decoding where
  lookup : Nat → Option Nat
  pad : Option Nat
  strictMode : Bool

structure Decoded where
  destination : List Nat
  count : Nat
  failure : Option Nat

private def fast (enc : Decoding) (wide : Bool) (source : List Nat) (offset : Nat) :
    Option (Nat × Nat × List Nat) := do
  let digits := (source.drop offset).take (if wide then 8 else 4)
  let digits ← digits.mapM fun b => (enc.lookup b).map (BitVec.ofNat 8)
  match digits with
  | [a,b,c,d,e,f,g,h] =>
    let (word, ok) := assemble64 a b c d e f g h
    if ok then some (8, 6, (List.range 8).map fun i => (word.toNat >>> (8*(7-i))) % 256)
    else none
  | [a,b,c,d] =>
    let (word, ok) := assemble32 a b c d
    if ok then some (4, 3, (List.range 4).map fun i => (word.toNat >>> (8*(3-i))) % 256)
    else none
  | _ => none

private def runDecode (enc : Decoding) (wide : Bool) (source : List Nat) :
    Nat → Nat → Nat → List Nat → Decoded
  | 0, _, count, destination => ⟨destination, count, none⟩
  | fuel+1, offset, count, destination =>
    if offset ≥ source.length then ⟨destination, count, none⟩
    else
      let block :=
        if wide && source.length-offset ≥ 8 && destination.length-count ≥ 8 then
          fast enc true source offset
        else if source.length-offset ≥ 4 && destination.length-count ≥ 4 then
          fast enc false source offset
        else none
      match block with
      | some (consumed, produced, bytes) =>
        let dst := destination.take count ++ bytes ++ destination.drop (count+bytes.length)
        runDecode enc wide source fuel (offset+consumed) (count+produced) dst
      | none =>
        let quantum := decodeQuantum enc.lookup enc.pad enc.strictMode source offset
        let dst := quantum.written.foldl (fun buffer (index, byte) =>
          buffer.set (count+index) byte) destination
        let count := count + quantum.count
        match quantum.failure with
        | some error => ⟨dst, count, some error⟩
        | none => runDecode enc wide source fuel quantum.next count dst

/-- Go 1.27.0 encoding/base64/base64.go:513–579. The destination has
enough space for the actual stores, including the fast path's zero bytes. -/
def decode (enc : Decoding) (wide : Bool) (destination source : List Nat) : Decoded :=
  runDecode enc wide source source.length 0 0 destination

private def internalLength (enc : Decoding) (length : Nat) : Nat :=
  length / 4 * 3 + if enc.pad.isNone then length % 4 * 6 / 8 else 0

def decodeString (enc : Decoding) (wide : Bool) (source : List Nat) : List Nat × Option Nat :=
  let result := decode enc wide (List.replicate (internalLength enc source.length) 0) source
  (result.destination.take result.count, result.failure)

def appendDecode (enc : Decoding) (wide : Bool) (initial source : List Nat) :
    List Nat × Option Nat :=
  let n := (source.reverse.dropWhile fun b => enc.pad == some b).length
  let result := decode enc wide (List.replicate (n / 4 * 3 + n % 4 * 6 / 8) 0) source
  (initial ++ result.destination.take result.count, result.failure)

theorem decode_empty (enc : Decoding) (wide : Bool) (destination : List Nat) :
    decode enc wide destination [] = ⟨destination, 0, none⟩ := rfl

theorem decodeString_empty (enc : Decoding) (wide : Bool) :
    decodeString enc wide [] = ([], none) := rfl

theorem appendDecode_prefix (enc : Decoding) (wide : Bool) (initial source : List Nat) :
    (appendDecode enc wide initial source).1.take initial.length = initial := by
  simp [appendDecode]

end GoLean.Encoding.Base64
