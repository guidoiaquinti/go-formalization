import GoLean.Image.Jpeg.FrameHeader
import GoLean.Image.Jpeg.DecoderMarkers
import GoLean.Image.Jpeg.IsRGB

namespace GoLean.Image.Jpeg

private structure ConfigState where
  frame : FrameHeader
  jfif : Bool := false
  adobeValid : Bool := false
  adobe : Nat := 0

def remaining (s : HuffmanBits) : Nat :=
  s.input.buffer.size - s.input.cursor + s.input.remaining.length

private def nextByte (s : HuffmanBits) : Except Nat Nat × HuffmanBits :=
  let (result,input) := readByte s.input
  (result.mapError (fun _ => 3), { s with input })

private def markerFill (s : HuffmanBits) : Nat → Except Nat Nat × HuffmanBits
  | 0 => (.error 3,s)
  | fuel+1 =>
    let (result,next) := nextByte s
    if (match result with | .ok 255 => true | _ => false) then markerFill next fuel
    else (result,next)

def markerWindow (s : HuffmanBits) (a b : Nat) :
    Nat → Except Nat (Option Nat) × HuffmanBits
  | 0 => (.error 3,s)
  | fuel+1 =>
    if a == 255 then
      if b == 0 then (.ok none,s)
      else if b == 255 then
        let (marker,next) := markerFill s (remaining s+1)
        (marker.map some,next)
      else (.ok (some b),s)
    else
      let (byte,next) := nextByte s
      match byte with
      | .error e => (.error e,next)
      | .ok c => markerWindow next b c fuel

def readPair (s : HuffmanBits) : Option (Nat × Nat) × HuffmanBits :=
  let (err,data,next) := readFull s #[0,0]
  (if err.isSome then none else some (data[0]!,data[1]!),next)

private def scanConfig (s : ConfigState) : Nat → Except Nat ConfigState
  | 0 => .error 3
  | fuel+1 =>
    let (pair,bits) := readPair s.frame.bits
    match pair with
    | none => .error 3
    | some (a,b) =>
      let (marker,bits) := markerWindow bits a b (remaining bits+1)
      match marker with
      | .error e => .error e
      | .ok none => scanConfig { s with frame := { s.frame with bits } } fuel
      | .ok (some marker) =>
        let s := { s with frame := { s.frame with bits } }
        if marker == 217 then .error 14
        else if marker ≥ 208 && marker ≤ 215 then scanConfig s fuel
        else
          let (size,bits) := readPair bits
          match size with
          | none => .error 3
          | some (a,b) =>
            let length := 256*a+b
            let n := length-2
            let s := { s with frame := { s.frame with bits } }
            if length < 2 then .error 11
            else if marker == 218 then .ok s
            else if marker == 192 || marker == 193 || marker == 194 then
              let (err,frame) := processSOF s.frame n
              let s := { s with frame }
              if err != 0 then .error err else if s.jfif then .ok s else scanConfig s fuel
            else if marker == 224 || marker == 238 then
              let ms : DecoderMarkers := ⟨bits,Array.replicate 12 0,0,s.jfif,s.adobeValid,s.adobe⟩
              let (err,next) := if marker == 224 then processApp0Marker ms n else processApp14Marker ms n
              if err.isSome then .error 3
              else scanConfig ⟨{ s.frame with bits := next.bits }, next.jfif, next.adobeValid, next.adobeTransform⟩ fuel
            else if marker == 196 || marker == 219 || marker == 221 || marker == 254 ||
                    (marker ≥ 224 && marker ≤ 239) then
              let (err,bits) := ignore bits n
              if err.isSome then .error 3 else scanConfig { s with frame := { s.frame with bits } } fuel
            else .error (if marker < 192 then 12 else 13)

/-- Config-only path through Go 1.27.0 image/jpeg/reader.go:525–670 and
803–833. Error tags preserve the public distinction between reader and format errors. -/
private def decodeConfigState (bytes : List Nat) : Except Nat ConfigState := do
  let input : ByteInput := ⟨#[],0,0,bytes⟩
  let (first,bits) := readPair ⟨input,0,0,0⟩
  let some (a,b) := first | throw 3
  if a != 255 || b != 216 then throw 10
  scanConfig ⟨⟨bits,Array.replicate 18 0,0,0,0,0,0,Array.replicate 4 {}⟩,false,false,0⟩ (bytes.length+1)

def decodeConfigOnly (bytes : List Nat) : Except Nat Unit :=
  (decodeConfigState bytes).map (fun _ => ())

def decodeConfig (bytes : List Nat) : Except Nat (Nat × Nat × Nat) := do
  let state ← decodeConfigState bytes
  let f := state.frame
  let model ← match f.count with
    | 1 => pure 1
    | 3 =>
      let rgb := isRGB state.jfif state.adobeValid state.adobe.toUInt8
        f.components[0]!.id.toUInt8 f.components[1]!.id.toUInt8 f.components[2]!.id.toUInt8
      pure (if rgb then 3 else 2)
    | 4 => pure 4
    | _ => throw 15
  return (model,f.width,f.height)

theorem decodeConfig_empty : decodeConfig [] = .error 3 := rfl

end GoLean.Image.Jpeg
