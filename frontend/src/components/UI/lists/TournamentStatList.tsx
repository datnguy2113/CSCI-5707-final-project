import useTournamentStartList from "../../../hooks/useTournamentStatList";
import TournamentStatCard from "../cards/TournamentStatCard";


const TournamentStatList = ({id} : {id: number}) => {
    const tournamentStats = useTournamentStartList(id);
    return (
        <table className="font-bold">
            <thead >
                <tr className="border-2 bg-[#EDDCC6]">
                    <td className="p-[1em]">Tournaments</td>
                    <td className="text-center">Games Played</td>
                    <td className="text-center">Average Score</td>
                </tr>
            </thead>
            <tbody>
                {tournamentStats.map(stat => (
                    <TournamentStatCard
                        stat={stat}
                    />
                ))}
            </tbody>
        </table>
        
    );
};

export default TournamentStatList;