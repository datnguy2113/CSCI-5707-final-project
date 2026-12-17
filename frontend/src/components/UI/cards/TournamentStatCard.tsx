import { useNavigate, useParams, useSearchParams } from "react-router";

export type TournamentStat = {
    tourid: number,
    name: string,
    avg_score: number,
    games_played: number
};

const TournamentStatCard = ({stat} : {stat: TournamentStat}) => {
    const {tid} = useParams();
    const navigate = useNavigate();
    return (
        <tr className="border-2 cursor-pointer" onClick={() => window.location.replace(`/team/${tid}?tourid=${stat.tourid}&state=games`)}>
            <td className="p-[1em]">{stat.name}</td>
            <td className="text-center">{stat.games_played}</td>
            <td className="text-center">{stat.avg_score}</td>
        </tr>
    );
};

export default TournamentStatCard;