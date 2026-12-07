package tournament

type Tournament struct {
	Tourid int64 `json:"tourid"`
	Name string	`json:"name"`
}

type TournamentBuilder struct {
	tournament Tournament
}

func NewTournamentBuilder() *TournamentBuilder {
	return &TournamentBuilder{
		tournament: Tournament{},
	}
}

func (builder *TournamentBuilder) Tourid(tourid int64) *TournamentBuilder{
	builder.tournament.Tourid = tourid
	return builder
}

func (builder *TournamentBuilder) Name(name string) *TournamentBuilder {
	builder.tournament.Name = name
	return builder
}

