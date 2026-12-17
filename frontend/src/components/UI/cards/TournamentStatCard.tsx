import { useNavigate } from "react-router";

export type TournamentStat = {
    tourid: number,
    name: string,
    avg_score: number,
    games_played: number
};

const TournamentStatCard = ({stat} : {stat: TournamentStat}) => {
    const navigate = useNavigate();
    return (
        <tr className="border-2" onClick={() => navigate(`/team/${0}?tourid=${stat.tourid}&state=tournaments`)}>
            <td className="p-[1em]">{stat.name}</td>
            <td className="text-center">{stat.games_played}</td>
            <td className="text-center">{stat.avg_score}</td>
        </tr>
    );
};

export default TournamentStatCard;