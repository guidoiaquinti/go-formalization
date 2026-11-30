import GoLean.Cmd.Compile.Internal.BitVecOps

namespace GoLean.Cmd.Compile.Internal

def vecCopy (dst src : CompileWords) : CompileWords :=
  src.take dst.length ++ dst.drop src.length

def vecOr (a b : CompileWords) : CompileWords := List.zipWith (· ||| ·) a b
def vecAnd (a b : CompileWords) : CompileWords := List.zipWith (· &&& ·) a b
def vecAndNot (a b : CompileWords) : CompileWords := List.zipWith (fun x y => x &&& ~~~y) a b

def vecNot (words : CompileWords) (size : Nat) : CompileWords :=
  let rest := size % 32
  let inverted := words.map (~~~ ·)
  if rest == 0 then inverted
  else inverted.modify (size / 32) (· &&& BitVec.ofNat 32 (2^rest - 1))

private def nextWord (base skip : Nat) : CompileWords → Option Nat
  | [] => none
  | word :: rest =>
    let shifted := word >>> skip
    if shifted == 0 then nextWord (base + 32) 0 rest
    else ((List.range 32).find? (shifted.toNat.testBit ·)).map (base + skip + ·)

def vecNext (words : CompileWords) (size start : Nat) : Option Nat :=
  if start ≥ size then none
  else nextWord (32 * (start / 32)) (start % 32) (words.drop (start / 32))

theorem vecCopy_short : vecCopy [7, 8] [3] = [3, 8] := rfl
theorem vecOr_disjoint : vecOr [1, 0] [0, 2] = [1, 2] := rfl
theorem vecAnd_overlap : vecAnd [3, 1] [5, 2] = [1, 0] := rfl
theorem vecAndNot_overlap : vecAndNot [3, 1] [5, 2] = [2, 1] := rfl
theorem vecNot_tails : vecNot [0, 0] 33 = [0xffffffff, 1] := by decide
theorem vecNext_skip : vecNext [0, 0, 1] 65 31 = some 64 := by decide

end GoLean.Cmd.Compile.Internal
