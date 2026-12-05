import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SignatureString

open GoLean.Go.Types.SignatureString

private def str : List Int → IO (String × List Int)
  | n :: raw => do
    if n < 0 || raw.length < n.toNat then throw (IO.userError "bad text length")
    let bytes := ByteArray.mk ((raw.take n.toNat).map (fun b => UInt8.ofNat b.toNat)).toArray
    let some text := String.fromUTF8? bytes | throw (IO.userError "invalid UTF-8")
    return (text, raw.drop n.toNat)
  | [] => throw (IO.userError "expected text")

private def list (item : List Int → IO (α × List Int)) : Nat → List Int → IO (List α × List Int)
  | 0, raw => pure ([], raw)
  | n+1, raw => do
    let (a, raw) ← item raw
    let (rest, raw) ← list item n raw
    return (a :: rest, raw)

private def counted (item : List Int → IO (α × List Int)) : List Int → IO (List α × List Int)
  | n :: raw => list item n.toNat raw
  | [] => throw (IO.userError "expected count")

private def pair (raw : List Int) : IO (Field × List Int) := do
  let (name, raw) ← str raw
  let (ty, raw) ← str raw
  return ((name, ty), raw)

private def group (raw : List Int) : IO ((List String × String) × List Int) := do
  let (names, raw) ← counted str raw
  let (bound, raw) ← str raw
  return ((names, bound), raw)

def main : IO Unit := runTuple fun row => do
  let (groups, raw) ← counted group row
  let (params, raw) ← counted pair raw
  let (results, raw) ← counted pair raw
  let tail ← match raw with
    | [0] => pure none
    | mode :: raw => do
      let (f, rest) ← pair raw
      if !rest.isEmpty then throw (IO.userError "unexpected tail")
      pure (some (f, mode == 1))
    | [] => throw (IO.userError "expected tail")
  return String.intercalate "," ((render groups params tail results).toUTF8.data.toList.map (toString ∘ UInt8.toNat))
