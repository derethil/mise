package section

type ImportConfig struct {
	AssignKeywords bool `key:"keywords" flag:"keyword" alias:"k" category:"ACTION OPTIONS" usage:"Assign keywords to the imported recipe using your keyword schema"`
	SortSteps      bool `key:"sort_steps" flag:"sort-steps" alias:"s" category:"ACTION OPTIONS" usage:"Sort ingredients into the steps that use them with Tandoor's AI step sort (Tandoor 2.6.15+)"`
}
