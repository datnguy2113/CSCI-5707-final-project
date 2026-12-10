export type Tournament = {
    id: number,
    name: string
}

type TournamentCardsType = {
    tournament: Tournament
}

const TournamentCards = ({tournament}: TournamentCardsType) => {
    return (
        <div>
            <p>{tournament.name}</p>
        </div>
    );
};

export default TournamentCards;