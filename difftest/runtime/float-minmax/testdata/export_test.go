package runtime

type GoLeanMinMaxFloat32 float32
type GoLeanMinMaxFloat64 float64

var GoLeanMin32 = fmin32
var GoLeanMin64 = fmin64
var GoLeanMax32 = fmax32
var GoLeanMax64 = fmax64
var GoLeanGenericMin32 = fmin[GoLeanMinMaxFloat32]
var GoLeanGenericMin64 = fmin[GoLeanMinMaxFloat64]
var GoLeanGenericMax32 = fmax[GoLeanMinMaxFloat32]
var GoLeanGenericMax64 = fmax[GoLeanMinMaxFloat64]
