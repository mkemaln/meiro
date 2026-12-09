package scoring

type Config struct {
	First  int
	Second int
	Third  int
	Miss   int
}

func Default() Config { return Config{First: 100, Second: 70, Third: 40, Miss: -30} }

func (c Config) Points(attempt int) int {
	switch attempt {
	case 1:
		return c.First
	case 2:
		return c.Second
	case 3:
		return c.Third
	default:
		return c.Miss
	}
}
