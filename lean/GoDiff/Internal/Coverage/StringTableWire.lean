import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.StringTableWire

open GoLean.Internal.Coverage
open GoLean.Internal.Coverage.StringTable

private def render (bytes : List Nat) := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let failAt :: short :: index :: leftLength :: rightLength :: cut :: bytes := row
    | throw (IO.userError "expected callback controls, index, lengths and bytes")
  let bytes := bytes.map Int.toNat
  let left := bytes.take leftLength.toNat
  let right := (bytes.drop leftLength.toNat).take rightLength.toNat
  let strs := [left,right]
  let w : Writer := ⟨strs,[],true,false,[]⟩
  let result := write w (fun i data =>
    if Int.ofNat i == failAt then
      if short != 0 then (if data.isEmpty then 1 else data.length-1,false) else (0,true)
    else (data.length,false))
  let wire := Uleb128.appendUleb128 [] 2 ++
    Uleb128.appendUleb128 [] left.length ++ left ++ Uleb128.appendUleb128 [] right.length ++ right
  let reader := newReader (SliceReader.newReader (wire.take cut.toNat) false)
  let (readBack,failed) := read reader
  let got := (get readBack index.toNat).elim "panic" (fun x => "ok:" ++ render x)
  let writes := String.intercalate " " (result.calls.map (fun x => "b:" ++ render x))
  let table := String.intercalate " " (readBack.strings.map (fun x => "s:" ++ render x))
  return s!"{result.error}:{render result.scratch} {writes} / {entries reader} {failed} {readBack.source.position.toInt} {entries readBack} {got} / {table} ;"
