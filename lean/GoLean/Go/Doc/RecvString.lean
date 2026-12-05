import Init.Data.List.Lemmas
import GoLean.Go.Doc.RecvParam

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

inductive ReceiverExpr where
  | ident (name : Option Bytes)
  | star (target : Option ReceiverExpr)
  | index (target : ReceiverExpr) (arg : RecvParamExpr)
  | indexList (target : ReceiverExpr) (args : List RecvParamExpr)
  | nilIndex
  | nilIndexList
  | other

private def badRecv : Bytes := [66, 65, 68, 82, 69, 67, 86]
private def renderParam (arg : RecvParamExpr) : Option Bytes := (recvParam arg).toOption

private def writeParams : List RecvParamExpr → Option Bytes
  | [] => some []
  | arg :: rest => do
    let arg ← renderParam arg
    return [44, 32] ++ arg ++ (← writeParams rest)

/-- Go 1.27.0, src/go/doc/reader.go:32–64. None represents a panic
    when a matched AST pointer is nil. A nil interface or unsupported
    node follows the ordinary BADRECV or BADPARAM fallback. -/
def recvString : ReceiverExpr → Option Bytes
  | .ident name => name
  | .star none | .nilIndex | .nilIndexList => none
  | .star (some target) => (recvString target).map (42 :: ·)
  | .index target arg => do
    let base ← recvString target
    let param ← renderParam arg
    return base ++ [91] ++ param ++ [93]
  | .indexList _ [] | .other => some badRecv
  | .indexList target (arg :: rest) => do
    let base ← recvString target
    let param ← renderParam arg
    let suffix ← writeParams rest
    return base ++ [91] ++ param ++ suffix ++ [93]

private structure ReceiverParts where
  stars : Nat
  base : Bytes
  args : List (List Bytes)

private def paramGroup (params : List Bytes) : Bytes :=
  [91] ++ List.intercalate [44, 32] params ++ [93]

private def ReceiverParts.bytes (parts : ReceiverParts) : Bytes :=
  List.replicate parts.stars 42 ++ parts.base ++ parts.args.flatMap paramGroup

private def partsOf : ReceiverExpr → Option ReceiverParts
  | .ident name => name.map (fun base => ⟨0, base, []⟩)
  | .star none | .nilIndex | .nilIndexList => none
  | .star (some target) => (partsOf target).map (fun parts => {parts with stars := parts.stars + 1})
  | .index target arg => do
    let parts ← partsOf target
    let param ← renderParam arg
    return {parts with args := parts.args ++ [[param]]}
  | .indexList _ [] | .other => some ⟨0, badRecv, []⟩
  | .indexList target (arg :: rest) => do
    let parts ← partsOf target
    let params ← (arg :: rest).mapM renderParam
    return {parts with args := parts.args ++ [params]}

private theorem writeParams_spec (head : Bytes) (tail : List RecvParamExpr) :
    ((writeParams tail).map (head ++ ·)) =
      (tail.mapM renderParam).map (fun params => List.intercalate [44, 32] (head :: params)) := by
  induction tail generalizing head with
  | nil => simp [writeParams]
  | cons arg rest ih =>
    cases h : renderParam arg with
    | none => simp [writeParams, h]
    | some arg =>
      cases t : rest.mapM renderParam with
      | none =>
        have failure := ih arg
        rw [t] at failure
        cases w : writeParams rest <;> simp_all [writeParams]
      | some args =>
        have eq := ih arg
        rw [t] at eq
        cases w : writeParams rest with
        | none => simp [w] at eq
        | some bytes =>
          simp only [w, Option.map_some, Option.some.injEq] at eq
          simp [writeParams, h, t, w, List.intercalate_cons_cons, ← eq, List.append_assoc]

/-- Every successful receiver has a byte-exact normal form consisting of
    all stars, the base name, and bracketed parameter groups from inside
    to outside. Both forms return none on dereferenced nil AST nodes. -/
theorem recvString_spec (expr : ReceiverExpr) :
    recvString expr = (partsOf expr).map ReceiverParts.bytes := by
  induction expr using recvString.induct with
  | case1 name => cases name <;> simp [recvString, partsOf, ReceiverParts.bytes]
  | case2 | case3 | case4 => rfl
  | case5 target ih =>
    rw [recvString, partsOf, ih]
    cases h : partsOf target <;> simp [ReceiverParts.bytes, List.replicate_succ]
  | case6 target arg ih =>
    simp only [recvString, partsOf, ih]
    cases b : partsOf target <;> cases a : renderParam arg <;>
      simp [ReceiverParts.bytes, paramGroup, List.append_assoc]
  | case7 | case8 => rfl
  | case9 target arg rest ih =>
    simp only [recvString, partsOf, ih]
    cases b : partsOf target with
    | none => rfl
    | some parts =>
      cases a : renderParam arg with
      | none => simp [a]
      | some param =>
        have groups := writeParams_spec param rest
        cases w : writeParams rest <;> cases t : rest.mapM renderParam <;>
          simp_all [ReceiverParts.bytes, paramGroup, List.append_assoc]
        simpa [List.append_assoc] using congrArg (· ++ [93]) groups

end GoLean.Go.Doc
