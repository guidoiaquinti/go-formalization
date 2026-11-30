package runtime

type GoLeanFloatLogic32 float32
type GoLeanFloatLogic64 float64

var GoLeanFloatOr32 = forbits[GoLeanFloatLogic32]
var GoLeanFloatOr64 = forbits[GoLeanFloatLogic64]
var GoLeanFloatAnd32 = fandbits[GoLeanFloatLogic32]
var GoLeanFloatAnd64 = fandbits[GoLeanFloatLogic64]
