package schema

var ModelRegistry = map[string]func() any{
	"EventSchema": func() any {
		return &EventSchema{}
	},
}
