import { Link } from "react-router";

export type Tournament = {
    tourid: number,
    name: string
}

type TournamentCardsType = {
    tournament: Tournament
}

const TournamentCards = ({tournament}: TournamentCardsType) => {
    return (
        <Link to={`/tournament/team?tourid=${tournament.tourid}`}>
            <div className="border-[0.2em] p-[1.5em] cursor-pointer">
                <p className="font-bold text-2xl">{tournament.name}</p>
            </div>
        </Link>
    );
};

export default TournamentCards;