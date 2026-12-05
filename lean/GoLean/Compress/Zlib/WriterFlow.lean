import GoLean.Compress.Zlib.Header

namespace GoLean.Compress.Zlib

structure Flow where
  header : Bool
  failed : Bool
  digest : UInt32
  scratch : List Nat

private def prepare (state : Flow) (headerError : Bool) : Flow :=
  if state.header then state
  else ⟨true,headerError,state.digest,[120,headerFlag 0 false] ++ state.scratch.drop 2⟩

/-- Go 1.27.0 compress/zlib/writer.go:156–173. The compressor
callback supplies the count and error returned by the DEFLATE layer. -/
def writerWrite (state : Flow) (headerError : Bool) (data : List UInt8)
    (backend : List UInt8 → Nat × Bool) : Flow × Nat :=
  let state := prepare state headerError
  if state.failed || data.isEmpty then (state,0)
  else
    let (count,failed) := backend data
    let checksum := if failed then state.digest else GoLean.Hash.Adler32.updateWord state.digest data
    ({state with failed := failed, digest := checksum},count)

def writerFlush (state : Flow) (headerError : Bool) (backend : Unit → Bool) : Flow :=
  let state := prepare state headerError
  if state.failed then state else {state with failed := backend ()}

def writerClose (state : Flow) (headerError : Bool) (backend : Unit → Bool)
    (sink : List Nat → Bool) : Flow :=
  let state := prepare state headerError
  if state.failed then state
  else if backend () then {state with failed := true}
  else
    let trailer := (List.range 4).map fun i => (state.digest.toNat >>> (8*(3-i))) % 256
    {state with scratch := trailer, failed := sink trailer}

theorem writerWrite_sticky (state : Flow) (headerError : Bool) (data : List UInt8)
    (backend : List UInt8 → Nat × Bool) (header : state.header = true) (failed : state.failed = true) :
    writerWrite state headerError data backend = (state,0) := by
  simp [writerWrite, prepare, header, failed]

theorem writerFlush_sticky (state : Flow) (headerError : Bool) (backend : Unit → Bool)
    (header : state.header = true) (failed : state.failed = true) :
    writerFlush state headerError backend = state := by
  simp [writerFlush, prepare, header, failed]

theorem writerClose_backend_failure (state : Flow) (headerError : Bool)
    (sink : List Nat → Bool) (header : state.header = true) (healthy : state.failed = false) :
    writerClose state headerError (fun _ => true) sink = {state with failed := true} := by
  simp [writerClose, prepare, header, healthy]

end GoLean.Compress.Zlib
