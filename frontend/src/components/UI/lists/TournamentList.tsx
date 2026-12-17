import useTournamentList from "../../../hooks/useTournamentList";
import type { Tournament } from "../cards/TournamentCards";
import TournamentCards from "../cards/TournamentCards";


const TournamentList = () =>{
    const tournaments = useTournamentList();
    return (
        <table>
            <thead className="bg-[#EDDCC6]">
                <tr className="text-2xl border-2">
                    <th className="text-left p-[1em]">Tournaments</th>
                    <th>Time</th>
                    <th>Participants</th>
                </tr>
            </thead>
            <tbody>
                {tournaments.map(tournament => (
                    <TournamentCards
                        tournament={tournament}
                    />
                ))}
            </tbody>
        </table>
    );
};

export default TournamentList;