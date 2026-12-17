package tournament

type Tournament struct {
	Tourid   int64  `json:"tourid"`
	Name     string `json:"name"`
	Day      int    `json:"day"`
	Month    int    `json:"month"`
	Year     int    `json:"year"`
	TeamsNum int    `json:"teams_num"`
}

type TournamentStatForTeam struct {
	Tourid      int64   `json:"tourid"`
	Name        string  `json:"name"`
	GamesPlayed int     `json:"games_played"`
	AvgScore    float64 `json:"avg_score"`
}

type TournamentBuilder struct {
	tournament Tournament
}

func NewTournamentBuilder() *TournamentBuilder {
	return &TournamentBuilder{
		tournament: Tournament{},
	}
}

func (builder *TournamentBuilder) Tourid(tourid int64) *TournamentBuilder {
	builder.tournament.Tourid = tourid
	return builder
}

func (builder *TournamentBuilder) Name(name string) *TournamentBuilder {
	builder.tournament.Name = name
	return builder
}
