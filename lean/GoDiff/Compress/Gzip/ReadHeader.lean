import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Gzip.ReadHeader

open GoLean.Compress.Gzip

private def render (result : HeaderRead) (length : Nat) : String :=
  let hdr := result.header
  let showBytes (bytes : List Nat) := String.intercalate "," (bytes.map toString)
  let extra := hdr.extra.elim "-" showBytes
  s!"{result.error}:{length-result.rest.length}:{result.digest.toNat}:{result.inflater}:{hdr.os}:{hdr.time}:{extra}:{showBytes hdr.name}:{showBytes hdr.comment}"

def main : IO Unit := runTuple fun row => do
  let flag :: bytes := row | throw (IO.userError "expected multistream flag and bytes")
  let source := bytes.map Int.toNat
  let size := source.length
  let prior := readerReset source true
  let fresh := match newReader source with
    | .error error => s!"err:{error}"
    | .ok state => render state.parsed size ++ s!":{state.multistream}"
  return s!"{render (readHeader source true) size} / {fresh} / {render prior.parsed size}:{prior.multistream}:{(multistream prior (flag != 0)).multistream}"
