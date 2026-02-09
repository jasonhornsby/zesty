package scraper

type SiteConfig struct {
	Slug        string `yaml:"slug"`
	Name        string `yaml:"name"`
	TargetModel string `yaml:"target_model"`
	BaseURL     string `yaml:"base_url"`
	Fetcher     string `yaml:"fetcher"`
	Version     string `yaml:"version"`

	Indexing IndexingConfig `yaml:"indexing"`
	Detail   DetailConfig   `yaml:"detail"`
}

type IndexingConfig struct {
	EntrySelector     string `yaml:"entry_selector"`
	ContainerSelector string `yaml:"container_selector"`
	NameSelector      string `yaml:"name_selector"`
	URLSelector       string `yaml:"url_selector"`
	NextURLSelector   string `yaml:"next_url_selector"`
}

type DetailConfig struct {
	EntrySelector string        `yaml:"entry_selector"`
	Fields        []FieldConfig `yaml:"fields"`
}

type FieldConfig struct {
	Name     string `yaml:"name"`
	Selector string `yaml:"selector"`
	Attr     string `yaml:"attr,omitempty"`
	Regex    string `yaml:"regex,omitempty"`
	Format   string `yaml:"format,omitempty"`
	Default  string `yaml:"default,omitempty"`
}
