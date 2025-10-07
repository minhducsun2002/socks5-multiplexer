package structures

type Route struct {
	Prefix string `yaml:"prefix"`
	Target string `yaml:"target"`
	Index  int    `yaml:"-"`
}

type Config struct {
	Routing []Route `yaml:"routing"`
}
