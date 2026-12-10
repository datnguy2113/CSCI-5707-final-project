import type { Tournament } from "../cards/TournamentCards";
import TournamentCards from "../cards/TournamentCards";

type TournamentListType = {
    tournaments: Tournament[]
}

const TournamentList = ({tournaments} : TournamentListType) =>{
    return (
        <div>
            {tournaments.map(tournament => (
                <TournamentCards
                    tournament={tournament}
                />
            ))}
        </div>
    );
};

export default TournamentList;