import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.AesCtrWrapper

def main : IO Unit := runTuple fun row => do
  let [stream, dst, src, outcome] := row |
    throw (IO.userError "expected stream, buffers and outcome")
  return GoLean.Crypto.Cipher.aesCtrWrapperXORKeyStream
    (fun s d i => s!"{s} {d} {i} {outcome}") stream dst src
