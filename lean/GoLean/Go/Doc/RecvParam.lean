namespace GoLean.Go.Doc

/-- Only the dynamic identifier type and the presence of its pointer are read. -/
inductive RecvParamExpr where
  | other
  | ident (name : Option (List Nat))

/-- Go 1.27.0, src/go/doc/reader.go:59–64. Results model raw string bytes. -/
def recvParam : RecvParamExpr → Except Unit (List Nat)
  | .ident (some name) => .ok name
  | .ident none => .error ()
  | .other => .ok [66, 65, 68, 80, 65, 82, 65, 77]

theorem recvParam_ident (name : List Nat) : recvParam (.ident (some name)) = .ok name := rfl

theorem recvParam_nilIdent : recvParam (.ident none) = .error () := rfl

theorem recvParam_other : recvParam .other = .ok [66, 65, 68, 80, 65, 82, 65, 77] := rfl

end GoLean.Go.Doc
