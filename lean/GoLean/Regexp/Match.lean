import GoLean.Regexp.Execute

namespace GoLean.Regexp.Match

open Syntax.ProgramWalk (Inst)

structure Compiled where
  code : Array Inst
  start : Nat
  conditions : Nat
  minimum : Nat
  longest : Bool

/-- Go 1.27.0 src/regexp/regexp.go:499–513. Inputs are represented by
their bytes, including ordinary UTF-8 rune-reader output with byte widths. -/
def methodMatch (p : Compiled) (input : List Nat) : Bool :=
  Execution.doMatch p.code p.start p.conditions p.minimum p.longest none input

/-- Go 1.27.0 src/regexp/regexp.go:518–546. The compilation result is
supplied separately, including the error returned to the caller. -/
def packageMatch (p : Except Nat Compiled) (input : List Nat) : Bool × Option Nat :=
  match p with
  | .error e => (false, some e)
  | .ok re => (methodMatch re input, none)

theorem methodMatch_short (p : Compiled) (input : List Nat)
    (short : input.length < p.minimum) : methodMatch p input = false :=
  Execution.doMatch_short p.code p.start p.conditions p.minimum p.longest none input short

theorem packageMatch_error (e : Nat) (input : List Nat) :
    packageMatch (.error e) input = (false, some e) := rfl

end GoLean.Regexp.Match
