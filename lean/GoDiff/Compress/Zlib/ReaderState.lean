import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Zlib.ReaderState

open GoLean.Compress.Zlib

private def renderState (state : ReaderState) : String :=
  let buffer := String.intercalate " " (state.scratch.map toString)
  s!"{state.consumed} {state.error} {state.inflater} {state.digest} {buffer}"

private def render : Except Nat ReaderState → String
  | .error code => s!"err:{code}"
  | .ok state => renderState state

def main : IO Unit := runTuple fun row => do
  let terminal :: dictLen :: bytes := row
    | throw (IO.userError "expected terminal error, dictionary length, dictionary and source")
  let dict := (bytes.take dictLen.toNat).map (fun b => UInt8.ofNat b.toNat)
  let source := (bytes.drop dictLen.toNat).map Int.toNat
  return s!"{render (newReader source terminal.toNat)} / {render (newReaderDict source dict terminal.toNat)} / {renderState (readerReset true source dict terminal.toNat)}"
