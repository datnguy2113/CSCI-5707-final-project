import useTournamentList from "../../../hooks/useTournamentList";
import type { Tournament } from "../cards/TournamentCards";
import TournamentCards from "../cards/TournamentCards";


const TournamentList = () =>{
    const tournaments = useTournamentList();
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