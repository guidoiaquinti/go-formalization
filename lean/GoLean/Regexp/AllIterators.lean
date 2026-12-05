import GoLean.Regexp.FindAll

namespace GoLean.Regexp.AllIterators

open Match (Compiled)
open FindIteration (collectMatches matches_zero)
open FindAll (matchPair submatches)

/-- Go 1.27.0 src/regexp/regexp.go:926–945. Project each overall match
to text. The callback returns false on the receive-th invocation. -/
def allText (p : Compiled) (input : List Nat) (limit : Int) (receive : Nat) :
    List (List Nat) :=
  (collectMatches p input 2 0 limit receive).map (matchPair input)

/-- Go 1.27.0 src/regexp/regexp.go:948–967. Yield only overall indexes. -/
def allIndex (p : Compiled) (input : List Nat) (limit : Int) (receive : Nat) :
    List (List Int) :=
  (collectMatches p input 2 0 limit receive).map (·.take 2)

/-- Go 1.27.0 src/regexp/regexp.go:971–986. Yield capture byte slices,
including absent captures. -/
def allSubmatch (p : Compiled) (input : List Nat) (count groups : Nat)
    (limit : Int) (receive : Nat) : List (List (Option (List Nat))) :=
  (collectMatches p input count groups limit receive).map (submatches input)

/-- Go 1.27.0 src/regexp/regexp.go:989–1004. Yield captures as strings,
using empty strings for absent captures. -/
def allStringSubmatch (p : Compiled) (input : List Nat) (count groups : Nat)
    (limit : Int) (receive : Nat) : List (List (List Nat)) :=
  (allSubmatch p input count groups limit receive).map (List.map (·.getD []))

/-- Go 1.27.0 src/regexp/regexp.go:1007–1027. Observe the capture index
values received by the callback. -/
def allSubmatchIndex (p : Compiled) (input : List Nat) (count groups : Nat)
    (limit : Int) (receive : Nat) : List (List Int) :=
  collectMatches p input count groups limit receive

theorem allText_zero (p : Compiled) (input : List Nat) (receive : Nat) :
    allText p input 0 receive = [] := by simp [allText, matches_zero]

theorem allIndex_zero (p : Compiled) (input : List Nat) (receive : Nat) :
    allIndex p input 0 receive = [] := by simp [allIndex, matches_zero]

theorem allSubmatch_zero (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    allSubmatch p input count groups 0 receive = [] := by simp [allSubmatch, matches_zero]

theorem allStringSubmatch_zero (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    allStringSubmatch p input count groups 0 receive = [] := by
  simp [allStringSubmatch, allSubmatch_zero]

theorem allSubmatchIndex_zero (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    allSubmatchIndex p input count groups 0 receive = [] := by simp [allSubmatchIndex, matches_zero]

end GoLean.Regexp.AllIterators
