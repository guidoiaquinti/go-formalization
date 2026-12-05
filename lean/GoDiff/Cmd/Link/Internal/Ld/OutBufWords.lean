import GoDiff.Math.Bits.Tuple
import GoLean.Cmd.Link.Internal.Ld.OutBufWords

open GoLean.Cmd.Link.Internal.Ld.OutBufWords

private def trace (out : Buffer) : List Int → List Int × Buffer
  | seek :: op :: value :: rest =>
    let out := seekSet out seek
    let out := match op with
      | 0 => write8 out value.toNat
      | 1 => (writeByte out value.toNat).1
      | 2 => write16 out value.toNat
      | 3 => write32 out value.toNat
      | 4 => write32b out value.toNat
      | 5 => write64 out value.toNat
      | 6 => write64b out value.toNat
      | _ => out
    let (offsets, finish) := trace out rest
    (offset out :: offsets, finish)
  | _ => ([], out)

private def list (values : List α) [ToString α] : String :=
  "[" ++ String.intercalate "," (values.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let little :: rest := row | throw (IO.userError "expected output buffer trace")
  let initial := newOutBuf (little = 1)
  let (offsets, finish) := trace initial rest
  return s!"{offset initial}|{list offsets}|{list finish.bytes}"
