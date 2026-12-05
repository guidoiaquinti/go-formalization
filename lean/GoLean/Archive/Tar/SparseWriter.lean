import GoLean.Archive.Tar.SparseReader

namespace GoLean.Archive.Tar

structure SparseWriterResult where
  position : Nat := 0
  consumed : Nat := 0
  bytes : List Nat := []
  reply : String := "ok"
  seeks : List Nat := []
  deriving DecidableEq

private def extentSize (fragments : List SparseFragment) : Nat :=
  fragments.foldl (fun n f => n + f.length) 0

def sparseFileWriterLogicalRemaining (fileEnd position : Nat) : Nat := fileEnd - position
def sparseFileWriterPhysicalRemaining (denseRemaining : Nat) : Nat := denseRemaining

private def push (s : SparseWriterResult) (n byte budget : Nat) : SparseWriterResult :=
  let written := min n (budget - s.bytes.length)
  { s with
    position := s.position + written
    bytes := s.bytes ++ List.replicate written byte
    reply := if written < n then "sink" else "ok"
  }

/-- Go 1.27.0, archive/tar/writer.go:580–618. Bounded valid file layout
and a logical input matching data fragments, optionally with nonzero holes. -/
def sparseFileWriterWrite (fragments : List SparseFragment) (request budget : Nat)
    (nonzeroHole : Bool) : SparseWriterResult := Id.run do
  let mut result : SparseWriterResult := {}
  for f in fragments do
    let n := min f.length (request - result.position)
    if n == 0 then continue
    if f.byte == 0 then
      if nonzeroHole then return {result with reply := "hole"}
      else result := {result with position := result.position + n}
    else
      result := push result n f.byte budget
      if result.reply != "ok" then return result
  return {result with reply := if request > extentSize fragments then "too-long" else "ok"}

/-- Go 1.27.0, archive/tar/writer.go:620–673. A seekable exact-length
source skips holes and reads one final byte when ending in a hole. Mode 2
falls back after a failed seek probe. Mode 3 fails on its first hole seek. -/
def sparseFileWriterReadFrom (fragments : List SparseFragment) (mode budget : Nat)
    (nonzeroHole : Bool) : SparseWriterResult := Id.run do
  if mode == 0 || mode == 2 then
    let r := sparseFileWriterWrite fragments (extentSize fragments) budget nonzeroHole
    return {r with consumed := extentSize fragments, seeks := if mode == 2 then [0] else []}
  let mut result : SparseWriterResult := {seeks := [0]}
  let physical := fragments.foldl (fun n f => if f.byte == 0 then n else n + f.length) 0
  for f in fragments do
    if f.length == 0 then continue
    if f.byte != 0 then
      result := push {result with consumed := result.consumed + f.length} f.length f.byte budget
    else
      let last := result.bytes.length == physical
      let n := f.length - (if last then 1 else 0)
      let failed := mode == 3
      result := {
        result with
        position := result.position + n + (if last && !failed then 1 else 0)
        consumed := result.consumed + (if failed then 0 else f.length)
        reply := if failed then "seek" else "ok"
        seeks := result.seeks ++ [n]
      }
    if result.reply != "ok" then return result
  return result

theorem sparseFileWriterWrite_empty : sparseFileWriterWrite [] 0 0 false = ({} : SparseWriterResult) := rfl
theorem sparseFileWriterReadFrom_empty : sparseFileWriterReadFrom [] 0 0 false = ({} : SparseWriterResult) := rfl
theorem sparseFileWriterLogicalRemaining_end (n : Nat) :
    sparseFileWriterLogicalRemaining n n = 0 := Nat.sub_self n
theorem sparseFileWriterPhysicalRemaining_exact (n : Nat) :
    sparseFileWriterPhysicalRemaining n = n := rfl

end GoLean.Archive.Tar
