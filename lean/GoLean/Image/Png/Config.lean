import GoLean.Image.Png.Palette

namespace GoLean.Image.Png

structure PNGMetadata where
  header : IHDRState := {}
  palette : PaletteState := {}
  stage : Nat := 0

private def word (bytes : List Nat) : Nat := bytes.foldl (fun x b => 256 * x + b) 0

private def finishIgnored (tag payload : List Nat) (length : Nat) : String × Nat :=
  if length > 0x7fffffff then ("oversize", 0)
  else if payload.length < length then
    (if payload.length % 4096 == 0 then "EOF" else "short", payload.length)
  else
    let (err, consumed) := verifyChecksum (chunkCRC (tag ++ payload.take length)) (payload.drop length)
    (err, length + consumed)

/-- Go 1.27.0, src/image/png/reader.go:870–944.
The normal IDAT pixel decoder is delegated; configuration mode stops at its header. -/
def parseChunk (nativeWidth : Nat) (state : PNGMetadata) (input : List Nat)
    (configOnly : Bool) : String × Nat × PNGMetadata := Id.run do
  if input.length < 8 then return (if input.isEmpty then "EOF" else "short", input.length, state)
  let length := word (input.take 4)
  let tag := (input.drop 4).take 4
  let payload := input.drop 8
  let stage := state.stage
  let cb := Int.ofNat state.header.cb
  let result := fun (err : String) (used : Nat) (next : PNGMetadata) => (err, 8 + used, next)
  let ignored := fun _ =>
    let (err, used) := finishIgnored tag payload length
    result err used state
  if tag == [73,72,68,82] then
    if stage != 0 then return result "order" 0 state
    let (err, used, header) := parseIHDRInto state.header nativeWidth length payload
    return result err used {state with stage := 1, header}
  if tag == [80,76,84,69] then
    if stage != 1 then return result "order" 0 state
    let (err, used, palette) := parsePLTE cb state.header.depth length payload
    let palette := if palette.palette.isEmpty then state.palette else palette
    return result err used {state with stage := 2, palette}
  if tag == [116,82,78,83] then
    let allowed := if cbPaletted cb then stage == 2
      else if cbTrueColor cb then stage == 1 || stage == 2 else stage == 1
    if !allowed then return result "order" 0 state
    let (err, used, palette) := parseTRNS cb length payload state.palette
    return result err used {state with stage := 3, palette}
  if tag == [73,68,65,84] then
    if stage < 1 || stage > 4 || (stage == 1 && cbPaletted cb) then return result "order" 0 state
    if stage == 4 then return ignored ()
    return result (if configOnly then "ok" else "IDAT") 0 {state with stage := 4}
  if tag == [73,69,78,68] then
    if stage != 4 then return result "order" 0 state
    let (err, used) := parseIEND length (chunkCRC tag) payload
    return result err used {state with stage := 5}
  return ignored ()

private def modelName (cb : Nat) : String :=
  if cb ≤ 4 then "gray"
  else if cb == 5 || cb == 11 then "nrgba"
  else if cb == 6 then "rgba"
  else if cb ≤ 10 then "palette"
  else if cb == 12 then "gray16"
  else if cb == 14 then "rgba64"
  else "nrgba64"

private def configChunks (width : Nat) (metadata : PNGMetadata) (input : List Nat) (offset : Nat) :
    Nat → String × Nat × Option PNGMetadata
  | 0 => ("short", offset, none)
  | fuel + 1 =>
    let (err, consumed, next) := parseChunk width metadata input true
    let endOffset := offset + consumed
    if err != "ok" then (if err == "EOF" then "short" else err, endOffset, none)
    else if next.stage ≥ (if cbPaletted next.header.cb then 3 else 1) then
      (modelName next.header.cb, endOffset, some next)
    else configChunks width next (input.drop consumed) endOffset fuel

/-- Go 1.27.0, src/image/png/reader.go:993–1050. -/
def decodeConfig (width : Nat) (input : List Nat) : String × Nat × Option PNGMetadata :=
  let (err, consumed) := checkHeader input
  if err != "ok" then (if err == "EOF" then "short" else err, consumed, none)
  else configChunks width {} (input.drop consumed) consumed (input.length + 1)

/-- Go 1.27.0, src/image/png/reader.go:1052–1054. -/
def registeredPNG (input : List Nat) : Bool := input.take 8 == pngSignature

theorem parseChunk_empty (width : Nat) (state : PNGMetadata) (configOnly : Bool) :
    parseChunk width state [] configOnly = ("EOF", 0, state) := rfl
theorem decodeConfig_empty (width : Nat) : decodeConfig width [] = ("short", 0, none) := rfl
theorem registeredPNG_signature : registeredPNG pngSignature = true := rfl

end GoLean.Image.Png
