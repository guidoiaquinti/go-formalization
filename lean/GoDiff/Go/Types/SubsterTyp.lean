import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SubsterTyp

open GoLean.Go.Types.SubsterTyp

private def parseType : Nat → List Int → IO (Ty × List Int)
  | 0, _ => throw (IO.userError "exhausted type tree")
  | _ + 1, 0 :: rest => pure (.absent, rest)
  | _ + 1, 1 :: value :: rest => pure (.basic value.toNat, rest)
  | _ + 1, 2 :: value :: rest => pure (.param value.toNat, rest)
  | fuel + 1, 3 :: length :: rest => do
    let (elem, tail) ← parseType fuel rest
    return (.array length elem, tail)
  | fuel + 1, 4 :: rest => do
    let (elem, tail) ← parseType fuel rest
    return (.slice elem, tail)
  | fuel + 1, 5 :: rest => do
    let (base, tail) ← parseType fuel rest
    return (.pointer base, tail)
  | fuel + 1, 6 :: rest => do
    let (key, tail) ← parseType fuel rest
    let (elem, final) ← parseType fuel tail
    return (.map key elem, final)
  | fuel + 1, 7 :: dir :: rest => do
    let (elem, tail) ← parseType fuel rest
    return (.channel dir.toNat elem, tail)
  | _, _ => throw (IO.userError "incomplete type tree")

private def mappings : Nat → List Int → IO (List (Nat × Ty) × List Int)
  | 0, raw => pure ([], raw)
  | count + 1, key :: raw => do
    let (value, rest) ← parseType raw.length raw
    let (tail, final) ← mappings count rest
    return ((key.toNat, value) :: tail, final)
  | _, _ => throw (IO.userError "invalid mapping")

private def render : Ty → List Int
  | .absent => [0]
  | .basic identity => [1, Int.ofNat identity]
  | .param identity => [2, Int.ofNat identity]
  | .array length elem => [3, length] ++ render elem
  | .slice elem => 4 :: render elem
  | .pointer base => 5 :: render base
  | .map key elem => 6 :: (render key ++ render elem)
  | .channel dir elem => [7, Int.ofNat dir] ++ render elem

def main : IO Unit := runTuple fun row => do
  let count :: rest := row | throw (IO.userError "missing mapping size")
  let (bindings, bytes) ← mappings count.toNat rest
  let (tree, tail) ← parseType bytes.length bytes
  if !tail.isEmpty then throw (IO.userError "extra type data")
  let mapping : Mapping := fun key => (bindings.find? fun pair => pair.1 == key).map Prod.snd
  return match substType mapping tree with
  | .error () => "nil typ"
  | .ok (changed, result) => s!"{changed}:" ++ String.intercalate "," ((render result).map toString)
