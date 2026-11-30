namespace GoLean.Math.Big

/-- Go 1.27.0 math/big/float.go:20,1196–1207. With the pinned debug
    constant false, the two operands are never read. -/
def validateBinaryOperands : Except String Unit :=
  .error "validateBinaryOperands called but debugFloat is not set"

theorem validateBinaryOperands_production :
    validateBinaryOperands = .error "validateBinaryOperands called but debugFloat is not set" := rfl

end GoLean.Math.Big
