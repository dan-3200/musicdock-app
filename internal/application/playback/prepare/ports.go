package prepare

type Engine interface {
	Prepare(string) (string, error)
}
