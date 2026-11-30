namespace GoLean.Runtime.Concat

abbrev Bytes := List Nat

structure Operand where
  bytes : Bytes
  onStack : Bool := false

inductive Storage where
  | empty
  | operand
  | scratch
  | fresh
  deriving DecidableEq

structure Result where
  bytes : Bytes
  storage : Storage
  clearsScratch : Bool := false

private def assemble (xs : List Operand) : Bytes := xs.flatMap Operand.bytes

/-- runtime/string.go:29–62. Operand lengths are assumed to fit native int.
    The scan retains only the nonempty operands for the aliasing decision. -/
def concatstrings (buf : Bool) (xs : List Operand) : Result :=
  let nonEmpty := xs.filter fun x => !x.bytes.isEmpty
  let bytes := assemble xs
  let copied := if buf && bytes.length ≤ 32 then Storage.scratch else .fresh
  match nonEmpty with
  | [] => ⟨[], .empty, false⟩
  | [x] => if buf || !x.onStack then ⟨x.bytes, .operand, false⟩ else ⟨bytes, copied, false⟩
  | _ => ⟨bytes, copied, false⟩

/-- runtime/string.go:85–113 uses writable storage and explicitly resets a
    selected scratch buffer before writing the concatenated bytes. -/
def concatbytes (buf : Bool) (xs : List Operand) : Result :=
  let bytes := assemble xs
  if bytes.isEmpty then ⟨[], .empty, false⟩
  else if buf && bytes.length ≤ 32 then ⟨bytes, .scratch, true⟩
  else ⟨bytes, .fresh, false⟩

theorem concatstrings_empty (buf : Bool) : (concatstrings buf []).storage = .empty := rfl

theorem concatstrings_single (b : Nat) (rest : Bytes) :
    (concatstrings false [⟨b :: rest, false⟩]).storage = .operand := rfl

theorem concatbytes_scratch (xs : List Operand) (h : (assemble xs).isEmpty = false)
    (small : (assemble xs).length ≤ 32) :
    (concatbytes true xs).clearsScratch = true := by
  simp [concatbytes, h, small]

theorem concatbytes_empty (buf : Bool) : (concatbytes buf []).storage = .empty := rfl

def concatstring2 (buf : Bool) (a b : Operand) : Result := concatstrings buf [a, b]
theorem concatstring2_delegates (buf : Bool) (a b : Operand) :
    concatstring2 buf a b = concatstrings buf [a, b] := rfl

def concatstring3 (buf : Bool) (a b c : Operand) : Result := concatstrings buf [a, b, c]
theorem concatstring3_delegates (buf : Bool) (a b c : Operand) :
    concatstring3 buf a b c = concatstrings buf [a, b, c] := rfl

def concatstring4 (buf : Bool) (a b c d : Operand) : Result := concatstrings buf [a, b, c, d]
theorem concatstring4_delegates (buf : Bool) (a b c d : Operand) :
    concatstring4 buf a b c d = concatstrings buf [a, b, c, d] := rfl

def concatstring5 (buf : Bool) (a b c d e : Operand) : Result := concatstrings buf [a, b, c, d, e]
theorem concatstring5_delegates (buf : Bool) (a b c d e : Operand) :
    concatstring5 buf a b c d e = concatstrings buf [a, b, c, d, e] := rfl

def concatbyte2 (buf : Bool) (a b : Operand) : Result := concatbytes buf [a, b]
theorem concatbyte2_delegates (buf : Bool) (a b : Operand) :
    concatbyte2 buf a b = concatbytes buf [a, b] := rfl

def concatbyte3 (buf : Bool) (a b c : Operand) : Result := concatbytes buf [a, b, c]
theorem concatbyte3_delegates (buf : Bool) (a b c : Operand) :
    concatbyte3 buf a b c = concatbytes buf [a, b, c] := rfl

def concatbyte4 (buf : Bool) (a b c d : Operand) : Result := concatbytes buf [a, b, c, d]
theorem concatbyte4_delegates (buf : Bool) (a b c d : Operand) :
    concatbyte4 buf a b c d = concatbytes buf [a, b, c, d] := rfl

def concatbyte5 (buf : Bool) (a b c d e : Operand) : Result := concatbytes buf [a, b, c, d, e]
theorem concatbyte5_delegates (buf : Bool) (a b c d e : Operand) :
    concatbyte5 buf a b c d e = concatbytes buf [a, b, c, d, e] := rfl

end GoLean.Runtime.Concat
