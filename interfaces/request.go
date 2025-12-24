package interfaces

type Request interface {
	Param(string) string
	Input(path ...string) any
	String(path ...string) string
	Bool(path ...string) bool
	Booleanish(path ...string) bool
	Int(path ...string) int64
	Float(path ...string) float64
}
