package section

type NormalizeConfig struct {
	SortSteps bool `key:"sort_steps" flag:"sort" alias:"s" category:"ACTION OPTIONS" usage:"Sort ingredients into the steps that use them with Tandoor's AI step sort"`
}
