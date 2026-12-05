import GoLean.Image.Gif.BlockReader

namespace GoLean.Image.Gif

structure ExtensionState where
  input : List Nat
  loopCount : Int := -1
  disposal : Nat := 7
  delay : Nat := 9
  transparent : Nat := 12
  hasTransparent : Bool := true

/-- Go 1.27.0, src/image/gif/reader.go:525–535. -/
def decoderReadBlock (input : List Nat) : List Nat × String × List Nat :=
  let (size, err, next) := readByte input
  if err != "ok" || size == 0 then ([], err, next)
  else
    let (payload, err, next) := readFull next size
    (if err == "ok" then payload else [], err, next)

/-- Go 1.27.0, src/image/gif/reader.go:363–381. -/
def readGraphicControl (state : ExtensionState) : String × ExtensionState :=
  let (fields, err, next) := readFull state.input 6
  let state := {state with input := next}
  if err != "ok" then ("control-short", state)
  else if fields[0]! != 4 then ("size", state)
  else
    let flags := fields[1]!
    let transparent := flags.testBit 0
    let state := { state with
      disposal := (flags &&& 28) >>> 2
      delay := fields[2]! + 256 * fields[3]!
      transparent := if transparent then fields[4]! else state.transparent
      hasTransparent := transparent || state.hasTransparent }
    (if fields[5]! == 0 then "ok" else "terminator", state)

private def skipBlocks (state : ExtensionState) : Nat → String × ExtensionState
  | 0 => ("short", state)
  | fuel + 1 =>
    let (data, err, next) := decoderReadBlock state.input
    let state := {state with input := next}
    if err != "ok" || data.isEmpty then (err, state)
    else skipBlocks state fuel

/-- Go 1.27.0, src/image/gif/reader.go:309–361. -/
def readExtension (state : ExtensionState) : String × ExtensionState :=
  let (label, err, next) := readByte state.input
  let state := {state with input := next}
  if err != "ok" then (err, state)
  else if label == 249 then readGraphicControl state
  else if label != 1 && label != 254 && label != 255 then ("unknown", state)
  else
    let (size, err, input) :=
      if label == 255 then readByte state.input
      else (if label == 1 then 13 else 0, "ok", state.input)
    let state := {state with input}
    if err != "ok" then (err, state)
    else
      let (name, err, input) := readFull input size
      let state := {state with input}
      if err != "ok" then (err, state)
      else if label == 255 && name == "NETSCAPE2.0".toUTF8.data.toList.map UInt8.toNat then
        let (data, err, input) := decoderReadBlock input
        let state := {state with input}
        if err != "ok" || data.isEmpty then (err, state)
        else
          let state := if data.length == 3 && data[0]! == 1 then
            {state with loopCount := Int.ofNat (data[1]! + 256 * data[2]!)}
          else state
          skipBlocks state (input.length + 1)
      else skipBlocks state (input.length + 1)

theorem decoderReadBlock_terminator (tail : List Nat) :
    decoderReadBlock (0 :: tail) = ([], "ok", tail) := rfl
theorem readGraphicControl_empty : (readGraphicControl {input := []}).1 = "control-short" := rfl
theorem readExtension_empty : (readExtension {input := []}).1 = "short" := rfl

end GoLean.Image.Gif
