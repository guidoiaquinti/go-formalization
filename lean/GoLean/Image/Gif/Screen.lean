import GoLean.Image.Gif.BlockReader

namespace GoLean.Image.Gif

structure Screen where
  version : List Nat := []
  width : Nat := 0
  height : Nat := 0
  background : Nat := 0
  colors : List Nat := []

/-- Go 1.27.0, src/image/gif/reader.go:295–307.
The RGB output is flattened, with an implicit opaque alpha for each color. -/
def readColorTable (fields : Nat) (input : List Nat) : List Nat × String × List Nat :=
  let (bytes, err, next) := readFull input (3 * 2 ^ (1 + (fields &&& 7)))
  if err != "ok" then ([], "palette", next) else (bytes, "ok", next)

/-- Go 1.27.0, src/image/gif/reader.go:273–293. -/
def readHeaderAndScreenDescriptor (input : List Nat) : Screen × String × List Nat :=
  let (header, err, next) := readFull input 13
  if err != "ok" then ({}, "header", next)
  else
    let version := header.take 6
    let screen : Screen := {version}
    if version != [71, 73, 70, 56, 55, 97] && version != [71, 73, 70, 56, 57, 97] then
      (screen, "version", next)
    else
      let screen := { screen with
        width := header[6]! + 256 * header[7]!
        height := header[8]! + 256 * header[9]! }
      let fields := header[10]!
      if fields &&& 128 == 0 then (screen, "ok", next)
      else
        let (colors, err, remaining) := readColorTable fields next
        ({screen with background := header[11]!, colors}, err, remaining)

/-- Go 1.27.0, src/image/gif/reader.go:645–655.
Config-only decoding stops after the screen descriptor and global table. -/
def decodeConfig (input : List Nat) : Screen × String :=
  let (screen, err, _) := readHeaderAndScreenDescriptor input
  (if err == "ok" then screen else {}, err)

/-- Registration pattern from Go 1.27.0, src/image/gif/reader.go:657–659. -/
def registeredGIF (input : List Nat) : Bool :=
  input.take 4 == [71,73,70,56] && input[5]? == some 97

theorem readColorTable_empty (fields : Nat)
    (short : 0 < 3 * 2 ^ (1 + (fields &&& 7))) :
    readColorTable fields [] = ([], "palette", []) := by simp [readColorTable, readFull, short]

theorem readHeaderAndScreenDescriptor_empty :
    readHeaderAndScreenDescriptor [] = ({}, "header", []) := rfl
theorem decodeConfig_empty : (decodeConfig []).2 = "header" := rfl
theorem registeredGIF_wildcard (version : Nat) :
    registeredGIF [71,73,70,56,version,97] = true := rfl

end GoLean.Image.Gif
