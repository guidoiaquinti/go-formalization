import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeBuilders

open GoLean.Reflect.TypeBuilders

private def str (bytes : List Int) : String :=
  String.fromUTF8! (ByteArray.mk (bytes.map (UInt8.ofNat ∘ Int.toNat)).toArray)

private def render : Except Nat Built → String
  | .error e => s!"e{e}"
  | .ok t => s!"{t.name}:{t.size}"

def main : IO Unit := runTuple fun row => do
  let width :: length :: dir :: elemSize :: elemComp :: keySize :: keyComp :: elemLen :: data := row
    | throw (IO.userError "expected reflect type metadata")
  let elem : TypeShape := ⟨str (data.take elemLen.toNat), elemSize.toNat, elemComp = 1⟩
  let key : TypeShape := ⟨str (data.drop elemLen.toNat), keySize.toNat, keyComp = 1⟩
  let bytes := width.toNat / 8
  return String.intercalate "|" [render (arrayOf width.toNat length elem),
    render (chanOf bytes dir elem), render (mapOf bytes key elem),
    render (.ok (pointerTo bytes elem)), render (.ok (ptrTo bytes elem))]
