import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.TripleEncrypt
import GoLean.Crypto.Des.InitFeistelBox

private def schedule (seed : BitVec 64) : List (BitVec 64) :=
  (List.range 16).map (fun i => seed ^^^ (BitVec.ofNat 64 i * 0x9e3779b97f4a7c15))

def main : IO Unit := do
  let table := ((List.finRange 8).flatMap (fun box =>
    (List.finRange 64).map (GoLean.Crypto.Des.initFeistelBox box))).toArray
  let box := fun s i => table[s * 64 + i]!
  runTuple fun row => do
    let (enc, dec) ← match row with
      | [word, a, b, c] => do
        let input ← wordInput 64 word
        let first := schedule (← wordInput 64 a)
        let middle := schedule (← wordInput 64 b)
        let last := schedule (← wordInput 64 c)
        pure (GoLean.Crypto.Des.tripleDESCipherEncrypt box input first middle last 8 9 false,
          GoLean.Crypto.Des.tripleDESCipherDecrypt box input first middle last 8 9 false)
      | [src, dst, overlap] =>
        pure (GoLean.Crypto.Des.tripleDESCipherEncrypt box 0 [] [] [] src.toNat dst.toNat (overlap == 1),
          GoLean.Crypto.Des.tripleDESCipherDecrypt box 0 [] [] [] src.toNat dst.toNat (overlap == 1))
      | _ => throw (IO.userError "expected validation geometry or word and three seeds")
    match enc, dec with
    | .ok a, .ok b => return s!"{a.toNat}|{b.toNat}"
    | .error a, .error b =>
      if a != b then throw (IO.userError "Triple DES validation errors differ")
      return a
    | _, _ => throw (IO.userError "Triple DES validation outcomes differ")
