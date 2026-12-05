import GoLean.Regexp.AllIterators

namespace GoLean.Regexp.UnlimitedIterators

open Match (Compiled)
open AllIterators

/-- Go 1.27.0 src/regexp/regexp.go:1030–1037. Delegate without a match limit. -/
def text (p : Compiled) (input : List Nat) (receive : Nat) : List (List Nat) :=
  allText p input (-1) receive

/-- Go 1.27.0 src/regexp/regexp.go:1040–1047. Delegate without a match limit. -/
def indexes (p : Compiled) (input : List Nat) (receive : Nat) : List (List Int) :=
  allIndex p input (-1) receive

/-- Go 1.27.0 src/regexp/regexp.go:1053–1055. Yield byte captures without a match limit. -/
def byteSubmatches (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    List (List (Option (List Nat))) :=
  allSubmatch p input count groups (-1) receive

/-- Go 1.27.0 src/regexp/regexp.go:1061–1063. Yield string captures without a match limit. -/
def stringSubmatches (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    List (List (List Nat)) :=
  allStringSubmatch p input count groups (-1) receive

/-- Go 1.27.0 src/regexp/regexp.go:1069–1079. Yield capture indexes without a match limit. -/
def submatchIndexes (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    List (List Int) :=
  allSubmatchIndex p input count groups (-1) receive

theorem text_unlimited (p : Compiled) (input : List Nat) (receive : Nat) :
    text p input receive = allText p input (-1) receive := rfl

theorem indexes_unlimited (p : Compiled) (input : List Nat) (receive : Nat) :
    indexes p input receive = allIndex p input (-1) receive := rfl

theorem byteSubmatches_unlimited (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    byteSubmatches p input count groups receive = allSubmatch p input count groups (-1) receive := rfl

theorem stringSubmatches_unlimited (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    stringSubmatches p input count groups receive =
      allStringSubmatch p input count groups (-1) receive := rfl

theorem submatchIndexes_unlimited (p : Compiled) (input : List Nat) (count groups receive : Nat) :
    submatchIndexes p input count groups receive =
      allSubmatchIndex p input count groups (-1) receive := rfl

end GoLean.Regexp.UnlimitedIterators
