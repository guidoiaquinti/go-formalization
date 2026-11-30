import GoLean.Cmd.Compile.Internal.BitVecOps

namespace GoLean.Cmd.Compile.Internal

structure CompilerVector where
  bits : Nat
  words : CompileWords
  capacity : Nat
  deriving DecidableEq

structure CompilerBulk where
  words : CompileWords
  bits : Nat
  wordsPerVector : Nat
  deriving DecidableEq

private def wordsFor (n : Nat) : Nat := (n + 31) / 32

def newCompilerVector (n : Nat) : CompilerVector :=
  let count := wordsFor n
  ⟨n, List.replicate count 0, count⟩

def newCompilerBulk (n count : Nat) : CompilerBulk :=
  let words := wordsFor n
  ⟨List.replicate (words * count) 0, n, words⟩

def compilerBulkNext (b : CompilerBulk) : Option (CompilerVector × CompilerBulk) :=
  if b.wordsPerVector ≤ b.words.length then
    let vector := ⟨b.bits, b.words.take b.wordsPerVector, b.words.length⟩
    some (vector, {b with words := b.words.drop b.wordsPerVector})
  else none

theorem newCompilerVector_boundaries :
    newCompilerVector 0 = ⟨0, [], 0⟩ ∧
    newCompilerVector 33 = ⟨33, [0,0], 2⟩ := ⟨rfl,rfl⟩

theorem newCompilerBulk_zeroed :
    newCompilerBulk 33 2 = ⟨[0,0,0,0], 33, 2⟩ := rfl

theorem compilerBulkNext_step :
    compilerBulkNext ⟨[1,2,3,4],33,2⟩ =
      some (⟨33,[1,2],4⟩,⟨[3,4],33,2⟩) := rfl

end GoLean.Cmd.Compile.Internal
