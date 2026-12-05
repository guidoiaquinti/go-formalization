import GoLean.Regexp.FindIteration

namespace GoLean.Regexp.FindAll

open Match (Compiled)
open FindIteration (collectMatches matches_zero)

/-- Go 1.27.0 src/regexp/regexp.go:925–1027. Model the contents emitted by
the eight internal iterators without early cancellation from the consumer. -/
def indexes (p : Compiled) (input : List Nat) (count groups : Nat) (limit : Int) :
    List (List Int) :=
  collectMatches p input count groups limit (input.length+1)

def matchBytes (input : List Nat) (start stop : Int) : List Nat :=
  (input.drop start.toNat).take (stop-start).toNat

def matchPair (input : List Nat) (indices : List Int) : List Nat :=
  matchBytes input indices[0]! indices[1]!

def submatches (input : List Nat) (indices : List Int) : List (Option (List Nat)) :=
  (List.range (indices.length / 2)).map fun i =>
    let start := indices[2*i]!
    if start < 0 then none else some (matchBytes input start indices[2*i+1]!)

private def collect (xs : List α) : Option (List α) :=
  if xs.isEmpty then none else some xs

/-- Go 1.27.0 src/regexp/regexp.go:1084–1093. Collect the matching text;
Go's byte slice and string wrappers have the same contents on nonnil input. -/
def findAll (p : Compiled) (input : List Nat) (limit : Int) : Option (List (List Nat)) :=
  collect ((indexes p input 2 0 limit).map (matchPair input))

/-- Go 1.27.0 src/regexp/regexp.go:1098–1107. Collect only overall indexes. -/
def findAllIndex (p : Compiled) (input : List Nat) (limit : Int) : Option (List (List Int)) :=
  collect ((indexes p input 2 0 limit).map (·.take 2))

/-- Go 1.27.0 src/regexp/regexp.go:1115–1117. Missing captures remain nil. -/
def findAllSubmatch (p : Compiled) (input : List Nat) (count groups : Nat) (limit : Int) :
    Option (List (List (Option (List Nat)))) :=
  collect ((indexes p input count groups limit).map (submatches input))

/-- Go 1.27.0 src/regexp/regexp.go:1125–1127. Missing captures are empty strings. -/
def findAllStringSubmatch (p : Compiled) (input : List Nat) (count groups : Nat) (limit : Int) :
    Option (List (List (List Nat))) :=
  (findAllSubmatch p input count groups limit).map (List.map (List.map (·.getD [])))

/-- Go 1.27.0 src/regexp/regexp.go:1135–1147. Collect padded capture indexes. -/
def findAllSubmatchIndex (p : Compiled) (input : List Nat) (count groups : Nat) (limit : Int) :
    Option (List (List Int)) :=
  collect (indexes p input count groups limit)

theorem findAll_zero (p : Compiled) (input : List Nat) : findAll p input 0 = none := by
  simp [findAll, indexes, matches_zero, collect]

theorem findAllIndex_zero (p : Compiled) (input : List Nat) : findAllIndex p input 0 = none := by
  simp [findAllIndex, indexes, matches_zero, collect]

theorem findAllSubmatch_zero (p : Compiled) (input : List Nat) (count groups : Nat) :
    findAllSubmatch p input count groups 0 = none := by
  simp [findAllSubmatch, indexes, matches_zero, collect]

theorem findAllStringSubmatch_zero (p : Compiled) (input : List Nat) (count groups : Nat) :
    findAllStringSubmatch p input count groups 0 = none := by
  simp [findAllStringSubmatch, findAllSubmatch_zero]

theorem findAllSubmatchIndex_zero (p : Compiled) (input : List Nat) (count groups : Nat) :
    findAllSubmatchIndex p input count groups 0 = none := by
  simp [findAllSubmatchIndex, indexes, matches_zero, collect]

end GoLean.Regexp.FindAll
