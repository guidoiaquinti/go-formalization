import GoLean.Internal.Coverage.StringTableWire

namespace GoLean.Internal.Coverage.EncodeMeta

structure FileWriter where
  filename : String
  table : StringTable.Writer
  scratch : List Nat

def newFileWriter (filename : String) : FileWriter :=
  ⟨filename, ⟨[[]], [([], 0)], true, false, List.replicate 64 0⟩, List.replicate 64 0⟩

private def word (width value : Nat) : List Nat :=
  (List.range width).map (fun i => (value >>> (8*i)) % 256)

private def offsets : Nat → List Nat → List Nat
  | _, [] => []
  | start, size :: rest => start :: offsets (start+size) rest

def fileBytes (state : FileWriter) (hash : List Nat) (blobs : List (List Nat)) (mode gran : Nat) :
    List Nat :=
  let table := (StringTable.write state.table (fun _ bytes => (bytes.length, false))).calls.flatten
  let tableOffset := 56 + 16 * blobs.length
  let start := tableOffset + table.length
  let sizes := blobs.map List.length
  let total := start + sizes.foldl (· + ·) 0
  [0,99,118,109] ++ word 4 1 ++ word 8 total ++ word 8 blobs.length ++ hash ++
    word 4 tableOffset ++ word 4 table.length ++ [mode,gran] ++ List.replicate 6 0 ++
    (offsets start sizes).flatMap (word 8) ++ sizes.flatMap (word 8) ++ table ++ blobs.flatten

inductive Sink where
  | accepts
  | fails (accepted : Nat) (message : String)
  | short (accepted : Nat)

def writeFile (state : FileWriter) (hash : List Nat) (blobs : List (List Nat)) (mode gran : Nat)
    (sink : Sink) : List Nat × Option String :=
  let data := fileBytes state hash blobs mode gran
  match sink with
  | .accepts => (data, none)
  | .fails n message => (data.take n, some s!"error writing {state.filename}: {message}")
  | .short n =>
    if n < data.length then (data.take n, some s!"error writing {state.filename}: short write")
    else (data, none)

theorem newFileWriter_table (filename : String) :
    (newFileWriter filename).table.entries = [[]] := rfl

theorem writeFile_accepts (state : FileWriter) (hash : List Nat) (blobs : List (List Nat))
    (mode gran : Nat) :
    writeFile state hash blobs mode gran .accepts = (fileBytes state hash blobs mode gran, none) := rfl

end GoLean.Internal.Coverage.EncodeMeta
