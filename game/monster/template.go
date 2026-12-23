package monster

type HP int64
type Attack int64

type Template struct {
	Name         string
	HealthPoints HP
	Attack       Attack
}
