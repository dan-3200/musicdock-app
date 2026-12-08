package prepare

func Execute(engine Engine, input Input) (string, error) {
	return engine.Prepare(input.URL)
}
