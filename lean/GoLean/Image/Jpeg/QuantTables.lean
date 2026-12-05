import GoLean.Image.Jpeg.RawTransfer

namespace GoLean.Image.Jpeg

structure QuantState where
  bits : HuffmanBits
  scratch : Array Nat
  tables : Array (Array Nat)

inductive QuantError where
  | shortInput | badIndex | badPrecision | badLength

private def quantLoop (s : QuantState) (length : Nat) :
    Nat → Option QuantError × QuantState
  | 0 => (if length == 0 then none else some .badLength, s)
  | fuel + 1 =>
    if length == 0 then (none, s) else
      let left := length - 1
      let (header, input) := readByte s.bits.input
      let s := { s with bits := { s.bits with input } }
      match header with
      | .error _ => (some .shortInput, s)
      | .ok header =>
        let index := header % 16
        let precision := header / 16
        if index > 3 then (some .badIndex, s)
        else if precision > 1 then (some .badPrecision, s)
        else
          let count := 64 * (precision + 1)
          if left < count then (if left == 0 then none else some .badLength, s)
          else
            let (err, payload, bits) := readFull s.bits (s.scratch.extract 0 count)
            let next := { s with bits, scratch := payload ++ s.scratch.extract count s.scratch.size }
            if err.isSome then (some .shortInput, next)
            else
              let table := ((List.range 64).map fun i =>
                if precision == 0 then payload[i]!
                else 256 * payload[2*i]! + payload[2*i+1]!).toArray
              quantLoop { next with tables := s.tables.set! index table } (left - count) fuel

/-- Go 1.27.0 image/jpeg/reader.go:430–473. For finite bytes.Reader input,
a table is committed after its complete payload has been read. -/
def processDQT (s : QuantState) (length : Nat) : Option QuantError × QuantState :=
  quantLoop s length (length / 65 + 1)

theorem processDQT_empty (s : QuantState) : processDQT s 0 = (none, s) := rfl

theorem processDQT_headerOnly :
    (processDQT ⟨⟨⟨#[0],0,0,[]⟩,0,0,0⟩,#[],#[]⟩ 1).1 = none := rfl

end GoLean.Image.Jpeg
